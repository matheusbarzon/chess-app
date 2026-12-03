importScripts('wasm_exec.js');

const ready = (async () => {
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch('engine.wasm'), go.importObject);
  go.run(instance);
  return self.chessEngine;
})();

self.onmessage = async ({ data: { id, fn, args } }) => {
  try {
    const engine = await ready;
    const res = JSON.parse(engine[fn](JSON.stringify(args ?? {})));
    self.postMessage({ id, ...res });
  } catch (e) {
    self.postMessage({ id, error: String(e) });
  }
};
