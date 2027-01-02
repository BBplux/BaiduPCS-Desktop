<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted } from "vue";
import { message } from "ant-design-vue";
import { useDisk } from "../store";
import { call } from "../api";
import type { CountryCodeOption, NativeLoginResult } from "../types";

import accountIcon1x from "../assets/official/login/account-icon.png";
import accountIcon2x from "../assets/official/login/account-icon@2x.png";
import phoneIcon1x from "../assets/official/login/phone-icon.png";
import phoneIcon2x from "../assets/official/login/phone-icon@2x.png";
import qrcodeIcon1x from "../assets/official/login/qrcode-icon.png";
import qrcodeIcon2x from "../assets/official/login/qrcode-icon@2x.png";
import errorTip1x from "../assets/official/login/error-tip.png";
import errorTip2x from "../assets/official/login/error-tip@2x.png";
import qrGuideImg from "../assets/official/login/qrcode-guide.png";
import scanSuccess1x from "../assets/official/login/scan-success.png";
import scanSuccess2x from "../assets/official/login/scan-success@2x.png";

type LoginTab = "account" | "sms" | "qr" | "cookie";
type QrOverlayState = "" | "scanned" | "expired" | "canceled" | "failed";

const DEFAULT_COUNTRIES: CountryCodeOption[] = [
  { code: "0086", display: "+86", name: "中国大陆" },
  { code: "00852", display: "+852", name: "中国香港" },
  { code: "00853", display: "+853", name: "中国澳门" },
  { code: "00886", display: "+886", name: "中国台湾" },
];

const store = useDisk();
const tab = ref<LoginTab>("account");
const busy = ref(false);
const sendingCode = ref(false);
const refreshingCaptcha = ref(false);
const errorMsg = ref("");

// Account / password state
const username = ref("");
const password = ref("");
const savedUsernames = ref<string[]>([]);
const accountDropdownOpen = ref(false);
const capsLockOn = ref(false);
const accountSessionId = ref("");
const accountCaptchaImg = ref("");
const accountCaptchaCode = ref("");
const accountVcodeStr = ref("");

// Secondary security verification state (inline, no WebView)
const verifyStep = ref(false);
const verifyType = ref<"mobile" | "email">("mobile");
const verifyPhone = ref("");
const verifyEmail = ref("");
const verifyHint = ref("");
const verifyCodeInput = ref("");
const verifyCountdown = ref(0);

// SMS dynamic password state
const countryCodes = ref<CountryCodeOption[]>(DEFAULT_COUNTRIES);
const smsCountryCode = ref("0086");
const countryDropdownOpen = ref(false);
const smsPhone = ref("");
const smsCode = ref("");
const smsCountdown = ref(0);
const smsSessionId = ref("");
const smsCaptchaImg = ref("");
const smsCaptchaCode = ref("");
const smsVcodeStr = ref("");
const smsVcodeSign = ref("");

// QR login state
const qr = ref("");
const qrSign = ref("");
const qrOverlayState = ref<QrOverlayState>("");
const qrOverlayMessage = ref("");

// Cookie login state
const cookies = ref("");

const accountBoxRef = ref<HTMLElement | null>(null);
const countryBoxRef = ref<HTMLElement | null>(null);

let qrTimer: ReturnType<typeof setInterval> | undefined;
let smsTimer: ReturnType<typeof setInterval> | undefined;
let verifyTimer: ReturnType<typeof setInterval> | undefined;
let polling = false;
let generation = 0;

const backendNotReadyMessage = computed(() =>
  store.backend.state !== "ready"
    ? store.backend.error || "后台正在启动，请稍候"
    : "",
);

const displayError = computed(
  () => errorMsg.value || backendNotReadyMessage.value,
);

const currentCountryDisplay = computed(() => {
  const found = countryCodes.value.find((c) => c.code === smsCountryCode.value);
  return found ? found.display : "+86";
});

const panelTitle = computed(() => {
  if (tab.value === "account") {
    return verifyStep.value ? "安全验证" : "请使用账号密码登录";
  }
  if (tab.value === "sms") return "请使用手机号验证码登录";
  if (tab.value === "cookie") return "Cookie 登录";
  return "";
});

const qrOverlayTitle = computed(() => {
  if (qrOverlayState.value === "canceled") return "已取消操作，请重试";
  if (qrOverlayState.value === "failed") return "二维码加载失败";
  if (qrOverlayState.value === "expired") return "二维码失效";
  return "";
});

const qrOverlaySub = computed(() => {
  if (qrOverlayState.value === "failed") return "请重试";
  return "";
});

