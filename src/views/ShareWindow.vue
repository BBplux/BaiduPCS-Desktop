<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { message } from "ant-design-vue";
import { LinkOutlined, QrcodeOutlined } from "@ant-design/icons-vue";
import { call } from "../api";
import { shareAddress, shareClipboardText } from "../share-link";
import type { CreateShareResult } from "../types";
import logo from "../assets/official/brand/tab.svg";
const foldersOnly = ref(false);
const paths = ref<string[]>([]),
  period = ref(0),
  custom = ref(false),
  pwd = ref(""),
  fill = ref(true);
const created = ref<CreateShareResult>(),
  qr = ref(false),
  busy = ref(false),
  error = ref("");
const title = computed(
  () =>
    `分享：${paths.value[0]?.split("/").pop() || ""}${paths.value.length > 1 ? `等共${paths.value.length}项` : ""}`,
);
const address = computed(() =>
  created.value
    ? shareAddress(created.value.link, created.value.pwd, fill.value)
    : "",
);
const periods = [
  { label: "1天", value: 1 },
  { label: "7天", value: 7 },
  { label: "30天", value: 30 },
  { label: "1年", value: 365 },
  { label: "永久有效", value: 0 },
];
onMounted(async () => {
  try {
    const selection = await call("share-window:selection");
    paths.value = selection.paths;
    foldersOnly.value = selection.foldersOnly;
  } catch (e) {
    error.value = (e as Error).message;
  }
});
async function create(asQr: boolean) {
  if (busy.value || !paths.value.length) return;
  if (custom.value && !/^[A-Za-z0-9]{4}$/.test(pwd.value)) {
    error.value = "请输入 4 位字母或数字作为提取码";
    return;
  }
  busy.value = true;
  error.value = "";
  try {
    created.value = await call("shares:create", {
      paths: [...paths.value],
      period: period.value,
      ...(custom.value ? { pwd: pwd.value } : {}),
    });
    qr.value = asQr;
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}
async function copy() {
  if (!created.value) return;
  try {
    await navigator.clipboard.writeText(
      shareClipboardText(created.value.link, created.value.pwd, fill.value),
    );
    message.success("已复制分享链接");
  } catch {
    message.error("无法写入剪贴板，请重试");
  }
}
function close() {
  if (!busy.value) void call("share-window:close");
}
</script>
<template>
  <main class="share-window" @keydown.esc="close">
    <header>
      <img :src="logo" alt="" /><span :title="title">{{ title }}</span
      ><button type="button" aria-label="关闭" :disabled="busy" @click="close">
        ×
      </button>
    </header>
    <section class="share-body">
      <h1>链接分享</h1>
      <template v-if="!created">
        <div v-if="foldersOnly" class="field">
          <span>以知识库分享：</span
          ><a-checkbox disabled title="当前内核不支持知识库分享"
            >分享文件夹支持被订阅和回答</a-checkbox
          >
        </div>
        <div class="field">
          <span>有效期：</span>
          <div>
            <div class="segments">
              <button
                v-for="opt in periods"
                :key="opt.value"
                :disabled="busy || opt.value === 365"
                :title="
                  opt.value === 365 ? '当前内核不支持 1 年有效期' : undefined
                "
                :aria-pressed="period === opt.value"
                @click="period = opt.value"
              >
                {{ opt.label }}
              </button>
            </div>
            <small
              >您可以随时取消分享或修改权限；长期协作、持续分享建议选择“永久有效”</small
            >
          </div>
        </div>
        <div class="field">
          <span>提取码：</span>
          <div class="pwd-mode">
            <div class="segments">
              <button
                :disabled="busy"
                :aria-pressed="!custom"
                @click="
                  custom = false;
                  error = '';
                "
              >
                随机生成</button
              ><button
                :disabled="busy"
                :aria-pressed="custom"
                @click="custom = true"
              >
                自定义
              </button>
            </div>
            <input
              v-if="custom"
              v-model="pwd"
              aria-label="自定义提取码"
              maxlength="4"
              placeholder="4 位字母或数字"
              :disabled="busy"
            />
          </div>
        </div>
        <div class="field">
          <span>提取码自动填充：</span
          ><a-checkbox v-model:checked="fill" :disabled="busy"
            >分享链接自动填充提取码</a-checkbox
          >
        </div>
        <div class="field">
          <span>访问人数限制：</span>
          <div>
            <button class="limit" disabled>不限制</button
            ><small>当前内核不支持设置人数上限</small>
          </div>
        </div>
      </template>
      <div v-else class="result">
        <h2>分享链接已创建</h2>
        <label>链接<input readonly :value="address" /></label>
        <p v-if="created.pwd">提取码：{{ created.pwd }}</p>
        <a-qrcode v-if="qr" :value="address" :size="148" />
      </div>
      <p v-if="error" role="alert">{{ error }}</p>
    </section>
    <footer v-if="!created">
      <button
        class="secondary"
        :disabled="busy || !paths.length"
        @click="create(true)"
      >
        <QrcodeOutlined /> 生成二维码</button
      ><button
        class="primary"
        :disabled="busy || !paths.length"
        @click="create(false)"
      >
        <LinkOutlined /> {{ busy ? "正在创建…" : "创建链接" }}
      </button>
    </footer>
    <footer v-else>
      <button class="secondary" @click="qr = !qr">
        {{ qr ? "隐藏二维码" : "显示二维码" }}</button
      ><button class="primary" @click="copy">复制链接</button>
    </footer>
  </main>
</template>
<style scoped>
.share-window {
  height: 100vh;
  background: white;
  display: flex;
  flex-direction: column;
  color: #172236;
  font:
    14px "Microsoft YaHei UI",
    sans-serif;
}
.share-window header {
  height: 26px;
  flex: none;
  background: #151515;
  color: white;
  display: flex;
  align-items: center;
  gap: 5px;
  padding-left: 5px;
  font-size: 12px;
  -webkit-app-region: drag;
}
.share-window header img {
  width: 16px;
  height: 16px;
}
.share-window header span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.share-window header button {
  margin-left: auto;
  height: 100%;
  width: 36px;
  border: 0;
  background: transparent;
  color: white;
  font-size: 17px;
  -webkit-app-region: no-drag;
}
.share-window header button:hover {
  background: #c42b1c;
}
.share-body {
  flex: 1;
  overflow: auto;
  padding: 17px 48px;
}
.share-body h1 {
  margin: 0 0 31px;
  color: #258aff;
  font-size: 16px;
  position: relative;
  width: max-content;
}
.share-body h1:after {
  content: "";
  display: block;
  background: #258aff;
  height: 3px;
  width: 20px;
  border-radius: 2px;
  margin: 4px auto 0;
}
.field {
  display: grid;
  grid-template-columns: 144px minmax(0, 1fr);
  margin-bottom: 24px;
  align-items: start;
}
.field > span {
  color: #495366;
  padding-top: 7px;
}
.field .ant-checkbox-wrapper {
  align-self: center;
}
.segments {
  display: inline-flex;
  background: #f5f7fa;
  border: 1px solid #dcdfe6;
  border-radius: 8px;
  max-width: 100%;
  overflow: hidden;
}
.segments button {
  min-width: 0;
  width: 91px;
  height: 32px;
  border: none;
  background: transparent;
  color: #657186;
}
.segments button[aria-pressed="true"] {
  background: white;
  color: #030b1a;
  box-shadow: inset 0 0 0 1px #dcdfe6;
  border-radius: 7px;
}
.segments button:disabled,
.limit:disabled {
  color: #99a2b3;
}
.share-body small {
  display: block;
  color: #818999;
  font-size: 12px;
  margin: 5px 0 0;
}
.pwd-mode {
  display: flex;
  align-items: center;
  gap: 12px;
}
.share-window input,
.limit {
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  padding: 7px 10px;
  background: white;
}
.pwd-mode input {
  width: 140px;
}
.limit {
  width: 120px;
  text-align: left;
}
.share-window footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 0 20px 20px;
}
.share-window footer button {
  height: 38px;
  min-width: 128px;
  border: 0;
  border-radius: 8px;
  font-size: 14px;
}
.primary {
  background: #258aff;
  color: white;
}
.secondary {
  color: #258aff;
  background: #e9f3ff;
}
.share-window button:not(:disabled) {
  cursor: pointer;
}
.result label {
  display: grid;
  gap: 7px;
}
.result h2 {
  font-size: 18px;
}
.share-body [role="alert"] {
  color: #c23245;
}
</style>
