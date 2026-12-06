<script setup lang="ts">
import sortCheck from "../assets/official/controls/sort-check.svg";
import { ref, onMounted, onUnmounted, nextTick } from "vue";
type Command = { label: string; action: () => unknown; divider?: boolean; checked?: boolean };
type Item = Command | { label: string; children: Command[]; divider?: boolean; checked?: undefined };
const props = defineProps<{
  x: number;
  y: number;
  items: Item[];
}>();
const emit = defineEmits<{ close: [] }>();
const menu = ref<HTMLElement>();
const submenu = ref<HTMLElement>();
const branch = ref<Command[]>();
const subPosition = ref({ left: "0px", top: "0px" });
let parentButton: HTMLElement | undefined;
async function expand(item: Item, target: HTMLElement, focus = false) {
  if (!("children" in item)) { branch.value = undefined; return; }
  parentButton = target;
  branch.value = item.children;
  await nextTick();
  if (!submenu.value || !menu.value) return;
  const r = menu.value.getBoundingClientRect(), b = target.getBoundingClientRect();
  const { offsetWidth: w, offsetHeight: h } = submenu.value;
  subPosition.value = {left: `${r.right + w < innerWidth - 8 ? r.right : Math.max(8, r.left-w)}px`, top: `${Math.max(8,Math.min(b.top-4,innerHeight-h-8))}px`};
  if (focus) submenu.value.querySelector('button')?.focus();
}
function activate(item: Item, target: HTMLElement) {
  if ("children" in item) { void expand(item, target, true); return; }
  close(); item.action();
}
const position = ref({
  left: "0px",
  top: "0px",
  visibility: "hidden" as "hidden" | "visible",
});
function dismiss(event: Event) {
  if (!menu.value?.contains(event.target as Node) && !submenu.value?.contains(event.target as Node)) emit("close");
}
function close() {
  emit("close");
}
function keyboard(event: KeyboardEvent) {
  const inSub = submenu.value?.contains(event.target as Node);
  if (inSub && ["ArrowLeft", "Escape"].includes(event.key)) {
    event.preventDefault(); branch.value = undefined; parentButton?.focus(); return;
  }
  const buttons = [
    ...(inSub ? submenu.value! : menu.value!).querySelectorAll<HTMLButtonElement>("button"),
  ];
  const current = buttons.indexOf(document.activeElement as HTMLButtonElement);
  if (event.key === "ArrowRight" && !inSub && current >= 0) {
    event.preventDefault(); void expand(props.items[current]!, buttons[current]!, true); return;
  }
  if (event.key === "Escape" || event.key === "Tab") {
    event.preventDefault();
    close();
  } else if (["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) {
    event.preventDefault();
    const index =
      event.key === "Home"
        ? 0
        : event.key === "End"
          ? buttons.length - 1
          : (current + (event.key === "ArrowDown" ? 1 : -1) + buttons.length) %
            buttons.length;
    buttons[index]?.focus();
  }
}
onMounted(async () => {
  await nextTick();
  const element = menu.value;
  if (!element) return;
  const { x, y } = props;
  position.value = {
    left: `${Math.max(8, Math.min(x, innerWidth - element.offsetWidth - 8))}px`,
    top: `${Math.max(8, Math.min(y, innerHeight - element.offsetHeight - 8))}px`,
    visibility: "visible",
  };
  await nextTick();
  if (!menu.value) return;
  element
    .querySelector<HTMLButtonElement>("button")
    ?.focus({ preventScroll: true });
  window.addEventListener("pointerdown", dismiss, true);
  window.addEventListener("scroll", dismiss, true);
  window.addEventListener("blur", close);
  window.addEventListener("resize", close);
});
onUnmounted(() => {
  window.removeEventListener("pointerdown", dismiss, true);
  window.removeEventListener("scroll", dismiss, true);
  window.removeEventListener("blur", close);
  window.removeEventListener("resize", close);
});
</script>
<template>
  <Teleport to="body">
    <div
      ref="menu"
      class="file-context-menu"
      role="menu"
      aria-label="文件操作"
      :data-x="x"
      :data-y="y"
      :style="position"
      @contextmenu.prevent
      @keydown="keyboard"
    >
      <template v-for="item in items" :key="item.label">
        <div v-if="item.divider" role="separator" class="context-separator" />
        <button
          :role="item.checked === undefined ? 'menuitem' : 'menuitemradio'"
          :aria-checked="item.checked"
          :aria-haspopup="'children' in item ? 'menu' : undefined"
          :aria-expanded="'children' in item ? !!branch : undefined"
          @mouseenter="expand(item, $event.currentTarget as HTMLElement)"
          @focus="!('children' in item) && (branch = undefined)"
          @click="activate(item, $event.currentTarget as HTMLElement)"
        >
          {{ item.label }}<span v-if="item.checked" aria-hidden="true" style="float:right">✓</span>
        </button>
      </template>
    </div>
    <div v-if="branch" ref="submenu" class="file-context-menu file-sort-submenu" role="menu" aria-label="排序" :style="subPosition" @contextmenu.prevent @keydown="keyboard">
      <template v-for="item in branch" :key="item.label">
        <div v-if="item.divider" role="separator" class="context-separator" />
        <button role="menuitemradio" :aria-checked="item.checked" @click="activate(item, $event.currentTarget as HTMLElement)">
          {{ item.label }}<img v-if="item.checked" :src="sortCheck" alt="" />
        </button>
      </template>
    </div>
  </Teleport>
</template>

<style scoped>
.file-sort-submenu img { float: right; width: 16px; height: 16px; }
</style>
