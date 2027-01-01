<script setup lang="ts">
import { LinkOutlined, QrcodeOutlined } from "@ant-design/icons-vue";
import type { CreateShareResult } from "../types";
import {
  computed,
  onBeforeUnmount,
  onMounted,
  ref,
  nextTick,
  watch,
} from "vue";
import { call } from "../api";
import { useBatchShare } from "../composables/useBatchShare";
import { shareAddress } from "../utils/shareLink";
import { copyText } from "../utils/clipboard";
import { useShareOptions, periods } from "../composables/useShareOptions";
const props = defineProps<{ paths: string[]; batch?: boolean }>();
const emit = defineEmits<{ close: []; view: [] }>();
const names = props.paths.map((path) => path.split("/").pop() || path);
const title = names.join("、");
const { items, running, completed, failed, run, copyAll } = useBatchShare();
const { period, custom, pwd, fill, invalid, options } = useShareOptions(
  !!props.batch,
);
const dialog = ref<HTMLDialogElement>();
const busy = ref(false),
  collapsed = ref(false);
let stopped = false;
onMounted(() => dialog.value?.showModal());
onBeforeUnmount(() => {
  stopped = true;
});
const codeInput = ref<HTMLInputElement>();
watch(custom, async (enabled) => {
  if (enabled) {
    await nextTick();
    codeInput.value?.focus();
  }
});
const qrBox = ref<HTMLElement>();
const linked = ref(false),
  qr = ref(false),
  error = ref(""),
  status = ref("");
