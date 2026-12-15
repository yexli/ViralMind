<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue"
import { RefreshCw } from "@lucide/vue"
import EmptyState from "../EmptyState.vue"
import { api, errorMessage } from "../../services/api"
import type { TaskView } from "../../types"
import { TASK_AUTO_REFRESH_MS } from "../../utils/knowledge"
import { formatDateTime } from "../../utils/format"

const tasks = ref<TaskView[]>([])
const loading = ref(false)
const loaded = ref(false)
const error = ref("")
const actionError = ref("")
const actionNotice = ref("")
const actionBusy = ref<string | null>(null)

let refreshTimer: number | null = null
let alive = true

const stateLabels: Record<string, string> = {
  queued: "排队中",
  running: "运行中",
  retry_wait: "等待重试",
  paused: "已暂停",
  succeeded: "已完成",
  failed: "失败",
  cancelled: "已取消",
  superseded: "已替代",
}

const kindLabels: Record<string, string> = {
  analyze: "案例深度分析",
  wiki_merge: "创作经验归纳",
  review: "深度复盘",
  rebuild: "向量索引重建",
}

function stateLabel(state: string): string {
  return stateLabels[state] || state || "未知"
}

function kindLabel(kind: string): string {
  return kindLabels[kind] || kind || "未知"
}

function stateTone(state: string): string {
  if (state === "succeeded") return "green"
  if (state === "failed") return "rose"
  if (state === "running" || state === "retry_wait" || state === "queued") return "amber"
  return "neutral"
}

function isFinalState(state: string): boolean {
  return ["succeeded", "failed", "cancelled", "superseded"].includes(state)
}

function canPause(task: TaskView): boolean {
  return !task.paused && ["running", "queued", "retry_wait"].includes(task.state)
}

function canResume(task: TaskView): boolean {
  return task.paused || task.state === "paused"
}

function canCancel(task: TaskView): boolean {
  return !isFinalState(task.state) && !task.cancelRequested
}

function canRetry(task: TaskView): boolean {
  return task.state === "failed" || task.state === "cancelled"
}

function busyKey(task: TaskView, action: string): string {
  return action + ":" + task.id
}

async function loadTasks(): Promise<void> {
  if (loading.value) return
  loading.value = true
  error.value = ""
  try {
    tasks.value = await api.taskList(100)
    loaded.value = true
  } catch (cause) {
    error.value = errorMessage(cause, "无法读取知识任务。")
  } finally {
    loading.value = false
  }
}

async function act(task: TaskView, action: "pause" | "resume" | "cancel" | "retry"): Promise<void> {
  if (actionBusy.value) return
  actionBusy.value = busyKey(task, action)
  actionError.value = ""
  actionNotice.value = ""
  try {
    if (action === "pause") await api.taskPause(task.id)
    else if (action === "resume") await api.taskResume(task.id)
    else if (action === "cancel") await api.taskCancel(task.id)
    else await api.taskRetry(task.id)
    actionNotice.value = "已提交「" + (action === "pause" ? "暂停" : action === "resume" ? "继续" : action === "cancel" ? "取消" : "重试") + "」，列表已刷新。"
    await loadTasks()
  } catch (cause) {
    actionError.value = errorMessage(cause, "知识任务操作失败。")
    await loadTasks()
  } finally {
    actionBusy.value = null
  }
}

onMounted(() => {
  void loadTasks()
  refreshTimer = window.setInterval(() => {
    if (!alive) return
    void loadTasks()
  }, TASK_AUTO_REFRESH_MS)
})

onBeforeUnmount(() => {
  alive = false
  if (refreshTimer !== null) window.clearInterval(refreshTimer)
  refreshTimer = null
})
</script>

