package erd

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const schemaName = "tools"

type Handler struct{}
type Schema struct {
	Name          string          `json:"schema"`
	Schemas       []string        `json:"schemas"`
	Tables        []Table         `json:"tables"`
	Relationships []Relationship  `json:"relationships"`
	Diagrams      []StoredDiagram `json:"diagrams,omitempty"`
}
type StoredDiagram struct {
	ID         int64  `json:"id"`
	SchemaName string `json:"schemaName"`
	Diagram    any    `json:"diagram"`
	CreatedAt  string `json:"createdAt"`
}
type Table struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Columns     []Column `json:"columns"`
}
type Column struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Nullable    bool   `json:"nullable"`
	Default     string `json:"default,omitempty"`
	PrimaryKey  bool   `json:"primaryKey"`
	Description string `json:"description,omitempty"`
}
type Relationship struct {
	ID           string `json:"id"`
	SourceTable  string `json:"sourceTable"`
	SourceColumn string `json:"sourceColumn"`
	TargetTable  string `json:"targetTable"`
	TargetColumn string `json:"targetColumn"`
}

func (Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == "/_app/health" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Endpoint skema hanya mendukung GET.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	conn, err := connect(ctx)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "database_unavailable", err.Error())
		return
	}
	defer conn.Close(ctx)
	schema := strings.TrimSpace(r.URL.Query().Get("schema"))
	if schema == "" {
		schema = schemaName
	}
	if len(schema) > 63 {
		writeError(w, http.StatusBadRequest, "invalid_schema", "Nama schema melebihi batas identifier PostgreSQL.")
		return
	}
	result, err := readSchema(ctx, conn, schema)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "schema_read_failed", err.Error())
		return
	}
	result.Diagrams, err = readStoredDiagrams(ctx, conn)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "diagram_read_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func readStoredDiagrams(ctx context.Context, conn *pgx.Conn) ([]StoredDiagram, error) {
	rows, err := conn.Query(ctx, `SELECT id, schema_name, diagram, created_at::text FROM tools."erd-diagram" ORDER BY id`)
	if err != nil {
		return nil, errors.New("Tidak dapat membaca tabel tools.erd-diagram.")
	}
	defer rows.Close()
	result := []StoredDiagram{}
	for rows.Next() {
		var item StoredDiagram
		var raw string
		if err := rows.Scan(&item.ID, &item.SchemaName, &raw, &item.CreatedAt); err != nil {
			return nil, errors.New("Rekaman diagram tidak dapat diproses.")
		}
		var parsed any
		if json.Unmarshal([]byte(raw), &parsed) == nil {
			item.Diagram = parsed
		} else {
			item.Diagram = raw
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.New("Gagal membaca rekaman dari tools.erd-diagram.")
	}
	return result, nil
}

func listSchemas(ctx context.Context, conn *pgx.Conn) ([]string, error) {
	rows, err := conn.Query(ctx, `SELECT schema_name FROM information_schema.schemata WHERE schema_name NOT LIKE 'pg_%' AND schema_name <> 'information_schema' ORDER BY schema_name`)
	if err != nil {
		return nil, errors.New("Tidak dapat membaca daftar schema PostgreSQL.")
	}
	defer rows.Close()
	result := []string{}
	for rows.Next() {
		var schema string
		if err := rows.Scan(&schema); err != nil {
			return nil, errors.New("Nama schema tidak dapat diproses.")
		}
		result = append(result, schema)
	}
	if err := rows.Err(); err != nil {
		return nil, errors.New("Gagal membaca daftar schema PostgreSQL.")
	}
	return result, nil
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
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, errors.New("Koneksi Neon gagal. Periksa URL dan akses database.")
	}
	return conn, nil
}

