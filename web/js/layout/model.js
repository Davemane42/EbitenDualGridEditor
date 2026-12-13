export const shapeNames = [
  "none",
  "outer_br",
  "outer_bl",
  "bottom_edge",
  "outer_tr",
  "right_edge",
  "diagonal_bl_tr",
  "inner_br",
  "outer_tl",
  "diagonal_tl_br",
  "left_edge",
  "inner_bl",
  "top_edge",
  "inner_tr",
  "inner_tl",
  "full",
];

const canonicalShapeCells = [
  ["outer_bl", "right_edge", "inner_bl", "bottom_edge"],
  ["diagonal_tl_br", "inner_br", "full", "inner_tl"],
  ["outer_tr", "top_edge", "inner_tr", "left_edge"],
  ["none", "outer_br", "diagonal_bl_tr", "outer_tl"],
];

const shapeCellsByName = new Map();
canonicalShapeCells.forEach((row, rowIndex) => {
  row.forEach((shape, colIndex) => {
    shapeCellsByName.set(shape, { col: colIndex, row: rowIndex });
  });
});

export function shapeSourceCell(shape) {
  return shapeCellsByName.get(shape) ?? null;
}

const shapeMaskSectionList = canonicalShapeCells.flatMap((row, rowIndex) =>
  row.map((name, colIndex) => ({ name, col: colIndex, row: rowIndex })),
);

export function shapeMaskSections() {
  return shapeMaskSectionList;
}

const shapeAbbreviations = new Set(["tl", "tr", "bl", "br"]);

export function shapeLabel(name) {
  return name
    .split("_")
    .map((part) =>
      shapeAbbreviations.has(part)
        ? part.toUpperCase()
        : part.charAt(0).toUpperCase() + part.slice(1),
    )
    .join(" ");
}

export function parseLayoutJSON(text) {
  const raw = JSON.parse(text);
  if (!raw || typeof raw !== "object") {
    throw new Error("layout JSON must be an object");
  }
  const cellsRaw = Array.isArray(raw.cells) ? raw.cells : [];
  const variantRowsRaw = Array.isArray(raw.variantRows) ? raw.variantRows : [];
  return {
    version: numberOr(raw.version, 0),
    name: typeof raw.name === "string" ? raw.name : "",
    tileSize: numberOr(raw.tileSize, 0),
    cellWidth: numberOr(raw.cellWidth, 0),
    cellHeight: numberOr(raw.cellHeight, 0),
    columns: numberOr(raw.columns, 0),
    rows: numberOr(raw.rows, 0),
    cells: cellsRaw.map(parseCell),
    variantRows: variantRowsRaw.map(parseVariantRow),
  };
}

export function serializeLayout(layout) {
  const data = {
    version: layout.version,
    name: layout.name,
    tileSize: layout.tileSize,
    cellWidth: layout.cellWidth,
    cellHeight: layout.cellHeight,
    columns: layout.columns,
    rows: layout.rows,
    cells: layout.cells.map((cell) => cell.map(serializeQuadrant)),
  };
  if (layout.variantRows?.length) {
    data.variantRows = layout.variantRows.map(serializeVariantRow);
  }
  return JSON.stringify(data, null, 2);
}

export function segments(layout) {
  if (layout.tileSize <= 0 || layout.cellHeight < layout.tileSize) {
    return 1;
  }
  return Math.floor(layout.cellHeight / layout.tileSize);
}

export function cellAt(layout, slot, segment) {
  const count = segments(layout);
  if (slot < 0 || slot >= 16 || segment < 0 || segment >= count) {
    return null;
  }
  return layout.cells[slot * count + segment] ?? null;
}

export function variantCellAt(layout, row, col, segment) {
  const count = segments(layout);
  if (row < 0 || col < 0 || col >= 4 || segment < 0 || segment >= count) {
    return null;
  }
  return layout.variantRows?.[row]?.cells?.[col]?.segments?.[segment] ?? null;
}

export function variantEntries(layout, rowOffset = 0) {
  const entries = [];
  (layout.variantRows ?? []).forEach((row, rowIndex) => {
    (row.cells ?? []).forEach((cell, col) => {
      if (cell.shape !== "none") {
        entries.push({
          name: row.name ?? "",
          shape: cell.shape,
          col,
          row: rowIndex + rowOffset,
        });
      }
    });
  });
  return entries;
}

export function addVariantRow(layout) {
  const count = segments(layout);
  const row = {
    name: "",
    cells: Array.from({ length: 4 }, () => ({
      shape: "none",
      segments: Array.from({ length: count }, () => [
        { empty: true },
        { empty: true },
        { empty: true },
        { empty: true },
      ]),
    })),
  };
  layout.variantRows ??= [];
  layout.variantRows.push(row);
  return layout.variantRows.length - 1;
}

export function removeVariantRow(layout, index) {
  layout.variantRows?.splice(index, 1);
}

export function clearVariantCell(layout, row, col) {
  const cell = layout.variantRows?.[row]?.cells?.[col];
  if (!cell) {
    return;
  }
  for (const segment of cell.segments) {
    for (let index = 0; index < 4; index++) {
      segment[index] = { empty: true };
    }
  }
}

export function quadrantAt(layout, slot, quadrant) {
  if (quadrant < 0 || quadrant >= 4 * segments(layout)) {
    return undefined;
  }
  return cellAt(layout, slot, Math.floor(quadrant / 4))?.[quadrant % 4];
}

export function setQuadrant(layout, slot, quadrant, mapping) {
  const cell = cellAt(layout, slot, Math.floor(quadrant / 4));
  if (cell) {
    cell[quadrant % 4] = mapping;
  }
}

