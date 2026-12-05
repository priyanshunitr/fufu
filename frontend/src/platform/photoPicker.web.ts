export function pickPhoto(): Promise<FormData | null> {
  return new Promise((resolve) => {
    const input = document.createElement("input");
    input.type = "file";
    input.accept = "image/*";
    input.oncancel = () => resolve(null);
    input.onchange = () => {
      const file = input.files?.[0];
      if (!file) return resolve(null);
      const form = new FormData();
      form.append("photo", file);
      resolve(form);
    };
    input.click();
  });
}
