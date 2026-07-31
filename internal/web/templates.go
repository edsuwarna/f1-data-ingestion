package web

const baseCSS = `
<style>
:root{--bg:#0d1117;--bg2:#161b22;--bg3:#21262d;--card:#161b22;--hover:#1c2128;--border:#30363d;--text:#e6edf3;--text2:#8b949e;--text3:#6e7681;--gold:#f0a500;--gold-bg:rgba(240,165,0,0.08);--green:#3fb950;--green-bg:rgba(63,185,80,0.12);--red:#f85149;--blue:#58a6ff;--r:8px;--rl:12px}
*,*::before,*::after{box-sizing:border-box;margin:0;padding:0}
html{font-size:15px}
body{font-family:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;background:var(--bg);color:var(--text);-webkit-font-smoothing:antialiased}
.l{display:flex;min-height:100vh}
.s{width:240px;flex-shrink:0;background:var(--bg2);border-right:1px solid var(--border);display:flex;flex-direction:column;padding:16px 8px}
.s-b{display:flex;align-items:center;gap:10px;padding:8px 12px 20px;font-size:15px;font-weight:600}
.s-g{padding:16px 12px 6px;font-size:10px;font-weight:600;color:var(--text3);text-transform:uppercase;letter-spacing:.5px}
.s-i{display:flex;align-items:center;gap:10px;padding:8px 12px;border-radius:var(--r);font-size:13px;color:var(--text2);cursor:default;transition:all .15s}
.s-i:hover{background:var(--hover);color:var(--text)}
.s-i.a{background:var(--gold-bg);color:var(--gold)}
.s-i svg{width:16px;height:16px;flex-shrink:0;opacity:.6}
.s-i.a svg{opacity:1}
.s-f{margin-top:auto;padding:12px;font-size:11px;color:var(--text3);line-height:1.6;border-top:1px solid var(--border);margin:auto -8px 0;padding:16px 12px 0}
.m{flex:1;padding:28px 36px;min-width:0}
.ph{display:flex;justify-content:space-between;align-items:flex-start;margin-bottom:28px}
.ph h1{font-size:20px;font-weight:600;letter-spacing:-.3px}
.ph .sub{font-size:12px;color:var(--text2);margin-top:2px}
.ph-r{display:flex;align-items:center;gap:10px;flex-shrink:0}
.badge{display:inline-flex;align-items:center;gap:6px;padding:3px 10px;border-radius:100px;font-size:11px;font-weight:500}
.badge-idle{background:var(--green-bg);color:var(--green);border:1px solid rgba(63,185,80,.2)}
.badge-idle::before{content:'';width:6px;height:6px;border-radius:50%;background:var(--green)}
.btn{display:inline-flex;align-items:center;gap:6px;padding:6px 14px;border-radius:var(--r);font-size:12px;font-weight:500;font-family:inherit;border:1px solid transparent;cursor:pointer;transition:all .15s;white-space:nowrap}
.btn-p{background:var(--gold);color:var(--bg)}.btn-p:hover{background:#c88800}
.btn-s{background:var(--bg3);color:var(--text2);border-color:var(--border)}.btn-s:hover{background:var(--hover);color:var(--text)}
.g2{display:grid;grid-template-columns:1.3fr 1fr;gap:8px}
@media(max-width:1100px){.g2{grid-template-columns:1fr}}
.cx{background:var(--card);border:1px solid var(--border);border-radius:var(--rl);overflow:hidden;margin-bottom:8px}
.cx-h{display:flex;justify-content:space-between;align-items:center;padding:10px 16px;border-bottom:1px solid var(--border)}
.cx-t{font-size:11px;font-weight:600;color:var(--text3);text-transform:uppercase;letter-spacing:.5px}
.cx-b{padding:16px}
.s2{display:grid;grid-template-columns:repeat(4,1fr);gap:8px;margin-bottom:20px}
@media(max-width:900px){.s2{grid-template-columns:repeat(2,1fr)}}
.st{background:var(--card);border:1px solid var(--border);border-radius:var(--rl);padding:16px}
.st-l{font-size:11px;font-weight:500;color:var(--text3);margin-bottom:2px}
.st-v{font-size:24px;font-weight:600;letter-spacing:-.6px;line-height:1.2}
.st-s{font-size:11px;color:var(--text3);margin-top:3px}
.rw{display:flex;justify-content:space-between;align-items:center;padding:6px 16px;font-size:13px;border-bottom:1px solid var(--border)}
.rw .n{color:var(--text2)}.rw .c{font-weight:500}
.lg{background:#090b10;margin:6px;padding:10px;border-radius:var(--r);font-family:'JetBrains Mono',ui-monospace,monospace;font-size:10.5px;line-height:1.6;height:200px;overflow-y:auto}
.ln{display:flex;gap:8px;white-space:nowrap}
.ln-t{color:var(--text3);flex-shrink:0}.l-i{color:var(--text2)}
.sh{display:flex;align-items:center;gap:6px;padding:6px 16px;font-size:12px;border-bottom:1px solid var(--border)}
.sh-d{width:6px;height:6px;border-radius:50%;flex-shrink:0}
.sh-d.done{background:var(--green)}.sh-d.error{background:var(--red)}.sh-d.running{background:var(--gold)}
.sh-m{flex:1;color:var(--text2)}.sh-r{color:var(--text3);width:65px;text-align:right;font-size:11px}
.sh-t{color:var(--text3);width:30px;text-align:right;font-size:11px}
.fl{margin-bottom:12px}
.fl-l{font-size:12px;font-weight:500;color:var(--text2);display:block;margin-bottom:4px}
.fl input{width:100%;padding:8px 12px;border-radius:var(--r);border:1px solid var(--border);background:var(--bg3);color:var(--text);font-size:13px;font-family:inherit;outline:none}
.fl input:focus{border-color:var(--gold)}
.btn-xs{padding:2px 6px;font-size:10px;border-radius:4px}
.tbl{width:100%;border-collapse:collapse}
.tbl th{padding:7px 16px;font-size:10px;font-weight:600;color:var(--text3);text-transform:uppercase;letter-spacing:.3px;text-align:left;background:var(--bg3);border-bottom:1px solid var(--border)}
.tbl td{padding:7px 16px;font-size:12px;border-bottom:1px solid var(--border)}
.tbl tr:hover{background:var(--hover)}
.tab-bar{display:flex;border-bottom:1px solid var(--border);padding:0 16px}
.tab{display:flex;align-items:center;gap:8px;padding:10px 16px;font-size:13px;color:var(--text2);cursor:default;border-bottom:2px solid transparent;margin-bottom:-1px}
.tab.a{color:var(--gold);border-bottom-color:var(--gold)}
.tab-c{font-size:10px;padding:1px 5px;border-radius:4px;font-weight:500}
.tab-c.g{background:var(--green-bg);color:var(--green)}
.tab-c.r{background:rgba(248,81,73,0.12);color:var(--red)}
.ft{margin-top:40px;padding-top:16px;border-top:1px solid var(--border);text-align:center;font-size:10px;color:var(--text3);padding-bottom:20px}
</style>`

