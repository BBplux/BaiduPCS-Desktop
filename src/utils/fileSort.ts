import type { FileEntry } from "../types";
import { entryType } from "./fileType";

const names = new Intl.Collator("zh-CN", { numeric: true, sensitivity: "base" });
const startsWithHan = /^\p{Script=Han}/u;

function compareNames(a: string, b: string) {
  // 中文排序器默认把汉字排在拉丁字母前，文件列表的升序顺序相反。
  return Number(startsWithHan.test(a)) - Number(startsWithHan.test(b))
    || names.compare(a, b);
}

export function sortFiles(entries: FileEntry[], key: string, descending: boolean) {
  const direction = descending ? -1 : 1;
  return entries.sort((a, b) => {
    if (a.isdir !== b.isdir) return b.isdir - a.isdir;
    let diff = 0;
    if (key === "size") diff = a.size - b.size;
    if (key === "time") diff = a.server_mtime - b.server_mtime;
    if (key === "type" && !a.isdir) diff = names.compare(entryType(a), entryType(b));
    return direction * (diff || compareNames(a.server_filename, b.server_filename));
  });
}
