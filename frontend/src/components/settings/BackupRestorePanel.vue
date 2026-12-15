<script setup lang="ts">
import { onMounted, ref } from "vue"
import { RefreshCw } from "@lucide/vue"
import { api, errorMessage } from "../../services/api"
import type { BackupFile, BackupManifest, BackupResult } from "../../types"
import { formatDateTime } from "../../utils/format"

const destination = ref("")
const creating = ref(false)
const createError = ref("")
const created = ref<BackupResult | null>(null)

const backups = ref<BackupFile[]>([])
const listLoading = ref(false)
const listError = ref("")
const selectedPath = ref("")

const inspectLoading = ref(false)
const inspectError = ref("")
const inspected = ref<BackupManifest | null>(null)
const inspectPath = ref("")
const prepareConfirm = ref(false)
const preparing = ref(false)
const prepareError = ref("")
const prepared = ref<BackupManifest | null>(null)

const pending = ref<boolean | null>(null)
const pendingError = ref("")

function formatBytes(value: number): string {
  if (!Number.isFinite(value) || value < 0) return String(value)
  if (value < 1024) return value + " B"
  if (value < 1024 * 1024) return (value / 1024).toFixed(1) + " KB"
  return (value / 1024 / 1024).toFixed(1) + " MB"
}

async function loadPending(): Promise<void> {
  pendingError.value = ""
  try {
    const result = await api.backupPending()
    pending.value = Boolean(result?.pending)
  } catch (cause) {
    pendingError.value = errorMessage(cause, "无法读取待生效恢复状态。")
  }
}

async function loadList(): Promise<void> {
  if (listLoading.value) return
  listLoading.value = true
  listError.value = ""
  try {
    backups.value = await api.backupList()
    if (selectedPath.value && !backups.value.some((item) => item.path === selectedPath.value)) {
      selectedPath.value = ""
      inspected.value = null
      inspectPath.value = ""
      prepareConfirm.value = false
    }
  } catch (cause) {
    listError.value = errorMessage(cause, "无法读取备份列表。")
  } finally {
    listLoading.value = false
  }
}

onMounted(() => {
  void loadPending()
  void loadList()
})

async function createBackup(): Promise<void> {
  if (creating.value) return
  creating.value = true
  createError.value = ""
  created.value = null
  try {
    const result = await api.backupCreate(destination.value.trim())
    created.value = result
    selectedPath.value = result.path
    inspected.value = null
    inspectPath.value = ""
    prepareConfirm.value = false
    prepared.value = null
    await loadList()
    await loadPending()
  } catch (cause) {
    createError.value = errorMessage(cause, "创建备份失败。")
  } finally {
    creating.value = false
  }
}

function selectBackup(path: string): void {
  selectedPath.value = path
  inspected.value = null
  inspectPath.value = ""
  inspectError.value = ""
  prepareConfirm.value = false
  prepareError.value = ""
  prepared.value = null
}

async function inspectBackup(): Promise<void> {
  if (!selectedPath.value || inspectLoading.value) return
  const path = selectedPath.value
  inspectLoading.value = true
  inspectError.value = ""
  prepareConfirm.value = false
  prepareError.value = ""
  prepared.value = null
  try {
    inspected.value = await api.backupInspect(path)
    inspectPath.value = path
  } catch (cause) {
    inspected.value = null
    inspectPath.value = ""
    inspectError.value = errorMessage(cause, "备份校验失败。")
  } finally {
    inspectLoading.value = false
  }
}

function askPrepare(): void {
  if (!inspected.value || inspectPath.value !== selectedPath.value) return
  prepareConfirm.value = true
  prepareError.value = ""
}

function cancelPrepare(): void {
  prepareConfirm.value = false
  prepareError.value = ""
}

async function confirmPrepare(): Promise<void> {
  if (preparing.value || inspectPath.value !== selectedPath.value) return
  preparing.value = true
  prepareError.value = ""
  try {
    prepared.value = await api.backupPrepareRestore(inspectPath.value)
    prepareConfirm.value = false
    await loadPending()
  } catch (cause) {
    prepareError.value = errorMessage(cause, "登记下次启动恢复失败。")
  } finally {
    preparing.value = false
  }
}
</script>

