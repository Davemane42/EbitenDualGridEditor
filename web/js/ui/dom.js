export function byId(id) {
  const element = document.getElementById(id);
  if (!element) {
    throw new Error(`missing element #${id}`);
  }
  return element;
}

export function bindFileInput(input, onFile) {
  input.addEventListener("change", () => {
    const file = input.files?.[0] ?? null;
    input.value = "";
    if (file) {
      void onFile(file);
    }
  });
}

export function openFilenameDialog(dialog, form, error, filename) {
  const field = form.elements.namedItem("filename");
  field.value = filename;
  error.textContent = "";
  dialog.showModal();
  field.focus();
  field.select();
}

export function setFormValues(form, values) {
  for (const [name, value] of Object.entries(values)) {
    const field = form.elements.namedItem(name);
    if (field && "value" in field) {
      field.value = String(value);
    }
  }
}
