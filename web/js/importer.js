import {
  ImageView,
  attachCssPanZoom,
  attachPanZoom,
  drawImageGrid,
  drawOriginMarker,
} from "./canvas/imageView.js";
import { createPreview, groupVariants } from "./canvas/preview.js";
import {
  addVariantRow,
  cellAt,
  clearCell,
  clearLayout,
  clearVariantCell,
  flipQuadrant,
  isMapping,
  isQuadrantEmpty,
  layoutFileName,
  mappedOutline,
  nameFromFileName,
  parseLayoutJSON,
  removeVariantRow,
  resizeSegments,
  rotateQuadrant,
  segments,
  serializeLayout,
  shapeLabel,
  shapeSourceCell,
  variantCellAt,
  variantEntries,
} from "./layout/model.js";
import { pickAsset } from "./ui/assetDialog.js";
import {
  bindFileInput,
  byId,
  openFilenameDialog,
  setFormValues,
} from "./ui/dom.js";
import { createShapePicker } from "./ui/shapePicker.js";
import {
  baseName,
  createBitmap,
  downloadBytes,
  downloadText,
  exportFileName,
  loadImageFile,
  saveTextFile,
} from "./ui/files.js";

const magenta = "FF00FFFF";

export function createImporter(client, status) {
  const ui = {
    sourceView: byId("importer-source"),
    outputView: byId("importer-output"),
    preview: byId("importer-preview"),
    previewShape: byId("importer-preview-shape"),
    quadrantGrid: byId("importer-quadrant-grid"),
    mappingLine: byId("importer-mapping"),
    sourceReset: byId("importer-source-reset"),
    outputInfo: byId("importer-output-info"),
    outputReset: byId("importer-output-reset"),
    previewReset: byId("importer-preview-reset"),
    regionXInput: byId("importer-region-x"),
    regionYInput: byId("importer-region-y"),
    gridToggle: byId("importer-grid-toggle"),
    unsetQuadrantButton: byId("importer-unset-quadrant"),
    previewGridToggle: byId("importer-preview-grid-toggle"),
    previewVariantsToggle: byId("importer-preview-variants-toggle"),
    maskMode: byId("importer-mask-mode"),
    settingsDialog: byId("importer-settings-dialog"),
    settingsForm: byId("importer-settings-form"),
    settingsError: byId("importer-settings-error"),
    saveDialog: byId("save-layout-dialog"),
    saveForm: byId("save-layout-form"),
    saveError: byId("save-layout-error"),
    exportDialog: byId("importer-export-dialog"),
    exportForm: byId("importer-export-form"),
    exportError: byId("importer-export-error"),
    exportSidecar: byId("importer-export-form").elements.namedItem("sidecar"),
    variantFields: byId("importer-variant-fields"),
    variantShape: byId("importer-variant-shape"),
    variantName: byId("importer-variant-name"),
    variantSummary: byId("importer-variant-summary"),
    addRowButton: byId("importer-add-variant-row"),
    removeRowButton: byId("importer-remove-variant-row"),
    fileSource: byId("importer-file-source"),
    fileLayout: byId("importer-file-layout"),
  };

  const sourceView = new ImageView(ui.sourceView);
  const outputView = new ImageView(ui.outputView);
  const preview = createPreview(ui.preview, ui.previewShape);
  const shapePicker = createShapePicker({
    button: ui.variantShape,
    onChange: (shape) => updateVariantShape(shape),
  });

  let pendingLayout = null;
  let source = null;
  let sourceToken = null;
  let layout = null;
  let layoutToken = null;
  let cachedLayoutText = null;
  let layoutCacheDirty = false;
  let layoutBytes = null;
  let layoutName = "layout";
  let result = null;
  let regionX = 0;
  let regionY = 0;
  let showGrid = true;
  let showPreviewGrid = true;
  let showPreviewVariants = false;
  let maskMode = "off";
  let maskOpacity = 50;
  let previewMaskBitmap = null;
  let previewMaskPromise = null;
  let placeholder = magenta;
  let selectedSlot = 0;
  let selectedQuadrant = 0;
  let convertSequence = 0;

  const releaseToken = (token) => {
    if (token) {
      void client.release([token]).catch(() => {});
    }
  };

  const variantRowCount = () => layout?.variantRows?.length ?? 0;
  const outputRowCount = () => 4 + variantRowCount();
  const outputCellCount = () => outputRowCount() * 4;

  const selectedVariant = () => {
    if (!layout || selectedSlot < 16) {
      return null;
    }
    const index = selectedSlot - 16;
    const row = Math.floor(index / 4);
    const col = index % 4;
    const cell = layout.variantRows?.[row]?.cells?.[col] ?? null;
    return cell ? { row, col, cell } : null;
  };

  const selectedCellAt = (segment) => {
    if (!layout) {
      return null;
    }
    if (selectedSlot < 16) {
      return cellAt(layout, selectedSlot, segment);
    }
    const variant = selectedVariant();
    return variant ? variantCellAt(layout, variant.row, variant.col, segment) : null;
  };

  const selectedQuadrantMapping = (quadrant) => {
    const cell = selectedCellAt(Math.floor(quadrant / 4));
    return cell?.[quadrant % 4];
  };

  const setSelectedQuadrant = (quadrant, mapping) => {
    const cell = selectedCellAt(Math.floor(quadrant / 4));
    if (cell) {
      cell[quadrant % 4] = mapping;
    }
  };

  const quadrantEdit = (mapping) => ({
    type: "setQuadrant",
    slot: selectedSlot,
    quadrant: selectedQuadrant,
    mapping:
      mapping === null
        ? null
        : isQuadrantEmpty(mapping)
          ? { empty: true }
          : {
              x: mapping.x,
              y: mapping.y,
              flipped: mapping.flipped === true,
              rotation: mapping.rotation ?? 0,
            },
  });

  const updateRegionInputs = () => {
    ui.regionXInput.value = String(regionX);
    ui.regionYInput.value = String(regionY);
  };

  const loadSource = async (file) => {
    convertSequence++;
    try {
      const nextSource = await loadImageFile(file);
      const token = (await client.loadImage(nextSource.bytes, true)).token;
      nextSource.bytes = null;
      releaseToken(sourceToken);
      source = nextSource;
      sourceToken = token;
      sourceView.setImage(source.bitmap);
      regionX = 0;
      regionY = 0;
      updateRegionInputs();
      selectedSlot = 0;
      selectedQuadrant = 0;
      await reloadLayoutSnapshot();
      renderAll();
      await convert();
    } catch (error) {
      status.fail("source load error", error);
    }
  };

  const loadLayout = async (file) => {
    convertSequence++;
    try {
      const text = await file.text();
      const nextName = nameFromFileName(file.name);
      const nextLayout = parseLayoutJSON(text);
      nextLayout.name = nextName;
      const serialized = serializeLayout(nextLayout);
      const token = (await client.loadLayout(serialized, nextName)).token;
      releaseToken(layoutToken);
      layout = nextLayout;
      layoutToken = token;
      cachedLayoutText = serialized;
      layoutCacheDirty = false;
      layoutBytes = new TextEncoder().encode(text);
      layoutName = nextName;
      regionX = 0;
      regionY = 0;
      updateRegionInputs();
      selectedSlot = 0;
      selectedQuadrant = 0;
      status.set(`Loaded layout ${layoutName}`);
      renderAll();
      await convert();
    } catch (error) {
      status.fail("layout load error", error);
    }
  };

  const convert = async (layoutEdit = null) => {
    if (!source || !layout) {
      clearResult();
      renderAll();
      status.set(source ? "Load a layout to convert" : "Load a source image");
      return;
    }

    const sequence = ++convertSequence;
    const layoutText = serializeLayout(layout);
    const sendFullLayout = !layoutToken || layoutCacheDirty;
    status.set("Converting…", "busy");
    try {
      const response = await client.convert({
        sourceToken,
        layoutToken,
        layout: sendFullLayout ? layoutText : null,
        layoutEdit: sendFullLayout ? null : layoutEdit,
        regionX,
        regionY,
        placeholder,
      });
      if (sequence !== convertSequence) {
        return;
      }
      const bitmap = await createBitmap(response.image, "image/png");
      if (sequence !== convertSequence) {
        return;
      }
      layoutToken = response.layoutToken;
      cachedLayoutText = layoutText;
      layoutCacheDirty = serializeLayout(layout) !== layoutText;
      result = {
        image: response.image,
        width: response.width,
        height: response.height,
        unresolved: response.unresolved,
        bitmap,
      };
      outputView.setImage(bitmap);
      renderAll();
      status.set(
        `Converted ${layout?.name ?? layoutName}; ${response.unresolved.length} unresolved`,
      );
    } catch (error) {
      if (sequence === convertSequence) {
        layoutCacheDirty = true;
        clearResult();
        renderAll();
        status.fail("conversion error", error);
      }
    }
  };

  const openExport = () => {
    if (!result || !source) {
      status.set("Convert a source before exporting", "error");
      return;
    }
    ui.exportSidecar.checked = layout ? variantEntries(layout).length > 0 : false;
    openFilenameDialog(
      ui.exportDialog,
      ui.exportForm,
      ui.exportError,
      `${baseName(source.name)}_dual.png`,
    );
  };

  const exportPng = async () => {
    if (!result) {
      ui.exportError.textContent = "Convert a source before exporting.";
      return;
    }
    const filename = ui.exportForm.elements.namedItem("filename");
    const imageName = exportFileName(filename.value);
    if (!imageName) {
      ui.exportError.textContent = "Enter a filename without path separators.";
      return;
    }
    const sidecarName = `${baseName(imageName)}.autotile.json`;
    try {
      const sidecarJSON = ui.exportSidecar.checked
        ? (
            await client.buildSidecar({
              imageName,
              tileSize: layout.tileSize,
              cellWidth: layout.cellWidth,
              cellHeight: layout.cellHeight,
              originX: Math.floor(layout.cellWidth / 2),
              originY: layout.cellHeight,
              variants: variantEntries(layout, 4),
            })
          ).sidecarJSON
        : null;
      downloadBytes(result.image, imageName, "image/png");
      if (sidecarJSON) {
        downloadText(sidecarJSON, sidecarName);
      }
      ui.exportDialog.close();
      status.set(
        sidecarJSON
          ? `Exported ${imageName} and ${sidecarName}`
          : `Exported ${imageName}`,
      );
    } catch (error) {
      status.fail("export error", error);
    }
  };

  const openSaveLayout = async () => {
    if (!layout) {
      status.set("Load a layout before saving", "error");
      return;
    }
    try {
      const encoded = await client.encodeLayout(serializeLayout(layout));
      pendingLayout = encoded.layout;
      openFilenameDialog(
        ui.saveDialog,
        ui.saveForm,
        ui.saveError,
        layoutFileName(layout.name),
      );
    } catch (error) {
      status.fail("layout save error", error);
    }
  };

  const saveLayout = async () => {
    if (!layout || pendingLayout === null) {
      return;
    }
    const filename = ui.saveForm.elements.namedItem("filename").value.trim();
    if (!filename) {
      ui.saveError.textContent = "Enter a filename.";
      return;
    }
    const suggestedName = layoutFileName(nameFromFileName(filename));
    try {
      convertSequence++;
      const savedName = await saveTextFile(suggestedName, pendingLayout);
      if (!savedName) {
        return;
      }
      layout = parseLayoutJSON(pendingLayout);
      releaseToken(layoutToken);
      layoutToken = null;
      cachedLayoutText = null;
      layoutCacheDirty = false;
      layoutBytes = new TextEncoder().encode(pendingLayout);
      layoutName = nameFromFileName(savedName);
      pendingLayout = null;
      ui.saveDialog.close();
      renderAll();
      status.set(`Saved layout ${savedName}`);
    } catch (error) {
      status.fail("layout save error", error);
    }
  };

  const currentMapping = () => {
    if (!layout) {
      return null;
    }
    const mapping = selectedQuadrantMapping(selectedQuadrant);
    return isMapping(mapping) ? mapping : null;
  };

  const selectQuadrant = (quadrant) => {
    if (!layout) {
      return;
    }
    selectedQuadrant = Math.max(0, Math.min(4 * segments(layout) - 1, quadrant));
    renderQuadrants();
    renderSource();
    renderMapping();
  };

  const selectSlot = (slot) => {
    if (!layout) {
      return;
    }
    selectedSlot = Math.max(0, Math.min(outputCellCount() - 1, slot));
    if (!isMapping(currentMapping())) {
      const count = 4 * segments(layout);
      for (let quadrant = 0; quadrant < count; quadrant++) {
        if (isMapping(selectedQuadrantMapping(quadrant))) {
          selectedQuadrant = quadrant;
          break;
        }
      }
    }
    renderAll();
  };

  const rotate = () => {
    const mapping = currentMapping();
    if (!layout || !mapping) {
      return;
    }
    const next = rotateQuadrant(mapping);
    setSelectedQuadrant(selectedQuadrant, next);
    renderAll();
    void convert(quadrantEdit(next));
  };

  const flip = () => {
    const mapping = currentMapping();
    if (!layout || !mapping) {
      return;
    }
    const next = flipQuadrant(mapping);
    setSelectedQuadrant(selectedQuadrant, next);
    renderAll();
    void convert(quadrantEdit(next));
  };

  const clearSelectedQuadrant = () => {
    if (!layout) {
      return;
    }
    const mapping = { empty: true };
    setSelectedQuadrant(selectedQuadrant, mapping);
    renderAll();
    void convert(quadrantEdit(mapping));
  };

  const unsetSelectedQuadrant = () => {
    if (!layout) {
      return;
    }
    setSelectedQuadrant(selectedQuadrant, null);
    renderAll();
    void convert(quadrantEdit(null));
  };

  const clearSelectedCell = () => {
    if (!layout) {
      return;
    }
    if (!window.confirm("Clear the selected cell?")) {
      return;
    }
    const variant = selectedVariant();
    if (variant) {
      clearVariantCell(layout, variant.row, variant.col);
    } else {
      clearCell(layout, selectedSlot);
    }
    renderAll();
    void convert({ type: "clearCell", slot: selectedSlot });
  };

  const clearAll = () => {
    if (!layout) {
      return;
    }
    if (!window.confirm("Clear all cells and variant rows?")) {
      return;
    }
    clearLayout(layout);
    renderAll();
    void convert({ type: "clearAll" });
  };

  const addRow = () => {
    if (!layout) {
      status.set("Load a layout before adding variant rows", "error");
      return;
    }
    const index = addVariantRow(layout);
    selectedSlot = 16 + index * 4;
    selectedQuadrant = 0;
    renderAll();
    void convert({ type: "addVariantRow" });
    status.set(`Added variant row ${index + 1}`);
  };

  const removeRow = () => {
    const variant = selectedVariant();
    if (!layout || !variant) {
      status.set("Select a variant tile to remove its row", "error");
      return;
    }
    const removed = variant.row;
    const hasAssignedShape = layout.variantRows[removed].cells.some(
      (cell) => cell.shape !== "none",
    );
    if (
      hasAssignedShape &&
      !window.confirm(
        `Remove variant row ${removed + 1}? Its shape assignments will be lost.`,
      )
    ) {
      return;
    }
    removeVariantRow(layout, removed);
    if (variantRowCount() > 0) {
      selectedSlot = 16 + Math.min(removed, variantRowCount() - 1) * 4;
    } else {
      selectedSlot = 15;
    }
    selectedQuadrant = 0;
    renderAll();
    void convert({ type: "removeVariantRow", row: removed });
    status.set(`Removed variant row ${removed + 1}`);
  };

  const updateVariantShape = (shape) => {
    const variant = selectedVariant();
    if (!variant) {
      return;
    }
    variant.cell.shape = shape;
    layoutCacheDirty = true;
    renderVariantControls();
    renderOutput();
    renderPreview();
    status.set(
      `Variant row ${variant.row + 1} · col ${variant.col + 1} → ${shapeLabel(variant.cell.shape)}`,
    );
  };

  const setRegion = (x, y) => {
    if (!Number.isFinite(x) || !Number.isFinite(y) || x < 0 || y < 0) {
      return;
    }
    regionX = Math.floor(x);
    regionY = Math.floor(y);
    updateRegionInputs();
    renderAll();
    void convert();
  };

  const reloadLayoutSnapshot = async () => {
    if (!layoutBytes) {
      if (!layout) {
        return;
      }
      layoutBytes = new TextEncoder().encode(serializeLayout(layout));
    }
    const text = new TextDecoder().decode(layoutBytes);
    const nextLayout = parseLayoutJSON(text);
    nextLayout.name = layoutName;
    const serialized = serializeLayout(nextLayout);
    if (serialized !== cachedLayoutText || !layoutToken) {
      const token = (await client.loadLayout(serialized, layoutName)).token;
      releaseToken(layoutToken);
      layoutToken = token;
      cachedLayoutText = serialized;
    }
    layout = nextLayout;
    layoutCacheDirty = false;
  };

  const assignQuadrant = (x, y) => {
    if (!layout) {
      return;
    }
    const mappingX = x - regionX * 2;
    const mappingY = y - regionY * 2;
    if (mappingX < 0 || mappingY < 0) {
      status.set("Source quadrant is before the selected region", "error");
      return;
    }
    const existing = currentMapping();
    const mapping = {
      x: mappingX,
      y: mappingY,
      flipped: isMapping(existing) ? existing.flipped : undefined,
      rotation: isMapping(existing) ? existing.rotation : undefined,
    };
    setSelectedQuadrant(selectedQuadrant, mapping);
    renderAll();
    void convert(quadrantEdit(mapping));
  };

  const sourceQuadrantAt = (clientX, clientY) => {
    if (!layout) {
      return null;
    }
    const point = sourceView.toImagePoint(clientX, clientY);
    if (!point) {
      return null;
    }
    const half = Math.max(1, Math.floor(layout.tileSize / 2));
    const x = Math.floor(point.x / half);
    const y = Math.floor(point.y / half);
    const maxX = Math.ceil((source?.width ?? 0) / half);
    const maxY = Math.ceil((source?.height ?? 0) / half);
    if (x < 0 || y < 0 || x >= maxX || y >= maxY) {
      return null;
    }
    return { x, y };
  };

  const outputSlotAt = (clientX, clientY) => {
    if (!layout || !result) {
      return -1;
    }
    const point = outputView.toImagePoint(clientX, clientY);
    if (!point) {
      return -1;
    }
    const column = Math.floor(point.x / layout.cellWidth);
    const row = Math.floor(point.y / layout.cellHeight);
    if (column < 0 || column > 3 || row < 0 || row >= outputRowCount()) {
      return -1;
    }
    return column + row * 4;
  };

  const renderAll = () => {
    renderSource();
    renderOutput();
    renderQuadrants();
    renderMapping();
    renderVariantControls();
    renderPreview();
  };

  const renderVariantControls = () => {
    const variant = selectedVariant();
    ui.variantFields.hidden = !variant;
    shapePicker.setDisabled(!variant);
    shapePicker.setValue(variant?.cell.shape ?? "");
    ui.variantName.disabled = !variant;
    ui.variantName.value = variant
      ? (layout.variantRows[variant.row].name ?? "")
      : "";
    const count = variantRowCount();
    ui.variantSummary.textContent = `${count} variant ${count === 1 ? "row" : "rows"}`;
    ui.addRowButton.disabled = !layout;
    ui.removeRowButton.disabled = !variant;
  };

  const previewVariants = () => {
    if (!showPreviewVariants || !layout) {
      return null;
    }
    return groupVariants(variantEntries(layout, 4));
  };

  const renderPreview = () => {
    preview.draw(result?.bitmap ?? null, previewGeometry(), showPreviewGrid, previewVariants());
  };

  const previewGeometry = () => ({
    tileSize: layout?.tileSize ?? 16,
    cellWidth: layout?.cellWidth ?? 16,
    cellHeight: layout?.cellHeight ?? 16,
    originX: Math.floor((layout?.cellWidth ?? 16) / 2),
    originY: layout?.cellHeight ?? 16,
  });

  const setGridVisible = (visible) => {
    showGrid = visible;
    ui.gridToggle.setAttribute("aria-pressed", String(visible));
    renderSource();
  };

  const setPreviewGridVisible = (visible) => {
    showPreviewGrid = visible;
    ui.previewGridToggle.setAttribute("aria-pressed", String(visible));
    renderPreview();
  };

  const loadPreviewMask = async () => {
    if (previewMaskBitmap) {
      return previewMaskBitmap;
    }
    if (!previewMaskPromise) {
      previewMaskPromise = (async () => {
        const response = await fetch(new URL("assets/masks/basic-mask.png", document.baseURI));
        if (!response.ok) {
          throw new Error(`preview mask is unavailable (${response.status})`);
        }
        return createImageBitmap(await response.blob());
      })().catch((error) => {
        previewMaskPromise = null;
        throw error;
      });
    }
    previewMaskBitmap = await previewMaskPromise;
    return previewMaskBitmap;
  };

  const setMaskMode = async (mode) => {
    if (mode !== "off") {
      try {
        await loadPreviewMask();
      } catch (error) {
        status.fail("preview mask", error);
        ui.maskMode.value = maskMode;
        return;
      }
    }
    maskMode = mode;
    ui.maskMode.value = mode;
    renderOutput();
  };

  const renderSource = () => {
    if (!source) {
      sourceView.clear();
      return;
    }
    sourceView.image = source.bitmap;
    sourceView.draw((context, transform) => {
      const half = Math.max(1, Math.floor((layout?.tileSize ?? 16) / 2));
      const step = half * transform.scale;
      if (showGrid) {
        drawImageGrid(context, transform, {
          stepX: step,
          stepY: step,
        });
        drawImageGrid(context, transform, {
          stepX: (layout?.tileSize ?? 16) * transform.scale,
          stepY: (layout?.tileSize ?? 16) * transform.scale,
          color: "rgba(170, 170, 195, 0.75)",
        });
      }
      if (!layout) {
        return;
      }

      const outline = mappedOutline(layout, regionX, regionY);
      if (outline.hasMappings) {
        context.strokeStyle = "#2ce8f5";
        context.lineWidth = 2;
        context.strokeRect(
          transform.offsetX + outline.minX * step,
          transform.offsetY + outline.minY * step,
          (outline.maxX - outline.minX) * step,
          (outline.maxY - outline.minY) * step,
        );
      }

      const drawQuadrantOutline = (quadrant, color, lineWidth) => {
        const mapping = selectedQuadrantMapping(quadrant);
        if (!isMapping(mapping)) {
          return;
        }
        const sourceX = (regionX * 2 + mapping.x) * step;
        const sourceY = (regionY * 2 + mapping.y) * step;
        context.strokeStyle = color;
        context.lineWidth = lineWidth;
        context.strokeRect(
          transform.offsetX + sourceX,
          transform.offsetY + sourceY,
          step,
          step,
        );
      };
      for (let quadrant = 0; quadrant < 4 * segments(layout); quadrant++) {
        if (quadrant !== selectedQuadrant) {
          drawQuadrantOutline(quadrant, "#a22633", 1);
        }
      }
      drawQuadrantOutline(selectedQuadrant, "#ff0044", 2);
      drawOriginMarker(
        context,
        transform.offsetX + regionX * 2 * step,
        transform.offsetY + regionY * 2 * step,
      );
    });
  };

  const drawMaskPieces = (context, transform) => {
    if (!previewMaskBitmap || !layout) {
      return;
    }
    const maskWidth = previewMaskBitmap.width;
    const maskHeight = previewMaskBitmap.height;
    const pieceWidth = maskWidth / 4;
    const pieceHeight = maskHeight / 4;
    const cellWidth = layout.cellWidth * transform.scale;
    const cellHeight = layout.cellHeight * transform.scale;
    const rows = outputRowCount();

    context.save();
    context.globalAlpha = Math.max(0, Math.min(100, maskOpacity)) / 100;
    for (let row = 0; row < rows; row++) {
      for (let col = 0; col < 4; col++) {
        let maskCol = col;
        let maskRow = row;
        if (row >= 4) {
          const shape = layout.variantRows[row - 4]?.cells?.[col]?.shape ?? "none";
          const sourceCell = shapeSourceCell(shape);
          maskCol = sourceCell?.col ?? 0;
          maskRow = sourceCell?.row ?? 3;
        }
        context.drawImage(
          previewMaskBitmap,
          maskCol * pieceWidth,
          maskRow * pieceHeight,
          pieceWidth,
          pieceHeight,
          transform.offsetX + col * cellWidth,
          transform.offsetY + row * cellHeight,
          cellWidth,
          cellHeight,
        );
      }
    }
    context.restore();
  };

  const renderOutput = () => {
    if (!result) {
      outputView.clear();
      ui.outputInfo.textContent = "No output";
      return;
    }
    outputView.image = result.bitmap;
    const unresolved = new Set(result.unresolved);
    const rows = outputRowCount();
    outputView.drawLayers(
      (context, transform) => {
        if (maskMode === "above") {
          drawMaskPieces(context, transform);
        }
        if (!layout) {
          return;
        }

        const cellWidth = layout.cellWidth * transform.scale;
        const cellHeight = layout.cellHeight * transform.scale;
        drawImageGrid(context, transform, {
          stepX: cellWidth,
          stepY: cellHeight,
        });
        for (let slot = 0; slot < rows * 4; slot++) {
          const selected = slot === selectedSlot;
          const isUnresolved = unresolved.has(slot);
          if (!selected && !isUnresolved) {
            continue;
          }
          const col = slot % 4;
          const row = Math.floor(slot / 4);
          const cellX = transform.offsetX + col * cellWidth;
          const cellY = transform.offsetY + row * cellHeight;
          context.strokeStyle = selected ? "#ff0044" : "#e43b44";
          context.lineWidth = selected ? 2 : 1;
          context.strokeRect(cellX, cellY, cellWidth, cellHeight);
        }
      },
      maskMode === "below" ? drawMaskPieces : null,
    );
    ui.outputInfo.textContent = `${result.width}×${result.height} · ${rows} rows · ${result.unresolved.length} unresolved`;
  };

  const renderQuadrants = () => {
    ui.quadrantGrid.replaceChildren();
    if (!layout) {
      return;
    }
    const labels = ["TL", "TR", "BL", "BR"];
    const count = 4 * segments(layout);
    for (let quadrant = 0; quadrant < count; quadrant++) {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "quadrant-button";
      button.dataset.quadrant = String(quadrant);
      button.setAttribute("aria-pressed", String(quadrant === selectedQuadrant));
      if (quadrant === selectedQuadrant) {
        button.classList.add("is-selected");
      }
      const segment = Math.floor(quadrant / 4) + 1;
      const label = document.createElement("span");
      label.className = "q-label";
      label.textContent = `${labels[quadrant % 4]}${segment > 1 ? ` ${segment}` : ""}`;
      const value = document.createElement("span");
      value.className = "q-value";
      value.textContent = mappingLabel(selectedQuadrantMapping(quadrant));
      button.append(label, value);
      ui.quadrantGrid.append(button);
    }
  };

  const renderMapping = () => {
    if (!layout) {
      ui.mappingLine.textContent = "No layout";
      return;
    }
    const mapping = currentMapping();
    if (!mapping) {
      ui.mappingLine.textContent = isQuadrantEmpty(
        selectedQuadrantMapping(selectedQuadrant),
      )
        ? "Empty"
        : "Unresolved";
      return;
    }
    ui.mappingLine.textContent = `Source ${mapping.x},${mapping.y} · R${mapping.rotation ?? 0} · Flip=${mapping.flipped ? "true" : "false"}`;
  };

  const clearResult = () => {
    result = null;
    outputView.clear();
    renderPreview();
    ui.outputInfo.textContent = "No output";
  };

  const openSettings = () => {
    if (!layout) {
      status.set("Load a layout before editing settings", "error");
      return;
    }
    setFormValues(ui.settingsForm, {
      name: layout.name,
      tileSize: layout.tileSize,
      cellWidth: layout.cellWidth,
      cellHeight: layout.cellHeight,
      placeholder,
      maskOpacity,
    });
    ui.settingsError.textContent = "";
    ui.settingsDialog.showModal();
  };

  const applySettings = () => {
    if (!layout) {
      return;
    }
    const data = new FormData(ui.settingsForm);
    const field = (name) => String(data.get(name) ?? "");
    const number = (name) => Number.parseInt(field(name), 10) || 0;
    const name = field("name").trim();
    const tileSize = number("tileSize");
    const cellWidth = number("cellWidth");
    const cellHeight = number("cellHeight");
    const nextPlaceholder = field("placeholder").replace(/^#/, "").toUpperCase();

    if (!name) {
      ui.settingsError.textContent = "Layout name cannot be empty.";
      return;
    }
    if (tileSize < 2 || tileSize % 2 !== 0) {
      ui.settingsError.textContent = "Logical tile size must be a positive even number.";
      return;
    }
    if (cellWidth !== tileSize) {
      ui.settingsError.textContent = "Source cell width must equal the logical tile size.";
      return;
    }
    if (cellHeight < tileSize || cellHeight % tileSize !== 0) {
      ui.settingsError.textContent =
        "Source cell height must be a multiple of the logical tile size.";
      return;
    }
    if (!/^[0-9A-F]{6}([0-9A-F]{2})?$/.test(nextPlaceholder)) {
      ui.settingsError.textContent = "Placeholder must be RRGGBB or RRGGBBAA.";
      return;
    }

    maskOpacity = Math.max(0, Math.min(100, number("maskOpacity")));
    layout.name = name;
    layout.tileSize = tileSize;
    layout.cellWidth = cellWidth;
    layout.cellHeight = cellHeight;
    resizeSegments(layout, Math.floor(cellHeight / tileSize));
    placeholder = nextPlaceholder;
    selectedQuadrant = Math.min(selectedQuadrant, 4 * segments(layout) - 1);
    regionX = 0;
    regionY = 0;
    updateRegionInputs();
    ui.settingsDialog.close();
    renderAll();
    void convert({ type: "resize", name, tileSize, cellWidth, cellHeight });
  };

  byId("importer-load-source").addEventListener("click", () => {
    void pickAsset({
      title: "Load Source",
      group: "textures",
      onLoad: loadSource,
      openFile: () => ui.fileSource.click(),
      downloadable: true,
      status,
    });
  });
  byId("importer-load-layout").addEventListener("click", () => {
    void pickAsset({
      title: "Load Layout",
      group: "layouts",
      onLoad: loadLayout,
      openFile: () => ui.fileLayout.click(),
      status,
    });
  });
  bindFileInput(ui.fileSource, loadSource);
  bindFileInput(ui.fileLayout, loadLayout);

  byId("importer-settings").addEventListener("click", openSettings);
  byId("importer-settings-apply").addEventListener("click", applySettings);
  byId("importer-save-layout").addEventListener("click", () => {
    void openSaveLayout();
  });
  byId("importer-export").addEventListener("click", openExport);

  ui.saveForm.addEventListener("submit", (event) => {
    event.preventDefault();
    void saveLayout();
  });
  ui.saveDialog.addEventListener("close", () => {
    pendingLayout = null;
  });
  ui.exportForm.addEventListener("submit", (event) => {
    event.preventDefault();
    void exportPng();
  });

  byId("importer-rotate").addEventListener("click", rotate);
  byId("importer-flip").addEventListener("click", flip);
  byId("importer-clear").addEventListener("click", clearSelectedQuadrant);
  ui.unsetQuadrantButton.addEventListener("click", unsetSelectedQuadrant);
  byId("importer-clear-cell").addEventListener("click", clearSelectedCell);
  byId("importer-clear-all").addEventListener("click", clearAll);

  ui.regionXInput.addEventListener("change", () => {
    setRegion(Number.parseInt(ui.regionXInput.value, 10) || 0, regionY);
  });
  ui.regionYInput.addEventListener("change", () => {
    setRegion(regionX, Number.parseInt(ui.regionYInput.value, 10) || 0);
  });
  ui.quadrantGrid.addEventListener("click", (event) => {
    const button = event.target.closest("button[data-quadrant]");
    if (button) {
      selectQuadrant(Number.parseInt(button.dataset.quadrant ?? "0", 10));
    }
  });

  ui.gridToggle.addEventListener("click", () => setGridVisible(!showGrid));
  ui.previewGridToggle.addEventListener("click", () =>
    setPreviewGridVisible(!showPreviewGrid),
  );
  ui.previewVariantsToggle.addEventListener("click", () => {
    showPreviewVariants = !showPreviewVariants;
    ui.previewVariantsToggle.setAttribute("aria-pressed", String(showPreviewVariants));
    renderPreview();
  });
  ui.maskMode.addEventListener("change", () => {
    void setMaskMode(ui.maskMode.value);
  });
  ui.variantName.addEventListener("input", () => {
    const variant = selectedVariant();
    if (!variant) {
      return;
    }
    layout.variantRows[variant.row].name = ui.variantName.value.trim();
    layoutCacheDirty = true;
  });
  ui.addRowButton.addEventListener("click", addRow);
  ui.removeRowButton.addEventListener("click", removeRow);

  attachPanZoom(sourceView, renderSource);
  attachPanZoom(outputView, renderOutput);
  const previewPanZoom = attachCssPanZoom(
    ui.preview.parentElement,
    ui.preview,
    preview.setViewTransform,
  );
  ui.sourceReset.addEventListener("click", () => {
    sourceView.resetView();
    renderSource();
  });
  ui.outputReset.addEventListener("click", () => {
    outputView.resetView();
    renderOutput();
  });
  ui.previewReset.addEventListener("click", () => previewPanZoom.reset());
  sourceView.canvas.addEventListener("click", (event) => {
    const quadrant = sourceQuadrantAt(event.clientX, event.clientY);
    if (quadrant) {
      assignQuadrant(quadrant.x, quadrant.y);
    }
  });
  sourceView.canvas.addEventListener("contextmenu", (event) => {
    event.preventDefault();
    const quadrant = sourceQuadrantAt(event.clientX, event.clientY);
    if (quadrant) {
      setRegion(Math.floor(quadrant.x / 2), Math.floor(quadrant.y / 2));
    }
  });

  outputView.canvas.addEventListener("click", (event) => {
    const slot = outputSlotAt(event.clientX, event.clientY);
    if (slot >= 0) {
      selectSlot(slot);
    }
  });
  outputView.canvas.addEventListener("contextmenu", (event) => {
    event.preventDefault();
    const slot = outputSlotAt(event.clientX, event.clientY);
    if (slot >= 0) {
      selectSlot(slot);
      clearSelectedQuadrant();
    }
  });
}

function mappingLabel(mapping) {
  if (mapping === undefined || mapping === null) {
    return "unset";
  }
  if (isQuadrantEmpty(mapping)) {
    return "empty";
  }
  return `${mapping.x},${mapping.y}`;
}


