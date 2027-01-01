<script setup lang="ts">
import { countTransferRoots } from "./utils/transferTasks";
import { computed, ref, onMounted, onUnmounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { message, Modal } from "ant-design-vue";
import { useDisk } from "./store";
import HeaderCapacity from "./components/HeaderCapacity.vue";
import { call } from "./api";
import menuExitIcon from "./assets/official/controls/main-menu-exit.svg";
import menuSettingsIcon from "./assets/official/controls/settings.png";
import CaptionControls from "./components/CaptionControls.vue";
import Icon from "./components/Icon.vue";
import ShareDialog from "./components/ShareDialog.vue";
import Login from "./components/Login.vue";
import GlobalSearch from "./components/GlobalSearch.vue";
const store = useDisk(),
  route = useRoute(),
  router = useRouter();
const floating = computed(() => route.path === "/float");
const auxiliary = computed(() => floating.value || route.path === "/settings");
let unsubscribe: (() => void) | undefined;
const avatar = ref("");
watch(() => store.user?.uid, () => {
  store.batchPaths = [];
  store.requestedTab = undefined;
});
watch(
  () => auxiliary.value ? undefined : store.user?.uid,
  async (uid, _, onCleanup) => {
    avatar.value = "";
    if (uid == null) return;
    let active = true;
    onCleanup(() => { active = false; });
    const image = await call("auth:avatar").catch(() => "");
    if (active) avatar.value = image;
  },
  { immediate: true },
);
function viewShares() {
  store.batchPaths = [];
  store.requestedTab = "shares";
  void router.push("/files");
}
const connectionLabel = computed(() => {
  const { state, connection } = store.backend;
  if (state === "failed") return "连接失败";
  if (state !== "ready") return "正在连接";
  if (connection === "polling") return "正在重连";
  if (connection === "suspended") return "等待唤醒";
  return "";
});
const restarting = ref(false);
async function restartBackend() {
  restarting.value = true;
  try {
    await call("backend:restart");
  } catch (error) {
    message.error((error as Error).message);
  } finally {
    restarting.value = false;
  }
}
async function logout() {
  Modal.confirm({
    title: "退出当前账号？",
    content: "传输将暂停，本客户端保存的账号登录信息将被清除。",
    okText: "退出账号",
    cancelText: "取消",
    onOk: async () => {
      try {
        await call("auth:logout");
      } catch (error) {
        message.error(`退出账号失败：${(error as Error).message}`);
      }
    },
  });
}
onMounted(async () => {
  unsubscribe = window.desktop?.on(async (event) => {
    if (event.type === "navigate" && !auxiliary.value) {
      if (event.route === "/settings") await call("settings:open");
      else if (event.route === "/recycle") {
        store.requestedTab = "recycle";
        await router.push("/files");
      } else if (event.route === "/login") store.loginOpen = true;
      else router.push(event.route);
    }
    if (event.type === "settings") store.settings = event.settings;
    if (event.type === "floating-upload" && !auxiliary.value) {
      if (!store.user) {
        store.loginOpen = true;
        return;
      }
      try {
        const added = await call("upload:choose", { dir: "/", folder: false });
        if (added?.length) {
          await store.refreshTasks();
          router.push("/transfers");
        }
      } catch (error) {
        message.error((error as Error).message);
      }
    }
    if (event.type === "tasks") store.acceptTasks(event.tasks);
    if (event.type === "tasks-changed") store.refreshTasks().catch(() => {});
    if (event.type === "backend") {
      const previous = store.backend.state;
      store.backend = event.status;
      if (event.status.state === "ready" && previous !== "ready")
        await store.refreshUser();
    }
    if (event.type === "logged-in") {
      store.user = event.user;
      store.loginOpen = false;
      if (!auxiliary.value) {
        router.push("/files");
        message.success("登录成功");
      }
    }
    if (event.type === "logged-out") {
      store.user = null;
      store.acceptTasks([]);
    }
    if (event.type === "login-error") message.error(event.message);
    if (event.type === "recovery-error" && !floating.value)
      message.error(event.message);
  });
  try {
    await store.initialize();
  } catch (e) {
    message.error((e as Error).message);
  }
});
onUnmounted(() => unsubscribe?.());
</script>
<template>
  <a-config-provider
    :theme="{
      token: {
        colorPrimary: '#258aff',
        borderRadius: 6,
        fontFamily: 'Microsoft YaHei UI, Microsoft YaHei, sans-serif',
        fontSize: 13,
      },
    }"
  >
    <router-view v-if="auxiliary" />
    <div v-else class="desktop-shell">
      <header class="titlebar">
        <span class="product-name">
          <Icon name="cloud" :size="16" />首页
        </span>
        <div class="title-spacer" />
        <a-dropdown
          v-if="store.user"
          placement="bottomRight"
          :trigger="['click']"
          ><button
            class="avatar"
            :title="store.user.nickname || store.user.username"
          >
            <img v-if="avatar" :src="avatar" alt="" @error="avatar = ''" />
            <Icon v-else name="user" /></button
          ><template #overlay
            ><a-menu
              ><a-menu-item disabled>{{
                store.user.nickname || store.user.username
              }}</a-menu-item
              ><a-menu-item @click="logout">退出账号</a-menu-item></a-menu
            ></template
          ></a-dropdown
        >
        <button
          v-else
          class="avatar"
          title="登录账号"
          @click="store.loginOpen = true"
        >
          <Icon name="user" />
        </button>
        <CaptionControls />
      </header>
      <div class="global-header">
        <GlobalSearch />
        <div class="title-spacer" />
        <HeaderCapacity
          v-if="store.user?.total_space"
          :used="store.user.used_space ?? 0"
          :total="store.user.total_space"
        />
        <span
          v-if="connectionLabel"
          class="connection-state"
          :title="store.backend.error || (store.backend.connection === 'polling'
            ? '实时连接中断，正在重连；任务状态通过定时刷新更新'
            : connectionLabel)"
        >
          <i class="status-dot" :class="store.backend.state" />
          {{ connectionLabel }}
        </span>
        <button
          v-if="store.backend.state === 'failed'"
          class="backend-retry"
          :disabled="restarting"
          @click="restartBackend"
        >
          {{ restarting ? "正在恢复…" : "重新连接" }}
        </button>
        <a-dropdown
          :trigger="['click']"
          placement="bottomRight"
          overlay-class-name="main-menu"
        >
          <button class="icon-button" aria-label="主菜单">
            <Icon name="menu" :size="20" />
          </button>
          <template #overlay
            ><a-menu>
              <a-menu-item key="settings" @click="call('settings:open')">
                <img :src="menuSettingsIcon" width="18" height="18" alt="" />设置
              </a-menu-item>
              <a-menu-item key="quit" @click="call('app:quit')">
                <img :src="menuExitIcon" width="18" height="18" alt="" />退出
              </a-menu-item>
            </a-menu></template
          >
        </a-dropdown>
      </div>
      <aside class="rail">
        <router-link to="/files" class="rail-item"
          ><Icon name="home" /><span>首页</span></router-link
        >
        <router-link to="/transfers" class="rail-item"
          ><span class="rail-icon"
            ><Icon name="transfer" /><i
              v-if="store.active.length"
              class="count"
              >{{ countTransferRoots(store.active) }}</i
            ></span
          ><span>传输</span></router-link
        >
        <div class="rail-spacer" />
      </aside>
      <div class="workspace">
        <main class="page-content"><router-view /></main>
      </div>
      <ShareDialog batch v-if="store.batchPaths.length" :paths="store.batchPaths" @close="store.batchPaths = []" @view="viewShares" />
      <Login />
    </div>
  </a-config-provider>
</template>