export function rotateQuadrant(mapping) {
  if (!isMapping(mapping)) {
    return mapping;
  }
  return {
    ...mapping,
    rotation: ((mapping.rotation ?? 0) + 90) % 360,
  };
}

export function flipQuadrant(mapping) {
  if (!isMapping(mapping)) {
    return mapping;
  }
  return {
    ...mapping,
    flipped: !mapping.flipped,
  };
}

export function isMapping(mapping) {
  return !!mapping && !isQuadrantEmpty(mapping);
}

export function isQuadrantEmpty(mapping) {
  return !!mapping && mapping.empty === true;
}

export function clearQuadrant(layout, slot, quadrant) {
  setQuadrant(layout, slot, quadrant, { empty: true });
}

export function clearCell(layout, slot) {
  for (let segment = 0; segment < segments(layout); segment++) {
    const cell = cellAt(layout, slot, segment);
    if (!cell) {
      continue;
    }
    for (let index = 0; index < 4; index++) {
      cell[index] = { empty: true };
    }
  }
}

export function clearLayout(layout) {
  for (let slot = 0; slot < 16; slot++) {
    clearCell(layout, slot);
  }
  for (let row = 0; row < (layout.variantRows?.length ?? 0); row++) {
    for (let col = 0; col < 4; col++) {
      clearVariantCell(layout, row, col);
    }
  }
}

export function resizeSegments(layout, nextSegments) {
  if (nextSegments <= 0) {
    return;
  }
  const oldSegments = Math.max(1, Math.floor(layout.cells.length / 16));
  const cells = [];
  for (let slot = 0; slot < 16; slot++) {
    for (let segment = 0; segment < nextSegments; segment++) {
      if (segment < oldSegments) {
        const source = layout.cells[slot * oldSegments + segment];
        cells.push(source ? [...source] : [null, null, null, null]);
      } else {
        cells.push([null, null, null, null]);
      }
    }
  }
  layout.cells = cells;
  for (const row of layout.variantRows ?? []) {
    for (const cell of row.cells) {
      const previous = cell.segments ?? [];
      const next = [];
      for (let segment = 0; segment < nextSegments; segment++) {
        next.push(segment < previous.length ? [...previous[segment]] : [null, null, null, null]);
      }
      cell.segments = next;
    }
  }
}

export function mappedOutline(layout, regionX, regionY) {
  let minX = Infinity;
  let minY = Infinity;
  let maxX = -Infinity;
  let maxY = -Infinity;
  const cells = [...layout.cells];
  for (const row of layout.variantRows ?? []) {
    for (const cell of row.cells) {
      cells.push(...cell.segments);
    }
  }
  for (const cell of cells) {
    for (const mapping of cell) {
      if (!isMapping(mapping)) {
        continue;
      }
      const x = regionX * 2 + mapping.x;
      const y = regionY * 2 + mapping.y;
      minX = Math.min(minX, x);
      minY = Math.min(minY, y);
      maxX = Math.max(maxX, x + 1);
      maxY = Math.max(maxY, y + 1);
    }
  }
  if (!Number.isFinite(minX)) {
    return {
      minX: regionX * 2,
      minY: regionY * 2,
      maxX: regionX * 2,
      maxY: regionY * 2,
      hasMappings: false,
    };
  }
  return { minX, minY, maxX, maxY, hasMappings: true };
}

export function layoutFileName(name) {
  const safe = name.trim().replace(/[^A-Za-z0-9._-]+/g, "_");
  return `${safe || "layout"}.json`;
}

export function nameFromFileName(fileName) {
  return fileName.replace(/\.[^.]+$/, "");
}

function parseVariantRow(raw) {
  const cellsRaw = Array.isArray(raw?.cells) ? raw.cells : [];
  return {
    name: typeof raw?.name === "string" ? raw.name : "",
    cells: cellsRaw.map(parseVariantCell),
  };
}

function parseVariantCell(raw) {
  const segmentsRaw = Array.isArray(raw?.segments) ? raw.segments : [];
  return {
    shape: typeof raw?.shape === "string" ? raw.shape : "",
    segments: segmentsRaw.map(parseCell),
  };
}

function serializeVariantRow(row) {
  const data = { cells: (row.cells ?? []).map(serializeVariantCell) };
  if (row.name) {
    data.name = row.name;
  }
  return data;
}

function serializeVariantCell(cell) {
  return {
    shape: cell.shape,
    segments: (cell.segments ?? []).map((segment) =>
      segment.map(serializeQuadrant),
    ),
  };
}

function parseCell(raw) {
  const values = Array.isArray(raw) ? raw : [];
  const cell = [];
  for (let index = 0; index < 4; index++) {
    cell.push(parseQuadrant(values[index]));
  }
  return cell;
}

function parseQuadrant(raw) {
  if (raw === null || raw === undefined) {
    return null;
  }
  if (typeof raw !== "object" || Array.isArray(raw)) {
    return null;
  }
  const hasFields =
    raw.x !== undefined ||
    raw.y !== undefined ||
    raw.flipped !== undefined ||
    raw.rotation !== undefined;
  if (!hasFields) {
    return { empty: true };
  }
  return {
    x: numberOr(raw.x, 0),
    y: numberOr(raw.y, 0),
    flipped: raw.flipped === true ? true : undefined,
    rotation: numberOr(raw.rotation, 0),
  };
}

function serializeQuadrant(mapping) {
  if (mapping === null) {
    return null;
  }
  if (isQuadrantEmpty(mapping)) {
    return {};
  }
  const value = { x: mapping.x, y: mapping.y };
  if (mapping.flipped) {
    value.flipped = true;
  }
  if ((mapping.rotation ?? 0) !== 0) {
    value.rotation = mapping.rotation;
  }
  return value;
}

function numberOr(value, fallback) {
  return typeof value === "number" && Number.isFinite(value) ? value : fallback;
}
