const $ = (s) => document.querySelector(s);
const API = '/api/schema';
const STORAGE = 'erd-studio-layout-v1';
const state = { schema: 'tools', schemas: [], tables: [], relationships: [], selected: '', search: '', zoom: 1, pan: { x: 0, y: 0 }, positions: {}, space: false, drag: null, panning: null, diagramRecord: null };
const svg = $('#diagramCanvas');
const wrap = $('#canvasWrap');
function loadPositions() { try { const saved = JSON.parse(localStorage.getItem(`${STORAGE}:${state.schema}`) || '{}'); state.positions = saved && typeof saved === 'object' && !Array.isArray(saved) ? Object.assign(Object.create(null), saved) : Object.create(null); } catch { state.positions = Object.create(null); } }
loadPositions();

function toast(message, isError = false) {
  const el = $('#toast');
  el.textContent = message;
  el.classList.toggle('error', isError);
  el.classList.add('show');
  window.setTimeout(() => el.classList.remove('show'), 3200);
}
function setConnection(ok, text) {
  $('#connectionDot').classList.toggle('off', !ok);
  $('#connectionText').textContent = text;
}
function point(table, index) {
  const saved = Object.hasOwn(state.positions, table.name) ? state.positions[table.name] : null;
  if (!saved || !Number.isFinite(Number(saved.x)) || !Number.isFinite(Number(saved.y))) {
    state.positions[table.name] = { x: 56 + (index % 3) * 310, y: 52 + Math.floor(index / 3) * 260 };
  } else {
    state.positions[table.name] = { x: Number(saved.x), y: Number(saved.y) };
  }
  return state.positions[table.name];
}
function renderSchemaChoices(diagrams) {
  state.schemas = [...new Set((diagrams || []).map((item) => item.schemaName).filter(Boolean))];
  const select = $('#schemaSelect');
  select.replaceChildren();
  for (const schema of state.schemas) {
    const option = document.createElement('option'); option.value = schema; option.textContent = schema; select.append(option);
  }
  if (!state.schemas.includes(state.schema)) state.schema = state.schemas.includes('tools') ? 'tools' : (state.schemas[0] || '');
  select.value = state.schema;
}
async function loadSchema() {
  setConnection(false, 'Menghubungkan ke Neon…');
  $('#emptyState').classList.remove('hidden');
  $('#emptyTitle').textContent = `Memuat schema ${state.schema}`;
  $('#emptyMessage').textContent = 'Mengambil tabel dan relasi dari Neon.';
  $('#retryBtn').hidden = true;
  try {
    const requestedSchema = state.schema;
    const response = await fetch(`${API}?schema=${encodeURIComponent(requestedSchema)}`, { headers: { Accept: 'application/json' }, cache: 'no-store' });
    const body = await response.json();
    if (!response.ok) throw new Error(body.error || `Permintaan gagal (${response.status})`);
    renderSchemaChoices(body.diagrams || []);
    if (state.schema !== requestedSchema) return loadSchema();
    state.schema = body.schema || 'tools';
    state.diagramRecord = (body.diagrams || []).filter((item) => item.schemaName === state.schema).sort((a, b) => String(b.createdAt).localeCompare(String(a.createdAt)))[0] || null;
    const parsedDiagram = state.diagramRecord ? parseStoredDiagram(state.diagramRecord.diagram) : { tables: [], relationships: [] };
    state.tables = parsedDiagram.tables;
    state.relationships = parsedDiagram.relationships;
    state.selected = state.tables.some((t) => t.name === state.selected) ? state.selected : '';
    setConnection(true, state.diagramRecord ? `Diagram #${state.diagramRecord.id} · Neon` : 'Diagram belum tersedia');
    $('#schemaTitle').textContent = state.schema;
    $('#tableCount').textContent = `${state.tables.length} tabel`;
    $('#sidebarCount').textContent = state.tables.length;
    $('#relationCount').textContent = `Foreign key: ${state.relationships.length}`;
    $('#emptyState').classList.toggle('hidden', state.tables.length > 0);
    $('#emptyTitle').textContent = state.tables.length ? '' : `Diagram ${state.schema} belum tersedia`;
    $('#emptyMessage').textContent = state.tables.length ? '' : `Tabel tools.erd-diagram belum memiliki diagram untuk schema ${state.schema}.`;
    renderList();
    renderCanvas();
  } catch (error) {
    state.tables = [];
    state.relationships = [];
    setConnection(false, 'Neon tidak tersambung');
    $('#tableCount').textContent = 'Tidak tersedia';
    $('#sidebarCount').textContent = '0';
    $('#relationCount').textContent = 'Foreign key: 0';
    $('#emptyState').classList.remove('hidden');
    $('#emptyTitle').textContent = 'Schema tidak dapat dimuat';
    $('#emptyMessage').textContent = error.message;
    $('#retryBtn').hidden = false;
    renderList();
    renderCanvas();
  }
}
function parseStoredDiagram(value) {
  let source = value;
  if (typeof source === 'string') {
    try { source = JSON.parse(source); } catch { return parseMermaid(source); }
  }
  if (!source || typeof source !== 'object') return { tables: [], relationships: [] };
  if (typeof source.code === 'string') return parseMermaid(source.code);
  const items = source.tables || source.entities || source.nodes || [];
  const tables = Array.isArray(items) ? items.map((item, index) => ({
    ...item,
    name: item.name || item.table || item.title || `table_${index + 1}`,
    columns: (item.columns || item.fields || []).map((column) => typeof column === 'string' ? { name: column, type: 'text' } : ({ ...column, name: column.name || column.column || 'column', type: column.type || column.dataType || 'text', primaryKey: Boolean(column.primaryKey || column.primary || column.isPrimary || column.key === 'PK'), foreignKey: Boolean(column.foreignKey || column.isForeign || column.key === 'FK') }))
  })) : [];
  const rels = source.relationships || source.relations || source.edges || [];
  const relationships = Array.isArray(rels) ? rels.map((rel, index) => ({
    ...rel, id: rel.id || `relation-${index}`, sourceTable: rel.sourceTable || rel.from || rel.source || '', sourceColumn: rel.sourceColumn || rel.fromColumn || '', targetTable: rel.targetTable || rel.to || rel.target || '', targetColumn: rel.targetColumn || rel.toColumn || ''
  })) : [];
  return { tables, relationships };
}
function parseMermaid(code) {
  const tables = [];
  const relationships = [];
  const names = new Set();
  let match;
  const source = String(code || '');
  const entityPattern = /^\s*([\w.-]+)\s*\{([^}]*)\}/gm;
  while ((match = entityPattern.exec(source))) {
    const table = { name: match[1], columns: [] };
    names.add(table.name);
    for (const line of match[2].split('\n')) {
      const tokens = line.trim().split(/\s+/).filter(Boolean);
      if (tokens.length < 2) continue;
      const marks = [];
      while (tokens.length > 1 && /^(PK|FK|UK)$/i.test(tokens[tokens.length - 1].replace(/[(),]/g, ''))) marks.unshift(tokens.pop().replace(/[(),]/g, '').toUpperCase());
      const name = tokens.pop();
      const type = tokens.join(' ') || 'text';
      table.columns.push({ name, type, primaryKey: marks.includes('PK'), foreignKey: marks.includes('FK'), unique: marks.includes('UK') });
    }
    tables.push(table);
  }
  const relationPattern = /^\s*([\w.-]+)\s+([|o}{.]+)--([|o}{.]+)\s+([\w.-]+)\s*:\s*(.+?)\s*$/gm;
  while ((match = relationPattern.exec(source))) {
    if (!names.has(match[1])) tables.push({ name: match[1], columns: [] });
    if (!names.has(match[4])) tables.push({ name: match[4], columns: [] });
    relationships.push({ id: `relation-${relationships.length}`, sourceTable: match[1], sourceColumn: '', targetTable: match[4], targetColumn: '', label: match[5] });
  }
  return { tables, relationships };
}
function filteredTables() {
  const q = state.search.trim().toLowerCase();
  if (!q) return state.tables;
  return state.tables.filter((t) => t.name.toLowerCase().includes(q) || (t.columns || []).some((c) => c.name.toLowerCase().includes(q)));
}
function renderList() {
  const list = $('#tableList');
  list.replaceChildren();
  for (const table of filteredTables()) {
    const button = document.createElement('button');
    button.className = `diagram-link${table.name === state.selected ? ' active' : ''}`;
    button.innerHTML = '<span class="file-icon">▤</span><span class="table-link-text"></span>';
    button.querySelector('.table-link-text').textContent = table.name;
    button.title = `${table.name} · ${(table.columns || []).length} kolom`;
    button.addEventListener('click', () => selectTable(table.name));
    list.append(button);
  }
  if (!list.childElementCount) {
    const empty = document.createElement('div');
    empty.className = 'sidebar-empty';
    empty.textContent = state.search ? 'Tidak ada hasil.' : 'Belum ada tabel.';
    list.append(empty);
  }
}
function selectTable(name) {
  state.selected = state.selected === name ? '' : name;
  renderList();
  renderCanvas();
  renderInspector();
}
function svgElement(name, attributes = {}) {
  const element = document.createElementNS('http://www.w3.org/2000/svg', name);
  for (const [key, value] of Object.entries(attributes)) element.setAttribute(key, value);
  return element;
}
function tableSize(table) {
  return { width: 258, height: 55 + Math.max(1, table.columns.length) * 28 + (table.description ? 24 : 0) };
}
function renderCanvas() {
  svg.replaceChildren();
  const defs = svgElement('defs');
  const marker = svgElement('marker', { id: 'arrow', markerWidth: 8, markerHeight: 8, refX: 7, refY: 3, orient: 'auto' });
  marker.append(svgElement('path', { d: 'M0,0 L0,6 L7,3 z', fill: '#6b9480' }));
  defs.append(marker);
  svg.append(defs);
  const group = svgElement('g', { transform: `translate(${state.pan.x} ${state.pan.y}) scale(${state.zoom})` });
  svg.append(group);
  const positions = new Map(state.tables.map((table, i) => [table.name, point(table, i)]));

  for (const rel of state.relationships) {
    const from = state.tables.find((table) => table.name === rel.sourceTable);
    const to = state.tables.find((table) => table.name === rel.targetTable);
    if (!from || !to) continue;
    const a = positions.get(from.name); const b = positions.get(to.name);
    const ah = tableSize(from).height; const bh = tableSize(to).height;
    const x1 = a.x + tableSize(from).width; const y1 = a.y + Math.min(ah - 20, 74 + from.columns.findIndex((c) => c.name === rel.sourceColumn) * 28);
    const x2 = b.x; const y2 = b.y + Math.min(bh - 20, 74 + to.columns.findIndex((c) => c.name === rel.targetColumn) * 28);
    const mid = (x1 + x2) / 2;
    group.append(svgElement('path', { class: 'relationship', d: `M${x1} ${y1} C${mid} ${y1},${mid} ${y2},${x2} ${y2}` }));
    const label = svgElement('text', { class: 'relationship-label', x: mid, y: (y1 + y2) / 2 - 5, 'text-anchor': 'middle' });
    label.textContent = rel.sourceColumn || rel.targetColumn ? `${rel.sourceColumn} → ${rel.targetColumn}` : (rel.label || 'relation');
    group.append(label);
  }

  for (const [index, table] of state.tables.entries()) {
    const pos = positions.get(table.name); const size = tableSize(table);
    const card = svgElement('g', { class: `entity${table.name === state.selected ? ' selected' : ''}`, transform: `translate(${pos.x} ${pos.y})`, 'data-table': table.name });
    card.append(svgElement('rect', { class: 'card', x: 0, y: 0, width: size.width, height: size.height, rx: 9 }));
    card.append(svgElement('rect', { class: 'head', x: 1, y: 1, width: size.width - 2, height: 39, rx: 8 }));
    card.append(svgElement('rect', { class: 'head', x: 1, y: 24, width: size.width - 2, height: 16 }));
    const title = svgElement('text', { class: 'entity-name', x: 13, y: 25 }); title.textContent = table.name; card.append(title);
    const meta = svgElement('text', { class: 'entity-meta', x: size.width - 12, y: 25, 'text-anchor': 'end' }); meta.textContent = `${table.columns.length} KOLOM`; card.append(meta);
    if (!table.columns.length) {
      const empty = svgElement('text', { class: 'field', x: 13, y: 66 }); empty.textContent = 'Tidak ada kolom'; card.append(empty);
    }
    table.columns.forEach((column, columnIndex) => {
      const y = 68 + columnIndex * 28;
      card.append(svgElement('line', { x1: 1, y1: y - 14, x2: size.width - 1, y2: y - 14, stroke: '#eef0eb' }));
      const name = svgElement('text', { class: `field${column.primaryKey ? ' pk' : ''}`, x: 13, y: y + 4 });
      name.textContent = `${column.primaryKey ? '◆ ' : ''}${column.name}`;
      card.append(name);
      const type = svgElement('text', { class: 'field-type', x: size.width - 13, y: y + 4, 'text-anchor': 'end' });
      type.textContent = column.type + (column.nullable ? ' · null' : '');
      card.append(type);
      if (column.description) name.setAttribute('aria-label', column.description);
    });
    if (table.description) {
      const desc = svgElement('text', { class: 'entity-meta', x: 13, y: size.height - 9 });
      desc.textContent = table.description.slice(0, 42);
      card.append(desc);
    }
    card.addEventListener('pointerdown', (event) => startDrag(event, table.name));
    card.addEventListener('click', (event) => { if (!state.dragMoved) selectTable(table.name); });
    group.append(card);
  }
  $('#zoomReset').textContent = `${Math.round(state.zoom * 100)}%`;
}
function startDrag(event, name) {
  if (state.space) return;
  event.stopPropagation();
  const index = state.tables.findIndex((table) => table.name === name);
  const table = index >= 0 ? state.tables[index] : { name };
  const pos = point(table, Math.max(index, 0));
  state.drag = { name, clientX: event.clientX, clientY: event.clientY, x: pos.x, y: pos.y };
  state.dragMoved = false;
  svg.classList.add('dragging');
  svg.setPointerCapture(event.pointerId);
}
function onPointerMove(event) {
  if (state.drag) {
    const dx = (event.clientX - state.drag.clientX) / state.zoom;
    const dy = (event.clientY - state.drag.clientY) / state.zoom;
    if (Math.abs(dx) + Math.abs(dy) > 2) state.dragMoved = true;
    state.positions[state.drag.name] = { x: Math.max(0, state.drag.x + dx), y: Math.max(0, state.drag.y + dy) };
    localStorage.setItem(`${STORAGE}:${state.schema}`, JSON.stringify(state.positions));
    renderCanvas();
  } else if (state.panning) {
    state.pan = { x: state.panning.x + event.clientX - state.panning.clientX, y: state.panning.y + event.clientY - state.panning.clientY };
    renderCanvas();
  }
}
svg.addEventListener('pointermove', onPointerMove);
svg.addEventListener('pointerup', () => { state.drag = null; state.panning = null; svg.classList.remove('dragging'); });
svg.addEventListener('pointerdown', (event) => {
  if (event.target !== svg) return;
  if (state.space || event.button === 1) {
    state.panning = { x: state.pan.x, y: state.pan.y, clientX: event.clientX, clientY: event.clientY };
    svg.setPointerCapture(event.pointerId);
  }
  if (state.selected) { state.selected = ''; renderList(); renderCanvas(); renderInspector(); }
});
wrap.addEventListener('wheel', (event) => { event.preventDefault(); state.zoom = Math.min(2, Math.max(0.35, state.zoom * (event.deltaY < 0 ? 1.08 : 0.92))); renderCanvas(); }, { passive: false });
window.addEventListener('keydown', (event) => { if (event.code === 'Space' && !['INPUT', 'TEXTAREA'].includes(document.activeElement.tagName)) { state.space = true; event.preventDefault(); } });
window.addEventListener('keyup', (event) => { if (event.code === 'Space') state.space = false; });