const loginPage = `<!DOCTYPE html>
<html lang="en" data-theme="dark">
<head><meta charset="UTF-8"/><meta name="viewport" content="width=device-width,initial-scale=1.0"/><title>Sign in — F1 Ingester</title>
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;450;500;600;700&display=swap" rel="stylesheet"/>
<style>
:root{--bg:#0d1117;--bg2:#161b22;--bg3:#21262d;--card:#161b22;--border:#30363d;--text:#e6edf3;--text2:#8b949e;--text3:#6e7681;--gold:#f0a500;--gold-dim:#c88800;--r:8px;--rl:12px}
*,*::before,*::after{box-sizing:border-box;margin:0;padding:0}
html{font-size:15px}
body{font-family:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;background:var(--bg);color:var(--text);-webkit-font-smoothing:antialiased;min-height:100vh;display:flex;align-items:center;justify-content:center}
.login-card{width:380px;background:var(--card);border:1px solid var(--border);border-radius:var(--rl);padding:32px}
.logo{width:40px;height:40px;border-radius:8px;background:var(--gold);display:flex;align-items:center;justify-content:center;font-size:20px;font-weight:700;color:var(--bg);margin-bottom:20px}
h2{font-size:18px;font-weight:600;margin-bottom:4px}
p{font-size:13px;color:var(--text2);margin-bottom:20px}
.field{margin-bottom:12px}
.field label{display:block;font-size:12px;font-weight:500;color:var(--text2);margin-bottom:4px}
.field input{width:100%;padding:10px 12px;border-radius:var(--r);border:1px solid var(--border);background:var(--bg3);color:var(--text);font-size:14px;font-family:inherit;outline:none;transition:border .15s}
.field input:focus{border-color:var(--gold)}
.pw-wrap{position:relative}
.pw-wrap input{width:100%;padding:10px 40px 10px 12px;border-radius:var(--r);border:1px solid var(--border);background:var(--bg3);color:var(--text);font-size:14px;font-family:inherit;outline:none}
.pw-wrap input:focus{border-color:var(--gold)}
.pw-toggle{position:absolute;right:8px;top:50%;transform:translateY(-50%);background:transparent;border:none;color:var(--text3);cursor:pointer;padding:4px;font-size:13px;line-height:1}
.btn{width:100%;padding:10px;border-radius:var(--r);background:var(--gold);color:var(--bg);border:none;font-size:14px;font-weight:600;font-family:inherit;cursor:pointer;margin-top:4px;transition:background .15s}
.btn:hover{background:var(--gold-dim)}
.error{background:rgba(248,81,73,0.12);color:#f85149;border:1px solid rgba(248,81,73,0.2);padding:8px 12px;border-radius:var(--r);font-size:12px;margin-bottom:12px;display:none}
</style></head>
<body>
<div class="login-card">
<div class="logo">F1</div>
<h2>Sign in</h2>
<p>Sign in to the F1 Ingester dashboard</p>
<div id="err" class="error"></div>
<form action="/login/submit" method="post">
<div class="field"><label>Username</label><input type="text" name="username" placeholder="Username" required/></div>
<div class="field"><label>Password</label>
<div class="pw-wrap"><input type="password" name="password" id="pw" placeholder="Password" required/><button type="button" class="pw-toggle" onclick="togglePw()">👁</button></div>
</div>
<button class="btn" type="submit">Sign in →</button>
</form>
</div>
<script>
function togglePw(){var f=document.getElementById('pw');var b=event.target;if(f.type==='password'){f.type='text';b.textContent='🙈'}else{f.type='password';b.textContent='👁'}}
</script>
</body></html>`

