import { createHash } from "node:crypto";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../", import.meta.url));
const { assets } = JSON.parse(
  readFileSync(join(root, "docs/official-assets-manifest.json"), "utf8"),
);
const pending = new Set();
for (const dir of ["src/assets/official", "build/appicon"]) {
  for (const name of readdirSync(join(root, dir), { recursive: true })) {
    if (/\.(svg|png|gif|jpe?g|ico|webp|woff2?|ttf)$/i.test(name)) {
      pending.add(`${dir}/${name.replaceAll("\\", "/")}`);
    }
  }
}
for (const { destination, sha256 } of assets) {
  if (!pending.delete(destination)) throw Error(`资源缺失或清单重复：${destination}`);
  const bytes = readFileSync(join(root, destination));
  if (createHash("sha256").update(bytes).digest("hex") !== sha256) {
    throw Error(`资源校验失败：${destination}`);
  }
}
if (pending.size) throw Error(`资源未登记：${[...pending].join("、")}`);
console.log(`已核对 ${assets.length} 项界面资源。`);
