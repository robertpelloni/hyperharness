#!/usr/bin/env node
// Reusable CDP audit harness for the recurring QA sweeps (task #4).
// WHY: hand-rolled curl probes only show HTTP status; this captures the three
// failure classes that actually matter for a SPA dashboard — JS console errors,
// uncaught exceptions, and failed/4xx/5xx network requests — from a *dedicated*
// audit tab so we never touch the user's existing tabs or profile.
// Reversible: it opens its own target and closes only that target when done.
const CDP = process.env.CDP || 'http://127.0.0.1:9222';
const TARGET = process.argv[2] || 'http://127.0.0.1:7779/dashboard';
const WAIT_MS = parseInt(process.argv[3] || '8000', 10);

async function newTarget(url) {
  // Newer Chromium disabled GET /json/new (DNS-rebinding hardening); PUT is the
  // sanctioned method, but fall back to GET for older builds.
  let r = await fetch(`${CDP}/json/new?${encodeURIComponent(url)}`, { method: 'PUT' });
  if (!r.ok) r = await fetch(`${CDP}/json/new?${encodeURIComponent(url)}`);
  if (!r.ok) throw new Error(`new target failed: HTTP ${r.status}`);
  return r.json();
}
const closeTarget = (id) => fetch(`${CDP}/json/close/${id}`).catch(() => {});

const connect = (wsUrl) => new Promise((res, rej) => {
  const ws = new WebSocket(wsUrl);
  ws.onopen = () => res(ws);
  ws.onerror = () => rej(new Error('WebSocket connect error'));
});

const events = [];
const record = (kind, data) => events.push({ kind, ...data });

(async () => {
  const tgt = await newTarget(TARGET);
  console.log('Audit target:', tgt.id, tgt.url);
  const ws = await connect(tgt.webSocketDebuggerUrl);
  let idc = 0; const pending = new Map();
  ws.onmessage = (m) => {
    const msg = JSON.parse(m.data);
    if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); return; }
    const { method, params } = msg;
    if (method === 'Runtime.consoleAPICalled' && ['error', 'warning', 'assert'].includes(params.type)) {
      record('console.' + params.type, { text: (params.args || []).map(a => a.value ?? a.description ?? '(obj)').join(' ') });
    } else if (method === 'Runtime.exceptionThrown') {
      record('exception', { text: params.exceptionDetails?.exception?.description || params.exceptionDetails?.text || '(unknown)' });
    } else if (method === 'Log.entryAdded') {
      const e = params.entry;
      if (e.level === 'error' || e.level === 'warning') record('log.' + e.level, { text: e.text, source: e.source, url: e.url || '' });
    } else if (method === 'Network.loadingFailed') {
      record('net.fail', { text: params.errorText, type: params.type, reason: params.blockedReason || '' });
    } else if (method === 'Network.responseReceived') {
      const s = params.response.status;
      if (s >= 400) record('http.' + s, { url: params.response.url, text: params.response.statusText, type: params.type });
    }
  };
  const send = (method, params = {}) => new Promise((res) => {
    const id = ++idc; pending.set(id, res);
    ws.send(JSON.stringify({ id, method, params }));
  });
  await send('Runtime.enable'); await send('Log.enable');
  await send('Network.enable'); await send('Page.enable');
  await send('Page.navigate', { url: TARGET });
  await new Promise(r => setTimeout(r, WAIT_MS));
  // Probe hydration/ready state — a stuck skeleton or blank root is the classic
  // silent SPA failure that never shows up as a console error.
  const ev = await send('Runtime.evaluate', {
    expression: `JSON.stringify({ready:document.readyState,title:document.title,bodyLen:document.body?document.body.innerHTML.length:0,scripts:document.scripts.length,root:!!document.querySelector('#__next,main,[data-reactroot],#root')})`,
    returnByValue: true,
  });
  console.log('Page state:', ev?.result?.result?.value || '(unavailable)');
  console.log(`=== CAPTURED EVENTS (${events.length}) ===`);
  console.log(JSON.stringify(events, null, 2));
  ws.close();
  await closeTarget(tgt.id);
})().catch(e => { console.error('AUDIT ERROR:', e.message); process.exit(1); });