<template>
  <div class="stack tasks-panel">
    <div class="between wrap">
      <div>
        <h2>知识任务</h2>
        <p>查看分析、归纳、复盘与索引任务的状态，并按状态暂停、继续、取消或重试。</p>
      </div>
      <button type="button" class="btn" aria-label="刷新知识任务列表" :disabled="loading" @click="loadTasks">
        <RefreshCw :size="15" :class="{ spin: loading }" aria-hidden="true" />{{ loading ? "刷新中…" : "刷新" }}
      </button>
    </div>

    <p class="sub">列表每 5 秒自动刷新；按钮只会在后端允许该操作的状态下出现。</p>
    <div v-if="actionError" class="notice rose" role="alert">{{ actionError }}</div>
    <div v-if="actionNotice" class="notice amber" role="status">{{ actionNotice }}</div>

    <div v-if="loading && !loaded" class="panel state-panel" role="status" aria-live="polite">正在读取知识任务…</div>

    <div v-else-if="error && !loaded" class="panel state-panel">
      <EmptyState title="知识任务读取失败" :description="error">
        <button type="button" class="btn primary" aria-label="重试读取知识任务" @click="loadTasks">重试</button>
      </EmptyState>
    </div>

    <template v-else>
      <div v-if="error" class="notice rose" role="alert">
        <span class="grow">{{ error }}</span>
        <button type="button" class="link" aria-label="重试读取知识任务" @click="loadTasks">重试</button>
      </div>

      <div v-if="tasks.length === 0" class="panel state-panel">
        <EmptyState title="还没有知识任务" description="录入案例、归纳创作经验或开始深度复盘后，后台任务会显示在这里。" />
      </div>

      <div v-else class="task-list">
        <article v-for="task in tasks" :key="task.id" class="panel task-row" :data-task-id="task.id">
          <div class="between wrap task-head">
            <div class="row wrap">
              <span class="badge neutral" :title="task.kind">{{ kindLabel(task.kind) }} · {{ task.kind }}</span>
              <span class="badge" :class="stateTone(task.state)">{{ stateLabel(task.state) }} · {{ task.state }}</span>
              <span v-if="task.paused" class="badge amber">paused=true</span>
              <span v-if="task.cancelRequested" class="badge amber">已请求取消</span>
            </div>
            <div class="row wrap">
              <button
                v-if="canPause(task)"
                type="button"
                class="btn"
                :aria-label="'暂停任务：' + task.id"
                :disabled="actionBusy !== null"
                @click="act(task, 'pause')"
              >
                {{ actionBusy === busyKey(task, "pause") ? "暂停中…" : "暂停" }}
              </button>
              <button
                v-if="canResume(task)"
                type="button"
                class="btn"
                :aria-label="'继续任务：' + task.id"
                :disabled="actionBusy !== null"
                @click="act(task, 'resume')"
              >
                {{ actionBusy === busyKey(task, "resume") ? "继续中…" : "继续" }}
              </button>
              <button
                v-if="canCancel(task)"
                type="button"
                class="btn danger"
                :aria-label="'取消任务：' + task.id"
                :disabled="actionBusy !== null"
                @click="act(task, 'cancel')"
              >
                {{ actionBusy === busyKey(task, "cancel") ? "取消中…" : "取消" }}
              </button>
              <button
                v-if="canRetry(task)"
                type="button"
                class="btn primary"
                :aria-label="'重试任务：' + task.id"
                :disabled="actionBusy !== null"
                @click="act(task, 'retry')"
              >
                {{ actionBusy === busyKey(task, "retry") ? "重试中…" : "重试" }}
              </button>
            </div>
          </div>

          <div class="row wrap task-meta">
            <span>任务 ID：<code>{{ task.id }}</code></span>
            <span>尝试 {{ task.attempts }} / {{ task.maxAttempts }}</span>
            <span v-if="task.nextRun">下次运行 {{ formatDateTime(task.nextRun) }}</span>
            <span>创建 {{ formatDateTime(task.createdAt) }}</span>
            <span>更新 {{ formatDateTime(task.updatedAt) }}</span>
          </div>

          <p v-if="task.pauseReason" class="task-pause-reason">暂停原因：{{ task.pauseReason }}</p>
          <p v-if="task.lastError" class="notice rose task-last-error" role="alert">最近错误：{{ task.lastError }}</p>
          <p v-if="!canPause(task) && !canResume(task) && !canCancel(task) && !canRetry(task)" class="sub">
            当前状态没有可用的操作。
          </p>
        </article>
      </div>
    </template>
  </div>
</template>
