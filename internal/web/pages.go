package web

// Meetings page template
const meetingsPage = topHTML + `<div class="l">` + sidebarHTML + `<main class="m">
<div class="ph"><div><h1>Meetings</h1><div class="sub">Season {{.Year}} — meetings from TimescaleDB</div></div>
<div class="ph-r"><form action="/sync" method="post"><button class="btn btn-p">Resync all</button></form></div></div>
<div class="cx"><div class="cx-h"><span class="cx-t">All Meetings</span></div>
<table class="tbl">
<thead><tr><th>Meeting</th><th>Location</th><th>Date</th><th>Sessions</th><th></th></tr></thead>
<tbody>
{{range .Meetings}}
<tr><td>{{.Name}}</td><td>{{.Location}}</td><td>{{.DateStart}} → {{.DateEnd}}</td><td>{{.SessionCount}}</td>
<td><form action="/resync/{{.Key}}" method="post" style="display:inline"><button class="btn btn-xs btn-s">↻ Resync</button></form></td></tr>
{{else}}
<tr><td colspan="5" style="text-align:center;color:var(--text3);padding:24px">No meetings yet — click Sync to fetch from OpenF1</td></tr>
{{end}}
</tbody></table></div>
<div class="ft">F1 Ingester · Meetings</div>
</main></div></body></html>`

// Logs page template
const logsPage = topHTML + `<div class="l">` + sidebarHTML + `<main class="m">
<div class="ph"><div><h1>Activity Log</h1><div class="sub">Real-time ingestion logs — persistent in SQLite</div></div>
<div class="ph-r"><button class="btn btn-xs btn-s" onclick="clearLog()">Clear</button></div></div>
<div class="cx"><div class="cx-h"><span class="cx-t">Live stream</span><span style="font-size:11px;color:var(--text3)">SSE</span></div>
<div class="lg" id="log" style="height:600px" hx-ext="sse" sse-connect="/logs/stream" sse-swap="message"><div class="ln"><span class="ln-t l-i">Connecting...</span></div></div></div>
<div class="ft">F1 Ingester · Activity Log</div>
</main></div></body></html>`

// Notifications page template
const notificationsPage = topHTML + `<div class="l">` + sidebarHTML + `<main class="m">
<div class="ph"><div><h1>Notifications</h1><div class="sub">Alert channels for sync events — saved to SQLite</div></div></div>
<div class="cx"><div class="cx-h"><span class="cx-t">Channel configuration</span><span style="font-size:11px;color:var(--text3)">instant apply</span></div>
<div class="tab-bar">
<a class="tab a">Discord {{if eq .discord_status "connected"}}<span class="tab-c g">Connected</span>{{else}}<span class="tab-c r">Not set</span>{{end}}</a>
<a class="tab">Slack {{if eq .slack_status "connected"}}<span class="tab-c g">Connected</span>{{else}}<span class="tab-c r">Not set</span>{{end}}</a>
<a class="tab">Telegram {{if eq .telegram_status "connected"}}<span class="tab-c g">Connected</span>{{else}}<span class="tab-c r">Not set</span>{{end}}</a>
</div>
<div class="cx-b">
<form action="/settings/notify" method="post">
<div class="fl"><label class="fl-l">Discord Webhook URL</label><input type="text" name="discord_webhook" value="{{.discord_webhook}}" placeholder="https://discord.com/api/webhooks/..." /></div>
<div class="fl"><label class="fl-l">Slack Webhook URL</label><input type="text" name="slack_webhook" value="{{.slack_webhook}}" placeholder="https://hooks.slack.com/services/..." /></div>
<div class="fl"><label class="fl-l">Telegram Bot Token</label><input type="password" name="telegram_token" value="{{.telegram_token}}" placeholder="123456:ABC..." /></div>
<div class="fl"><label class="fl-l">Telegram Chat ID</label><input type="text" name="telegram_chat_id" value="{{.telegram_chat_id}}" placeholder="-1001234567890" /></div>
<button class="btn btn-p" style="width:100%">Save notification config</button>
</form>
</div></div>
<div class="cx"><div class="cx-h"><span class="cx-t">Events that trigger notifications</span></div>
<div class="cx-b" style="padding:12px 20px">
<table class="tbl"><thead><tr><th>Event</th><th>Level</th><th>Auto?</th></tr></thead><tbody>
<tr><td>Sync complete</td><td style="color:var(--green)">success</td><td style="color:var(--green)">Auto</td></tr>
<tr><td>Sync error</td><td style="color:var(--red)">error</td><td style="color:var(--green)">Auto</td></tr>
<tr><td>Consecutive failures</td><td style="color:var(--gold)">critical</td><td style="color:var(--green)">Auto</td></tr>
<tr><td>Ingester start/stop</td><td style="color:var(--blue)">info</td><td style="color:var(--green)">Auto</td></tr>
</tbody></table></div></div>
<div class="ft">F1 Ingester · Notifications</div>
</main></div></body></html>`
