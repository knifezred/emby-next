// Run with node --test internal/webui/app.test.cjs. No browser or npm install required.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const app = fs.readFileSync(__dirname + '/static/app.js', 'utf8');
const flush = () => new Promise(resolve => setImmediate(resolve));

class Element extends EventTarget {
  style = {};
  innerHTML = '';
  insertAdjacentHTML(_, html) { this.innerHTML += html; }
  querySelector(selector) { return this.innerHTML.includes(selector.slice(1, -1)) ? {} : null; }
  getBoundingClientRect() { return { top: 5000 }; }
}

// Exercise the embedded entry point, including boot, routing and WS handlers.
async function open(hash, respond) {
  const elements = new Map();
  const el = id => {
    if (!elements.has(id)) elements.set(id, new Element());
    return elements.get(id);
  };
  let socket;
  vm.runInNewContext(app, {
    document: { getElementById: el, querySelectorAll: () => [] },
    localStorage: { getItem: key => key === 'embynext_token' ? 'test' : null, setItem() {} },
    window: { addEventListener() {}, innerHeight: 800 },
    location: { hash, protocol: 'http:', host: 'localhost' },
    WebSocket: class { constructor() { socket = this; } },
    IntersectionObserver: class { observe() {} disconnect() {} },
    URLSearchParams, AbortController, CustomEvent, setTimeout, clearTimeout,
    fetch: async (path, options) => {
      const data = path === '/Users/Me' ? { Id: '1' } :
        path === '/System/Info/Public' ? {} : await respond(path, options);
      return { status: 200, ok: true, text: async () => JSON.stringify(data) };
    },
  });
  await flush();
  return { el, socket };
}

test('home routes box sets to collection management', async () => {
  const { el } = await open('#/', path => path.endsWith('/Views') ? {
    Items: [{ Id: '900000999', Name: 'Collections', CollectionType: 'boxsets', ChildCount: 2 }],
  } : []);
  assert.match(el('view').innerHTML, /href="#\/collections"/);
  assert.doesNotMatch(el('view').innerHTML, /library\/900000999/);
});

test('a delayed previous search cannot overwrite the latest selection', async () => {
  const pending = [];
  const { el } = await open('#/search?q=OLD', (path, { signal }) =>
    new Promise(resolve => pending.push({ path, signal, resolve })));
  el('grid-q').value = 'NEW';
  el('grid-apply').dispatchEvent(new Event('click'));
  assert.equal(pending.length, 2);
  assert.equal(pending[0].signal.aborted, true);
  assert.match(pending[1].path, /SearchTerm=NEW/);
  for (const [i, name] of [[1, 'NEW'], [0, 'OLD']]) {
    pending[i].resolve({ Items: [{ Id: '1', Name: name }], TotalRecordCount: 1 });
    await flush();
  }
  assert.match(el('grid').innerHTML, /NEW/);
  assert.doesNotMatch(el('grid').innerHTML, /OLD/);
});

for (const [page, field] of [['favorites', 'IsFavorite'], ['watched', 'Played']]) {
  test(page + ' reflects cross-device additions and removals', async () => {
    let member = true;
    const { el, socket } = await open('#/' + page, () => ({
      Items: member ? [{ Id: '2', Name: 'Sample', UserData: { [field]: true } }] : [],
      TotalRecordCount: Number(member),
    }));
    assert.match(el('grid').innerHTML, /Sample/);
    for (member of [false, true]) {
      socket.onmessage({ data: JSON.stringify({
        MessageType: 'UserDataChanged',
        Data: { UserId: '1', UserDataList: [{ ItemId: '2', [field]: member }] },
      }) });
      await flush();
      assert.equal(el('grid').innerHTML.includes('Sample'), member);
      assert.equal(el('grid-empty').style.display, member ? 'none' : 'block');
      assert.match(el('grid-status').textContent, member ? /1 \/ 1/ : /0/);
    }
  });
}
