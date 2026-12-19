import { prepareCanvas, resizeCanvas } from "./imageView.js";
import { shapeNames, shapeSourceCell } from "../layout/model.js";

const previewShapes = [
  {
    id: "square-perimeter",
    label: "Square perimeter",
    pattern: [
      [true, true, true, true, true, true, true, true, true],
      [true, false, false, false, false, false, false, false, true],
      [true, false, false, false, false, false, false, false, true],
      [true, false, false, false, false, false, false, false, true],
      [true, false, false, false, false, false, false, false, true],
      [true, false, false, false, false, false, false, false, true],
      [true, false, false, false, false, false, false, false, true],
      [true, false, false, false, false, false, false, false, true],
      [true, true, true, true, true, true, true, true, true],
    ],
  },
  {
    id: "square-block",
    label: "Square block",
    pattern: Array.from({ length: 9 }, () => Array.from({ length: 9 }, () => true)),
  },
  {
    id: "round-perimeter",
    label: "Round perimeter",
    pattern: [
      [false, false, true, true, true, true, true, false, false],
      [false, true, true, true, true, true, true, true, false],
      [true, true, false, false, false, false, false, true, true],
      [true, true, true, false, false, false, true, true, true],
      [true, true, true, false, false, false, true, true, true],
      [true, true, true, false, false, false, true, true, true],
      [true, true, false, false, false, false, false, true, true],
      [false, true, true, true, true, true, true, true, false],
      [false, false, true, true, true, true, true, false, false],
    ],
  },
  {
    id: "circle",
    label: "Circle",
    pattern: [
      [false, false, true, true, true, true, true, false, false],
      [false, true, true, true, true, true, true, true, false],
      [true, true, true, true, true, true, true, true, true],
      [true, true, true, true, true, true, true, true, true],
      [true, true, true, true, true, true, true, true, true],
      [true, true, true, true, true, true, true, true, true],
      [true, true, true, true, true, true, true, true, true],
      [false, true, true, true, true, true, true, true, false],
      [false, false, true, true, true, true, true, false, false],
    ],
  },
];

const defaultPreviewShape = previewShapes[0].id;

// Groups assigned variant cells by canonical shape, in row-major output order.
// The preview then uses the same candidate order as the runtime library.
export function groupVariants(entries) {
  const byShape = Array.from({ length: shapeNames.length }, () => []);
  const ordered = [...entries].sort(
    (left, right) => left.row - right.row || left.col - right.col,
  );
  for (const entry of ordered) {
    if (entry.shape === "none") {
      continue;
    }
    const shapeIndex = shapeNames.indexOf(entry.shape);
    if (shapeIndex >= 0) {
      byShape[shapeIndex].push({ col: entry.col, row: entry.row });
    }
  }
  return byShape;
}

export function createPreview(canvas, shapeSelect) {
  const context = canvas.getContext("2d");
  const composition = document.createElement("canvas");
  const compositionContext = composition.getContext("2d");
  const gridCanvas = document.createElement("canvas");
  gridCanvas.className = "preview-grid-overlay";
  gridCanvas.setAttribute("aria-hidden", "true");
  const gridContext = gridCanvas.getContext("2d");
  if (!context || !compositionContext || !gridContext) {
    throw new Error("Canvas 2D is unavailable");
  }
  canvas.insertAdjacentElement("afterend", gridCanvas);

  let shapeId = defaultPreviewShape;
  let state = null;
  let grid = null;
  let viewTransform = { zoom: 1, panX: 0, panY: 0 };

  shapeSelect.replaceChildren();
  for (const shape of previewShapes) {
    const option = document.createElement("option");
    option.value = shape.id;
    option.textContent = shape.label;
    shapeSelect.append(option);
  }
  shapeSelect.value = shapeId;

  const redraw = () => {
    if (state) {
      grid = drawPreview(canvas, context, composition, compositionContext, state, shapeId);
      drawPreviewGrid(gridCanvas, gridContext, grid, state.showGrid, viewTransform);
    }
  };
  shapeSelect.addEventListener("change", () => {
    shapeId = shapeSelect.value;
    redraw();
  });
  window.addEventListener("resize", redraw);
  if (typeof ResizeObserver !== "undefined") {
    new ResizeObserver(redraw).observe(canvas);
  }

  return {
    draw(image, geometry, showGrid = false, variants = null) {
      state = { image, geometry, showGrid, variants };
      redraw();
    },
    setViewTransform(transform) {
      viewTransform = transform;
      if (state) {
        drawPreviewGrid(gridCanvas, gridContext, grid, state.showGrid, viewTransform);
      }
    },
  };
}

