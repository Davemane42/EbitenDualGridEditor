import { shapeLabel, shapeMaskSections, shapeSourceCell } from "../layout/model.js";
import { byId } from "./dom.js";

const maskURL = new URL("assets/masks/basic-mask.png", document.baseURI).href;
const dialog = byId("shape-picker-dialog");
const grid = byId("shape-picker-grid");
let pendingResolve = null;
let selectedShape = null;

for (const section of shapeMaskSections()) {
  const item = document.createElement("button");
  item.type = "button";
  item.className = "shape-picker-item";
  item.dataset.shape = section.name;

  const name = document.createElement("span");
  name.className = "shape-picker-name";
  name.textContent = shapeLabel(section.name);

  const mask = document.createElement("span");
  mask.className = "shape-picker-mask";
  applyMaskPreview(mask, section);

  item.append(name, mask);
  item.addEventListener("click", () => {
    selectedShape = section.name;
    dialog.close();
  });
  grid.append(item);
}

dialog.addEventListener("close", () => {
  const resolve = pendingResolve;
  const result = selectedShape;
  pendingResolve = null;
  selectedShape = null;
  resolve?.(result);
});

export function createShapePicker({ button, onChange }) {
  const preview = button.querySelector(".shape-button-preview");
  const label = button.querySelector(".shape-button-label");
  let value = "";
  let disabled = button.disabled;

  const apply = () => {
    button.disabled = disabled;
    preview.hidden = !value;
    if (value) {
      applyMaskPreview(preview, shapeSourceCell(value));
      label.textContent = shapeLabel(value);
    } else {
      label.textContent = "Choose shape";
    }
  };

  button.addEventListener("click", async () => {
    if (disabled) {
      return;
    }
    const chosen = await chooseShape(value);
    if (chosen !== null) {
      value = chosen;
      apply();
      onChange(chosen);
    }
  });

  apply();
  return {
    setValue(next) {
      value = next ?? "";
      apply();
    },
    setDisabled(next) {
      disabled = next;
      apply();
    },
  };
}

function chooseShape(current) {
  if (dialog.open) {
    return Promise.resolve(null);
  }
  selectedShape = null;
  for (const item of grid.querySelectorAll(".shape-picker-item")) {
    item.classList.toggle("is-selected", item.dataset.shape === current);
  }

  return new Promise((resolve) => {
    pendingResolve = resolve;
    dialog.showModal();
    const selected = grid.querySelector(".shape-picker-item.is-selected");
    (selected ?? grid.querySelector(".shape-picker-item"))?.focus();
  });
}

function applyMaskPreview(element, sourceCell) {
  element.style.backgroundImage = `url("${maskURL}")`;
  element.style.backgroundSize = "400% 400%";
  if (sourceCell) {
    element.style.backgroundPosition = `${(sourceCell.col / 3) * 100}% ${(sourceCell.row / 3) * 100}%`;
  } else {
    element.style.backgroundPosition = "0% 0%";
  }
}
