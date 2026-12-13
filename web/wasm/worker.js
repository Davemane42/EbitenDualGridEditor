"use strict";

let resolveReady;
const ready = new Promise((resolve) => {
  resolveReady = resolve;
});

importScripts(new URL("wasm_exec.js", self.location.href).href);

const go = new Go();

(async () => {
  let instance;
  const wasmURL = new URL("autotile.wasm", self.location.href).href;
  try {
    const response = await fetch(wasmURL);
    if (!response.ok) {
      throw new Error(`failed to fetch ${wasmURL}: ${response.status}`);
    }
    instance = await WebAssembly.instantiateStreaming(response, go.importObject);
  } catch (streamingError) {
    const response = await fetch(wasmURL);
    const bytes = await response.arrayBuffer();
    instance = await WebAssembly.instantiate(bytes, go.importObject);
  }

  go.run(instance.instance).catch((error) => {
    self.postMessage({
      type: "fatal",
      error: error instanceof Error ? error.message : String(error),
    });
  });

  while (!globalThis.autotileReady) {
    await new Promise((resolve) => setTimeout(resolve, 10));
  }
  resolveReady(true);
  self.postMessage({ type: "ready" });
})().catch((error) => {
  self.postMessage({
    type: "fatal",
    error: error instanceof Error ? error.message : String(error),
  });
});

self.onmessage = async (event) => {
  const message = event.data;
  if (!message || message.type === "ping") {
    return;
  }
  await ready;
  const { id, op, payload } = message;
  try {
    let result;
    switch (op) {
      case "loadImage":
        result = globalThis.autotileLoadImage(payload);
        break;
      case "loadLayout":
        result = globalThis.autotileLoadLayout(payload);
        break;
      case "release":
        result = globalThis.autotileRelease(payload);
        break;
      case "generate":
        result = globalThis.autotileGenerate(payload);
        break;
      case "convert":
        result = globalThis.autotileConvert(payload);
        break;
      case "encodeLayout":
        result = globalThis.autotileEncodeLayout(payload);
        break;
      case "buildSidecar":
        result = globalThis.autotileBuildSidecar(payload);
        break;
      default:
        result = {
          ok: false,
          error: { code: "unknown_operation", message: `unknown op ${op}` },
        };
    }
    if (!result || typeof result !== "object") {
      throw new Error("engine returned an invalid response");
    }
    if (result.ok && result.image instanceof Uint8Array) {
      self.postMessage({ id, result }, [result.image.buffer]);
    } else {
      self.postMessage({ id, result });
    }
  } catch (error) {
    self.postMessage({
      id,
      result: {
        ok: false,
        error: {
          code: "bridge",
          message: error instanceof Error ? error.message : String(error),
        },
      },
    });
  }
};
