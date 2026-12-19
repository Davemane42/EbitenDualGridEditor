import { fetchAssetFile, loadCatalog } from "../js/assets/catalog.js";
import {
  ImageView,
  attachCssPanZoom,
  attachPanZoom,
  drawOriginMarker,
} from "../js/canvas/imageView.js";
import { createPreview, groupVariants } from "../js/canvas/preview.js";
import { createEngineClient } from "../js/engine/client.js";
import { shapeNames, shapeSourceCell, variantEntries } from "../js/layout/model.js";

const resultElement = document.getElementById("results");
const results = [];

function assert(condition, message) {
  if (!condition) {
    throw new Error(message);
  }
}

function assertBytesEqual(left, right, label) {
  assert(left.length === right.length, `${label}: length ${left.length} != ${right.length}`);
  for (let index = 0; index < left.length; index++) {
    if (left[index] !== right[index]) {
      throw new Error(`${label}: byte ${index} differs`);
    }
  }
}

async function fileBytes(file) {
  return new Uint8Array(await file.arrayBuffer());
}

async function check(name, action) {
  try {
    await action();
    results.push({ name, ok: true });
    console.log("PASS", name);
  } catch (error) {
    results.push({
      name,
      ok: false,
      message: error instanceof Error ? error.message : String(error),
    });
    console.error("FAIL", name, error);
  }
}

