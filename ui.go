package main

const indexHTML = `<!doctype html>
<html lang="en" data-default-lang="{{.UIDefaultLang}}">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>ProtocolScope</title>
  <style>
    :root { color-scheme: dark; --bg:#070b14; --card:#111827; --card2:#0f172a; --line:#243047; --text:#edf2ff; --muted:#9aa9c7; --good:#8bd17c; --bad:#ff8585; --warn:#ffd166; --accent:#8ab4ff; --accent2:#b18cff; }
    * { box-sizing: border-box; }
    body { margin:0; font-family: Inter, system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif; background: radial-gradient(circle at 20% 0%, rgba(138,180,255,.16), transparent 34%), radial-gradient(circle at 80% 0%, rgba(177,140,255,.12), transparent 36%), linear-gradient(180deg,#070b14,#0c1220 45%,#0b1020); color:var(--text); }
    header { padding:26px 30px 14px; display:flex; justify-content:space-between; gap:20px; align-items:flex-start; border-bottom:1px solid rgba(36,48,71,.45); position:sticky; top:0; backdrop-filter: blur(16px); background:rgba(7,11,20,.74); z-index:10; }
    h1 { margin:0; font-size:30px; letter-spacing:.2px; }
    h2 { margin:0 0 12px; font-size:16px; }
    a { color: var(--accent); }
    .muted { color:var(--muted); }
    .layout { display:grid; grid-template-columns: 380px 1fr; gap:18px; padding:18px 30px 30px; }
    .side { display:flex; flex-direction:column; gap:14px; }
    .grid { display:grid; grid-template-columns: repeat(4, minmax(160px,1fr)); gap:12px; margin-bottom:14px; }
    .card { background:linear-gradient(180deg,rgba(17,24,39,.94),rgba(15,23,42,.94)); border:1px solid var(--line); border-radius:18px; padding:15px; box-shadow:0 20px 60px rgba(0,0,0,.22); }
    .card b { display:block; margin-bottom:6px; }
    code { color:#d7e3ff; background:#07101f; padding:2px 7px; border-radius:8px; border:1px solid rgba(36,48,71,.8); }
    input, select, textarea, button { width:100%; background:#07101f; color:var(--text); border:1px solid var(--line); border-radius:12px; padding:10px 12px; outline:none; }
    textarea { min-height:88px; resize:vertical; }
    input:focus, select:focus, textarea:focus { border-color:var(--accent); }
    button { cursor:pointer; font-weight:700; background:linear-gradient(180deg,#172238,#0c1528); transition:.12s ease; }
    button:hover { border-color:var(--accent); transform: translateY(-1px); }
    .row { display:grid; grid-template-columns:1fr 1fr; gap:8px; }
    .row3 { display:grid; grid-template-columns:1fr 1fr 1fr; gap:8px; }
    .toolbar { display:grid; grid-template-columns: 1fr 180px 130px 130px; gap:10px; align-items:center; margin-bottom:12px; }
    table { width:100%; border-collapse:separate; border-spacing:0 8px; }
    th { text-align:left; font-weight:600; color:var(--muted); font-size:12px; padding:0 10px; white-space:nowrap; }
    td { background:rgba(17,24,39,.88); border-top:1px solid var(--line); border-bottom:1px solid var(--line); padding:10px; vertical-align:top; font-size:13px; }
    td:first-child { border-left:1px solid var(--line); border-radius:13px 0 0 13px; }
    td:last-child { border-right:1px solid var(--line); border-radius:0 13px 13px 0; }
    .ok { color:var(--good); font-weight:800; }
    .error { color:var(--bad); font-weight:800; }
    .pill { display:inline-flex; border:1px solid var(--line); border-radius:999px; padding:2px 8px; color:#d7e3ff; background:#07101f; font-size:12px; margin:1px 3px 1px 0; }
    .pill.good { border-color:rgba(139,209,124,.45); color:var(--good); }
    .pill.bad { border-color:rgba(255,133,133,.45); color:var(--bad); }
    details pre, pre { max-width:960px; overflow:auto; white-space:pre-wrap; color:#cbd6f6; background:#050b16; border:1px solid var(--line); border-radius:12px; padding:10px; }
    .values { max-width:360px; white-space:normal; overflow-wrap:anywhere; }
    .snapshot { display:grid; gap:8px; max-height:280px; overflow:auto; padding-right:4px; }
    .regline { display:grid; grid-template-columns:78px 70px 1fr; gap:8px; align-items:center; background:#07101f; border:1px solid var(--line); border-radius:12px; padding:8px; font-size:13px; }
    .hint { font-size:12px; color:var(--muted); margin-top:8px; line-height:1.45; }
    .hint strong { color:#d7e3ff; }
    .tabs { display:flex; gap:8px; flex-wrap:wrap; margin-bottom:12px; }
    .tab { width:auto; padding:8px 12px; border-radius:999px; color:var(--muted); }
    .tab.active { color:var(--text); border-color:var(--accent); }
    .panel { display:none; }
    .panel.active { display:block; }
    .statusbar { display:flex; gap:10px; flex-wrap:wrap; align-items:center; justify-content:flex-end; min-width:260px; }
    .language-box { display:grid; grid-template-columns:92px 150px; gap:8px; align-items:center; width:100%; max-width:260px; }
    .language-box select { padding:8px 10px; }
    .proto-list { display:flex; flex-wrap:wrap; gap:6px; }
    @media (max-width: 1200px) { .layout { grid-template-columns:1fr; } .grid { grid-template-columns:1fr 1fr; } }
    @media (max-width: 720px) { header { flex-direction:column; } .toolbar { grid-template-columns:1fr; } .grid, .row, .row3, .language-box { grid-template-columns:1fr; } .layout { padding:14px; } .statusbar { justify-content:flex-start; } }
  </style>
</head>
<body>
<header>
  <div>
    <h1>ProtocolScope</h1>
    <div class="muted" data-i18n="tagline">Protocol inspection, mock, receiver, and shared register memory for development and QA environments.</div>
    <div class="proto-list" style="margin-top:10px">
      <span class="pill">Modbus TCP</span><span class="pill">HTTP</span><span class="pill">TCP</span><span class="pill">UDP</span><span class="pill">MQTT</span><span class="pill">WebSocket</span><span class="pill">SSE</span><span class="pill">JSON-RPC</span><span class="pill">net/rpc</span><span class="pill">gRPC</span><span class="pill">SOAP/XML</span><span class="pill">GraphQL-like</span>
    </div>
  </div>
  <div class="statusbar">
    <div class="language-box"><span class="muted" data-i18n="language">Language</span><select id="langSelect"><option value="en">English</option><option value="ru">Русский</option><option value="de">Deutsch</option><option value="es">Español</option><option value="fr">Français</option><option value="pt">Português</option><option value="zh">中文</option></select></div>
    <span class="pill">SSE: <span id="sse" data-i18n="sseConnecting">connecting…</span></span><span class="pill" id="total">0 events</span>
  </div>
</header>
<div class="layout">
  <aside class="side">
    <section class="card">
      <h2 data-i18n="services">Services</h2>
      <div class="grid" style="grid-template-columns:1fr 1fr">
        <div><b>Web/API</b><code>{{.WebAddr}}</code></div>
        <div><b>Modbus</b><code>{{.ModbusAddr}}</code></div>
        <div><b>TCP</b><code>{{.RawTCPAddr}}</code></div>
        <div><b>UDP</b><code>{{.UDPAddr}}</code></div>
        <div><b>MQTT</b><code>{{.MQTTAddr}}</code></div>
        <div><b>net/rpc</b><code>{{.RPCAddr}}</code></div>
      </div>
      <div class="hint"><strong data-i18n="hintLabel">Hint:</strong> <span data-i18n="servicesTip">Start by writing holding[100] from the UI, then read the same address via Modbus FC3, TCP GET, HTTP GET, or JSON-RPC.</span></div>
      <div class="hint">Modbus upstream: <code>{{.ModbusUpstream}}</code><br>HTTP upstream: <code>{{.HTTPUpstream}}</code><br>State file: <code>{{.StateFile}}</code></div>
    </section>

    <section class="card">
      <h2 data-i18n="registers">Registers</h2>
      <div class="row">
        <select id="regType"><option value="holding">holding</option><option value="input">input</option><option value="coil">coil</option><option value="discrete">discrete</option></select>
        <input id="regAddr" value="100" placeholder="addr" data-i18n-placeholder="addrPlaceholder" data-i18n-title="addrTitle" />
      </div>
      <textarea id="regValues" data-i18n-placeholder="valuesPlaceholder">42</textarea>
      <div class="row">
        <button onclick="writeRegister()" data-i18n="write">Write</button>
        <button onclick="readRegister()" data-i18n="read">Read</button>
      </div>
      <div class="hint" id="regResult" data-i18n="regHint">All protocols use the same memory. Write through MQTT, read through Modbus or HTTP.</div>
    </section>

    <section class="card">
      <h2 data-i18n="httpClientProxy">HTTP client / proxy</h2>
      <input id="httpUrl" data-i18n-placeholder="httpUrlPlaceholder" />
      <div class="row">
        <select id="httpMethod"><option>GET</option><option>POST</option><option>PUT</option><option>PATCH</option><option>DELETE</option></select>
        <button onclick="sendHTTP()" data-i18n="send">Send</button>
      </div>
      <textarea id="httpBody" data-i18n-placeholder="httpBodyPlaceholder"></textarea>
      <div class="hint" data-i18n-html="httpHint">Incoming requests: <code>/sink/name</code>. Proxy: <code>/proxy/path?target=http://host</code>. The outgoing client stores request and response in the event log.</div>
    </section>

    <section class="card">
      <h2 data-i18n="snapshot">Snapshot</h2>
      <button onclick="loadSnapshot()" data-i18n="refreshSnapshot">Refresh snapshot</button>
      <div class="snapshot" id="snapshot"></div>
    </section>
  </aside>

  <main>
    <section class="grid">
      <div class="card"><b data-i18n="cardMemoryTitle">Register memory</b><span class="muted" data-i18n="cardMemoryDesc">holding, input, coil, discrete; read-after-write through any protocol</span></div>
      <div class="card"><b data-i18n="cardReceiversTitle">Receivers</b><span class="muted" data-i18n="cardReceiversDesc">HTTP, TCP, UDP, MQTT, WebSocket, SOAP/XML, GraphQL-like</span></div>
      <div class="card"><b data-i18n="cardProxyTitle">Proxy/client</b><span class="muted" data-i18n="cardProxyDesc">HTTP proxy/client and Modbus TCP proxy</span></div>
      <div class="card"><b data-i18n="cardExportTitle">Export</b><span class="muted"><a href="/api/export/json">JSON</a> · <a href="/api/export/csv">CSV</a></span></div>
    </section>

    <section class="card">
      <div class="tabs">
        <button class="tab active" onclick="setPanel('events', this)" data-i18n="eventsTab">Events</button>
        <button class="tab" onclick="setPanel('docs', this)" data-i18n="examplesTab">Examples</button>
        <button class="tab" onclick="setPanel('tips', this)" data-i18n="tipsTab">Tips</button>
      </div>
      <div class="panel active" id="panel-events">
        <div class="toolbar">
          <input id="filter" data-i18n-placeholder="filterPlaceholder" />
          <select id="proto"><option value="" data-i18n="allProtocols">All protocols</option><option>modbus</option><option>http</option><option>tcp</option><option>udp</option><option>mqtt</option><option>websocket</option><option>rpc</option><option>grpc</option><option>soap-xml</option><option>graphql</option></select>
          <select id="dir"><option value="" data-i18n="allDirections">All directions</option><option value="read">read</option><option value="write">write</option><option value="incoming">incoming</option><option value="outgoing">outgoing</option><option value="in/out">in/out</option></select>
          <button onclick="clearEvents()" data-i18n="clear">Clear</button>
        </div>
        <table>
          <thead><tr><th data-i18n="time">Time</th><th data-i18n="protocol">Protocol</th><th data-i18n="sourceTarget">Source → target</th><th data-i18n="operation">Operation</th><th data-i18n="address">Address</th><th data-i18n="values">Values</th><th data-i18n="status">Status</th><th data-i18n="rawBody">Raw / body</th></tr></thead>
          <tbody id="rows"></tbody>
        </table>
      </div>
      <div class="panel" id="panel-docs">
        <h2 data-i18n="examplesTitle">Request examples</h2>
        <pre><code>curl -X POST 'http://localhost:8080/api/registers?type=holding&addr=100&values=42,43'
curl 'http://localhost:8080/api/registers?type=holding&addr=100&qty=2'

printf 'SET holding 100 55\nGET holding 100 1\n' | nc localhost 9000
printf 'SET holding 101 66' | nc -u -w1 localhost 9100

curl -X POST 'http://localhost:8080/sink/app?status=202&reply=accepted' -d 'payload'
curl -X POST 'http://localhost:8080/proxy/api/test?target=http://127.0.0.1:8080/sink/upstream' -d '{"x":1}'

curl -X POST http://localhost:8080/rpc \
  -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","method":"register.set","params":{"type":"holding","addr":100,"value":77},"id":1}'

curl -X POST http://localhost:8080/graphql \
  -H 'Content-Type: application/json' \
  -d '{"query":"mutation { setRegister }","variables":{"type":"holding","addr":100,"value":88}}'

curl -X POST http://localhost:8080/xml \
  -H 'Content-Type: application/xml' \
  -d '&lt;SetRegister type="holding" addr="100" value="99"/&gt;'</code></pre>
        <div class="hint" data-i18n-html="mqttWriteHint">MQTT write topic: <code>protoscope/register/set/holding/100</code>, payload: <code>123</code>. Read topic: <code>protoscope/register/get/holding/100/1</code>.</div>
        <div class="hint" data-i18n-html="wsHint">WebSocket: <code>ws://localhost:8080/ws</code>. Commands match TCP: <code>SET</code>, <code>GET</code>, <code>DUMP</code>, <code>HELP</code>.</div>
      </div>
      <div class="panel" id="panel-tips">
        <h2 data-i18n="tipsTitle">How to use the test stand</h2>
        <p class="muted" data-i18n="tips1">1. Write a value to a register using any protocol. 2. Read it using another protocol. 3. Open the event and compare request, response, raw HEX, source, and decoded values.</p>
        <p class="muted" data-i18n-html="tips2">For Modbus TCP, use port <code>1502</code> and any Unit ID. Holding registers are read with FC3 and written with FC6/FC16. Coils are read with FC1 and written with FC5/FC15.</p>
        <p class="muted" data-i18n-html="tips3">For outgoing HTTP tests, use <code>/api/http/send</code> or proxy a service through <code>/proxy/*</code>. For incoming webhook/API tests, send requests to <code>/sink/name</code>.</p>
        <p class="muted" data-i18n-html="tips4">For long-running stands, set <code>STATE_FILE</code> so registers persist across container restarts.</p>
      </div>
    </section>
  </main>
</div>
<script>
let events = [];
let currentLang = 'en';
const rows = document.getElementById('rows');
const filter = document.getElementById('filter');
const proto = document.getElementById('proto');
const dir = document.getElementById('dir');
const langSelect = document.getElementById('langSelect');` + i18nScript + `

filter.oninput = render; proto.onchange = render; dir.onchange = render;
langSelect.onchange = () => setLanguage(langSelect.value, true);

function supportedLang(lang) { return Object.prototype.hasOwnProperty.call(I18N, lang) ? lang : 'en'; }
function detectLanguage() {
  const urlLang = new URLSearchParams(location.search).get('lang');
  const saved = localStorage.getItem('protoscope.lang');
  const configured = document.documentElement.dataset.defaultLang || 'en';
  const browser = (navigator.language || '').slice(0,2);
  return supportedLang(urlLang || saved || configured || browser || 'en');
}
function t(key) { return (I18N[currentLang] && I18N[currentLang][key]) || I18N.en[key] || key; }
function setLanguage(lang, persist) {
  currentLang = supportedLang(lang);
  document.documentElement.lang = currentLang;
  langSelect.value = currentLang;
  if (persist) localStorage.setItem('protoscope.lang', currentLang);
  document.querySelectorAll('[data-i18n]').forEach(el => { el.textContent = t(el.dataset.i18n); });
  document.querySelectorAll('[data-i18n-html]').forEach(el => { el.innerHTML = t(el.dataset.i18nHtml); });
  document.querySelectorAll('[data-i18n-placeholder]').forEach(el => { el.setAttribute('placeholder', t(el.dataset.i18nPlaceholder)); });
  document.querySelectorAll('[data-i18n-title]').forEach(el => { el.setAttribute('title', t(el.dataset.i18nTitle)); });
  render();
  loadSnapshot();
}
async function load() { events = await fetch('/api/events').then(r => r.json()); render(); loadSnapshot(); }
function setPanel(name, el){ document.querySelectorAll('.panel').forEach(p=>p.classList.remove('active')); document.getElementById('panel-'+name).classList.add('active'); document.querySelectorAll('.tab').forEach(t=>t.classList.remove('active')); el.classList.add('active'); }
function render() {
  const q = filter.value.toLowerCase(); const p = proto.value; const d = dir.value;
  const data = events.slice().reverse().filter(e => (!p || e.protocol === p) && (!d || e.direction === d) && (!q || JSON.stringify(e).toLowerCase().includes(q)));
  document.getElementById('total').textContent = t('eventsCount').replace('{n}', data.length);
  rows.innerHTML = data.map(e => {
    const op = e.protocol === 'modbus'
      ? (escapeHtml(e.function || '') + ' <span class="pill">FC ' + escapeHtml(e.function_code || '-') + '</span>')
      : (escapeHtml(e.method || '') + ' ' + escapeHtml(e.path || e.note || ''));
    const addr = (e.register_type ? e.register_type + ' ' : '') + ((e.address || e.quantity) ? ((e.address || 0) + ' / ' + (e.quantity || '')) : '');
    const vals = (e.values || []).join(', ') || escapeHtml((e.body || '').slice(0, 180));
    const raw = 'REQUEST HEX:\n' + (e.request_hex || '') + '\n\nREQUEST BODY:\n' + escapeHtml(e.body || '') + '\n\nRESPONSE HEX:\n' + (e.response_hex || '') + '\n\nRESPONSE BODY:\n' + escapeHtml(e.response_body || '') + '\n\nHEADERS:\n' + escapeHtml(e.headers || '') + '\n\nERROR:\n' + escapeHtml(e.error || '');
    const time = e.timestamp ? new Date(e.timestamp).toLocaleString(currentLang) : '';
    const target = escapeHtml(e.remote || '') + (e.target ? '<br><span class="muted">→ ' + escapeHtml(e.target) + '</span>' : '');
    const statusCls = e.status === 'ok' ? 'ok' : 'error';
    return '<tr><td>' + escapeHtml(time) + '<br><span class="muted">#' + e.id + '</span></td><td><span class="pill">' + escapeHtml(e.protocol) + '</span><br><span class="pill">' + escapeHtml(e.mode || '') + '</span><br><span class="muted">' + escapeHtml(e.direction || '') + '</span></td><td>' + target + '</td><td>' + op + '<br><span class="muted">' + (e.duration_ms || 0) + ' ms</span></td><td>' + escapeHtml(addr) + '</td><td class="values">' + escapeHtml(vals) + '</td><td class="' + statusCls + '">' + escapeHtml(e.status) + (e.status_code ? '<br><span class="muted">HTTP ' + e.status_code + '</span>' : '') + '</td><td><details><summary>' + t('detailsRaw') + '</summary><pre>' + raw + '</pre></details></td></tr>';
  }).join('');
}
function escapeHtml(s) { return String(s ?? '').replace(/[&<>'"]/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;',"'":'&#039;','"':'&quot;'}[c])); }
async function clearEvents(){ await fetch('/api/clear', {method:'POST'}); events=[]; render(); }
async function writeRegister(){
  const type = document.getElementById('regType').value, addr = document.getElementById('regAddr').value, values = document.getElementById('regValues').value;
  const res = await fetch('/api/registers?type='+encodeURIComponent(type)+'&addr='+encodeURIComponent(addr)+'&values='+encodeURIComponent(values), {method:'POST'});
  document.getElementById('regResult').textContent = await res.text(); loadSnapshot();
}
async function readRegister(){
  const type = document.getElementById('regType').value, addr = document.getElementById('regAddr').value;
  const qty = Math.max(1, document.getElementById('regValues').value.split(/[ ,;\n\t]+/).filter(Boolean).length || 1);
  const res = await fetch('/api/registers?type='+encodeURIComponent(type)+'&addr='+encodeURIComponent(addr)+'&qty='+qty);
  document.getElementById('regResult').textContent = await res.text(); loadSnapshot();
}
async function loadSnapshot(){
  const s = await fetch('/api/registers').then(r=>r.json());
  const lines = [];
  for (const type of ['holding','input','coil','discrete']) {
    const bank = s[type] || {}; const keys = Object.keys(bank).map(Number).sort((a,b)=>a-b).slice(0,80);
    for (const k of keys) lines.push('<div class="regline"><span class="pill">'+type+'</span><code>'+k+'</code><b>'+escapeHtml(bank[k].value)+'</b><span class="muted" style="grid-column:1/4">'+escapeHtml(bank[k].updated_by || '')+'</span></div>');
  }
  document.getElementById('snapshot').innerHTML = lines.join('') || '<span class="muted">' + t('noRegisters') + '</span>';
}
async function sendHTTP(){
  const spec = {method:document.getElementById('httpMethod').value, url:document.getElementById('httpUrl').value, body:document.getElementById('httpBody').value, headers:{'Content-Type':'application/json'}};
  const r = await fetch('/api/http/send', {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(spec)});
  const text = await r.text(); document.getElementById('httpBody').value = text;
}
setLanguage(detectLanguage(), false);
load();
const es = new EventSource('/events');
es.onopen = () => document.getElementById('sse').textContent = t('sseOnline');
es.onerror = () => document.getElementById('sse').textContent = t('sseReconnect');
es.onmessage = (msg) => { events.push(JSON.parse(msg.data)); if (events.length > 5000) events = events.slice(-5000); render(); };
</script>
</body>
</html>`
