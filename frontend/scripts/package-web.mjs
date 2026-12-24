import { readFile, readdir, writeFile } from "node:fs/promises";
import { zipSync } from "fflate";
import { relative, join } from "node:path";
import { fileURLToPath } from "node:url";

// Render builds from backend/ alone. Keep its embedded browser release
// reproducible without requiring Node or the mobile project on the host.
const files = {};
const dist = fileURLToPath(new URL("../dist/", import.meta.url));
const entries = await readdir(dist, { recursive: true, withFileTypes: true });
for (const path of entries.filter(e => e.isFile()).map(e => join(e.parentPath, e.name)).sort()) {
  const name = relative(dist, path).replaceAll("\\", "/");
  if (!/^(index\.html|[\w-]+\.svg|assets\/[\w.-]+\.(js|css|woff2|ttf|png|svg))$/.test(name))
    throw new Error("Unexpected web asset: " + name);
  files[name] = await readFile(path);
}
if (!files["index.html"]) throw new Error("Missing web entry point");
for (const font of ["dm-sans", "fraunces"]) {
  files[font + "-license.txt"] = await readFile(new URL("../node_modules/@fontsource-variable/" + font + "/LICENSE", import.meta.url));
}
const bundle = zipSync(files, { level: 9, mtime: new Date(2000, 0, 1) });
await writeFile(new URL("../../backend/internal/httpapi/web.zip", import.meta.url), bundle);
console.log("Packaged", Object.keys(files).length, "web assets for the Go API.");
