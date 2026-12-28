// Temp QA probe: dump Muse.ai visible text near "Side chats" to find lane names.
// Delete after use — do not commit.
const tabs = await fetch('http://127.0.0.1:9222/json/list').then(r => r.json());
const muse = tabs.find(t => (t.url || '').includes('muse.ai') || (t.title || '') === 'Muse');
if (!muse) { console.log('muse-tab=ABSENT'); process.exit(0); }
console.log('muse-tab=' + muse.id);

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
await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej; });

const evalRes = await cdp('Runtime.evaluate', {
  expression: `(() => {
    const out = { lines: [], hyper: [], all: [] };
    // Grab every element whose text is short and title-ish, deduped.
    const seen = new Set();
    for (const el of document.querySelectorAll('div,span,button,a,li,p,h1,h2,h3,h4')) {
      const direct = Array.from(el.childNodes)
        .filter(n => n.nodeType === 3)
        .map(n => n.textContent.trim())
        .join(' ')
        .trim();
      if (direct && direct.length >= 2 && direct.length < 60 && !seen.has(direct)) {
        seen.add(direct);
        out.all.push(direct);
      }
    }
    const body = (document.body.innerText || '');
    for (const kw of ['hyperharness','hypercode','borg','harness session','workspace main','RealEstateCRM','HyperNexus','FWBer','DDACC']) {
      if (body.toLowerCase().includes(kw.toLowerCase())) out.hyper.push(kw);
    }
    out.lines = out.all.slice(0, 200);
    return JSON.stringify(out);
  })()`,
  returnByValue: true,
});
const data = JSON.parse(evalRes.result.value);
console.log('short-text-nodes=' + data.all.length);
console.log('keyword-hits=' + JSON.stringify(data.hyper));
data.lines.forEach(l => console.log('  - ' + l));
ws.close();
process.exit(0);
