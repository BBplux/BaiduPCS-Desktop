<script setup lang="ts">
import { ACTIVE_SPEED_STATUSES, bytes, done, progress, taskName } from "../api";
import type { Task, TaskAction } from "../types";
import Icon from "./Icon.vue";
import FileActionTip from "./FileActionTip.vue";
import FileIcon from "./FileIcon.vue";

import type { TransferEntry } from "../transferEntries";
const props = defineProps<{
  task: TransferEntry;
  taskKey: string;
  selected: boolean;
  busy: boolean;
  batchBusy: boolean;
  anyBusy: boolean;
  completed: boolean;
}>();

const emit = defineEmits<{
  enter: [task: TransferEntry];
  select: [task: Task];
  action: [task: Task, action: TaskAction];
  openFile: [task: TransferEntry];
  openDirectory: [task: Task];
  remove: [task: Task];
}>();

const statusNames: Record<string, string> = {
  pending: "等待中",
  queued: "等待中",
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

const actionLabel = (t: Task) =>
  t.status === "failed" ? "重试" : t.status === "paused" ? "开始" : "暂停";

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

function directory(t: Task) {
  const path = (t.kind === "upload" ? t.remote_path : t.local_path).replace(
    /[\\/]+$/,
    "",
  );
  const slash = Math.max(path.lastIndexOf("/"), path.lastIndexOf("\\"));
  if (slash === 2 && /^[A-Za-z]:/.test(path)) return path.slice(0, 3);
  return path.slice(0, slash) || "/";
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
    @dblclick="task.members && emit('enter', task)"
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
      <strong :title="completed ? taskName(task) : task.remote_path">{{
        taskName(props.task)
      }}</strong>
      <div class="task-actions" @click.stop @dblclick.stop>
        <FileActionTip v-if="!done(task)" :text="actionLabel(task)">
          <a-button
            type="text"
            :loading="busy"
            :disabled="batchBusy"
            :aria-label="actionLabel(task)"
            @click="
              emit(
                'action',
                task,
                ['paused', 'failed'].includes(task.status) ? 'resume' : 'pause',
              )
            "
          >
            <Icon
              :name="
                task.status === 'failed'
                  ? 'row-retry'
                  : task.status === 'paused'
                    ? 'row-play'
                    : 'row-pause'
              "
              :size="32"
            />
          </a-button>
        </FileActionTip>
        <FileActionTip v-if="!completed" text="查看所在位置">
          <a-button
            type="text"
            aria-label="查看所在位置"
            data-action="open-directory"
            :disabled="!task.local_path"
            @click="emit('openDirectory', task)"
            ><Icon name="row-location" :size="32"
          /></a-button>
        </FileActionTip>
        <FileActionTip
          :completed-transfer="completed"
          :text="completed ? '清除记录' : '删除任务'"
        >
          <a-button
            type="text"
            :aria-label="completed ? '清除记录' : '删除任务'"
            :disabled="batchBusy || anyBusy"
            @click="emit('remove', task)"
            ><Icon name="trash" :size="16"
          /></a-button>
        </FileActionTip>
        <FileActionTip v-if="completed" completed-transfer text="打开文件">
          <a-button
            type="text"
            aria-label="打开文件"
            data-action="open-file"
            :disabled="!task.local_path"
            @click="emit('openFile', task)"
            ><Icon name="row-open" :size="32"
          /></a-button>
        </FileActionTip>
      </div>
    </div>
    <FileActionTip
      v-if="completed"
      completed-transfer
      :text="task.kind === 'upload' ? '打开云端上传位置' : '打开本地下载位置'"
    >
      <button class="task-directory" @click.stop="emit('openDirectory', task)">
        {{
          directory(task).split(/[\\/]/).pop() ||
          (task.kind === "upload" ? "全部文件" : directory(task))
        }}
      </button>
    </FileActionTip>
    <span
      class="task-size"
      v-if="completed && task.members && task.remainingCount"
      >已{{ task.kind === "upload" ? "上传" : "下载" }}
      {{ task.members.length }}/{{ task.fileCount }}</span
    >
    <span v-else class="task-size"
      ><template v-if="!props.completed"
        >{{ bytes(transferred(props.task), 2) }}/</template
      >{{ bytes(props.task.total_size, 2) }}</span
    >
    <div
      v-if="!completed"
      class="task-progress-cell"
      @dblclick.stop="
        !batchBusy &&
        !busy &&
        emit(
          'action',
          task,
          ['paused', 'failed'].includes(task.status) ? 'resume' : 'pause',
        )
      "
    >
      <div
        class="task-status-line"
        :title="
          task.status === 'failed'
            ? task.failure_reason || task.error
            : undefined
        "
      >
        <span
          :class="{
            'error-text': props.task.status === 'failed',
            'task-speed': transferring(props.task),
          }"
          >{{
            props.task.status === "failed"
              ? props.task.kind === "download"
                ? "下载失败，请重试"
                : "上传失败，请重试"
              : transferring(props.task)
                ? props.task.speed > 0
                  ? bytes(props.task.speed, 2) + "/s"
                  : "正在请求中..."
                : statusNames[props.task.status] || props.task.status
          }}</span
        >
        <div v-if="task.members && transferring(task)" class="task-remaining">
          剩余数量: {{ task.remainingCount }}
        </div>
        <div
          v-else-if="transferring(props.task) && remaining(props.task) !== '—'"
          class="task-remaining"
        >
          剩余时间: {{ remaining(props.task) }}
        </div>
      </div>
      <a-progress
        v-if="transferring(task) || task.status === 'paused'"
        :percent="progress(props.task)"
        :show-info="false"
        :stroke-width="4"
        :stroke-color="
          task.status === 'failed'
            ? '#ff195f'
            : task.status === 'paused'
              ? '#ccd4df'
              : '#258aff'
        "
        :status="props.task.status === 'failed' ? 'exception' : 'normal'"
      />
    </div>
    <span v-if="props.completed" class="task-time">{{
      completionTime(props.task)
    }}</span>
  </div>
</template>
