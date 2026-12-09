export function shareAddress(link: string, pwd: string, fill: boolean) {
  const url = new URL(link, "https://pan.baidu.com");
  if (fill && pwd) url.searchParams.set("pwd", pwd);
  else url.searchParams.delete("pwd");
  return url.href;
}
export function shareClipboardText(link: string, pwd: string, fill: boolean) {
  return `链接:${shareAddress(link, pwd, fill)}${pwd ? ` 提取码:${pwd}` : ""} 复制这段内容后打开百度网盘手机App，操作更方便哦`;
}

export function parseShareText(raw: string) {
  const urlMatch = raw.match(/https?:\/\/[^\s]+/i);
  const pwdMatch =
    raw.match(/(?:提取码|密码|pwd)\s*[:：=]?\s*([a-zA-Z0-9]{4})\b/i) ||
    raw.match(/[?&]pwd=([a-zA-Z0-9]{4})\b/i);
  return {
    url: urlMatch ? urlMatch[0] : raw.trim(),
    pwd: pwdMatch ? pwdMatch[1] : "",
  };
}
