export function createEngineClient() {
  const worker = new Worker(new URL("wasm/worker.js", document.baseURI));
  const pending = new Map();
  let nextID = 1;
  let resolveReady;
  let rejectReady;

  const ready = new Promise((resolve, reject) => {
    resolveReady = resolve;
    rejectReady = reject;
  });

  const failAll = (error) => {
    rejectReady(error);
    for (const request of pending.values()) {
      request.reject(error);
    }
    pending.clear();
  };

  const handleMessage = (event) => {
    const message = event.data;
    if (message.type === "ready") {
      resolveReady(true);
      return;
    }
    if (message.type === "fatal") {
      failAll(new Error(message.error));
      return;
    }
    if (!("id" in message)) {
      return;
    }
    const request = pending.get(message.id);
    if (!request) {
      return;
    }
    pending.delete(message.id);
    if (message.result.ok) {
      request.resolve(message.result);
    } else {
      const body = message.result.error;
      request.reject(new Error(body?.message ?? "engine failed"));
    }
  };

  worker.onmessage = handleMessage;
  worker.onerror = (event) => {
    failAll(new Error(event.message || "engine worker failed"));
  };

  const request = async (op, payload) => {
    await ready;
    const id = nextID++;
    return new Promise((resolve, reject) => {
      pending.set(id, { resolve, reject });
      worker.postMessage({ id, op, payload });
    });
  };

  const client = {
    ready: () => ready,
    loadImage: (data, png = false) => request("loadImage", { data, png }),
    loadLayout: (layout, name = "") => request("loadLayout", { layout, name }),
    release: (tokens) => request("release", { tokens }),
    generate: (payload) => request("generate", payload),
    convert: (payload) => request("convert", payload),
    encodeLayout: (layout) => request("encodeLayout", layout),
    buildSidecar: (payload) => request("buildSidecar", payload),
  };
  return client;
}
