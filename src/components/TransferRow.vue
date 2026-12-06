<script setup lang="ts">
import {
  ACTIVE_SPEED_STATUSES,
  bytes,
  done,
  progress,
  taskName,
} from "../api";
import type { Task, TaskAction } from "../types";
import Icon from "./Icon.vue";
import FileIcon from "./FileIcon.vue";

const props = defineProps<{
  task: Task;
  taskKey: string;
  selected: boolean;
  busy: boolean;
  batchBusy: boolean;
  anyBusy: boolean;
  completed: boolean;
  showProgressColumn: boolean;
}>();

const emit = defineEmits<{
  select: [task: Task];
  action: [task: Task, action: TaskAction];
  openDirectory: [task: Task];
  remove: [task: Task];
}>();

const statusNames: Record<string, string> = {
  pending: "等待中",
  downloading: "下载中",
  uploading: "上传中",
  paused: "已暂停",
  failed: "失败",
  completed: "已完成",
  rapid_upload_success: "秒传完成",
  checking_rapid: "正在校验",
  encrypting: "处理中",
  decrypting: "处理中",
  skipped: "已跳过",
  scanning: "正在扫描",
  cancelled: "已取消",
};

const transferring = (t: Task) => ACTIVE_SPEED_STATUSES.includes(t.status);
const transferred = (t: Task) =>
  (t.kind === "download" ? t.downloaded_size : t.uploaded_size) || 0;

function remaining(t: Task) {
  if (
    !transferring(t) ||
    !Number.isFinite(t.speed) ||
    t.speed <= 0 ||
    !t.total_size
  )
    return "—";
  const seconds = Math.ceil(
    Math.max(0, t.total_size - transferred(t)) / t.speed,
  );
  return [
    Math.floor(seconds / 3600),
    Math.floor(seconds / 60) % 60,
    seconds % 60,
  ]
    .map((n) => String(n).padStart(2, "0"))
    .join(":");
}

function completionTime(t: Task) {
  if (!t.completed_at) return "—";
  const date = new Date(t.completed_at * 1000);
  if (Number.isNaN(date.getTime())) return "—";
  const today = new Date();
  if (date.toDateString() === today.toDateString())
    return date.toLocaleTimeString("zh-CN", { hour12: false });
  return `${date.getFullYear() === today.getFullYear() ? "" : date.getFullYear() + "年"}${date.getMonth() + 1}月${date.getDate()}日`;
}
</script>
<template>
  <div
    class="task-row"
    :class="{ selected: props.selected }"
    :data-task="props.taskKey"
    @click="emit('select', props.task)"
  >
    <div class="task-info">
      <a-checkbox
        class="task-checkbox"
        :checked="props.selected"
        :aria-label="'选择 ' + taskName(props.task)"
        @click.stop
        @change="emit('select', props.task)"
      />
      <span class="task-file-icon"
        ><FileIcon
          :name="taskName(props.task)"
          :folder="props.task.folder"
          :size="32"
      /></span>
      <strong :title="props.task.remote_path">{{
        taskName(props.task)
      }}</strong>
      <div class="task-actions" @click.stop>
        <a-button
          v-if="!done(props.task)"
          type="text"
          :loading="props.busy"
          :disabled="props.batchBusy"
          :title="
            props.task.status === 'failed'
              ? '重试'
              : props.task.status === 'paused'
                ? '继续'
                : '暂停'
          "
          @click="
            emit(
              'action',
              props.task,
              ['paused', 'failed'].includes(props.task.status)
                ? 'resume'
                : 'pause',
            )
          "
          ><Icon
            :name="
              ['paused', 'failed'].includes(props.task.status)
                ? 'row-play'
                : 'row-pause'
            "
            :size="32"
        /></a-button>
        <a-button
          v-if="props.task.kind === 'download' || done(props.task)"
          type="text"
          title="查看所在位置"
          aria-label="查看所在位置"
          data-action="open-directory"
          :disabled="
            props.task.kind === 'upload'
              ? !props.task.remote_path
              : !props.task.local_path
          "
          @click="emit('openDirectory', props.task)"
          ><Icon name="row-location" :size="32"
        /></a-button>
        <a-button
          type="text"
          :title="done(props.task) ? '清除记录' : '删除任务'"
          :aria-label="done(props.task) ? '清除记录' : '删除任务'"
          :disabled="props.batchBusy || props.anyBusy"
          @click="emit('remove', props.task)"
        >
          <Icon name="trash" :size="16" />
        </a-button>
      </div>
    </div>
    <span class="task-size"
      ><template v-if="!props.completed"
        >{{ bytes(transferred(props.task), 2) }}/</template
      >{{ bytes(props.task.total_size, 2) }}</span
    >
    <div v-if="props.showProgressColumn" class="task-progress-cell">
      <span
        :class="{
          'error-text': props.task.status === 'failed',
          'task-speed': transferring(props.task),
        }"
        >{{
          transferring(props.task)
            ? bytes(props.task.speed, 2) + "/s"
            : statusNames[props.task.status] || props.task.status
        }}</span
      >
      <a-progress
        v-if="!done(props.task)"
        :percent="progress(props.task)"
        :show-info="false"
        :stroke-width="3"
        :stroke-color="
          transferring(props.task)
            ? { '0%': '#ffe8b0', '100%': '#ffb4bf' }
            : undefined
        "
        :status="props.task.status === 'failed' ? 'exception' : 'normal'"
      />
      <div v-if="transferring(props.task)" class="task-remaining">
        剩余时间: {{ remaining(props.task) }}
      </div>
      <p
        v-if="props.task.failure_reason || props.task.error"
        class="error-text task-error"
        :title="props.task.failure_reason || props.task.error"
      >
        {{ props.task.failure_reason || props.task.error }}
      </p>
    </div>
    <span
      v-if="props.completed"
      class="task-time"
      :title="
        props.task.completed_at
          ? new Date(props.task.completed_at * 1000).toLocaleString('zh-CN')
          : ''
      "
      >{{
        props.completed
          ? completionTime(props.task)
          : transferring(props.task)
            ? bytes(props.task.speed) + "/s"
            : "—"
      }}</span
    >
  </div>
</template>
