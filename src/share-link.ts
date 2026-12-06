export function shareAddress(link: string, pwd: string, fill: boolean) {
  const url = new URL(link, "https://pan.baidu.com");
  if (fill && pwd) url.searchParams.set("pwd", pwd);
  else url.searchParams.delete("pwd");
  return url.href;
}
export function shareClipboardText(link: string, pwd: string, fill: boolean) {
  return `链接:${shareAddress(link, pwd, fill)}${pwd ? ` 提取码:${pwd}` : ""} 复制这段内容后打开百度网盘手机App，操作更方便哦`;
}