const topHTML = `<!DOCTYPE html>
<html lang="en" data-theme="dark">
<head><meta charset="UTF-8"/><meta name="viewport" content="width=device-width,initial-scale=1.0"/><title>F1 Ingester</title>
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;450;500;600;700&family=JetBrains+Mono:wght@400;500&display=swap" rel="stylesheet"/>
<script src="https://unpkg.com/htmx.org@2.0.4"></script>` + baseCSS + `</head><body>`

const sidebarHTML = `<aside class="s">
  <div class="s-b"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48" fill="none" width="28" height="28"><rect x="2" y="2" width="14" height="14" rx="3" fill="#f0a500"/><rect x="20" y="2" width="14" height="14" rx="3" fill="#f0a500" opacity="0.35"/><rect x="2" y="20" width="14" height="14" rx="3" fill="#f0a500" opacity="0.35"/><rect x="20" y="20" width="14" height="14" rx="3" fill="#f0a500"/><path d="M0 44 L28 44" stroke="#f0a500" stroke-width="3" stroke-linecap="round"/><path d="M0 48 L28 48" stroke="#f0a500" stroke-width="3" stroke-linecap="round"/></svg>Ingester</div>
  <div class="s-g">Overview</div>
  <a class="s-i" href="/"><svg viewBox="0 0 16 16" fill="currentColor"><path d="M2 1.75C2 .784 2.784 0 3.75 0h8.5C13.216 0 14 .784 14 1.75v12.5A1.75 1.75 0 0112.25 16h-8.5A1.75 1.75 0 012 14.25V1.75zM3.75 1a.25.25 0 00-.25.25v12.5c0 .138.112.25.25.25h8.5a.25.25 0 00.25-.25V1.75a.25.25 0 00-.25-.25h-3.5z"/><path d="M5 3.5h6v1H5v-1zm0 3h6v1H5v-1zm0 3h4v1H5v-1z"/></svg>Dashboard</a>
  <a class="s-i" href="/tables"><svg viewBox="0 0 16 16" fill="currentColor"><path d="M1 1.75A.75.75 0 011.75 1h2.5a.75.75 0 01.75.75v2.5a.75.75 0 01-.75.75h-2.5A.75.75 0 011 4.25v-2.5zm5 0A.75.75 0 016.75 1h2.5a.75.75 0 01.75.75v2.5a.75.75 0 01-.75.75h-2.5A.75.75 0 016 4.25v-2.5zm5 0a.75.75 0 01.75-.75h2.5a.75.75 0 01.75.75v2.5a.75.75 0 01-.75.75h-2.5a.75.75 0 01-.75-.75v-2.5zm-10 5a.75.75 0 01.75-.75h2.5a.75.75 0 01.75.75v2.5a.75.75 0 01-.75.75h-2.5A.75.75 0 011 9.25v-2.5zm5 0a.75.75 0 01.75-.75h2.5a.75.75 0 01.75.75v2.5a.75.75 0 01-.75.75h-2.5a.75.75 0 01-.75-.75v-2.5zm5 0a.75.75 0 01.75-.75h2.5a.75.75 0 01.75.75v2.5a.75.75 0 01-.75.75h-2.5a.75.75 0 01-.75-.75v-2.5z"/></svg>Tables</a>
  <a class="s-i" href="/meetings"><svg viewBox="0 0 16 16" fill="currentColor"><path d="M0 2.75C0 1.784.784 1 1.75 1h2.5C5.216 1 6 1.784 6 2.75v2.5C6 6.216 5.216 7 4.25 7h-2.5A1.75 1.75 0 010 5.25v-2.5zm6 0C6 1.784 6.784 1 7.75 1h2.5c.966 0 1.75.784 1.75 1.75v2.5c0 .966-.784 1.75-1.75 1.75h-2.5A1.75 1.75 0 016 5.25v-2.5zm6 0c0-.966.784-1.75 1.75-1.75h2.5c.966 0 1.75.784 1.75 1.75v2.5c0 .966-.784 1.75-1.75 1.75h-2.5A1.75 1.75 0 0112 5.25v-2.5z"/></svg>Meetings</a>
  <a class="s-i" href="/logs"><svg viewBox="0 0 16 16" fill="currentColor"><path d="M2 0a2 2 0 00-2 2v7a2 2 0 002 2h2v2h-.5a.5.5 0 000 1H10a.5.5 0 000-1H9.5v-2H14a2 2 0 002-2V2a2 2 0 00-2-2H2z"/></svg>Logs</a>
  <div class="s-g" style="margin-top:8px">System</div>
  <a class="s-i" href="/notifications"><svg viewBox="0 0 16 16" fill="currentColor"><path d="M1.5 8a6.5 6.5 0 1113 0 6.5 6.5 0 01-13 0zM8 0a8 8 0 100 16A8 8 0 008 0zM5 8a.5.5 0 01.5-.5h5a.5.5 0 010 1h-5A.5.5 0 015 8z"/></svg>Notifications</a>
  <a class="s-i" href="/settings"><svg viewBox="0 0 16 16" fill="currentColor"><path d="M8 0a8 8 0 110 16A8 8 0 018 0zM7.5 4a.5.5 0 101 0 .5.5 0 00-1 0zm0 3a.5.5 0 101 0 .5.5 0 00-1 0zm0 3a.5.5 0 101 0 .5.5 0 00-1 0z"/></svg>Settings</a>
  <div class="s-f">v1.0.0 · <a href="/logout" style="color:var(--text3)">logout</a></div>
</aside>`

