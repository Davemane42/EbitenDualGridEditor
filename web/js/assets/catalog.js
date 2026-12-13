let catalogPromise = null;

export function loadCatalog() {
  if (!catalogPromise) {
    catalogPromise = fetchCatalog().catch((error) => {
      catalogPromise = null;
      throw error;
    });
  }
  return catalogPromise;
}

async function fetchCatalog() {
  const response = await fetch(new URL("assets/catalog.json", document.baseURI), {
    cache: "no-cache",
  });
  if (!response.ok) {
    throw new Error(
      `asset catalog is unavailable (${response.status}); run "sh web/scripts/build-web.sh"`,
    );
  }
  return response.json();
}

export async function fetchAssetFile(asset) {
  const response = await fetch(new URL(asset.path, document.baseURI));
  if (!response.ok) {
    throw new Error(
      `default asset ${asset.path} is unavailable (${response.status}); run "sh web/scripts/build-web.sh"`,
    );
  }
  const blob = await response.blob();
  const type = asset.path.endsWith(".json")
    ? "application/json"
    : blob.type || "image/png";
  return new File([blob], asset.filename, { type });
}
