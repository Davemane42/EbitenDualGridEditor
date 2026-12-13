export async function loadImageFile(file) {
  const bytes = new Uint8Array(await file.arrayBuffer());
  const bitmap = await createBitmap(bytes, file.type || "image/png");
  return {
    name: file.name,
    bytes,
    bitmap,
    width: bitmap.width,
    height: bitmap.height,
  };
}

export async function createBitmap(bytes, mime = "image/png") {
  const buffer = bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength);
  const blob = new Blob([buffer], { type: mime });
  return createImageBitmap(blob);
}

export function downloadBytes(bytes, filename, mime) {
  const buffer = bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength);
  const blob = new Blob([buffer], { type: mime });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  anchor.click();
  URL.revokeObjectURL(url);
}

export function downloadText(text, filename) {
  downloadBytes(new TextEncoder().encode(text), filename, "application/json");
}

export async function saveTextFile(suggestedName, text) {
  if (typeof window.showSaveFilePicker !== "function") {
    downloadText(text, suggestedName);
    return suggestedName;
  }
  try {
    const handle = await window.showSaveFilePicker({
      suggestedName,
      types: [
        {
          description: "Autotile layout",
          accept: { "application/json": [".json"] },
        },
      ],
    });
    const writable = await handle.createWritable();
    await writable.write(text);
    await writable.close();
    return handle.name || suggestedName;
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") {
      return null;
    }
    throw error;
  }
}

export function baseName(filename) {
  const normalized = filename.replace(/\\/g, "/");
  const name = normalized.slice(normalized.lastIndexOf("/") + 1);
  return name.replace(/\.[^.]+$/, "");
}

export function exportFileName(value) {
  const filename = value.trim();
  if (!filename || /[\\/]/.test(filename)) {
    return null;
  }
  const stem = filename.replace(/\.png$/i, "");
  if (!stem || stem === "." || stem === "..") {
    return null;
  }
  return `${stem}.png`;
}