const dashboardPage = topHTML + `<div class="l">` + sidebarHTML + `<main class="m">
<div class="ph"><div><h1>Dashboard</h1><div class="sub">Season {{.Year}} · {{.Meetings}} meetings</div></div>
<div class="ph-r"><span class="badge badge-idle">Idle</span><span style="font-size:11px;color:var(--text3)">last sync: {{.LastSync}}</span>
<form action="/sync" method="post" style="display:inline"><button class="btn btn-p">Sync now</button></form></div></div>
<div class="s2">
<div class="st"><div class="st-l">Meetings</div><div class="st-v" style="color:var(--gold)">{{.Meetings}}</div><div class="st-s">{{.Year}} season</div></div>
<div class="st"><div class="st-l">Sessions</div><div class="st-v" style="color:var(--blue)">{{.Sessions}}</div><div class="st-s">all types</div></div>
<div class="st"><div class="st-l">Total rows</div><div class="st-v" style="color:var(--green)">{{.TotalRows}}</div><div class="st-s">TimescaleDB</div></div>
<div class="st"><div class="st-l">Sync runs</div><div class="st-v">{{.SyncCount}}</div><div class="st-s">SQLite</div></div>
</div>
<div class="g2"><div>
<div class="cx"><div class="cx-h"><span class="cx-t">Tables</span></div>
<div id="tables" hx-get="/tables" hx-trigger="every 30s" hx-swap="innerHTML"><div class="rw"><span class="n">loading...</span></div></div></div>
</div><div>
<div class="cx"><div class="cx-h"><span class="cx-t">Recent syncs</span></div>
<div id="history" hx-get="/history" hx-trigger="every 30s" hx-swap="innerHTML"><div class="sh"><span class="sh-m">loading...</span></div></div></div>
<div class="cx"><div class="cx-h"><span class="cx-t">Activity log</span></div>
<div class="lg" id="log" hx-ext="sse" sse-connect="/logs/stream" sse-swap="message"><div class="ln"><span class="ln-t l-i">Waiting for logs...</span></div></div></div>
</div></div>
<div class="ft">F1 Ingester · Go + HTMX · OpenF1 → TimescaleDB + SQLite</div>
</main></div></body></html>`