function stopQrPolling() {
  clearInterval(qrTimer);
  qrTimer = undefined;
  polling = false;
  generation++;
}

function clearCountdowns() {
  clearInterval(smsTimer);
  smsTimer = undefined;
  smsCountdown.value = 0;
  clearInterval(verifyTimer);
  verifyTimer = undefined;
  verifyCountdown.value = 0;
}

function startSmsCountdown(seconds = 60) {
  clearInterval(smsTimer);
  smsCountdown.value = seconds;
  smsTimer = setInterval(() => {
    if (smsCountdown.value <= 1) {
      clearInterval(smsTimer);
      smsTimer = undefined;
      smsCountdown.value = 0;
    } else {
      smsCountdown.value--;
    }
  }, 1000);
}

function startVerifyCountdown(seconds = 60) {
  clearInterval(verifyTimer);
  verifyCountdown.value = seconds;
  verifyTimer = setInterval(() => {
    if (verifyCountdown.value <= 1) {
      clearInterval(verifyTimer);
      verifyTimer = undefined;
      verifyCountdown.value = 0;
    } else {
      verifyCountdown.value--;
    }
  }, 1000);
}

function resetSensitiveFields() {
  password.value = "";
  accountCaptchaImg.value = "";
  accountCaptchaCode.value = "";
  accountVcodeStr.value = "";
  accountSessionId.value = "";
  verifyStep.value = false;
  verifyCodeInput.value = "";
  verifyPhone.value = "";
  verifyEmail.value = "";
  verifyHint.value = "";
  smsCode.value = "";
  smsCaptchaImg.value = "";
  smsCaptchaCode.value = "";
  smsVcodeStr.value = "";
  smsVcodeSign.value = "";
  smsSessionId.value = "";
  cookies.value = "";
  errorMsg.value = "";
  capsLockOn.value = false;
  accountDropdownOpen.value = false;
  countryDropdownOpen.value = false;
}

async function loadInitialMetadata() {
  try {
    const names = await call("auth:usernames");
    if (Array.isArray(names)) {
      savedUsernames.value = names;
      if (!username.value && names.length > 0) {
        username.value = names[0];
      }
    }
  } catch {
    // Ignore metadata load errors when backend is still warming up.
  }
  try {
    const codes = await call("auth:country-codes");
    if (Array.isArray(codes) && codes.length > 0) {
      countryCodes.value = codes;
    }
  } catch {
    // Keep built-in fallback country codes.
  }
}

function checkCapsLock(e: KeyboardEvent) {
  if (typeof e.getModifierState === "function") {
    capsLockOn.value = e.getModifierState("CapsLock");
  }
}

function resetAccountChallenge() {
  accountCaptchaImg.value = "";
  accountCaptchaCode.value = "";
  accountVcodeStr.value = "";
  accountSessionId.value = "";
}

function resetSmsChallenge() {
  smsCaptchaImg.value = "";
  smsCaptchaCode.value = "";
  smsVcodeStr.value = "";
  smsVcodeSign.value = "";
  smsSessionId.value = "";
}

function onAccountUsernameInput() {
  errorMsg.value = "";
  if (accountCaptchaImg.value) {
    resetAccountChallenge();
  }
}

function clearAccount() {
  username.value = "";
  password.value = "";
  errorMsg.value = "";
  resetAccountChallenge();
}

function selectSavedUsername(item: string) {
  if (username.value !== item) {
    resetAccountChallenge();
  }
  username.value = item;
  accountDropdownOpen.value = false;
  errorMsg.value = "";
}

async function removeSavedUsername(item: string) {
  try {
    const next = await call("auth:username-delete", { username: item });
    savedUsernames.value = next;
    if (username.value === item) username.value = "";
    if (!next.length) accountDropdownOpen.value = false;
  } catch (e) {
    errorMsg.value = (e as Error).message;
  }
}

function selectCountry(code: string) {
  smsCountryCode.value = code;
  countryDropdownOpen.value = false;
  if (code === "0086" && smsPhone.value.length > 11) {
    smsPhone.value = smsPhone.value.slice(0, 11);
  }
}

function onSmsPhoneInput() {
  smsPhone.value = smsPhone.value.replace(/[^\d]/g, "");
  if (smsCountryCode.value === "0086" && smsPhone.value.length > 11) {
    smsPhone.value = smsPhone.value.slice(0, 11);
  }
  if (smsCaptchaImg.value) {
    resetSmsChallenge();
  }
  errorMsg.value = "";
}

