// Native ESM entrypoint for rivendell-forge-mf-commerce (Go + WebAssembly).
// Implements ForgeImperativeRemote: mount(container, bridge) => unmount.

const BASE_URL = new URL("./", import.meta.url);
const WASM_URL = new URL("assets/__WASM_FILE__", BASE_URL).href;
const CSS_URL = new URL("assets/__CSS_FILE__", BASE_URL).href;
const WASM_EXEC_URL = new URL("assets/__WASM_EXEC_FILE__", BASE_URL).href;

let runtimePromise = null;

function ensureStylesheet() {
  if (document.head.querySelector('link[data-mf-commerce-css="true"]')) {
    return;
  }
  const link = document.createElement("link");
  link.rel = "stylesheet";
  link.href = CSS_URL;
  link.dataset.mfCommerceCss = "true";
  document.head.appendChild(link);
}

function loadWasmExec() {
  if (typeof globalThis.Go === "function") {
    return Promise.resolve();
  }
  return new Promise((resolve, reject) => {
    const existing = document.head.querySelector(
      'script[data-mf-commerce-wasm-exec="true"]',
    );
    if (existing) {
      existing.addEventListener("load", () => resolve(), { once: true });
      existing.addEventListener(
        "error",
        () => reject(new Error("Failed to load Go wasm_exec.js")),
        { once: true },
      );
      return;
    }
    const script = document.createElement("script");
    script.src = WASM_EXEC_URL;
    script.dataset.mfCommerceWasmExec = "true";
    script.onload = () => resolve();
    script.onerror = () => reject(new Error("Failed to load Go wasm_exec.js"));
    document.head.appendChild(script);
  });
}

async function instantiateWasm(go) {
  const response = await fetch(WASM_URL);
  if (!response.ok) {
    throw new Error(`Failed to fetch Commerce WASM (HTTP ${response.status})`);
  }
  if (typeof WebAssembly.instantiateStreaming === "function") {
    try {
      return await WebAssembly.instantiateStreaming(response.clone(), go.importObject);
    } catch {
      // Fall back to arrayBuffer instantiation if streaming is unavailable.
    }
  }
  const bytes = await response.arrayBuffer();
  return WebAssembly.instantiate(bytes, go.importObject);
}

function ensureRuntime() {
  if (typeof globalThis.__forgeCommerceMount === "function") {
    return Promise.resolve();
  }
  if (runtimePromise) {
    return runtimePromise;
  }
  runtimePromise = (async () => {
    await loadWasmExec();
    const go = new globalThis.Go();
    const readyPromise = new Promise((resolve) => {
      globalThis.__forgeCommerceReady = () => {
        delete globalThis.__forgeCommerceReady;
        resolve();
      };
    });
    const { instance } = await instantiateWasm(go);
    void go.run(instance);
    await readyPromise;
  })().catch((err) => {
    runtimePromise = null;
    throw err;
  });
  return runtimePromise;
}

export async function mount(container, bridge) {
  ensureStylesheet();
  await ensureRuntime();
  return globalThis.__forgeCommerceMount(container, bridge);
}