const tablesPartial = `{{range $name, $count := .}}<div class="rw"><span class="n">{{$name}}</span><span class="c">{{$count}}</span></div>{{end}}`

const historyPartial = `{{range .}}<div class="sh"><span class="sh-d {{.status}}"></span><span class="sh-m">{{.meeting_key}} / {{.session_key}}</span><span class="sh-r">{{.rows}} rows</span><span class="sh-t">{{.duration_ms}}ms</span></div>{{end}}`

const settingsPage = topHTML + `<div class="l">` + sidebarHTML + `<main class="m">
<div class="ph"><div><h1>Settings</h1><div class="sub">Configuration stored in SQLite</div></div></div>
<div class="g2"><div>
<div class="cx"><div class="cx-h"><span class="cx-t">TimescaleDB</span></div>
<div class="cx-b">
<form action="/settings/db" method="post">
<div class="fl"><label class="fl-l">Host</label><input type="text" name="db_host" value="{{.db_host}}" /></div>
<div class="fl"><label class="fl-l">Port</label><input type="text" name="db_port" value="{{.db_port}}" /></div>
<div class="fl"><label class="fl-l">User</label><input type="text" name="db_user" value="{{.db_user}}" /></div>
<div class="fl"><label class="fl-l">Password</label><input type="password" name="db_password" value="" placeholder="unchanged" /></div>
<div class="fl"><label class="fl-l">Database</label><input type="text" name="db_name" value="{{.db_name}}" /></div>
<button class="btn btn-p" style="width:100%;margin-top:8px">Save DB config</button>
</form></div></div></div>
<div>
<div class="cx"><div class="cx-h"><span class="cx-t">Notifications</span></div>
<div class="cx-b">
<form action="/settings/notify" method="post">
<div class="fl"><label class="fl-l">Discord Webhook</label><input type="text" name="discord_webhook" value="{{.discord_webhook}}" /></div>
<div class="fl"><label class="fl-l">Slack Webhook</label><input type="text" name="slack_webhook" value="{{.slack_webhook}}" /></div>
<div class="fl"><label class="fl-l">Telegram Token</label><input type="password" name="telegram_token" value="{{.telegram_token}}" /></div>
<div class="fl"><label class="fl-l">Telegram Chat ID</label><input type="text" name="telegram_chat_id" value="{{.telegram_chat_id}}" /></div>
<button class="btn btn-p" style="width:100%;margin-top:8px">Save notification config</button>
</form></div></div></div></div>
<div class="ft">F1 Ingester</div></main></div></body></html>`
