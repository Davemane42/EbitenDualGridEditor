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
  if (!context) {
    throw new Error("Canvas 2D is unavailable");
  }

  let shapeId = defaultPreviewShape;
  let state = null;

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
      drawPreview(canvas, context, state, shapeId);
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
  };
}

function ensureCanvasSize(canvas, width, height) {
  if (canvas.width !== width || canvas.height !== height) {
    canvas.width = width;
    canvas.height = height;
  }
}

function drawPreview(
  canvas,
  context,
  { image, geometry, showGrid, variants },
  shapeId,
) {
  if (!image) {
    const dpr = window.devicePixelRatio || 1;
    const width = Math.max(1, canvas.clientWidth);
    const height = Math.max(1, canvas.clientHeight);
    ensureCanvasSize(canvas, Math.round(width * dpr), Math.round(height * dpr));
    context.setTransform(dpr, 0, 0, dpr, 0, 0);
    context.clearRect(0, 0, width, height);
    context.fillStyle = "#1f1f28";
    context.fillRect(0, 0, width, height);
    context.fillStyle = "#8d8d9b";
    context.font = "13px ui-sans-serif, system-ui, sans-serif";
    context.fillText("No preview", 14, 24);
    return;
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
  const viewWidth = Math.max(1, canvas.clientWidth);
  const viewHeight = Math.max(1, canvas.clientHeight);
  const dpr = window.devicePixelRatio || 1;
  ensureCanvasSize(canvas, Math.round(viewWidth * dpr), Math.round(viewHeight * dpr));
  context.setTransform(dpr, 0, 0, dpr, 0, 0);
  context.clearRect(0, 0, viewWidth, viewHeight);
  context.fillStyle = "#1f1f28";
  context.fillRect(0, 0, viewWidth, viewHeight);
  const fit = Math.min(viewWidth / renderWidth, viewHeight / renderHeight);
  const offsetX = (viewWidth - renderWidth * fit) / 2;
  const offsetY = (viewHeight - renderHeight * fit) / 2;
  context.imageSmoothingEnabled = false;
  context.save();
  context.translate(offsetX, offsetY);
  context.scale(fit, fit);
  context.translate(0, overhang);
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
      context.drawImage(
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
  if (showGrid) {
    const gridLeft = 0.5 * tileSize;
    const gridTop = 0.5 * tileSize;
    const gridRight = (columns + 0.5) * tileSize;
    const gridBottom = (rows + 0.5) * tileSize;
    context.strokeStyle = "rgba(120, 120, 140, 0.55)";
    context.lineWidth = 1;
    for (let x = 0; x <= columns; x++) {
      const px = (x + 0.5) * tileSize + 0.5;
      context.beginPath();
      context.moveTo(px, gridTop);
      context.lineTo(px, gridBottom);
      context.stroke();
    }
    for (let y = 0; y <= rows; y++) {
      const py = (y + 0.5) * tileSize + 0.5;
      context.beginPath();
      context.moveTo(gridLeft, py);
      context.lineTo(gridRight, py);
      context.stroke();
    }
  }
  context.restore();
}
