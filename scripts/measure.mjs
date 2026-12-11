import fs from "node:fs";
import zlib from "node:zlib";
import path from "node:path";

const files = [
  { label: "kitze-ui.min.js (full zero-React runtime)", path: "dist/kitze-ui.min.js" },
  { label: "kitze-ui.min.css (Tailwind v4 + Basecoat + ui.kitze)", path: "dist/kitze-ui.min.css" },
  { label: "demo.min.css (with showcase utilities)", path: "demo/demo.min.css" },
];

const fmt = (bytes) => `${(bytes / 1024).toFixed(2)} KB (${bytes} B)`;

const rows = [];
for (const f of files) {
  const full = path.resolve(f.path);
  if (!fs.existsSync(full)) continue;
  const buf = fs.readFileSync(full);
  const gz = zlib.gzipSync(buf, { level: 9 });
  const br = zlib.brotliCompressSync(buf);
  rows.push({
    file: f.label,
    raw: fmt(buf.length),
    gzip: fmt(gz.length),
    brotli: fmt(br.length),
    rawBytes: buf.length,
    gzipBytes: gz.length,
    brotliBytes: br.length,
  });
}

console.log("\n=== ui.kitze Basecoat Bundle Sizes (Zero React) ===");
for (const r of rows) {
  console.log(`- ${r.file}`);
  console.log(`    Minified: ${r.raw} | Gzip: ${r.gzip} | Brotli: ${r.brotli}`);
}

fs.writeFileSync("dist/metrics.json", JSON.stringify(rows, null, 2));