func readSchema(ctx context.Context, conn *pgx.Conn, schemaName string) (Schema, error) {
	availableSchemas, err := listSchemas(ctx, conn)
	if err != nil {
		return Schema{}, err
	}
	result := Schema{Name: schemaName, Schemas: availableSchemas, Tables: []Table{}, Relationships: []Relationship{}}
	tables := make(map[string]int)
	rows, err := conn.Query(ctx, `
		SELECT t.table_name, COALESCE(obj_description(format('%I.%I', t.table_schema, t.table_name)::regclass, 'pg_class'), '')
		FROM information_schema.tables AS t
		WHERE t.table_schema = $1 AND t.table_type = 'BASE TABLE'
		ORDER BY t.table_name`, schemaName)
	if err != nil {
		return result, errors.New("Tidak dapat membaca daftar tabel pada schema tools.")
	}
	for rows.Next() {
		var table Table
		if err := rows.Scan(&table.Name, &table.Description); err != nil {
			rows.Close()
			return result, errors.New("Metadata tabel tidak dapat diproses.")
		}
		table.Columns = []Column{}
		tables[table.Name] = len(result.Tables)
		result.Tables = append(result.Tables, table)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return result, errors.New("Gagal membaca daftar tabel pada schema tools.")
	}
	rows.Close()

	columns, err := conn.Query(ctx, `
		SELECT c.table_name, c.column_name, c.data_type,
		       c.is_nullable = 'YES', COALESCE(c.column_default, ''),
		       EXISTS (
		           SELECT 1
		           FROM information_schema.table_constraints AS tc
		           JOIN information_schema.key_column_usage AS kcu
		             ON kcu.constraint_catalog = tc.constraint_catalog
		            AND kcu.constraint_schema = tc.constraint_schema
		            AND kcu.constraint_name = tc.constraint_name
		            AND kcu.table_schema = tc.table_schema
		            AND kcu.table_name = tc.table_name
		           WHERE tc.constraint_type = 'PRIMARY KEY'
		             AND tc.table_schema = c.table_schema
		             AND tc.table_name = c.table_name
		             AND kcu.column_name = c.column_name
		       ),
		       COALESCE(col_description(format('%I.%I', c.table_schema, c.table_name)::regclass, c.ordinal_position), '')
		FROM information_schema.columns AS c
		WHERE c.table_schema = $1
		ORDER BY c.table_name, c.ordinal_position`, schemaName)
	if err != nil {
		return result, errors.New("Tidak dapat membaca kolom pada schema tools.")
	}
	for columns.Next() {
		var tableName string
		var column Column
		if err := columns.Scan(&tableName, &column.Name, &column.Type, &column.Nullable, &column.Default, &column.PrimaryKey, &column.Description); err != nil {
			columns.Close()
			return result, errors.New("Metadata kolom tidak dapat diproses.")
		}
		if index, ok := tables[tableName]; ok {
			result.Tables[index].Columns = append(result.Tables[index].Columns, column)
		}
	}
	if err := columns.Err(); err != nil {
		columns.Close()
		return result, errors.New("Gagal membaca kolom pada schema tools.")
	}
	columns.Close()

	fks, err := conn.Query(ctx, `
		SELECT con.conname, src.relname, srcatt.attname, tgt.relname, tgtatt.attname
		FROM pg_constraint AS con
		JOIN pg_class AS src ON src.oid = con.conrelid
		JOIN pg_namespace AS src_ns ON src_ns.oid = src.relnamespace
		JOIN pg_class AS tgt ON tgt.oid = con.confrelid
		JOIN pg_namespace AS tgt_ns ON tgt_ns.oid = tgt.relnamespace
		JOIN LATERAL unnest(con.conkey) WITH ORDINALITY AS src_key(attnum, pos) ON true
		JOIN LATERAL unnest(con.confkey) WITH ORDINALITY AS tgt_key(attnum, pos) ON tgt_key.pos = src_key.pos
		JOIN pg_attribute AS srcatt ON srcatt.attrelid = src.oid AND srcatt.attnum = src_key.attnum
		JOIN pg_attribute AS tgtatt ON tgtatt.attrelid = tgt.oid AND tgtatt.attnum = tgt_key.attnum
		WHERE con.contype = 'f' AND src_ns.nspname = $1 AND tgt_ns.nspname = $1
		ORDER BY src.relname, con.conname, src_key.pos`, schemaName)
	if err != nil {
		return result, errors.New("Tidak dapat membaca relasi foreign key pada schema tools.")
	}
	for fks.Next() {
		var rel Relationship
		if err := fks.Scan(&rel.ID, &rel.SourceTable, &rel.SourceColumn, &rel.TargetTable, &rel.TargetColumn); err != nil {
			fks.Close()
			return result, errors.New("Metadata foreign key tidak dapat diproses.")
		}
		result.Relationships = append(result.Relationships, rel)
	}
	if err := fks.Err(); err != nil {
		fks.Close()
		return result, errors.New("Gagal membaca foreign key pada schema tools.")
	}
	fks.Close()
	return result, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "error": message})
}