<template>
  <section class="panel backup-panel" aria-label="备份与恢复">
    <div class="between wrap">
      <div>
        <h3>备份与恢复</h3>
        <p>创建一致性备份 zip；恢复只会在下次启动时生效，不会立即切换当前数据库。</p>
      </div>
      <button type="button" class="link" aria-label="刷新待生效恢复状态" @click="loadPending">刷新恢复状态</button>
    </div>

    <div v-if="pendingError" class="notice rose" role="alert">
      <span class="grow">{{ pendingError }}</span>
      <button type="button" class="link" aria-label="重试读取待生效恢复状态" @click="loadPending">重试</button>
    </div>
    <div v-else-if="pending === null" class="state-inline" role="status">正在读取待生效恢复状态…</div>
    <div v-else-if="pending" class="notice amber" role="status">
      存在待生效的恢复：将在下次启动时生效；重启前不会切换当前数据库。重启时旧数据会保存在 backups。
    </div>
    <div v-else class="sub">当前没有待生效的恢复。</div>

    <div class="hr"></div>
    <h4>创建备份</h4>
    <div class="field">
      <label class="field-label" for="backup-destination">目标 zip 路径（可选）</label>
      <input
        id="backup-destination"
        v-model="destination"
        class="input"
        type="text"
        aria-label="备份目标路径（可选）"
        placeholder="留空 = 默认 backups 目录，也可填写 .zip 完整路径"
      />
      <p class="field-hint">留空由后端选择默认 backups 目录中的新文件名；非 .zip 后缀会被后端补全 .zip。</p>
    </div>
    <div class="row wrap">
      <button type="button" class="btn primary" aria-label="创建备份" :disabled="creating" @click="createBackup">
        {{ creating ? "正在创建备份…" : "创建备份" }}
      </button>
    </div>
    <div v-if="createError" class="notice rose" role="alert">{{ createError }}</div>
    <div v-if="created" class="notice green backup-created" role="status">
      <div class="stack">
        <b>备份已创建</b>
        <span>路径：<code>{{ created.path }}</code></span>
        <span>大小：{{ formatBytes(created.size) }}（{{ created.size }} 字节） · 文件 {{ created.fileCount }} 个 · schema {{ created.schemaVersion }}</span>
        <span>创建于 {{ formatDateTime(created.createdAt) }}</span>
        <span>SHA-256：<code>{{ created.sha256 }}</code></span>
      </div>
    </div>

    <div class="hr"></div>
    <div class="between wrap">
      <h4>备份列表</h4>
      <button type="button" class="btn" aria-label="刷新备份列表" :disabled="listLoading" @click="loadList">
        <RefreshCw :size="14" :class="{ spin: listLoading }" aria-hidden="true" />{{ listLoading ? "刷新中…" : "刷新" }}
      </button>
    </div>
    <div v-if="listError" class="notice rose" role="alert">
      <span class="grow">{{ listError }}</span>
      <button type="button" class="link" aria-label="重试读取备份列表" @click="loadList">重试</button>
    </div>
    <div v-if="listLoading && !backups.length" class="state-inline" role="status">正在读取备份列表…</div>
    <p v-else-if="!backups.length && !listError" class="inline-empty">还没有备份文件。创建一次备份后会出现在这里。</p>
    <div v-else-if="backups.length" class="backup-list">
      <button
        v-for="item in backups"
        :key="item.path"
        type="button"
        class="backup-row"
        :class="{ selected: selectedPath === item.path }"
        :aria-label="'选择备份：' + item.path"
        @click="selectBackup(item.path)"
      >
        <span class="grow backup-row-copy">
          <b>{{ item.path }}</b>
          <small>{{ formatBytes(item.size) }} · 修改于 {{ formatDateTime(item.modifiedAt) }}</small>
        </span>
        <span class="badge" :class="selectedPath === item.path ? 'green' : 'neutral'">{{ selectedPath === item.path ? "已选择" : "选择" }}</span>
      </button>
    </div>

    <p v-if="selectedPath" class="sub">当前选择：<code>{{ selectedPath }}</code></p>
    <div class="row wrap">
      <button
        type="button"
        class="btn"
        aria-label="检查所选备份"
        :disabled="!selectedPath || inspectLoading"
        @click="inspectBackup"
      >
        {{ inspectLoading ? "正在校验…" : "检查备份" }}
      </button>
    </div>
    <div v-if="inspectError" class="notice rose" role="alert">{{ inspectError }}</div>

    <div v-if="inspected" class="backup-manifest">
      <div class="between wrap">
        <b>已通过检查的备份 manifest</b>
        <span class="badge green">校验通过</span>
      </div>
      <div class="row wrap backup-manifest-meta">
        <span class="chip neutral">{{ inspected.format }} · formatVersion {{ inspected.formatVersion }}</span>
        <span class="chip neutral">app {{ inspected.appVersion || "—" }}</span>
        <span class="chip neutral">schema {{ inspected.schemaVersion }}</span>
        <span class="chip neutral">创建于 {{ formatDateTime(inspected.createdAt) }}</span>
        <span class="chip neutral">文件 {{ inspected.files.length }} 个</span>
      </div>
      <div class="backup-file-list">
        <div v-for="file in inspected.files" :key="file.path" class="backup-file-row">
          <code>{{ file.path }}</code>
          <small>{{ formatBytes(file.size) }} · {{ file.sha256 }}</small>
        </div>
      </div>

      <div class="row wrap">
        <button
          type="button"
          class="btn primary"
          aria-label="将所选备份用于下次启动恢复"
          :disabled="preparing || prepareConfirm"
          @click="askPrepare"
        >
          将下次启动恢复…
        </button>
      </div>
      <div v-if="prepareConfirm" class="notice amber" role="alert">
        <div class="stack grow">
          <b>确认登记「下次启动恢复」？</b>
          <span>恢复不会立即切换当前数据库，只有重新启动应用时才生效；旧数据会保存在 backups。</span>
          <div class="row wrap">
            <button
              type="button"
              class="btn primary"
              aria-label="确认下次启动恢复"
              :disabled="preparing"
              @click="confirmPrepare"
            >
              {{ preparing ? "正在登记…" : "确认下次启动恢复" }}
            </button>
            <button type="button" class="btn" aria-label="取消下次启动恢复" :disabled="preparing" @click="cancelPrepare">取消</button>
          </div>
        </div>
      </div>
      <div v-if="prepareError" class="notice rose" role="alert">{{ prepareError }}</div>
      <div v-if="prepared" class="notice green" role="status">
        已登记下次启动恢复：重启后生效，重启前不会切换当前数据库，旧数据会保存在 backups。
      </div>
    </div>
  </section>
</template>