const created = ref<CreateShareResult>();
const address = computed(() =>
  created.value
    ? shareAddress(created.value.link, created.value.pwd, fill.value)
    : "",
);
watch(options, () => {
  created.value = undefined;
  linked.value = qr.value = false;
});
watch([options, fill], () => {
  status.value = "";
  error.value = "";
});
async function createLink(asQr = false) {
  if (busy.value || invalid.value) return;
  busy.value = true;
  error.value = status.value = "";
  try {
    created.value ??= await call("shares:create", {
      paths: [...props.paths],
      ...options.value,
    });
    if (stopped) return;
    if (asQr) {
      qr.value = true;
      await nextTick();
      await copyQr();
      return;
    }
    linked.value = true;
    const suffix =
      props.paths.length > 1 ? `等${props.paths.length}个文件` : "";
    const code = created.value.pwd;
    const expiry = period.value ? `${period.value}天内有效` : "永久有效";
    try {
      await navigator.clipboard.writeText(
        `通过网盘分享的文件：${names[0]}${suffix}\n链接: ${address.value}${code ? ` 提取码: ${code}` : ""}`,
      );
      status.value = `复制成功  链接${expiry}${fill.value ? "，已开启自动填充提取码" : ""}`;
    } catch {
      error.value = "无法写入剪贴板，请重试";
    }
  } catch (e) {
    error.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}
async function copyQr() {
  const canvas = qrBox.value?.querySelector("canvas");
  if (!canvas) throw new Error("二维码生成失败，请重试");
  const blob = await new Promise<Blob | null>((resolve) =>
    canvas.toBlob(resolve),
  );
  if (!blob) throw new Error("二维码生成失败，请重试");
  try {
    await navigator.clipboard.write([new ClipboardItem({ "image/png": blob })]);
    status.value = "二维码已复制";
  } catch {
    error.value = "无法复制二维码，请重试或直接扫码";
  }
}
function createBatch() {
  if (running.value || invalid.value) return;
  dialog.value?.close();
  void run(props.paths, options.value, fill.value);
}
</script>
<template>
  <dialog
    v-if="!items.length"
    ref="dialog"
    class="batch-settings"
    :class="{ 'link-settings': !batch }"
    aria-labelledby="batch-title"
    @cancel.prevent="!busy && emit('close')"
  >
    <button
      class="close"
      :disabled="busy"
      aria-label="关闭"
      @click="emit('close')"
    >
      ×
    </button>
    <h2 autofocus tabindex="-1" id="batch-title" :title="title">
      {{ batch ? "批量分享文件（夹）" : "分享文件（夹）" }}：{{ title }}
    </h2>
    <small v-if="batch">一次最多创建500个分享链接</small>
    <small v-else-if="paths.length > 1"
      >所选 {{ paths.length }} 项将合并为一个分享链接</small
    >
    <h3 v-if="!batch" class="link-heading">链接分享</h3>
    <form @submit.prevent="batch ? createBatch() : createLink()">
      <template v-if="batch">
        <div class="field">
          <span>有效期：</span
          ><a-radio-group v-model:value="period" :disabled="busy"
            ><a-radio v-for="n in periods" :key="n" :value="n">{{
              n ? `${n}天` : "永久有效"
            }}</a-radio></a-radio-group
          >
        </div>
        <div class="field">
          <span>提取码：</span
          ><a-radio-group v-model:value="custom" :disabled="busy"
            ><a-radio :value="false">系统随机生成提取码</a-radio>
            <div class="code">
              <a-radio :value="true" aria-label="自定义提取码" /><input
                ref="codeInput"
                v-model="pwd"
                :disabled="busy || !custom"
                aria-label="提取码"
                maxlength="4"
                placeholder="请输入4位提取码"
              />
              <span v-if="invalid" class="bad">仅可输入4位字母和数字</span>
              <small v-else>仅支持数字及英文字母</small>
            </div></a-radio-group
          >
        </div>
      </template>
      <template v-else>
        <div class="field">
          <span>有效期：</span>
          <div>
            <div class="segments">
              <button
                v-for="n in periods"
                :key="n"
                type="button"
                :disabled="busy"
                :aria-pressed="period === n"
                @click="period = n"
              >
                {{ n === 365 ? "1年" : n ? `${n}天` : "永久有效" }}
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
                type="button"
                :disabled="busy"
                :aria-pressed="!custom"
                @click="custom = false"
              >
                随机生成
              </button>
              <button
                type="button"
                :disabled="busy"
                :aria-pressed="custom"
                @click="custom = true"
              >
                自定义
              </button>
            </div>
            <template v-if="custom">
              <div class="pwd-input">
                <input
                  ref="codeInput"
                  v-model="pwd"
                  :disabled="busy"
                  aria-label="自定义提取码"
                  maxlength="4"
                  placeholder="仅支持4位字母/数字"
                />
                <span v-if="pwd" class="pwd-count">{{ pwd.length }}/4</span>
              </div>
              <span v-if="!pwd" class="bad">请输入提取码</span>
              <span
                v-else-if="invalid"
                class="bad"
                :class="{ partial: /^[a-zA-Z0-9]{1,3}$/.test(pwd) }"
                >请输入4位字母/数字</span
              >
            </template>
          </div>
        </div>
      </template>
      <div class="field">
        <span>提取码自动填充：</span>
        <div>
          <a-checkbox v-model:checked="fill" :disabled="busy">{{
            batch ? "打开分享链接自动填充提取码" : "分享链接自动填充提取码"
          }}</a-checkbox>
          <button
            type="button"
            class="fill-help"
            aria-label="自动填充说明"
            aria-describedby="batch-fill-tip"
          >
            <span class="official-font" aria-hidden="true">&#xe6c0;</span>
            <span id="batch-fill-tip" role="tooltip">{{
              batch
                ? "开启后分享链接会带上提取码，用户点击链接可自动填充提取码"
                : "点击分享链接可自动填充提取码"
            }}</span>
          </button>
        </div>
      </div>
      <button v-if="batch" class="submit" :disabled="invalid">
        批量创建链接
      </button>
      <template v-else>
        <div v-if="qr" ref="qrBox" class="qr">
          <a-qrcode type="canvas" :value="address" :size="150" />
          <span v-if="!fill">提取码：{{ created?.pwd }}</span>
        </div>
        <div v-if="error || status" role="status" :class="{ bad: error }">
          {{ error || status }}
        </div>
        <div class="link-actions">
          <button
            class="submit secondary"
            type="button"
            :disabled="busy || invalid"
            @click="createLink(true)"
          >
            <QrcodeOutlined /> {{ qr ? "复制二维码" : "生成二维码" }}
          </button>
          <button class="submit" type="submit" :disabled="busy || invalid">
            <LinkOutlined /> {{ linked ? "复制链接" : "创建链接" }}
          </button>
        </div>
      </template>
    </form>
  </dialog>
  <section
    v-else
    class="batch-progress"
    :class="{ collapsed }"
    aria-label="批量分享进度"
  >
    <header>
      <strong>{{
        running
          ? `正在批量分享 ${completed + failed}/${items.length}`
          : "批量分享完成"
      }}</strong>
      <button
        :aria-label="collapsed ? '展开' : '收起'"
        @click="collapsed = !collapsed"
      >
        {{ collapsed ? "展开" : "收起" }}</button
      ><button v-if="!running" aria-label="关闭" @click="emit('close')">
        ×
      </button>
    </header>
    <template v-if="!collapsed">
      <p aria-live="polite">
        成功创建{{ completed }}条链接，失败{{ failed }}条
      </p>
      <ul>
        <li
          v-for="item in items"
          :key="item.path"
          v-memo="[item.link, item.error]"
        >
          <span :title="item.path">{{ item.name }}</span
          ><button v-if="item.link" @click="copyText(item.link)">
            复制链接</button
          ><span v-else :title="item.error" :class="{ bad: item.error }">{{
            item.error || "等待创建"
          }}</span>
        </li>
      </ul>
      <footer>
        <button v-if="completed" @click="copyAll">复制全部链接</button
        ><button v-if="failed && !running" @click="createBatch">
          重试失败项</button
        ><button v-if="completed && !running" @click="emit('view')">
          立即查看
        </button>
      </footer>
    </template>
  </section>
</template>
<style scoped>
.batch-settings,
.batch-progress {
  background: white;
  color: #030b1a;
  border: 0;
  border-radius: 12px;
  font-size: 14px;
  box-shadow: 0 6px 30px #17223626;
}
.batch-settings {
  position: fixed;
  inset: clamp(0px, 100vh - 420px, 106px) 0 0;
  margin: auto;
  width: min(762px, 96vw);
  max-height: 96vh;
  padding: 22px 28px;
  overflow: auto;
}
.batch-settings::backdrop {
  background: #0005;
}
button {
  border: 0;
  background: transparent;
  cursor: pointer;
  color: #258aff;
}
.close {
  position: absolute;
  right: 20px;
  top: 16px;
  font-size: 22px;
  color: #818999;
}
h2,
li span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
h2 {
  outline: none;
  font-size: 16px;
  line-height: 24px;
  margin: 0 32px 4px 0;
  font-weight: 600;
}
small {
  color: #818999;
  font-size: 12px;
}
form {
  margin-top: 36px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}
.field {
  display: grid;
  grid-template-columns: 140px 1fr;
  line-height: 22px;
}
.field :deep(.ant-checkbox-wrapper),
.field :deep(.ant-radio-wrapper) {
  font-size: 14px;
  color: #030b1a;
}
.field :deep(.ant-radio-wrapper) {
  margin-right: 22px;
}
.code {
  font-size: 14px;
  display: flex;
  align-items: center;
  margin-top: 14px;
}
.code small {
  font-size: inherit;
}
.code :deep(.ant-radio-wrapper) {
  margin-right: 8px;
}
.code input {
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  padding: 0 10px;
  height: 32px;
  width: 160px;
  margin-right: 16px;
}
.code input:focus {
  outline: none;
  border-color: #4096ff;
  box-shadow: 0 0 0 2px #1677ff1a;
}
.code input::placeholder,
.pwd-input input::placeholder {
  color: #bfc5d0;
  opacity: 1;
}
.code input:disabled {
  background: #f5f7fa;
}
.code .bad,
.pwd-mode .bad {
  color: #ff3355;
}
.bad {
  color: #e33f50;
}
.fill-help {
  position: relative;
  display: inline-flex;
  vertical-align: middle;
  padding: 0;
  color: #99a2b3;
  font-size: 14px;
}
.fill-help [role="tooltip"] {
  display: none;
  position: absolute;
  left: calc(100% + 16px);
  top: 50%;
  transform: translateY(-50%);
  width: 238px;
  padding: 7px 8px;
  border-radius: 6px;
  background: #262626;
  box-shadow: 0 6px 16px #0002;
  color: white;
  line-height: 21px;
  text-align: left;
  pointer-events: none;
  z-index: 1;
}
.fill-help:hover [role="tooltip"],
.fill-help:focus-visible [role="tooltip"] {
  display: block;
}
.fill-help [role="tooltip"]::before {
  content: "";
  position: absolute;
  right: 100%;
  top: 50%;
  transform: translateY(-50%);
  border: 6px solid transparent;
  border-right-color: #262626;
}
.submit {
  margin: 0 auto;
  background: #258aff;
  color: white;
  width: 128px;
  height: 36px;
  border-radius: 18px;
}
.link-actions,
.qr {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
}
.link-settings {
  inset: 0;
  width: min(780px, 96vw);
  padding: 22px 28px 20px;
}
.link-heading {
  margin: 16px 0 0 20px;
  width: max-content;
  font-size: 16px;
  font-weight: 700;
  line-height: 24px;
  color: #258aff;
}
.link-heading::after {
  content: "";
  display: block;
  width: 20px;
  height: 4px;
  margin: 4px auto 0;
  border-radius: 2px;
  background: currentColor;
}
.link-settings form {
  margin-top: 16px;
  min-height: min(366px, 96vh - 156px);
  gap: 16px;
}
.link-settings .field {
  margin: 0 20px;
  grid-template-columns: 144px minmax(0, 1fr);
  align-items: baseline;
}
.link-settings .field > span {
  color: #495366;
}
.link-settings small {
  display: block;
  margin-top: 5px;
  line-height: 16px;
}
.segments {
  display: inline-flex;
  background: #f5f7fa;
  border: 1px solid #dcdfe6;
  border-radius: 8px;
  max-width: 100%;
}
.segments button {
  width: 91px;
  min-width: 0;
  height: 32px;
  color: #818999;
}
.segments button[aria-pressed="true"] {
  background: white;
  color: #030b1a;
  box-shadow: inset 0 0 0 1px #dcdfe6;
  border-radius: 7px;
}
.pwd-mode {
  display: flex;
  gap: 9px;
  align-items: center;
  flex-wrap: wrap;
}
.pwd-mode button {
  width: 90px;
  height: 36px;
}
.pwd-input {
  position: relative;
}
.pwd-input input {
  width: 165px;
  height: 36px;
  border: 1px solid #dcdfe6;
  border-radius: 8px;
  padding: 0 15px;
  font-size: 14px;
}
.pwd-input input:focus {
  outline: none;
  border-color: #0095ff;
}
.pwd-count {
  position: absolute;
  right: 44px;
  top: 50%;
  transform: translateY(-50%);
  color: #99a2b3;
  font-size: 12px;
  pointer-events: none;
}
.pwd-input:focus-within + .partial {
  display: none;
}
.link-settings .fill-help {
  color: #030b1a;
}
.link-settings .fill-help [role="tooltip"] {
  width: max-content;
  left: calc(100% + 12px);
  font-size: 12px;
  line-height: 18px;
  padding: 8px 12px;
  border-radius: 8px;
  box-shadow: none;
}
.link-actions {
  margin: auto -8px 0 0;
  justify-content: flex-end;
}
.link-actions .submit {
  border-radius: 8px;
  margin: 0;
}
.submit.secondary {
  color: #258aff;
  background: #e9f3ff;
}
[role="status"] {
  text-align: center;
  font-size: 13px;
}
.submit:disabled {
  opacity: 0.45;
  cursor: default;
}
.batch-progress {
  position: fixed;
  z-index: 950;
  bottom: 20px;
  right: 20px;
  width: 380px;
  padding: 16px 20px;
}
.collapsed {
  width: 260px;
  right: 40px;
}
header,
li,
.batch-progress footer {
  display: flex;
  align-items: center;
  gap: 12px;
}
strong,
li span:first-child {
  margin-right: auto;
}
.batch-progress button {
  flex: none;
  padding: 0;
}
.batch-progress footer {
  justify-content: flex-end;
}
p,
ul {
  margin: 12px 0;
  color: #657186;
}
ul {
  max-height: 32vh;
  overflow: auto;
  padding: 0;
}
li {
  height: 34px;
}
li span:last-child {
  max-width: 60%;
}
</style>
