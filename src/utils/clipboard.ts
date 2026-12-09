import { message } from "ant-design-vue";

export async function copyText(
  text: string,
  successMessage = "已复制到剪贴板",
  errorMessage?: string,
) {
  try {
    await navigator.clipboard.writeText(text);
    if (successMessage) message.success(successMessage);
    return true;
  } catch (e) {
    message.error(errorMessage || (e as Error).message || "无法写入剪贴板，请重试");
    return false;
  }
}