function applyNativeLoginOutcome(
  res: NativeLoginResult,
  mode: "account" | "sms",
) {
  if (res.status === "success") {
    if (res.user) store.user = res.user;
    store.loginOpen = false;
    return;
  }
  if (res.status === "need_captcha") {
    if (mode === "account") {
      accountSessionId.value = res.session_id || accountSessionId.value;
      accountCaptchaImg.value = res.captcha_image || "";
      accountVcodeStr.value = res.vcode_str || "";
      accountCaptchaCode.value = "";
    } else {
      smsSessionId.value = res.session_id || smsSessionId.value;
      smsCaptchaImg.value = res.captcha_image || "";
      smsVcodeStr.value = res.vcode_str || "";
      smsVcodeSign.value = res.vcode_sign || "";
      smsCaptchaCode.value = "";
    }
    errorMsg.value = res.message || "请输入图形验证码";
    return;
  }
  if (res.status === "need_verify") {
    if (mode === "sms") {
      tab.value = "account";
    }
    accountSessionId.value = res.session_id || accountSessionId.value;
    verifyPhone.value = res.phone || "";
    verifyEmail.value = res.email || "";
    verifyType.value = res.phone ? "mobile" : res.email ? "email" : "mobile";
    verifyHint.value = res.message || "为保障账号安全，请完成身份验证";
    verifyCodeInput.value = "";
    verifyStep.value = true;
    errorMsg.value = "";
    return;
  }
  errorMsg.value = res.message || "登录未成功，请重试";
}