async function run() {
  const engine = createEngineClient();
  await engine.ready();

  let sourceToken = null;
  let maskToken = null;
  let textureToken = null;
  let layoutToken = null;

  try {
    await check("canonical shape metadata", () => {
      assert(shapeNames.length === 16, "expected 16 shapes");
      assert(shapeSourceCell("full")?.col === 2, "full shape should be at col 2");
      assert(shapeSourceCell("full")?.row === 1, "full shape should be at row 1");
    });

    await check("variant grouping order", () => {
      const grouped = groupVariants([
        { shape: "full", col: 3, row: 5 },
        { shape: "none", col: 0, row: 4 },
        { shape: "outer_bl", col: 2, row: 4 },
        { shape: "outer_bl", col: 0, row: 5 },
      ]);
      assert(grouped[2].length === 2, "expected two outer_bl candidates");
      assert(grouped[2][0].row === 4 && grouped[2][1].row === 5, "candidates should be row-major");
      assert(grouped[0].length === 0, "none cells must be omitted");
    });

    await check("variant entry names", () => {
      const entries = variantEntries(
        {
          variantRows: [
            {
              name: "Moss",
              cells: [
                { shape: "full" },
                { shape: "none" },
                { shape: "none" },
                { shape: "none" },
              ],
            },
          ],
        },
        4,
      );
      assert(entries.length === 1, "expected one assigned variant");
      assert(entries[0].name === "Moss", "variant name was not propagated");
      assert(entries[0].row === 4 && entries[0].col === 0, "variant location changed");
    });

    await check("preview integer pixel scaling", () => {
      const canvas = document.createElement("canvas");
      canvas.style.cssText = "display:block;width:340px;height:340px";
      const shapeSelect = document.createElement("select");
      document.body.append(canvas, shapeSelect);
      const image = document.createElement("canvas");
      image.width = 64;
      image.height = 64;
      const imageContext = image.getContext("2d");
      imageContext.fillStyle = "#ff0000";
      imageContext.fillRect(32, 16, 1, 1);

      try {
        const preview = createPreview(canvas, shapeSelect);
        shapeSelect.value = "square-block";
        shapeSelect.dispatchEvent(new Event("change"));
        preview.draw(
          image,
          { tileSize: 16, cellWidth: 16, cellHeight: 16, originX: 8, originY: 16 },
          false,
        );
        const dpr = window.devicePixelRatio || 1;
        const pixels = canvas.getContext("2d").getImageData(0, 0, canvas.width, canvas.height).data;
        const red = (x, y) => {
          const index = (Math.round(y * dpr) * canvas.width + Math.round(x * dpr)) * 4;
          return pixels[index] === 255 && pixels[index + 1] === 0 && pixels[index + 2] === 0 && pixels[index + 3] === 255;
        };
        assert(red(42, 42) && red(43, 43), "one source pixel should render as a 2×2 square");
        assert(!red(44, 42) && !red(42, 44), "source pixel was scaled unevenly");
      } finally {
        canvas.nextElementSibling?.remove();
        canvas.remove();
        shapeSelect.remove();
      }
    });

    await check("preview grid follows pan and zoom", () => {
      const shell = document.createElement("div");
      shell.style.cssText = "position:relative;display:block;width:340px;height:340px";
      const canvas = document.createElement("canvas");
      canvas.style.cssText = "display:block;width:100%;height:100%";
      shell.append(canvas);
      const shapeSelect = document.createElement("select");
      document.body.append(shell, shapeSelect);
      const image = document.createElement("canvas");
      image.width = 64;
      image.height = 64;

      try {
        const preview = createPreview(canvas, shapeSelect);
        shapeSelect.value = "square-block";
        shapeSelect.dispatchEvent(new Event("change"));
        preview.draw(
          image,
          { tileSize: 16, cellWidth: 16, cellHeight: 16, originX: 8, originY: 16 },
          true,
        );
        const overlay = canvas.nextElementSibling;
        overlay.style.cssText = "position:absolute;inset:0;width:100%;height:100%;pointer-events:none";
        preview.draw(
          image,
          { tileSize: 16, cellWidth: 16, cellHeight: 16, originX: 8, originY: 16 },
          true,
        );
        const overlayContext = overlay.getContext("2d");
        const initialPixels = overlayContext.getImageData(0, 0, overlay.width, overlay.height).data.slice();
        const panZoom = attachCssPanZoom(shell, canvas, preview.setViewTransform);
        const rect = shell.getBoundingClientRect();
        shell.dispatchEvent(
          new WheelEvent("wheel", {
            deltaY: -100,
            clientX: rect.left + rect.width / 2,
            clientY: rect.top + rect.height / 2,
            bubbles: true,
            cancelable: true,
          }),
        );
        assert(canvas.style.transform.includes("scale(1.15)"), "preview wheel zoom did not update the canvas");
        const zoomedPixels = overlayContext.getImageData(0, 0, overlay.width, overlay.height).data;
        assert(
          initialPixels.some((value, index) => value !== zoomedPixels[index]),
          "preview grid did not follow the canvas zoom",
        );
        panZoom.reset();
        const resetPixels = overlayContext.getImageData(0, 0, overlay.width, overlay.height).data;
        assertBytesEqual(initialPixels, resetPixels, "preview grid reset");
      } finally {
        shell.remove();
        shapeSelect.remove();
      }
    });

    await check("canvas pan, pinch zoom, and click suppression", () => {
      const canvas = document.createElement("canvas");
      canvas.style.cssText = "width:120px;height:120px";
      document.body.append(canvas);
      canvas.setPointerCapture = () => {};
      canvas.releasePointerCapture = () => {};
      const image = document.createElement("canvas");
      image.width = 16;
      image.height = 16;
      const view = new ImageView(canvas);
      view.setImage(image);
      let clicks = 0;
      canvas.addEventListener("click", () => clicks++);
      attachPanZoom(view, () => {});
      const pointer = (type, id, x, y) => {
        canvas.dispatchEvent(
          new PointerEvent(type, {
            pointerId: id,
            pointerType: "touch",
            clientX: x,
            clientY: y,
            bubbles: true,
            cancelable: true,
          }),
        );
      };
      const click = () => canvas.dispatchEvent(new MouseEvent("click", { bubbles: true }));
      const middlePointer = (type, x, y) => {
        canvas.dispatchEvent(
          new PointerEvent(type, {
            pointerId: 3,
            pointerType: "mouse",
            button: 1,
            clientX: x,
            clientY: y,
            bubbles: true,
            cancelable: true,
          }),
        );
      };

      try {
        pointer("pointerdown", 1, 40, 40);
        pointer("pointermove", 1, 60, 55);
        pointer("pointerup", 1, 60, 55);
        click();
        assert(view.panX === 20 && view.panY === 15, "touch drag did not pan");
        assert(clicks === 0, "touch drag dispatched a tile click");

        pointer("pointerdown", 1, 60, 55);
        pointer("pointerup", 1, 60, 55);
        click();
        assert(clicks === 1, "touch tap did not dispatch a tile click");

        view.resetView();
        pointer("pointerdown", 1, 40, 40);
        pointer("pointerdown", 2, 60, 40);
        pointer("pointermove", 2, 80, 40);
        pointer("pointerup", 2, 80, 40);
        pointer("pointerup", 1, 40, 40);
        click();
        assert(Math.abs(view.zoom - 2) < 0.001, `pinch zoom = ${view.zoom}, want 2`);
        assert(clicks === 1, "pinch dispatched a tile click");

        view.resetView();
        middlePointer("pointerdown", 10, 10);
        middlePointer("pointermove", 25, 18);
        middlePointer("pointerup", 25, 18);
        assert(view.panX === 15 && view.panY === 8, "middle drag did not pan");
      } finally {
        canvas.remove();
      }
    });

    await check("layout origin marker", () => {
      const canvas = document.createElement("canvas");
      canvas.width = 24;
      canvas.height = 24;
      const context = canvas.getContext("2d");
      const pixel = (x, y) => {
        const data = context.getImageData(x, y, 1, 1).data;
        return [...data];
      };
      const isMarker = (x, y) => {
        const [red, green, blue, alpha] = pixel(x, y);
        return red === 255 && green === 209 && blue === 102 && alpha === 255;
      };

      drawOriginMarker(context, 12, 12);
      assert(isMarker(12, 12), "origin marker center was not drawn");
      context.clearRect(0, 0, canvas.width, canvas.height);
      drawOriginMarker(context, 4, 4);
      assert(isMarker(4, 4), "origin marker did not move to the new origin");
      assert(pixel(12, 12)[3] === 0, "origin marker left a stale center behind");
    });

    const catalog = await loadCatalog();
    const material = catalog.materials[0];
    const mask = catalog.masks.find((item) => item.filename === "basic-mask.png");
    assert(material && mask, "bundled material/mask missing");

    await check("tokenized image generation", async () => {
      const sourceFile = await fetchAssetFile(material);
      const maskFile = await fetchAssetFile(mask);
      const source = await engine.loadImage(await fileBytes(sourceFile));
      const maskImage = await engine.loadImage(await fileBytes(maskFile));
      sourceToken = source.token;
      maskToken = maskImage.token;
      const payload = {
        sourceToken,
        maskToken,
        tile: 0,
        cellWidth: 16,
        cellHeight: 16,
        tileOverrides: [],
      };
      const first = await engine.generate(payload);
      const second = await engine.generate(payload);
      assert(first.width === 64 && first.height === 64 && first.rows === 4, "unexpected generated size");
      assertBytesEqual(first.image, second.image, "cached generate");
    });

    await check("Go sidecar construction", async () => {
      const response = await engine.buildSidecar({
        imageName: "smoke.png",
        tileSize: 16,
        cellWidth: 16,
        cellHeight: 16,
        originX: 8,
        originY: 16,
        variants: [
          { name: "Moss", shape: "none", col: 0, row: 4 },
          { name: "Moss", shape: "full", col: 2, row: 4 },
        ],
      });
      const sidecar = JSON.parse(response.sidecarJSON);
      assert(sidecar.version === 1 && sidecar.image === "smoke.png", "bad sidecar header");
      assert(sidecar.variants.length === 1, "none variant was not omitted");
      assert(sidecar.variants[0].shape === "full", "bad sidecar variant");
      assert(sidecar.variants[0].name === "Moss", "variant name missing");
    });

    const texture = catalog.textures.find((item) => item.filename === "dual-grid-4x4.png");
    const layoutAsset = catalog.layouts.find((item) => item.filename === "dual-grid-4x4.json");
    assert(texture && layoutAsset, "bundled texture/layout missing");

    await check("tokenized layout conversion", async () => {
      const textureFile = await fetchAssetFile(texture);
      const layoutFile = await fetchAssetFile(layoutAsset);
      const loaded = await engine.loadImage(await fileBytes(textureFile), true);
      textureToken = loaded.token;
      const layoutText = await layoutFile.text();
      const loadedLayout = await engine.loadLayout(layoutText, "smoke-layout");
      layoutToken = loadedLayout.token;
      const payload = {
        sourceToken: textureToken,
        layoutToken,
        regionX: 0,
        regionY: 0,
        placeholder: "FF00FFFF",
      };
      const first = await engine.convert(payload);
      const second = await engine.convert(payload);
      assert(first.width === 64 && first.height === 64, "unexpected converted size");
      assert(first.layoutToken === layoutToken, "layout token should be stable");
      assertBytesEqual(first.image, second.image, "cached convert");
    });

    await check("tokenized layout edits", async () => {
      const base = {
        sourceToken: textureToken,
        layoutToken,
        regionX: 0,
        regionY: 0,
        placeholder: "FF00FFFF",
      };
      const edited = await engine.convert({
        ...base,
        layoutEdit: {
          type: "setQuadrant",
          slot: 0,
          quadrant: 0,
          mapping: { x: 1, y: 1 },
        },
      });
      assert(edited.layoutToken === layoutToken, "edit should reuse the layout token");

      const added = await engine.convert({
        ...base,
        layoutEdit: { type: "addVariantRow" },
      });
      assert(added.height === 80, `added row height = ${added.height}, want 80`);

      const removed = await engine.convert({
        ...base,
        layoutEdit: { type: "removeVariantRow", row: 0 },
      });
      assert(removed.height === 64, `removed row height = ${removed.height}, want 64`);

      const cleared = await engine.convert({
        ...base,
        layoutEdit: { type: "clearAll" },
      });
      assert(cleared.unresolved.length === 0, "clearAll should resolve to empty cells");
    });

    await check("engine error propagation", async () => {
      let rejected = false;
      try {
        await engine.generate({
          sourceToken: "missing",
          maskToken: "missing",
          tile: 0,
          cellWidth: 16,
          cellHeight: 16,
        });
      } catch {
        rejected = true;
      }
      assert(rejected, "missing token did not reject");
    });
  } finally {
    await engine
      .release([sourceToken, maskToken, textureToken, layoutToken].filter(Boolean))
      .catch(() => {});
  }

  const passed = results.filter((result) => result.ok).length;
  const failed = results.length - passed;
  resultElement.textContent = results
    .map((result) =>
      result.ok ? `PASS ${result.name}` : `FAIL ${result.name}\n     ${result.message}`,
    )
    .join("\n");
  resultElement.className = failed === 0 ? "pass" : "fail";
  document.title = failed === 0 ? "PASS - DualGrid Autotile Editor smoke test" : "FAIL - DualGrid Autotile Editor smoke test";
  window.__smoke = { passed, failed, results };
}

void run().catch((error) => {
  resultElement.textContent = `FAIL ${error instanceof Error ? error.message : String(error)}`;
  resultElement.className = "fail";
  document.title = "FAIL - DualGrid Autotile Editor smoke test";
  window.__smoke = { passed: 0, failed: 1, results: [] };
});
