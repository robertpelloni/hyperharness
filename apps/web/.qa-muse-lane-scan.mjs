// Temp QA probe: find the Muse.ai tab and scan its side-chat lane names.
// Delete after use — do not commit.
const tabs = await fetch('http://127.0.0.1:9222/json/list').then(r => r.json());
const muse = tabs.find(t => (t.url || '').includes('muse.ai') || (t.title || '') === 'Muse');
console.log('muse-tab=' + (muse ? `${muse.id} ${muse.title}` : 'ABSENT') + ' total=' + tabs.length);
if (!muse) process.exit(0);

const ws = new WebSocket(muse.webSocketDebuggerUrl);
let msgId = 0;
const pending = new Map();
function cdp(method, params = {}) {
  return new Promise((resolve, reject) => {
    const id = ++msgId;
    pending.set(id, { resolve, reject });
    ws.send(JSON.stringify({ id, method, params }));
    setTimeout(() => { if (pending.delete(id)) reject(new Error('cdp-timeout ' + method)); }, 15000);
  });
}
ws.onmessage = (ev) => {
  const m = JSON.parse(ev.data);
  if (m.id && pending.has(m.id)) {
    const { resolve, reject } = pending.get(m.id);
    pending.delete(m.id);
    m.error ? reject(new Error(m.error.message)) : resolve(m.result);
  }
};
ws.onerror = (e) => { console.log('ws-error ' + (e.message || 'unknown')); process.exit(1); };

await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej; });

const evalRes = await cdp('Runtime.evaluate', {
  expression: `(() => {
    const out = { lanes: [], composer: false, hits: [] };
    const tas = document.querySelectorAll('textarea');
    for (const t of tas) {
      const ph = (t.getAttribute('placeholder') || '') + ' ' + (t.getAttribute('aria-label') || '');
      if (/message/i.test(ph)) { out.composer = true; break; }
    }
    // Side-chat lane candidates: nav items / list rows / buttons with short labels.
    const seen = new Set();
    const cands = document.querySelectorAll('nav a, nav button, [role="navigation"] a, [role="navigation"] button, [role="listitem"], [role="tab"], aside a, aside button');
    for (const el of cands) {
      const label = (el.getAttribute('aria-label') || el.getAttribute('title') || el.textContent || '').trim();
      if (label && label.length > 1 && label.length < 60 && !seen.has(label)) {
        seen.add(label);
        out.lanes.push(label);
      }
    }
    const body = (document.body.innerText || '').toLowerCase();
    for (const kw of ['hyperharness', 'hypercode', 'borg', 'workspace main', 'harness session check-in']) {
      if (body.includes(kw.toLowerCase())) out.hits.push(kw);
    }
    return JSON.stringify(out);
  })()`,
  returnByValue: true,
});
const data = JSON.parse(evalRes.result.value);
console.log('composer=' + data.composer);
console.log('lanes=' + data.lanes.length);
data.lanes.forEach(l => console.log('  - ' + l));
console.log('dom-hits=' + JSON.stringify(data.hits));
ws.close();
process.exit(0);