async function submitPasswordLogin() {
  if (
    busy.value ||
    store.backend.state !== "ready" ||
    !username.value.trim() ||
    !password.value
  ) {
    return;
  }
  if (accountCaptchaImg.value && !accountCaptchaCode.value.trim()) {
    errorMsg.value = "请输入图形验证码";
    return;
  }
  errorMsg.value = "";
  accountDropdownOpen.value = false;
  busy.value = true;
  try {
    const res = await call("auth:password", {
      session_id: accountSessionId.value || undefined,
      username: username.value.trim(),
      password: password.value,
      verify_code: accountCaptchaCode.value.trim() || undefined,
      vcode_str: accountVcodeStr.value || undefined,
    });
    applyNativeLoginOutcome(res, "account");
  } catch (e) {
    errorMsg.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}

async function refreshCaptcha(mode: "account" | "sms") {
  const sid = mode === "account" ? accountSessionId.value : smsSessionId.value;
  if (!sid || refreshingCaptcha.value) return;
  refreshingCaptcha.value = true;
  errorMsg.value = "";
  try {
    const res = await call("auth:captcha-refresh", { session_id: sid });
    if (mode === "account") {
      accountSessionId.value = res.session_id;
      accountCaptchaImg.value = res.captcha_image;
      accountVcodeStr.value = res.vcode_str;
      accountCaptchaCode.value = "";
    } else {
      smsSessionId.value = res.session_id;
      smsCaptchaImg.value = res.captcha_image;
      smsVcodeStr.value = res.vcode_str;
      smsVcodeSign.value = res.vcode_sign || "";
      smsCaptchaCode.value = "";
    }
  } catch (e) {
    errorMsg.value = (e as Error).message;
  } finally {
    refreshingCaptcha.value = false;
  }
}

async function sendSecondaryVerifyCode() {
  if (
    !accountSessionId.value ||
    sendingCode.value ||
    verifyCountdown.value > 0
  ) {
    return;
  }
  sendingCode.value = true;
  errorMsg.value = "";
  try {
    const res = await call("auth:verify-send", {
      session_id: accountSessionId.value,
      verify_type: verifyType.value,
    });
    startVerifyCountdown(60);
    if (res.message) message.success(res.message);
  } catch (e) {
    errorMsg.value = (e as Error).message;
  } finally {
    sendingCode.value = false;
  }
}

async function submitSecondaryVerify() {
  if (
    busy.value ||
    !accountSessionId.value ||
    !verifyCodeInput.value.trim() ||
    store.backend.state !== "ready"
  ) {
    return;
  }
  busy.value = true;
  errorMsg.value = "";
  try {
    const res = await call("auth:verify-submit", {
      session_id: accountSessionId.value,
      verify_type: verifyType.value,
      code: verifyCodeInput.value.trim(),
    });
    applyNativeLoginOutcome(res, "account");
  } catch (e) {
    errorMsg.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}

function exitVerifyStep() {
  verifyStep.value = false;
  verifyCodeInput.value = "";
  errorMsg.value = "";
}

async function sendSmsCode() {
  if (
    sendingCode.value ||
    smsCountdown.value > 0 ||
    store.backend.state !== "ready"
  ) {
    return;
  }
  const phone = smsPhone.value.trim();
  if (!phone) {
    errorMsg.value = "请输入手机号";
    return;
  }
  if (smsCountryCode.value === "0086" && !/^1\d{10}$/.test(phone)) {
    errorMsg.value = "请输入正确的 11 位手机号";
    return;
  }
  if (smsCaptchaImg.value && !smsCaptchaCode.value.trim()) {
    errorMsg.value = "请先输入图形验证码";
    return;
  }
  sendingCode.value = true;
  errorMsg.value = "";
  try {
    const res = await call("auth:sms-send", {
      session_id: smsSessionId.value || undefined,
      phone,
      country_code: smsCountryCode.value,
      verify_code: smsCaptchaCode.value.trim() || undefined,
      vcode_str: smsVcodeStr.value || undefined,
      vcode_sign: smsVcodeSign.value || undefined,
    });
    smsSessionId.value = res.session_id || smsSessionId.value;
    if (res.status === "need_captcha") {
      smsCaptchaImg.value = res.captcha_image || "";
      smsVcodeStr.value = res.vcode_str || "";
      smsVcodeSign.value = res.vcode_sign || "";
      smsCaptchaCode.value = "";
      errorMsg.value = res.message || "请输入图形验证码后继续获取短信";
      return;
    }
    smsCaptchaImg.value = "";
    smsCaptchaCode.value = "";
    smsVcodeStr.value = "";
    smsVcodeSign.value = "";
    startSmsCountdown(60);
    if (res.message) message.success(res.message);
  } catch (e) {
    errorMsg.value = (e as Error).message;
  } finally {
    sendingCode.value = false;
  }
}

async function submitSmsLogin() {
  if (
    busy.value ||
    store.backend.state !== "ready" ||
    !smsPhone.value.trim() ||
    !smsCode.value.trim()
  ) {
    return;
  }
  if (smsCaptchaImg.value && !smsCaptchaCode.value.trim()) {
    errorMsg.value = "请输入图形验证码";
    return;
  }
  errorMsg.value = "";
  busy.value = true;
  try {
    const res = await call("auth:sms-login", {
      session_id: smsSessionId.value || undefined,
      phone: smsPhone.value.trim(),
      country_code: smsCountryCode.value,
      dynamic_pass: smsCode.value.trim(),
      verify_code: smsCaptchaCode.value.trim() || undefined,
      vcode_str: smsVcodeStr.value || undefined,
    });
    applyNativeLoginOutcome(res, "sms");
  } catch (e) {
    errorMsg.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}

async function cookieLogin() {
  if (busy.value || !cookies.value.trim() || store.backend.state !== "ready") {
    return;
  }
  busy.value = true;
  errorMsg.value = "";
  try {
    store.user = await call("auth:cookie", { cookies: cookies.value });
    cookies.value = "";
    store.loginOpen = false;
  } catch (e) {
    errorMsg.value = (e as Error).message;
  } finally {
    busy.value = false;
  }
}

async function generateQr() {
  stopQrPolling();
  const epoch = generation;
  qr.value = "";
  qrOverlayState.value = "";
  qrOverlayMessage.value = "";
  errorMsg.value = "";
  busy.value = true;
  try {
    const result = await call("auth:qr");
    if (epoch !== generation) return;
    qr.value = result.image_base64.startsWith("data:")
      ? result.image_base64
      : `data:image/png;base64,${result.image_base64}`;
    qrSign.value = result.sign;
    qrTimer = setInterval(async () => {
      if (polling) return;
      polling = true;
      try {
        const res = await call("auth:qr-status", { sign: qrSign.value });
        if (epoch !== generation) return;
        if (res.status === "success") {
          stopQrPolling();
          store.user = res.user ?? null;
          store.loginOpen = false;
        } else if (res.status === "scanned") {
          qrOverlayState.value = "scanned";
        } else if (res.status === "canceled") {
          stopQrPolling();
          qrOverlayState.value = "canceled";
        } else if (res.status === "expired") {
          stopQrPolling();
          qrOverlayState.value = res.message?.includes("取消")
            ? "canceled"
            : "expired";
          qrOverlayMessage.value = res.message || "";
        } else if (res.status === "failed") {
          stopQrPolling();
          qrOverlayState.value = "failed";
          qrOverlayMessage.value = res.message || "";
        }
      } catch (e) {
        if (epoch !== generation) return;
        stopQrPolling();
        qrOverlayState.value = "failed";
        qrOverlayMessage.value = (e as Error).message;
      } finally {
        polling = false;
      }
    }, 2000);
  } catch (e) {
    if (epoch === generation) {
      qrOverlayState.value = "failed";
      qrOverlayMessage.value = (e as Error).message;
    }
  } finally {
    if (epoch === generation) busy.value = false;
  }
}

function switchTab(next: LoginTab) {
  if (tab.value === next) return;
  tab.value = next;
}

function handleDocumentMouseDown(e: MouseEvent) {
  const target = e.target as Node | null;
  if (
    accountDropdownOpen.value &&
    accountBoxRef.value &&
    target &&
    !accountBoxRef.value.contains(target)
  ) {
    accountDropdownOpen.value = false;
  }
  if (
    countryDropdownOpen.value &&
    countryBoxRef.value &&
    target &&
    !countryBoxRef.value.contains(target)
  ) {
    countryDropdownOpen.value = false;
  }
}

watch(
  () => store.loginOpen,
  (open) => {
    stopQrPolling();
    busy.value = false;
    if (open) {
      errorMsg.value = "";
      void loadInitialMetadata();
      if (tab.value === "qr") void generateQr();
    } else {
      clearCountdowns();
      resetSensitiveFields();
    }
  },
);

watch(tab, (next) => {
  stopQrPolling();
  busy.value = false;
  errorMsg.value = "";
  accountDropdownOpen.value = false;
  countryDropdownOpen.value = false;
  if (store.loginOpen && next === "qr") {
    void generateQr();
  }
});

onMounted(() => {
  document.addEventListener("mousedown", handleDocumentMouseDown);
});

onUnmounted(() => {
  stopQrPolling();
  clearCountdowns();
  document.removeEventListener("mousedown", handleDocumentMouseDown);
});
</script>

<template>
  <a-modal
    v-model:open="store.loginOpen"
    :footer="null"
    :width="543"
    :destroy-on-close="true"
    centered
    class="login-modal"
  >
    <div class="login-panel">
      <h2 v-if="panelTitle" class="login-heading">{{ panelTitle }}</h2>
      <h2 v-else class="login-qr-heading">
        请使用 <span>百度网盘App</span> 扫码登录
      </h2>

      <div class="login-method-content">
        <!-- 1. 账号密码登录 & 原生二次安全验证 -->
        <template v-if="tab === 'account'">
          <form
            v-if="!verifyStep"
            class="login-form-column"
            @submit.prevent="submitPasswordLogin"
          >
            <div ref="accountBoxRef" class="login-field-wrap">
              <input
                v-model="username"
                type="text"
                class="login-input"
                placeholder="手机号/邮箱/用户名"
                autocomplete="username"
                aria-label="手机号、邮箱或用户名"
                @focus="accountDropdownOpen = savedUsernames.length > 0"
                @input="onAccountUsernameInput"
              />
              <div class="login-input-actions">
                <button
                  v-if="username"
                  type="button"
                  class="login-clear-btn"
                  title="清除账号"
                  aria-label="清除账号"
                  @click="clearAccount"
                />
                <button
                  v-if="savedUsernames.length > 0"
                  type="button"
                  class="login-dropdown-toggle"
                  :class="{ open: accountDropdownOpen }"
                  title="已保存账号"
                  aria-label="展开已保存账号"
                  @click="accountDropdownOpen = !accountDropdownOpen"
                >
                  <i class="login-caret" />
                </button>
              </div>
              <ul
                v-if="accountDropdownOpen && savedUsernames.length > 0"
                class="login-account-dropdown"
                role="listbox"
              >
                <li
                  v-for="item in savedUsernames"
                  :key="item"
                  class="login-account-option"
                  role="option"
                  @click="selectSavedUsername(item)"
                >
                  <span class="login-account-text">{{ item }}</span>
                  <button
                    type="button"
                    class="login-delete-account-btn"
                    title="清除账号"
                    aria-label="从历史记录移除此账号"
                    @click.stop="removeSavedUsername(item)"
                  />
                </li>
              </ul>
            </div>

            <div class="login-field-wrap">
              <input
                v-model="password"
                type="password"
                class="login-input"
                placeholder="请输入密码"
                autocomplete="current-password"
                aria-label="密码"
                @input="errorMsg = ''"
                @keydown="checkCapsLock"
                @keyup="checkCapsLock"
                @blur="capsLockOn = false"
              />
              <div v-if="password" class="login-input-actions">
                <button
                  type="button"
                  class="login-clear-btn"
                  title="清除密码"
                  aria-label="清除密码"
                  @click="
                    password = '';
                    errorMsg = '';
                  "
                />
              </div>
              <div v-if="capsLockOn" class="login-capslock-tip" role="status">
                大写锁定已打开
              </div>
            </div>

            <div v-if="accountCaptchaImg" class="login-captcha-row">
              <div class="login-field-wrap captcha-input-wrap">
                <input
                  v-model="accountCaptchaCode"
                  type="text"
                  class="login-input"
                  placeholder="验证码"
                  maxlength="8"
                  autocomplete="off"
                  aria-label="图形验证码"
                  @input="errorMsg = ''"
                />
                <div v-if="accountCaptchaCode" class="login-input-actions">
                  <button
                    type="button"
                    class="login-clear-btn"
                    title="清除验证码"
                    aria-label="清除验证码"
                    @click="accountCaptchaCode = ''"
                  />
                </div>
              </div>
              <button
                type="button"
                class="login-captcha-img-btn"
                title="点击换一张"
                :disabled="refreshingCaptcha"
                @click="refreshCaptcha('account')"
              >
                <img :src="accountCaptchaImg" alt="图形验证码" />
              </button>
              <button
                type="button"
                class="login-link-btn"
                :disabled="refreshingCaptcha"
                @click="refreshCaptcha('account')"
              >
                换一张
              </button>
            </div>

            <div v-if="displayError" class="login-error-row" role="alert">
              <img
                :src="errorTip1x"
                :srcset="`${errorTip1x} 1x, ${errorTip2x} 2x`"
                width="16"
                height="16"
                alt=""
              />
              <span>{{ displayError }}</span>
            </div>

            <button
              type="submit"
              class="login-submit-btn"
              :disabled="
                busy ||
                !username.trim() ||
                !password ||
                (Boolean(accountCaptchaImg) && !accountCaptchaCode.trim()) ||
                store.backend.state !== 'ready'
              "
            >
              {{ busy ? "登录中..." : "登录" }}
            </button>
          </form>

          <!-- 原生二次安全验证（手机/邮箱验证码） -->
          <form
            v-else
            class="login-form-column"
            @submit.prevent="submitSecondaryVerify"
          >
            <p class="login-verify-desc">{{ verifyHint }}</p>

            <div
              v-if="verifyPhone && verifyEmail"
              class="login-verify-switcher"
              role="radiogroup"
              aria-label="验证方式"
            >
              <button
                type="button"
                :class="{ active: verifyType === 'mobile' }"
                @click="verifyType = 'mobile'"
              >
                手机 {{ verifyPhone }}
              </button>
              <button
                type="button"
                :class="{ active: verifyType === 'email' }"
                @click="verifyType = 'email'"
              >
                邮箱 {{ verifyEmail }}
              </button>
            </div>
            <div
              v-else-if="verifyPhone || verifyEmail"
              class="login-verify-target"
            >
              {{
                verifyType === "mobile"
                  ? `绑定手机：${verifyPhone}`
                  : `绑定邮箱：${verifyEmail}`
              }}
            </div>

            <div class="login-field-wrap inline-action-wrap">
              <input
                v-model="verifyCodeInput"
                type="text"
                inputmode="numeric"
                class="login-input with-inline-action"
                placeholder="验证码"
                maxlength="8"
                autocomplete="one-time-code"
                aria-label="安全验证码"
                @input="errorMsg = ''"
              />
              <div class="login-inline-tail">
                <button
                  v-if="verifyCodeInput"
                  type="button"
                  class="login-clear-btn"
                  title="清除验证码"
                  aria-label="清除验证码"
                  @click="verifyCodeInput = ''"
                />
                <span class="login-inline-divider" />
                <button
                  type="button"
                  class="login-inline-action"
                  :disabled="sendingCode || verifyCountdown > 0"
                  @click="sendSecondaryVerifyCode"
                >
                  {{
                    verifyCountdown > 0
                      ? `${verifyCountdown}s后重发`
                      : "获取验证码"
                  }}
                </button>
              </div>
            </div>

            <div v-if="displayError" class="login-error-row" role="alert">
              <img
                :src="errorTip1x"
                :srcset="`${errorTip1x} 1x, ${errorTip2x} 2x`"
                width="16"
                height="16"
                alt=""
              />
              <span>{{ displayError }}</span>
            </div>

            <button
              type="submit"
              class="login-submit-btn"
              :disabled="
                busy ||
                !verifyCodeInput.trim() ||
                store.backend.state !== 'ready'
              "
            >
              {{ busy ? "验证中..." : "确定" }}
            </button>

            <button
              type="button"
              class="login-back-link"
              @click="exitVerifyStep"
            >
              返回账号登录
            </button>
          </form>
        </template>

        <!-- 2. 手机号短信验证码登录 -->
        <template v-else-if="tab === 'sms'">
          <form class="login-form-column" @submit.prevent="submitSmsLogin">
            <div ref="countryBoxRef" class="login-field-wrap phone-field-wrap">
              <button
                type="button"
                class="login-country-trigger"
                :class="{ open: countryDropdownOpen }"
                aria-label="选择国家或地区代码"
                @click="countryDropdownOpen = !countryDropdownOpen"
              >
                <span>{{ currentCountryDisplay }}</span>
                <i class="login-caret" />
              </button>
              <span class="login-inline-divider" />
              <input
                v-model="smsPhone"
                type="tel"
                inputmode="numeric"
                class="login-input phone-input"
                placeholder="请输入手机号"
                :maxlength="smsCountryCode === '0086' ? 11 : 20"
                autocomplete="tel"
                aria-label="手机号"
                @input="onSmsPhoneInput"
              />
              <div v-if="smsPhone" class="login-input-actions">
                <button
                  type="button"
                  class="login-clear-btn"
                  title="清除手机号"
                  aria-label="清除手机号"
                  @click="
                    smsPhone = '';
                    errorMsg = '';
                  "
                />
              </div>
              <ul
                v-if="countryDropdownOpen"
                class="login-country-dropdown"
                role="listbox"
              >
                <li
                  v-for="item in countryCodes"
                  :key="item.code"
                  class="login-country-option"
                  :class="{ selected: item.code === smsCountryCode }"
                  role="option"
                  @click="selectCountry(item.code)"
                >
                  <span>{{ item.name }}</span>
                  <em>{{ item.display }}</em>
                </li>
              </ul>
            </div>

            <div v-if="smsCaptchaImg" class="login-captcha-row">
              <div class="login-field-wrap captcha-input-wrap">
                <input
                  v-model="smsCaptchaCode"
                  type="text"
                  class="login-input"
                  placeholder="验证码"
                  maxlength="8"
                  autocomplete="off"
                  aria-label="图形验证码"
                  @input="errorMsg = ''"
                />
                <div v-if="smsCaptchaCode" class="login-input-actions">
                  <button
                    type="button"
                    class="login-clear-btn"
                    title="清除验证码"
                    aria-label="清除验证码"
                    @click="smsCaptchaCode = ''"
                  />
                </div>
              </div>
              <button
                type="button"
                class="login-captcha-img-btn"
                title="点击换一张"
                :disabled="refreshingCaptcha"
                @click="refreshCaptcha('sms')"
              >
                <img :src="smsCaptchaImg" alt="图形验证码" />
              </button>
              <button
                type="button"
                class="login-link-btn"
                :disabled="refreshingCaptcha"
                @click="refreshCaptcha('sms')"
              >
                换一张
              </button>
            </div>

            <div class="login-field-wrap inline-action-wrap">
              <input
                v-model="smsCode"
                type="text"
                inputmode="numeric"
                class="login-input with-inline-action"
                placeholder="验证码"
                maxlength="8"
                autocomplete="one-time-code"
                aria-label="短信验证码"
                @input="errorMsg = ''"
              />
              <div class="login-inline-tail">
                <button
                  v-if="smsCode"
                  type="button"
                  class="login-clear-btn"
                  title="清除验证码"
                  aria-label="清除验证码"
                  @click="smsCode = ''"
                />
                <span class="login-inline-divider" />
                <button
                  type="button"
                  class="login-inline-action"
                  :disabled="
                    sendingCode ||
                    smsCountdown > 0 ||
                    !smsPhone.trim() ||
                    store.backend.state !== 'ready'
                  "
                  @click="sendSmsCode"
                >
                  {{
                    smsCountdown > 0 ? `${smsCountdown}s后重发` : "获取验证码"
                  }}
                </button>
              </div>
            </div>

            <div v-if="displayError" class="login-error-row" role="alert">
              <img
                :src="errorTip1x"
                :srcset="`${errorTip1x} 1x, ${errorTip2x} 2x`"
                width="16"
                height="16"
                alt=""
              />
              <span>{{ displayError }}</span>
            </div>

            <button
              type="submit"
              class="login-submit-btn"
              :disabled="
                busy ||
                !smsPhone.trim() ||
                !smsCode.trim() ||
                store.backend.state !== 'ready'
              "
            >
              {{ busy ? "登录中..." : "登录" }}
            </button>

            <p class="login-sms-note">未注册将自动创建百度账号</p>
          </form>
        </template>

        <!-- 3. 扫码登录 -->
        <template v-else-if="tab === 'qr'">
          <div class="login-qr-stage">
            <div class="login-qr-frame">
              <img
                v-if="qr"
                :src="qr"
                class="login-qr-img"
                alt="百度网盘登录二维码"
              />
              <div v-else-if="busy" class="login-qr-loading">
                <a-spin :spinning="true" />
              </div>

              <div
                v-if="qrOverlayState === 'scanned'"
                class="login-qr-mask"
                role="status"
              >
                <img
                  :src="scanSuccess1x"
                  :srcset="`${scanSuccess1x} 1x, ${scanSuccess2x} 2x`"
                  width="46"
                  height="46"
                  alt=""
                />
                <strong>扫描成功</strong>
                <span>请在手机端确认登录</span>
              </div>

              <div
                v-else-if="qrOverlayState"
                class="login-qr-mask"
                role="status"
              >
                <button
                  type="button"
                  class="login-qr-reload-btn"
                  title="刷新二维码"
                  aria-label="刷新二维码"
                  :disabled="busy"
                  @click="generateQr"
                />
                <strong>{{ qrOverlayTitle }}</strong>
                <span v-if="qrOverlaySub">{{ qrOverlaySub }}</span>
              </div>
            </div>

            <img
              :src="qrGuideImg"
              class="login-qr-guide"
              width="160"
              height="152"
              alt=""
            />
          </div>

          <div
            v-if="backendNotReadyMessage || qrOverlayMessage"
            class="login-error-row qr-error-row"
            role="alert"
          >
            <img
              :src="errorTip1x"
              :srcset="`${errorTip1x} 1x, ${errorTip2x} 2x`"
              width="16"
              height="16"
              alt=""
            />
            <span>{{ backendNotReadyMessage || qrOverlayMessage }}</span>
          </div>
        </template>

        <!-- 4. Cookie 登录（第三方客户端扩展） -->
        <template v-else>
          <form class="login-form-column" @submit.prevent="cookieLogin">
            <p class="login-cookie-desc">
              粘贴已登录的百度网盘 Cookie（需包含 BDUSS）
            </p>
            <textarea
              v-model="cookies"
              class="login-cookie-textarea"
              rows="4"
              placeholder="BDUSS=…; STOKEN=…"
              autocomplete="off"
              aria-label="百度网盘 Cookie"
              @input="errorMsg = ''"
            />

            <div v-if="displayError" class="login-error-row" role="alert">
              <img
                :src="errorTip1x"
                :srcset="`${errorTip1x} 1x, ${errorTip2x} 2x`"
                width="16"
                height="16"
                alt=""
              />
              <span>{{ displayError }}</span>
            </div>

            <button
              type="submit"
              class="login-submit-btn"
              :disabled="
                busy || !cookies.trim() || store.backend.state !== 'ready'
              "
            >
              {{ busy ? "登录中..." : "登录" }}
            </button>
          </form>
        </template>
      </div>

      <nav class="login-methods" aria-label="登录方式">
        <button
          type="button"
          :class="{ active: tab === 'account' }"
          :aria-pressed="tab === 'account'"
          @click="switchTab('account')"
        >
          <img
            :src="accountIcon1x"
            :srcset="`${accountIcon1x} 1x, ${accountIcon2x} 2x`"
            width="20"
            height="20"
            alt=""
          />账号登录
        </button>
        <button
          type="button"
          :class="{ active: tab === 'sms' }"
          :aria-pressed="tab === 'sms'"
          @click="switchTab('sms')"
        >
          <img
            :src="phoneIcon1x"
            :srcset="`${phoneIcon1x} 1x, ${phoneIcon2x} 2x`"
            width="20"
            height="20"
            alt=""
          />短信登录
        </button>
        <button
          type="button"
          :class="{ active: tab === 'qr' }"
          :aria-pressed="tab === 'qr'"
          @click="switchTab('qr')"
        >
          <img
            :src="qrcodeIcon1x"
            :srcset="`${qrcodeIcon1x} 1x, ${qrcodeIcon2x} 2x`"
            width="20"
            height="20"
            alt=""
          />扫码登录
        </button>
        <button
          type="button"
          :class="{ active: tab === 'cookie' }"
          :aria-pressed="tab === 'cookie'"
          @click="switchTab('cookie')"
        >
          Cookie 登录
        </button>
      </nav>
      <p class="login-footnote">网盘桌面 · 第三方客户端</p>
    </div>
  </a-modal>
</template>
