import { loadCatalog } from "./assets/catalog.js";
import { createEngineClient } from "./engine/client.js";
import { createGenerator } from "./generator.js";
import { createImporter } from "./importer.js";
import { byId } from "./ui/dom.js";

const engine = createEngineClient();
const engineStatus = byId("engine-status");
const modeButtons = {
  generator: byId("mode-generator"),
  importer: byId("mode-importer"),
};
const views = {
  generator: byId("generator-view"),
  importer: byId("importer-view"),
};
const status = createStatus(byId("status"));
let mode = "generator";

createGenerator(engine, status);
createImporter(engine, status);

modeButtons.generator.addEventListener("click", () => setMode("generator"));
modeButtons.importer.addEventListener("click", () => setMode("importer"));
window.addEventListener("keydown", handleKeydown);
document.addEventListener("click", (event) => {
  if (!(event.target instanceof Element)) {
    return;
  }
  const close = event.target.closest("[data-close-dialog]");
  close?.closest("dialog")?.close();
});

void loadCatalog().catch((error) => console.error("asset catalog", error));
void startEngine();
setMode("generator");

function createStatus(element) {
  const set = (message, kind = "info") => {
    element.textContent = message;
    element.classList.toggle("is-error", kind === "error");
    element.classList.toggle("is-busy", kind === "busy");
  };
  return {
    set,
    fail(prefix, error) {
      const message = error instanceof Error ? error.message : String(error);
      set(`${prefix}: ${message}`, "error");
    },
  };
}

async function startEngine() {
  try {
    await engine.ready();
    engineStatus.textContent = "Engine ready";
    engineStatus.classList.add("is-ready");
  } catch (error) {
    engineStatus.textContent = "Engine failed";
    engineStatus.classList.add("is-error");
    status.fail("Engine failed", error);
  }
}

function setMode(nextMode) {
  mode = nextMode;
  views.generator.hidden = mode !== "generator";
  views.importer.hidden = mode !== "importer";
  modeButtons.generator.classList.toggle("is-active", mode === "generator");
  modeButtons.importer.classList.toggle("is-active", mode === "importer");
  status.set(
    mode === "generator"
      ? "Load a source and mask to begin."
      : "Load a source and layout to begin.",
  );
}

function handleKeydown(event) {
  if (document.querySelector("dialog[open]")) {
    return;
  }
  const target = event.target;
  if (
    target instanceof HTMLElement &&
    (target.matches("input, textarea, select") || target.isContentEditable)
  ) {
    return;
  }

  const key = event.key.toLowerCase();
  if (key === "m") {
    event.preventDefault();
    setMode(mode === "generator" ? "importer" : "generator");
    return;
  }
  if (key === "escape" && mode === "importer") {
    event.preventDefault();
    setMode("generator");
    return;
  }
  if (key === "t") {
    event.preventDefault();
    click(mode === "generator" ? "generator-settings" : "importer-settings");
    return;
  }
  if (key === "e") {
    event.preventDefault();
    click(mode === "generator" ? "generator-export" : "importer-export");
    return;
  }
  if (mode !== "importer") {
    return;
  }
  if (key === "s") {
    event.preventDefault();
    click("importer-save-layout");
  } else if (key === "r") {
    event.preventDefault();
    click("importer-rotate");
  } else if (key === "h") {
    event.preventDefault();
    click("importer-flip");
  } else if (key === "delete" || key === "backspace") {
    event.preventDefault();
    click("importer-clear");
  } else if (key === "x") {
    event.preventDefault();
    click(event.shiftKey ? "importer-clear-all" : "importer-clear-cell");
  }
}

function click(id) {
  byId(id).click();
}