function drawPreview(
  canvas,
  context,
  composition,
  compositionContext,
  { image, geometry, variants },
  shapeId,
) {
  if (!image) {
    prepareCanvas(canvas, context, "#1f1f28");
    context.fillStyle = "#8d8d9b";
    context.font = "13px ui-sans-serif, system-ui, sans-serif";
    context.fillText("No preview", 14, 24);
    return null;
  }

  const shape = previewShapes.find((entry) => entry.id === shapeId) ?? previewShapes[0];
  const pattern = shape.pattern;
  const rows = pattern.length;
  const columns = pattern[0]?.length ?? 0;
  const displayRows = rows + 1;
  const displayColumns = columns + 1;
  const tileSize = Math.max(1, geometry.tileSize);
  const overhang = Math.max(0, geometry.originY - tileSize);
  const renderWidth = displayColumns * tileSize;
  const renderHeight = displayRows * tileSize + overhang;
  const { width: viewWidth, height: viewHeight } = prepareCanvas(
    canvas,
    context,
    "#1f1f28",
  );
  const fit = Math.min(viewWidth / renderWidth, viewHeight / renderHeight);
  const scale = fit >= 1 ? Math.floor(fit) : fit;
  const offsetX = (viewWidth - renderWidth * scale) / 2;
  const offsetY = (viewHeight - renderHeight * scale) / 2;
  context.imageSmoothingEnabled = false;
  resizeCanvas(composition, renderWidth, renderHeight);
  compositionContext.setTransform(1, 0, 0, 1, 0, 0);
  compositionContext.clearRect(0, 0, renderWidth, renderHeight);
  compositionContext.imageSmoothingEnabled = false;
  compositionContext.save();
  compositionContext.translate(0, overhang);
  for (let y = 0; y < displayRows; y++) {
    for (let x = 0; x < displayColumns; x++) {
      const bitmask =
        (pattern[y - 1]?.[x - 1] ? 8 : 0) |
        (pattern[y - 1]?.[x] ? 4 : 0) |
        (pattern[y]?.[x - 1] ? 2 : 0) |
        (pattern[y]?.[x] ? 1 : 0);
      if (bitmask === 0) {
        continue;
      }
      const canonical = shapeSourceCell(shapeNames[bitmask]) ?? { col: 0, row: 3 };
      let sourceCol = canonical.col;
      let sourceRow = canonical.row;
      const candidates = variants?.[bitmask];
      if (candidates?.length) {
        const hash = (x * 7919 + y * 6151) >>> 0;
        const index = hash % (candidates.length + 1);
        if (index > 0) {
          const candidate = candidates[index - 1];
          sourceCol = candidate.col;
          sourceRow = candidate.row;
        }
      }
      const destinationX = x * tileSize + tileSize / 2 - geometry.originX;
      const destinationY = y * tileSize + tileSize - geometry.originY;
      compositionContext.drawImage(
        image,
        sourceCol * geometry.cellWidth,
        sourceRow * geometry.cellHeight,
        geometry.cellWidth,
        geometry.cellHeight,
        destinationX,
        destinationY,
        geometry.cellWidth,
        geometry.cellHeight,
      );
    }
  }
  compositionContext.restore();
  context.save();
  context.translate(offsetX, offsetY);
  context.scale(scale, scale);
  context.drawImage(composition, 0, 0);
  context.restore();
  return { viewWidth, viewHeight, offsetX, offsetY, scale, tileSize, overhang, columns, rows };
}

function drawPreviewGrid(canvas, context, grid, visible, transform) {
  prepareCanvas(canvas, context);
  if (!grid || !visible) {
    return;
  }

  const point = (x, y) => ({
    x: grid.viewWidth / 2 + transform.panX + (x - grid.viewWidth / 2) * transform.zoom,
    y: grid.viewHeight / 2 + transform.panY + (y - grid.viewHeight / 2) * transform.zoom,
  });
  const left = point(grid.offsetX + 0.5 * grid.tileSize * grid.scale, 0).x;
  const top = point(0, grid.offsetY + (grid.overhang + 0.5 * grid.tileSize) * grid.scale).y;
  const right = point(grid.offsetX + (grid.columns + 0.5) * grid.tileSize * grid.scale, 0).x;
  const bottom = point(0, grid.offsetY + (grid.overhang + (grid.rows + 0.5) * grid.tileSize) * grid.scale).y;
  context.save();
  context.strokeStyle = "rgba(120, 120, 140, 0.55)";
  context.lineWidth = 1;
  for (let x = 0; x <= grid.columns; x++) {
    const px = point(grid.offsetX + (x + 0.5) * grid.tileSize * grid.scale, 0).x + 0.5;
    context.beginPath();
    context.moveTo(px, top);
    context.lineTo(px, bottom);
    context.stroke();
  }
  for (let y = 0; y <= grid.rows; y++) {
    const py = point(0, grid.offsetY + (grid.overhang + (y + 0.5) * grid.tileSize) * grid.scale).y + 0.5;
    context.beginPath();
    context.moveTo(left, py);
    context.lineTo(right, py);
    context.stroke();
  }
  context.restore();
}
