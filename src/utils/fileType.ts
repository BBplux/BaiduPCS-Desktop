import type { FileEntry } from "../types";

// 参考最新版 UFileIcon，重叠后缀保留首次匹配的分组。single 使用同名图标。
const groups = {
  ai: "ai ait",
  audio: "aac mp3 flac wma wav amr asx ra eaac mp2 ogg aif mpega m4a 3gpp ac3 ape m2a ram midi mid audio mmf ma4 acc+ aac+ eaac+",
  cad: "dwg dxf dwt dwl dwl2 cad dws par psm sldprt prt ipt catpart cgr model 3dxml x_b x_t xmt xmt_txt sat sab igs iges stp step jt xcgm 3dm stl obj 3mf fbx vda rvm glb gltf 3ds",
  css: "css less sass scss stylus",
  dmg: "dmg ipa",
  doc: "doc docx dot dotx rtf ots odm odt word",
  exe: "exe msi",
  excel: "xls xlsx xlt xltx excel csv ods",
  font: "eot otf fon font ttf ttc woff woff2",
  flash: "flash flv fla swf",
  ppt: "ppt pptx potx pps ppsx pot",
  image: "png jpeg jpg gif bmp cur svg svgz tif tiff ico jpe webp heic heif avci livp png8 png24 rw2 raf",
  js: "js jsx es6 json",
  key: "key keynote",
  code: "html umd chm mht md xml htm xhtm vue java dll class php c h m cpp pch py ruby applescript asp aspx bat cc clj dart e el erl f fs go groovy hs jl jsp kt lisp lua pas perl pm r rb rs rust sh scala sql swift v vb vba vbs vb.net yaml",
  psd: "psd psb pdd",
  single: "txt pdf apk torrent mmap mm numbers pages link vcard epub web sketch pand",
  zip: "zip rar 7z arj jar gz tgz tar compress cab iso",
  video: "mpeg4 mpeg2 3gp rm mov rmvb mkv wmv avi f4v mp4 m3u8 webm dat divx wmx wm mpg mpga qt wmz wmd wvx m3u asf 3g2 mj2 mpeg ts m4v mts m2ts vob",
  vsd: "vsd vsdx vsdm vssx vssm vstx vstm",
  xmind: "xmind xmap",
  fcb: "fcb",
};
const icons = new Map<string, string>();
for (const [kind, extensions] of Object.entries(groups)) {
  for (const ext of extensions.split(" ")) {
    icons.set(ext, kind === "single" ? ext : kind);
  }
}

export function fileIconKind(name: string) {
  const dot = name.lastIndexOf(".");
  if (dot < 0) return "other";
  if (/\.prt\.\d+$/i.test(name)) return "cad";
  if (/\.vb\.net$/i.test(name)) return "code";
  return icons.get(name.slice(dot + 1).toLowerCase()) ?? "other";
}

export function entryType(file: FileEntry) {
  if (file.isdir) return "文件夹";
  const name = file.server_filename;
  const dot = name.lastIndexOf(".");
  return dot > 0 && dot < name.length - 1
    ? `${name.slice(dot + 1).toLowerCase()}文件`
    : "文件";
}
