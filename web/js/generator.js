import { createPreview, groupVariants } from "./canvas/preview.js";
import {
  ImageView,
  attachCssPanZoom,
  attachPanZoom,
  drawGridLines,
} from "./canvas/imageView.js";
import { shapeLabel } from "./layout/model.js";
import { pickAsset } from "./ui/assetDialog.js";
import { bindFileInput, byId, openFilenameDialog, setFormValues } from "./ui/dom.js";
import {
  baseName,
  createBitmap,
  downloadBytes,
  downloadText,
  exportFileName,
  loadImageFile,
} from "./ui/files.js";
import { createShapePicker } from "./ui/shapePicker.js";

export function createGenerator(client, status) {
  const ui = {
    sourceView: byId("generator-source"),
    outputView: byId("generator-output"),
    preview: byId("generator-preview"),
    previewShape: byId("generator-preview-shape"),
    previewGridToggle: byId("generator-preview-grid-toggle"),
    previewVariantsToggle: byId("generator-preview-variants-toggle"),
    previewReset: byId("generator-preview-reset"),
    sourceInfo: byId("generator-source-info"),
    sourceReset: byId("generator-source-reset"),
    outputReset: byId("generator-output-reset"),
    outputInfo: byId("generator-output-info"),
    settingsDialog: byId("generator-settings-dialog"),
    settingsForm: byId("generator-settings-form"),
    settingsError: byId("generator-settings-error"),
    exportDialog: byId("generator-export-dialog"),
    exportForm: byId("generator-export-form"),
    exportError: byId("generator-export-error"),
    exportButton: byId("generator-export"),
    variantInfo: byId("generator-variant-info"),
    variantShape: byId("generator-variant-shape"),
    variantName: byId("generator-variant-name"),
    variantTransform: byId("generator-variant-transform"),
    variantRotate: byId("generator-variant-rotate"),
    variantFlip: byId("generator-variant-flip"),
    variantClear: byId("generator-variant-clear"),
    fileSource: byId("generator-file-source"),
    fileMask: byId("generator-file-mask"),
  };

  const sourceView = new ImageView(ui.sourceView);
  const outputView = new ImageView(ui.outputView);
  const preview = createPreview(ui.preview, ui.previewShape);
  const shapePicker = createShapePicker({
    button: ui.variantShape,
    onChange: (shape) => applyVariantShape(shape),
  });

  let geometry = {
    tileSize: 16,
    cellWidth: 16,
    cellHeight: 16,
    originX: 8,
    originY: 16,
  };
  let source = null;
  let mask = null;
  let sourceToken = null;
  let maskToken = null;
  let generated = null;
  let selectedTile = 0;
  let includeSidecar = true;
  let generateSequence = 0;
  let selectedVariantCell = null;
  let showPreviewGrid = false;
  let showPreviewVariants = false;
  const variantAssignments = new Map();
  const variantRowNames = new Map();

  const releaseToken = (token) => {
    if (token) {
      void client.release([token]).catch(() => {});
    }
  };

  const variantKey = (row, col) => `${row}:${col}`;
  const selectedVariantAssignment = () => {
    if (!selectedVariantCell) {
      return null;
    }
    return variantAssignments.get(
      variantKey(selectedVariantCell.row, selectedVariantCell.col),
    );
  };
  const generatedRowCount = () =>
    generated ? Math.floor(generated.height / geometry.cellHeight) : 0;

  const updateVariantControls = () => {
    if (selectedVariantCell && selectedVariantCell.row >= generatedRowCount()) {
      selectedVariantCell = null;
    }
    const assignment = selectedVariantAssignment();
    if (!selectedVariantCell || !assignment) {
      ui.variantInfo.textContent = "Select a variant cell in Output";
      ui.variantTransform.textContent = "R0 · Flip=false";
      shapePicker.setDisabled(true);
      shapePicker.setValue("");
      ui.variantName.disabled = true;
      ui.variantName.value = "";
      ui.variantRotate.disabled = true;
      ui.variantFlip.disabled = true;
      ui.variantClear.disabled = true;
      return;
    }
    ui.variantInfo.textContent = `Mask x${selectedVariantCell.col}, y${selectedVariantCell.row} · source tile ${assignment.tile}`;
    ui.variantTransform.textContent = `R${assignment.rotation ?? 0} · Flip=${assignment.flipped ? "true" : "false"}`;
    shapePicker.setDisabled(false);
    shapePicker.setValue(assignment.shape);
    ui.variantName.disabled = false;
    ui.variantName.value = variantRowNames.get(selectedVariantCell.row) ?? "";
    ui.variantRotate.disabled = false;
    ui.variantFlip.disabled = false;
    ui.variantClear.disabled = false;
  };

  const syncVariantAssignments = () => {
    const valid = new Set();
    for (let row = 4; row < generatedRowCount(); row++) {
      for (let col = 0; col < 4; col++) {
        const key = variantKey(row, col);
        valid.add(key);
        if (!variantAssignments.has(key)) {
          variantAssignments.set(key, {
            tile: selectedTile,
            shape: "none",
            rotation: 0,
            flipped: false,
          });
        }
      }
    }
    for (const key of [...variantAssignments.keys()]) {
      if (!valid.has(key)) {
        variantAssignments.delete(key);
      }
    }
    for (const row of [...variantRowNames.keys()]) {
      if (row < 4 || row >= generatedRowCount()) {
        variantRowNames.delete(row);
      }
    }
    if (
      selectedVariantCell &&
      !valid.has(variantKey(selectedVariantCell.row, selectedVariantCell.col))
    ) {
      selectedVariantCell = null;
    }
    updateVariantControls();
  };

  const buildTileOverrides = () => {
    const overrides = [];
    for (const [key, assignment] of variantAssignments) {
      const [row, col] = key.split(":").map(Number);
      overrides.push({
        index: row * 4 + col,
        tile: assignment.tile,
        rotation: assignment.rotation ?? 0,
        flipped: assignment.flipped ?? false,
      });
    }
    return overrides;
  };

  const sidecarVariants = () => {
    const variants = [];
    for (const [key, assignment] of variantAssignments) {
      if (assignment.shape === "none") {
        continue;
      }
      const [row, col] = key.split(":").map(Number);
      variants.push({
        name: variantRowNames.get(row) ?? "",
        shape: assignment.shape,
        col,
        row,
      });
    }
    return variants;
  };

  const loadSource = async (file) => {
    try {
      const nextSource = await loadImageFile(file);
      const token = (await client.loadImage(nextSource.bytes)).token;
      nextSource.bytes = null;
      releaseToken(sourceToken);
      source = nextSource;
      sourceToken = token;
      selectedTile = 0;
      selectedVariantCell = null;
      variantAssignments.clear();
      variantRowNames.clear();
      sourceView.setImage(source.bitmap);
      renderAll();
      await generate();
    } catch (error) {
      status.fail("source load error", error);
    }
  };

  const loadMask = async (file) => {
    try {
      const nextMask = await loadImageFile(file);
      const token = (await client.loadImage(nextMask.bytes)).token;
      nextMask.bytes = null;
      releaseToken(maskToken);
      mask = nextMask;
      maskToken = token;
      selectedVariantCell = null;
      variantAssignments.clear();
      variantRowNames.clear();
      renderAll();
      await generate();
    } catch (error) {
      status.fail("mask load error", error);
    }
  };

  const generate = async () => {
    if (!source || !mask || !sourceToken || !maskToken) {
      generated = null;
      selectedVariantCell = null;
      renderAll();
      status.set(source ? "Load a mask to generate" : "Load a source to begin");
      return;
    }

    const sequence = ++generateSequence;
    ui.exportButton.disabled = true;
    status.set("Generating…", "busy");
    try {
      const result = await client.generate({
        sourceToken,
        maskToken,
        tile: selectedTile,
        cellWidth: geometry.cellWidth,
        cellHeight: geometry.cellHeight,
        tileOverrides: buildTileOverrides(),
      });
      if (sequence !== generateSequence) {
        return;
      }
      const bitmap = await createBitmap(result.image, "image/png");
      if (sequence !== generateSequence) {
        return;
      }
      generated = {
        image: result.image,
        width: result.width,
        height: result.height,
        bitmap,
      };
      syncVariantAssignments();
      outputView.setImage(bitmap);
      renderAll();
      status.set(`Generated ${result.width}×${result.height} ${currentPresetName()}`);
    } catch (error) {
      if (sequence === generateSequence) {
        generated = null;
        renderOutput();
        renderPreview();
        status.fail("generation error", error);
      }
    } finally {
      if (sequence === generateSequence) {
        ui.exportButton.disabled = false;
      }
    }
  };

  const openExport = () => {
    if (!source) {
      status.set("Load a source before exporting", "error");
      return;
    }
    if (!generated) {
      status.set("Generate a sheet before exporting", "error");
      return;
    }
    ui.exportForm.elements.namedItem("sidecar").checked = includeSidecar;
    openFilenameDialog(
      ui.exportDialog,
      ui.exportForm,
      ui.exportError,
      "material.png",
    );
  };

  const exportCurrent = async () => {
    if (!generated) {
      ui.exportError.textContent = "Generate a sheet before exporting.";
      return;
    }
    const filename = ui.exportForm.elements.namedItem("filename");
    const imageName = exportFileName(filename.value);
    if (!imageName) {
      ui.exportError.textContent = "Enter a filename without path separators.";
      return;
    }

    const writeSidecar = ui.exportForm.elements.namedItem("sidecar").checked;
    const sidecarName = `${baseName(imageName)}.autotile.json`;
    try {
      const sidecarJSON = writeSidecar
        ? (
            await client.buildSidecar({
              imageName,
              tileSize: geometry.tileSize,
              cellWidth: geometry.cellWidth,
              cellHeight: geometry.cellHeight,
              originX: geometry.originX,
              originY: geometry.originY,
              variants: sidecarVariants(),
            })
          ).sidecarJSON
        : null;
      downloadBytes(generated.image, imageName, "image/png");
      if (sidecarJSON) {
        downloadText(sidecarJSON, sidecarName);
      }
      includeSidecar = writeSidecar;
      ui.exportDialog.close();
      status.set(writeSidecar ? `Exported ${imageName} and ${sidecarName}` : `Exported ${imageName}`);
    } catch (error) {
      status.fail("export error", error);
    }
  };

  const openSettings = () => {
    setFormValues(ui.settingsForm, geometry);
    ui.settingsError.textContent = "";
    ui.settingsDialog.showModal();
  };

  const applySettings = () => {
    const data = new FormData(ui.settingsForm);
    const field = (name) => Number.parseInt(String(data.get(name) ?? ""), 10) || 0;
    const candidate = {
      tileSize: field("tileSize"),
      cellWidth: field("cellWidth"),
      cellHeight: field("cellHeight"),
      originX: field("originX"),
      originY: field("originY"),
    };
    const previous = geometry;
    if (
      candidate.originX === previous.cellWidth / 2 &&
      candidate.originY === previous.cellHeight
    ) {
      candidate.originX = Math.floor(candidate.cellWidth / 2);
      candidate.originY = candidate.cellHeight;
    }

    const error = validateGeometry(candidate);
    if (error) {
      ui.settingsError.textContent = error;
      return;
    }
    if (
      source &&
      (source.width % candidate.cellWidth !== 0 ||
        source.height % candidate.cellHeight !== 0)
    ) {
      ui.settingsError.textContent =
        "Source dimensions must be divisible by the new source cell size.";
      return;
    }

    geometry = candidate;
    selectedTile = 0;
    ui.settingsDialog.close();
    renderAll();
    void generate();
  };

  const renderAll = () => {
    renderSource();
    renderOutput();
    renderPreview();
    updateVariantControls();
  };

  const previewVariants = () => {
    if (!showPreviewVariants) {
      return null;
    }
    const entries = [];
    for (const [key, assignment] of variantAssignments) {
      const [row, col] = key.split(":").map(Number);
      entries.push({ shape: assignment.shape, col, row });
    }
    return groupVariants(entries);
  };

  const renderPreview = () => {
    preview.draw(generated?.bitmap ?? null, geometry, showPreviewGrid, previewVariants());
  };

  const renderSource = () => {
    if (!source) {
      sourceView.clear();
      ui.sourceInfo.textContent = "Select a tile";
      return;
    }
    sourceView.image = source.bitmap;
    const columns = Math.max(1, Math.floor(source.width / geometry.cellWidth));
    const rows = Math.max(1, Math.floor(source.height / geometry.cellHeight));
    sourceView.draw((context, transform) => {
      const cellWidth = geometry.cellWidth * transform.scale;
      const cellHeight = geometry.cellHeight * transform.scale;
      drawGridLines(context, {
        x: transform.offsetX,
        y: transform.offsetY,
        width: transform.imageWidth,
        height: transform.imageHeight,
        stepX: cellWidth,
        stepY: cellHeight,
      });

      const col = selectedTile % columns;
      const row = Math.floor(selectedTile / columns);
      context.strokeStyle = "#ff0044";
      context.lineWidth = 2;
      context.strokeRect(
        transform.offsetX + col * cellWidth,
        transform.offsetY + row * cellHeight,
        cellWidth,
        cellHeight,
      );

      const assignment = selectedVariantAssignment();
      if (assignment && assignment.tile !== selectedTile) {
        const variantCol = assignment.tile % columns;
        const variantRow = Math.floor(assignment.tile / columns);
        context.strokeStyle = "#2ce8f5";
        context.lineWidth = 2;
        context.strokeRect(
          transform.offsetX + variantCol * cellWidth,
          transform.offsetY + variantRow * cellHeight,
          cellWidth,
          cellHeight,
        );
      }
    });
    ui.sourceInfo.textContent = `${source.name} · ${source.width}×${source.height} · ${columns}×${rows}`;
  };

  const renderOutput = () => {
    if (!generated) {
      outputView.clear();
      ui.outputInfo.textContent = "No output";
      return;
    }
    outputView.image = generated.bitmap;
    const rows = Math.max(1, Math.floor(generated.height / geometry.cellHeight));
    outputView.draw((context, transform) => {
      const cellWidth = geometry.cellWidth * transform.scale;
      const cellHeight = geometry.cellHeight * transform.scale;
      drawGridLines(context, {
        x: transform.offsetX,
        y: transform.offsetY,
        width: transform.imageWidth,
        height: transform.imageHeight,
        stepX: cellWidth,
        stepY: cellHeight,
        color: "rgba(120, 120, 140, 0.65)",
      });
      if (selectedVariantCell && selectedVariantCell.row < rows) {
        context.strokeStyle = "#ff0044";
        context.lineWidth = 2;
        context.strokeRect(
          transform.offsetX + selectedVariantCell.col * cellWidth,
          transform.offsetY + selectedVariantCell.row * cellHeight,
          cellWidth,
          cellHeight,
        );
      }
    });
    ui.outputInfo.textContent = `${generated.width}×${generated.height} · ${rows} rows`;
  };

  const currentPresetName = () => (source ? baseName(source.name) : "Material");

  byId("generator-load-source").addEventListener("click", () => {
    void pickAsset({
      title: "Load Source",
      group: "materials",
      onLoad: loadSource,
      openFile: () => ui.fileSource.click(),
      status,
    });
  });
  byId("generator-load-mask").addEventListener("click", () => {
    void pickAsset({
      title: "Load Mask",
      group: "masks",
      onLoad: loadMask,
      openFile: () => ui.fileMask.click(),
      downloadable: true,
      status,
    });
  });
  bindFileInput(ui.fileSource, loadSource);
  bindFileInput(ui.fileMask, loadMask);

  byId("generator-settings").addEventListener("click", openSettings);
  byId("generator-settings-apply").addEventListener("click", applySettings);
  byId("generator-export").addEventListener("click", openExport);

  ui.exportForm.addEventListener("submit", (event) => {
    event.preventDefault();
    void exportCurrent();
  });

  attachPanZoom(sourceView, renderAll);
  attachPanZoom(outputView, renderOutput);
  const previewPanZoom = attachCssPanZoom(ui.preview.parentElement, ui.preview);
  ui.sourceReset.addEventListener("click", () => {
    sourceView.resetView();
    renderAll();
  });
  ui.outputReset.addEventListener("click", () => {
    outputView.resetView();
    renderOutput();
  });
  ui.previewReset.addEventListener("click", () => previewPanZoom.reset());
  ui.previewGridToggle.addEventListener("click", () => {
    showPreviewGrid = !showPreviewGrid;
    ui.previewGridToggle.setAttribute("aria-pressed", String(showPreviewGrid));
    renderPreview();
  });
  ui.previewVariantsToggle.addEventListener("click", () => {
    showPreviewVariants = !showPreviewVariants;
    ui.previewVariantsToggle.setAttribute("aria-pressed", String(showPreviewVariants));
    renderPreview();
  });
  sourceView.canvas.addEventListener("click", (event) => {
    const point = sourceView.toImagePoint(event.clientX, event.clientY);
    if (!point || !source) {
      return;
    }
    const columns = Math.max(1, Math.floor(source.width / geometry.cellWidth));
    const rows = Math.max(1, Math.floor(source.height / geometry.cellHeight));
    const col = Math.floor(point.x / geometry.cellWidth);
    const row = Math.floor(point.y / geometry.cellHeight);
    if (col < 0 || row < 0 || col >= columns || row >= rows) {
      return;
    }
    const tile = row * columns + col;
    if (selectedVariantCell) {
      let assignment = selectedVariantAssignment();
      if (!assignment) {
        assignment = { tile, shape: "none", rotation: 0, flipped: false };
        variantAssignments.set(
          variantKey(selectedVariantCell.row, selectedVariantCell.col),
          assignment,
        );
      }
      assignment.tile = tile;
      renderAll();
      void generate();
      return;
    }

    const previous = selectedTile;
    selectedTile = tile;
    for (const assignment of variantAssignments.values()) {
      if (assignment.tile === previous) {
        assignment.tile = selectedTile;
      }
    }
    renderAll();
    void generate();
  });
  sourceView.canvas.addEventListener("contextmenu", (event) => event.preventDefault());

  outputView.canvas.addEventListener("click", (event) => {
    if (!generated) {
      return;
    }
    const point = outputView.toImagePoint(event.clientX, event.clientY);
    if (!point) {
      return;
    }
    const col = Math.floor(point.x / geometry.cellWidth);
    const row = Math.floor(point.y / geometry.cellHeight);
    if (col < 0 || col > 3 || row < 4 || row >= generatedRowCount()) {
      selectedVariantCell = null;
    } else {
      selectedVariantCell = { row, col };
      if (!variantAssignments.has(variantKey(row, col))) {
        variantAssignments.set(variantKey(row, col), {
          tile: selectedTile,
          shape: "none",
          rotation: 0,
          flipped: false,
        });
      }
    }
    renderOutput();
    updateVariantControls();
  });

  const applyVariantShape = (shape) => {
    const assignment = selectedVariantAssignment();
    if (!assignment) {
      return;
    }
    assignment.shape = shape;
    renderPreview();
    status.set(
      `Variant mask x${selectedVariantCell.col}, y${selectedVariantCell.row} → ${shapeLabel(assignment.shape)}`,
    );
  };

  const rotateVariant = () => {
    const assignment = selectedVariantAssignment();
    if (!assignment) {
      return;
    }
    if (geometry.cellWidth !== geometry.cellHeight) {
      status.set("90° variant rotation requires square source cells", "error");
      return;
    }
    assignment.rotation = ((assignment.rotation ?? 0) + 90) % 360;
    updateVariantControls();
    status.set(
      `Variant mask x${selectedVariantCell.col}, y${selectedVariantCell.row} → R${assignment.rotation}`,
    );
    void generate();
  };

  const flipVariant = () => {
    const assignment = selectedVariantAssignment();
    if (!assignment) {
      return;
    }
    assignment.flipped = !assignment.flipped;
    updateVariantControls();
    status.set(
      `Variant mask x${selectedVariantCell.col}, y${selectedVariantCell.row} → Flip=${assignment.flipped}`,
    );
    void generate();
  };

  const clearVariant = () => {
    const assignment = selectedVariantAssignment();
    if (!assignment) {
      return;
    }
    assignment.tile = selectedTile;
    assignment.shape = "none";
    assignment.rotation = 0;
    assignment.flipped = false;
    updateVariantControls();
    status.set(
      `Cleared variant mask x${selectedVariantCell.col}, y${selectedVariantCell.row}`,
    );
    void generate();
  };

  ui.variantName.addEventListener("input", () => {
    if (!selectedVariantCell) {
      return;
    }
    const name = ui.variantName.value.trim();
    if (name) {
      variantRowNames.set(selectedVariantCell.row, name);
    } else {
      variantRowNames.delete(selectedVariantCell.row);
    }
  });
  ui.variantRotate.addEventListener("click", rotateVariant);
  ui.variantFlip.addEventListener("click", flipVariant);
  ui.variantClear.addEventListener("click", clearVariant);
}

function validateGeometry(geometry) {
  if (geometry.tileSize <= 0) {
    return "Logical tile size must be positive.";
  }
  if (geometry.cellWidth <= 0 || geometry.cellHeight <= 0) {
    return "Source cell dimensions must be positive.";
  }
  const left = Math.floor(geometry.tileSize / 2) - geometry.originX;
  if (left < 0 || left + geometry.cellWidth > geometry.tileSize) {
    return "Origin and cell width must fit within the logical tile width.";
  }
  if (geometry.originY < geometry.cellHeight) {
    return "Origin Y must be at least the cell height.";
  }
  return null;
}
