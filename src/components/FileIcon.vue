<script setup lang="ts">
import { computed } from "vue";
import { fileIconKind } from "../utils/fileType";
const props = defineProps<{
  name: string;
  folder?: boolean;
  multiple?: boolean;
  folderColor?: "blue" | "yellow";
  size?: number;
}>();
const artwork = import.meta.glob<string>(
  "../assets/official/file-types/*.svg",
  { eager: true, query: "?url", import: "default" },
);
const kind = computed(() => {
  if (props.multiple) return "polymer";
  if (props.folder) return props.folderColor === "blue" ? "folder" : "folder-y";
  return fileIconKind(props.name || "");
});
const source = computed(
  () => artwork[`../assets/official/file-types/ic_${kind.value}.svg`],
);
</script>
<template>
  <span
    class="file-artwork"
    :style="{ width: `${size || 32}px`, height: `${size || 32}px` }"
  >
    <img
      :src="source"
      :data-file-type="kind"
      alt=""
      aria-hidden="true"
      draggable="false"
    />
  </span>
</template>