function renderInspector() {
  const panel = $('#inspector');
  const table = state.tables.find((item) => item.name === state.selected);
  if (!table) {
    panel.innerHTML = '<div class="inspector-empty"><div class="inspector-icon">▤</div><strong>Detail tabel</strong><span>Pilih tabel di kanvas atau daftar untuk melihat semua kolomnya.</span></div>';
    return;
  }
  panel.replaceChildren();
  const heading = document.createElement('h3'); heading.textContent = table.name; panel.append(heading);
  const sub = document.createElement('p'); sub.className = 'inspector-description'; sub.textContent = table.description || `${table.columns.length} kolom dalam schema ${state.schema}`; panel.append(sub);
  const count = document.createElement('span'); count.className = 'field-label'; count.textContent = 'KOLOM'; panel.append(count);
  for (const column of table.columns) {
    const item = document.createElement('div'); item.className = 'schema-column';
    const name = document.createElement('strong'); name.textContent = column.name; item.append(name);
    const type = document.createElement('span'); type.textContent = column.type; item.append(type);
    const flags = document.createElement('small'); flags.textContent = [column.primaryKey ? 'PRIMARY KEY' : '', column.nullable ? 'NULL' : 'NOT NULL'].filter(Boolean).join(' · '); item.append(flags);
    if (column.default) { const d = document.createElement('small'); d.textContent = `DEFAULT ${column.default}`; item.append(d); }
    if (column.description) { const d = document.createElement('small'); d.textContent = column.description; item.append(d); }
    panel.append(item);
  }
  const outgoing = state.relationships.filter((rel) => rel.sourceTable === table.name);
  const incoming = state.relationships.filter((rel) => rel.targetTable === table.name);
  const relHeading = document.createElement('span'); relHeading.className = 'field-label'; relHeading.textContent = `RELATION (${outgoing.length + incoming.length})`; panel.append(relHeading);
  for (const rel of [...outgoing, ...incoming]) {
    const item = document.createElement('div'); item.className = 'schema-relation';
    item.textContent = `${rel.sourceTable}.${rel.sourceColumn} → ${rel.targetTable}.${rel.targetColumn}`;
    panel.append(item);
  }
}
function exportMermaid() {
  const lines = ['erDiagram'];
  for (const table of state.tables) {
    lines.push(`    ${table.name} {`);
    for (const column of table.columns || []) {
      const marks = [column.primaryKey ? 'PK' : '', column.foreignKey ? 'FK' : '', column.unique ? 'UK' : ''].filter(Boolean).join(',');
      lines.push(`        ${column.type || 'text'} ${column.name}${marks ? ` ${marks}` : ''}`);
    }
    lines.push('    }');
  }
  for (const rel of state.relationships) {
    const label = rel.sourceColumn || rel.targetColumn || rel.label || 'relation';
    lines.push(`    ${rel.sourceTable} ||--o{ ${rel.targetTable} : "${String(label).replaceAll('"', '\\"')}"`);
  }
  return `${lines.join('\n')}\n`;
}
$('#exportDiagram').addEventListener('click', () => {
  if (!state.tables.length) { toast('Tidak ada ERD untuk diunduh.', true); return; }
  const blob = new Blob([exportMermaid()], { type: 'text/plain;charset=utf-8' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a'); link.href = url; link.download = `erd-${state.schema || 'diagram'}.mmd`; link.click();
  URL.revokeObjectURL(url);
  toast('ERD berhasil diunduh sebagai Mermaid.');
});
$('#importDiagram').addEventListener('click', () => $('#diagramFile').click());
$('#diagramFile').addEventListener('change', async (event) => {
  const file = event.target.files?.[0];
  if (!file) return;
  try {
    const text = await file.text();
    const parsed = file.name.toLowerCase().endsWith('.json') ? parseStoredDiagram(JSON.parse(text)) : parseMermaid(text);
    if (!parsed.tables.length) throw new Error('File tidak berisi tabel ERD Mermaid atau JSON yang didukung.');
    state.tables = parsed.tables;
    state.relationships = parsed.relationships;
    state.diagramRecord = null;
    state.selected = '';
    state.positions = Object.create(null);
    localStorage.removeItem(`${STORAGE}:${state.schema}`);
    setConnection(true, 'Diagram lokal · belum disimpan ke Neon');
    $('#tableCount').textContent = `${state.tables.length} tabel · lokal`;
    $('#sidebarCount').textContent = state.tables.length;
    $('#relationCount').textContent = `Foreign key: ${state.relationships.length}`;
    $('#emptyState').classList.add('hidden');
    renderList(); renderCanvas(); renderInspector();
    toast(`Diagram ${file.name} dimuat di browser.`);
  } catch (error) {
    toast(`Gagal memuat ERD: ${error.message}`, true);
  } finally {
    event.target.value = '';
  }
});
$('#searchInput').addEventListener('input', (event) => { state.search = event.target.value; renderList(); });
$('#schemaSelect').addEventListener('change', (event) => { state.schema = event.target.value; state.selected = ''; state.tables = []; state.relationships = []; state.pan = { x: 0, y: 0 }; loadPositions(); renderInspector(); loadSchema(); });
$('#refreshBtn').addEventListener('click', loadSchema);
$('#reloadSmall').addEventListener('click', loadSchema);
$('#retryBtn').addEventListener('click', loadSchema);
$('#zoomIn').addEventListener('click', () => { state.zoom = Math.min(2, state.zoom * 1.12); renderCanvas(); });
$('#zoomOut').addEventListener('click', () => { state.zoom = Math.max(0.35, state.zoom / 1.12); renderCanvas(); });
$('#zoomReset').addEventListener('click', () => { state.zoom = 1; state.pan = { x: 0, y: 0 }; renderCanvas(); });
$('#fitCanvas').addEventListener('click', () => { state.zoom = 1; state.pan = { x: 0, y: 0 }; state.positions = {}; localStorage.removeItem(`${STORAGE}:${state.schema}`); renderCanvas(); });
loadSchema();
