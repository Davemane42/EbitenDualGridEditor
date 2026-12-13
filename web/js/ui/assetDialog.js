import { fetchAssetFile, loadCatalog } from "../assets/catalog.js";
import { byId } from "./dom.js";
import { downloadBytes } from "./files.js";

function showAssetDialog({ title, items, onSelect, onOpenFile, onDownload }) {
  const dialog = byId("asset-dialog");
  byId("asset-dialog-title").textContent = title;
  const list = byId("asset-list");
  list.replaceChildren();

  for (const item of items) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "asset-item";
    const label = document.createElement("span");
    label.className = "asset-label";
    label.textContent = item.filename;
    button.append(label);
    button.addEventListener("click", () => {
      dialog.close();
      onSelect(item);
    });

    const row = document.createElement("div");
    row.className = "asset-row";
    row.append(button);
    if (onDownload) {
      const downloadButton = document.createElement("button");
      downloadButton.type = "button";
      downloadButton.className = "button button-small";
      downloadButton.textContent = "Download";
      downloadButton.title = `Download ${item.filename}`;
      downloadButton.setAttribute("aria-label", `Download ${item.filename}`);
      downloadButton.addEventListener("click", async () => {
        downloadButton.disabled = true;
        try {
          await onDownload(item);
        } finally {
          downloadButton.disabled = false;
        }
      });
      row.append(downloadButton);
    }
    list.append(row);
  }

  if (items.length === 0) {
    const empty = document.createElement("p");
    empty.className = "asset-empty";
    empty.textContent = "No bundled assets are available. Run sh web/scripts/build-web.sh.";
    list.append(empty);
  }

  byId("asset-open-file").onclick = () => {
    dialog.close();
    onOpenFile();
  };
  dialog.showModal();
}

export async function pickAsset({ title, group, onLoad, openFile, downloadable = false, status }) {
  let items = [];
  try {
    items = (await loadCatalog())[group] ?? [];
  } catch (error) {
    status.fail("asset catalog", error);
  }

  showAssetDialog({
    title,
    items,
    onSelect: async (item) => {
      try {
        await onLoad(await fetchAssetFile(item));
      } catch (error) {
        status.fail("default asset", error);
      }
    },
    onOpenFile: openFile,
    onDownload: downloadable
      ? async (item) => {
          try {
            const file = await fetchAssetFile(item);
            const bytes = new Uint8Array(await file.arrayBuffer());
            downloadBytes(bytes, file.name, file.type || "image/png");
          } catch (error) {
            status.fail("asset download", error);
          }
        }
      : undefined,
  });
}
