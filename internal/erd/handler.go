package erd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Handler struct{}
type record map[string]any

type diagram struct {
	ID    any    `json:"id"`
	Title string `json:"title"`
	Data  any    `json:"data"`
	Raw   record `json:"raw,omitempty"`
}

func (Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodOptions {
		w.Header().Set("Allow", "GET, POST, PUT, OPTIONS")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.URL.Path == "/_app/health" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost && r.Method != http.MethodPut {
		w.Header().Set("Allow", "GET, POST, PUT, OPTIONS")
		writeError(w, 405, "method_not_allowed", "Metode ini tidak didukung.")
		return
	}
	ctx := r.Context()
	conn, err := connect(ctx)
	if err != nil {
		writeError(w, 503, "database_unavailable", err.Error())
		return
	}
	defer conn.Close(ctx)
	if r.Method == http.MethodGet {
		rows, err := conn.Query(ctx, `SELECT to_jsonb(t) FROM tools.erd_diagram AS t LIMIT 500`)
		if err != nil {
			writeError(w, 503, "diagram_read_failed", explain(err))
			return
		}
		defer rows.Close()
		out := make([]diagram, 0)
		for rows.Next() {
			var b []byte
			if err := rows.Scan(&b); err != nil {
				writeError(w, 500, "decode_failed", "Baris diagram tidak dapat dibaca.")
				return
			}
			var raw record
			if json.Unmarshal(b, &raw) != nil {
				continue
			}
			out = append(out, normalize(raw))
		}
		if err := rows.Err(); err != nil {
			writeError(w, 503, "diagram_read_failed", explain(err))
			return
		}
		writeJSON(w, 200, map[string]any{"diagrams": out})
		return
	}
	var input struct {
		ID    any             `json:"id"`
		Title string          `json:"title"`
		Data  json.RawMessage `json:"data"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&input); err != nil {
		writeError(w, 400, "invalid_json", "Body harus berupa JSON valid berisi title dan data.")
		return
	}
	if strings.TrimSpace(input.Title) == "" || len(input.Data) == 0 || !json.Valid(input.Data) {
		writeError(w, 400, "invalid_diagram", "Nama diagram dan data ERD JSON wajib diisi.")
		return
	}
	var data any
	if err := json.Unmarshal(input.Data, &data); err != nil {
		writeError(w, 400, "invalid_diagram", "Data ERD harus berupa JSON.")
		return
	}
	if input.ID == nil || strings.TrimSpace(fmt.Sprint(input.ID)) == "" {
		id, err := insert(ctx, conn, input.Title, input.Data)
		if err != nil {
			writeError(w, 422, "diagram_save_failed", explain(err))
			return
		}
		writeJSON(w, 201, map[string]any{"diagram": diagram{ID: id, Title: input.Title, Data: data}})
		return
	}
	if err := update(ctx, conn, input.ID, input.Title, input.Data); err != nil {
		writeError(w, 422, "diagram_save_failed", explain(err))
		return
	}
	writeJSON(w, 200, map[string]any{"diagram": diagram{ID: input.ID, Title: input.Title, Data: data}})
}

func connect(ctx context.Context) (*pgx.Conn, error) {
	dsn := strings.TrimSpace(os.Getenv("NEON_DATABASE_URL"))
	if dsn == "" {
		return nil, errors.New("Secret NEON_DATABASE_URL belum dikonfigurasi di environment server.")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return nil, errors.New("NEON_DATABASE_URL bukan URL PostgreSQL yang valid.")
	}
	c, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, errors.New("Koneksi Neon gagal. Periksa URL dan akses jaringan database.")
	}
	return c, nil
}
func normalize(raw record) diagram {
	id := pick(raw, "id", "erd_id", "uuid", "diagram_id")
	title := fmt.Sprint(pick(raw, "name", "title", "diagram_name", "label"))
	if title == "<nil>" || title == "" {
		title = "Diagram tanpa nama"
	}
	data := pick(raw, "diagram_data", "diagram_json", "erd_json", "definition", "diagram", "content", "data", "schema_json", "schema")
	if data == nil {
		data = raw
	}
	if s, ok := data.(string); ok {
		var parsed any
		if json.Unmarshal([]byte(s), &parsed) == nil {
			data = parsed
		}
	}
	return diagram{ID: id, Title: title, Data: data, Raw: raw}
}
func pick(m record, keys ...string) any {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			return v
		}
	}
	return nil
}
func columns(ctx context.Context, c *pgx.Conn) (map[string]string, string, error) {
	rows, err := c.Query(ctx, `SELECT column_name, data_type FROM information_schema.columns WHERE table_schema='tools' AND table_name='erd_diagram' ORDER BY ordinal_position`)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	cols := map[string]string{}
	for rows.Next() {
		var n, t string
		if err := rows.Scan(&n, &t); err != nil {
			return nil, "", err
		}
		cols[n] = t
	}
	if len(cols) == 0 {
		return nil, "", errors.New("Tabel tools.erd_diagram tidak ditemukan pada database ini.")
	}
	var pk string
	_ = c.QueryRow(ctx, `SELECT a.attname FROM pg_index i JOIN pg_attribute a ON a.attrelid=i.indrelid AND a.attnum=ANY(i.indkey) WHERE i.indrelid='tools.erd_diagram'::regclass AND i.indisprimary LIMIT 1`).Scan(&pk)
	if pk == "" {
		for _, k := range []string{"id", "erd_id", "diagram_id"} {
			if _, ok := cols[k]; ok {
				pk = k
				break
			}
		}
	}
	if pk == "" {
		return cols, "", errors.New("Kolom primary key tidak dikenali; diperlukan salah satu id, erd_id, atau diagram_id.")
	}
	return cols, pk, nil
}
func dataCol(cols map[string]string) string {
	for _, k := range []string{"diagram_data", "diagram_json", "erd_json", "definition", "diagram", "content", "data", "schema_json", "schema"} {
		if _, ok := cols[k]; ok {
			return k
		}
	}
	return ""
}
func insert(ctx context.Context, c *pgx.Conn, title string, data []byte) (any, error) {
	cols, _, err := columns(ctx, c)
	if err != nil {
		return nil, err
	}
	d := dataCol(cols)
	if d == "" {
		return nil, errors.New("Kolom JSON diagram tidak dikenali. Tambahkan kolom diagram_data, diagram_json, erd_json, definition, diagram, content, data, schema_json, atau schema.")
	}
	name := ""
	for _, k := range []string{"name", "title", "diagram_name", "label"} {
		if _, ok := cols[k]; ok {
			name = k
			break
		}
	}
	var q string
	var args []any
	if name != "" {
		q = fmt.Sprintf(`INSERT INTO tools.erd_diagram (%q,%q) VALUES ($1,$2::jsonb) RETURNING to_jsonb(tools.erd_diagram.*)`, name, d)
		args = []any{title, string(data)}
	} else {
		q = fmt.Sprintf(`INSERT INTO tools.erd_diagram (%q) VALUES ($1::jsonb) RETURNING to_jsonb(tools.erd_diagram.*)`, d)
		args = []any{string(data)}
	}
	var b []byte
	if err := c.QueryRow(ctx, q, args...).Scan(&b); err != nil {
		return nil, err
	}
	var raw record
	_ = json.Unmarshal(b, &raw)
	return pick(raw, "id", "erd_id", "uuid", "diagram_id"), nil
}
func update(ctx context.Context, c *pgx.Conn, id any, title string, data []byte) error {
	cols, pk, err := columns(ctx, c)
	if err != nil {
		return err
	}
	d := dataCol(cols)
	if d == "" {
		return errors.New("Kolom JSON diagram tidak dikenali pada tools.erd_diagram.")
	}
	name := ""
	for _, k := range []string{"name", "title", "diagram_name", "label"} {
		if _, ok := cols[k]; ok {
			name = k
			break
		}
	}
	var tag pgconn.CommandTag
	if name != "" {
		tag, err = c.Exec(ctx, fmt.Sprintf(`UPDATE tools.erd_diagram SET %q=$1,%q=$2::jsonb WHERE %q::text=$3`, name, d, pk), title, string(data), fmt.Sprint(id))
	} else {
		tag, err = c.Exec(ctx, fmt.Sprintf(`UPDATE tools.erd_diagram SET %q=$1::jsonb WHERE %q::text=$2`, d, pk), string(data), fmt.Sprint(id))
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("Diagram tidak ditemukan untuk ID tersebut.")
	}
	return nil
}
func explain(err error) string {
	if err == nil {
		return "Kesalahan tidak diketahui."
	}
	s := err.Error()
	if strings.Contains(s, "relation") && strings.Contains(s, "does not exist") {
		return "Tabel tools.erd_diagram tidak ditemukan. Pastikan database Neon yang dipilih benar."
	}
	return "Operasi database gagal. Periksa skema tools.erd_diagram dan tipe kolom diagram."
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{"error": msg, "code": code})
}
