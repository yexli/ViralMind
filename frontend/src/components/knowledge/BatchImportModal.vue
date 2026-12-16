<script setup lang="ts">
import { computed, ref } from "vue"
import { Files, RefreshCw, RotateCw, Upload } from "@lucide/vue"
import AppModal from "../AppModal.vue"
import { api, errorMessage } from "../../services/api"
import { useProductsStore } from "../../stores/products"
import type {
  BatchCommitResult,
  BatchItemPreview,
  BatchPreview,
  BatchPreviewRequest,
} from "../../types"

const props = defineProps<{ defaultProductId?: string }>()
const emit = defineEmits<{ (e: "close"): void; (e: "committed"): void }>()

const products = useProductsStore()

const step = ref<"edit" | "preview" | "result">("edit")
const productId = ref(props.defaultProductId || "")
const text = ref("")
const mode = ref<"delimiter" | "whole" | "line">("delimiter")
const delimiter = ref("---")
const sourceUrl = ref("")
const note = ref("")
const sourceKind = ref<"paste" | "txt" | "markdown">("paste")
const fileName = ref("")
const fileInput = ref<HTMLInputElement | null>(null)

const preview = ref<BatchPreview | null>(null)
const result = ref<BatchCommitResult | null>(null)
const batchId = ref("")
const allowDuplicates = ref(false)
type PreviewSnapshot = BatchPreviewRequest & { sourceKind: "paste" | "txt" | "markdown" }
let previewSnapshot: PreviewSnapshot | null = null

const previewing = ref(false)
const committing = ref(false)
const refreshing = ref(false)
const retrying = ref(false)
const error = ref("")
const actionNotice = ref("")

const busy = computed(() => previewing.value || committing.value || refreshing.value || retrying.value)

const previewCountLabel = computed(() => {
  if (!preview.value) return ""
  return (
    "共 " + preview.value.total + " 条 · 新增 " + preview.value.newCount
    + " · 完全重复 " + preview.value.duplicateCount
    + " · 同源 " + preview.value.sameSourceCount
    + " · 无效 " + preview.value.invalidCount
  )
})

const resultCountLabel = computed(() => {
  if (!result.value) return ""
  const value = result.value
  return (
    "共 " + value.total + " 条 · 已创建 " + value.created
    + " · 跳过 " + value.skipped
    + " · 失败 " + value.failed
    + " · 无效 " + value.invalid
    + " · 待处理 " + value.pending
  )
})

function previewStateLabel(state: string): string {
  switch (state) {
    case "new":
      return "新增"
    case "exact_duplicate":
      return "完全重复"
    case "same_source":
      return "同源"
    case "invalid":
      return "无效"
    default:
      return state
  }
}

function previewStateTone(state: string): string {
  if (state === "new") return "green"
  if (state === "invalid") return "rose"
  return "amber"
}

function resultStateLabel(state: string): string {
  switch (state) {
    case "created":
      return "已创建"
    case "skipped":
      return "已跳过"
    case "failed":
      return "失败"
    case "invalid":
      return "无效"
    case "pending":
      return "待处理"
    default:
      return state
  }
}

function resultStateTone(state: string): string {
  if (state === "created") return "green"
  if (state === "failed" || state === "invalid") return "rose"
  if (state === "skipped" || state === "pending") return "amber"
  return "neutral"
}

function makeBatchId(): string {
  const cryptoObj = globalThis.crypto as Crypto | undefined
  if (cryptoObj && typeof cryptoObj.randomUUID === "function") return cryptoObj.randomUUID()
  return "batch-" + Date.now() + "-" + Math.random().toString(36).slice(2)
}

function readFileAsText(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(typeof reader.result === "string" ? reader.result : "")
    reader.onerror = () => reject(new Error("无法读取文本文件。"))
    reader.readAsText(file, "utf-8")
  })
}

function chooseFile(): void {
  fileInput.value?.click()
}

async function onFileChange(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ""
  if (!file) return
  error.value = ""
  try {
    const content = await readFileAsText(file)
    text.value = content
    fileName.value = file.name
    sourceKind.value = file.name.toLowerCase().endsWith(".md") ? "markdown" : "txt"
    actionNotice.value = "已读取本地文件 " + file.name + "，只读取文本内容，不会上传文件。"
  } catch (cause) {
    error.value = errorMessage(cause, "无法读取文本文件。")
  }
}

function usePasteAgain(): void {
  sourceKind.value = "paste"
  fileName.value = ""
  actionNotice.value = ""
}

function buildPreviewRequest(): BatchPreviewRequest {
  return {
    productId: productId.value,
    text: text.value,
    mode: mode.value,
    delimiter: delimiter.value,
    sourceUrl: sourceUrl.value.trim(),
    note: note.value.trim(),
  }
}

async function runPreview(): Promise<void> {
  if (previewing.value) return
  const request = buildPreviewRequest()
  const snapshot = { ...request, sourceKind: sourceKind.value }
  error.value = ""
  actionNotice.value = ""
  previewing.value = true
  try {
    const resultPreview = await api.batchPreview(request)
    preview.value = resultPreview
    previewSnapshot = snapshot
    batchId.value = makeBatchId()
    allowDuplicates.value = false
    step.value = "preview"
  } catch (cause) {
    error.value = errorMessage(cause, "无法生成批量预览。")
  } finally {
    previewing.value = false
  }
}

async function commit(): Promise<void> {
  if (committing.value || !preview.value) return
  error.value = ""
  actionNotice.value = ""
  const snapshot = previewSnapshot
  if (!snapshot) {
    error.value = "预览结果已失效，请重新生成预览。"
    return
  }
  committing.value = true
  try {
    const committed = await api.batchCommit({
      batchId: batchId.value,
      productId: snapshot.productId,
      text: snapshot.text,
      mode: preview.value.mode,
      delimiter: preview.value.delimiter,
      sourceUrl: snapshot.sourceUrl,
      note: snapshot.note,
      sourceKind: snapshot.sourceKind,
      allowDuplicates: allowDuplicates.value,
    })
    result.value = committed
    step.value = "result"
    emit("committed")
  } catch (cause) {
    error.value = errorMessage(cause, "批量导入提交失败。")
  } finally {
    committing.value = false
  }
}

async function refreshStatus(): Promise<void> {
  if (busy.value || !batchId.value) return
  refreshing.value = true
  error.value = ""
  try {
    result.value = await api.batchStatus(batchId.value)
  } catch (cause) {
    error.value = errorMessage(cause, "刷新批次状态失败。")
  } finally {
    refreshing.value = false
  }
}

async function retryFailed(): Promise<void> {
  if (busy.value || !batchId.value) return
  retrying.value = true
  error.value = ""
  try {
    result.value = await api.batchRetry(batchId.value)
    emit("committed")
    actionNotice.value = "已重试失败项并刷新批次状态。"
  } catch (cause) {
    error.value = errorMessage(cause, "重试失败项失败。")
  } finally {
    retrying.value = false
  }
}

function backToEdit(): void {
  if (busy.value) return
  step.value = "edit"
  previewSnapshot = null
  preview.value = null
  result.value = null
  batchId.value = ""
  error.value = ""
  actionNotice.value = ""
}

function requestClose(): void {
  if (!busy.value) emit("close")
}

function previewItems(): BatchItemPreview[] {
  return preview.value?.items ?? []
}
</script>

<template>
  <AppModal title="批量录入案例" :wide="true" :locked="busy" @close="requestClose">
    <div class="stack batch-modal">
      <div class="notice">
        粘贴文本或选择本地 .txt / .md 文件。程序只读取文件文本内容，不访问来源 URL。批量录入保存原文；分析可在案例详情中手动开始。
      </div>

      <div v-if="actionNotice" class="notice amber" role="status">{{ actionNotice }}</div>
      <div v-if="error" class="notice rose" role="alert">{{ error }}</div>

      <template v-if="step === 'edit'">
        <div class="grid form-two-col">
          <div class="field">
            <label class="field-label" for="batch-product">关联产品 <span class="req" aria-hidden="true">*</span></label>
            <select id="batch-product" v-model="productId" class="input" :disabled="previewing" aria-label="批量录入关联产品">
              <option value="">请选择产品</option>
              <option v-for="product in products.items" :key="product.id" :value="product.id">{{ product.name }}</option>
            </select>
          </div>
          <div class="field">
            <label class="field-label" for="batch-mode">分割方式</label>
            <select id="batch-mode" v-model="mode" class="input" :disabled="previewing" aria-label="批量分割方式">
              <option value="delimiter">按分隔符拆分（分隔符独占一行）</option>
              <option value="whole">整份文本作为一条案例</option>
              <option value="line">每一行作为一条案例</option>
            </select>
          </div>
        </div>

        <div v-if="mode === 'delimiter'" class="field">
          <label class="field-label" for="batch-delimiter">分隔符</label>
          <input id="batch-delimiter" v-model="delimiter" class="input" type="text" maxlength="80" :disabled="previewing" aria-label="批量分隔符" placeholder="---" />
          <p class="field-hint">分隔符需独占一行，默认 ---；不包含换行。</p>
        </div>

        <div class="field">
          <div class="between wrap">
            <label class="field-label" for="batch-text">文本内容 <span class="req" aria-hidden="true">*</span></label>
            <div class="row wrap">
              <button type="button" class="btn" :disabled="previewing" aria-label="选择文本文件" @click="chooseFile">
                <Upload :size="15" aria-hidden="true" />选择 .txt / .md 文件
              </button>
              <button v-if="sourceKind !== 'paste'" type="button" class="link" :disabled="previewing" aria-label="改回粘贴文本" @click="usePasteAgain">
                改回粘贴
              </button>
            </div>
          </div>
          <input
            ref="fileInput"
            class="sr-only"
            type="file"
            accept=".txt,.md,text/plain,text/markdown"
            aria-label="批量导入文本文件"
            tabindex="-1"
            @change="onFileChange"
          />
          <p v-if="fileName" class="field-hint">当前来源：{{ sourceKind === "markdown" ? "Markdown" : "TXT" }} 文件 · {{ fileName }}</p>
          <textarea
            id="batch-text"
            v-model="text"
            class="textarea batch-text"
            rows="9"
            aria-label="批量录入文本内容"
            :disabled="previewing"
            placeholder="在这里粘贴多条案例原文"
          ></textarea>
          <p class="field-hint">当前来源类型：{{ sourceKind }}。提交时会按此类型记录。</p>
        </div>

        <div class="grid form-two-col">
          <div class="field">
            <label class="field-label" for="batch-source-url">来源链接</label>
            <input id="batch-source-url" v-model="sourceUrl" class="input" type="url" :disabled="previewing" aria-label="批量来源链接" placeholder="选填，本条批次的来源 URL" />
          </div>
          <div class="field">
            <label class="field-label" for="batch-note">备注</label>
            <input id="batch-note" v-model="note" class="input" type="text" :disabled="previewing" aria-label="批量备注" placeholder="选填" />
          </div>
        </div>
      </template>

      <template v-else-if="step === 'preview' && preview">
        <div class="between wrap">
          <div class="stack">
            <b>预览结果</b>
            <small>产品：{{ preview.productName }} · {{ previewCountLabel }}</small>
          </div>
          <span class="badge neutral">尚未写入</span>
        </div>

        <div class="row wrap batch-stats">
          <span class="chip">新增 {{ preview.newCount }}</span>
          <span class="chip amber">完全重复 {{ preview.duplicateCount }}</span>
          <span class="chip amber">同源 {{ preview.sameSourceCount }}</span>
          <span class="chip rose">无效 {{ preview.invalidCount }}</span>
        </div>

        <label v-if="preview.duplicateCount > 0" class="check-row" for="batch-allow-duplicates">
          <input id="batch-allow-duplicates" v-model="allowDuplicates" type="checkbox" />
          <span>我确认允许导入完全重复的原文（allowDuplicates）；不勾选时重复项会被跳过。</span>
        </label>

        <div v-if="preview.total === 0" class="notice amber">没有可导入的条目，请返回检查文本与分割方式。</div>

        <div class="batch-items">
          <div v-for="item in previewItems()" :key="item.ordinal" class="batch-item">
            <div class="between wrap">
              <span class="row"><b>#{{ item.ordinal }}</b><span class="badge" :class="previewStateTone(item.state)">{{ previewStateLabel(item.state) }}</span></span>
              <small>{{ item.length }} 字</small>
            </div>
            <p v-if="item.message" class="batch-message">{{ item.message }}</p>
            <div class="batch-excerpt">
              <div><span>首</span><code>{{ item.excerptHead || "（空）" }}</code></div>
              <div><span>尾</span><code>{{ item.excerptTail || "（空）" }}</code></div>
            </div>
          </div>
        </div>
      </template>

      <template v-else-if="step === 'result' && result">
        <div class="between wrap">
          <div class="stack">
            <b>导入结果</b>
            <small>{{ resultCountLabel }}</small>
          </div>
          <span class="badge green">已提交</span>
        </div>
        <div class="row wrap batch-stats">
          <span class="chip">已创建 {{ result.created }}</span>
          <span class="chip neutral">跳过 {{ result.skipped }}</span>
          <span class="chip rose">失败 {{ result.failed }}</span>
          <span class="chip rose">无效 {{ result.invalid }}</span>
          <span class="chip amber">待处理 {{ result.pending }}</span>
        </div>
        <p class="sub">批次 ID：{{ result.batchId }}</p>
        <div class="batch-items">
          <div v-for="item in result.items" :key="item.ordinal" class="batch-item">
            <div class="between wrap">
              <span class="row"><b>#{{ item.ordinal }}</b><span class="badge" :class="resultStateTone(item.state)">{{ resultStateLabel(item.state) }}</span></span>
              <small v-if="item.caseId">案例 {{ item.caseId }}</small>
            </div>
            <p v-if="item.error" class="batch-message" role="alert">{{ item.error }}</p>
          </div>
        </div>
      </template>
    </div>

    <template #footer>
      <template v-if="step === 'edit'">
        <button type="button" class="btn" aria-label="取消批量录入" @click="requestClose">取消</button>
        <button type="button" class="btn primary" aria-label="生成批量导入预览" :disabled="previewing" @click="runPreview">
          {{ previewing ? "正在生成预览…" : "生成预览" }}
        </button>
      </template>
      <template v-else-if="step === 'preview'">
        <button type="button" class="btn" aria-label="返回修改批量导入" :disabled="busy" @click="backToEdit">返回修改</button>
        <button
          type="button"
          class="btn primary"
          aria-label="确认批量导入"
          :disabled="busy || !preview || preview.total === 0"
          @click="commit"
        >
          {{ committing ? "正在导入…" : "确认导入" }}
        </button>
      </template>
      <template v-else>
        <button type="button" class="link" aria-label="导入新的批次" :disabled="busy" @click="backToEdit">导入新批次</button>
        <button type="button" class="btn" aria-label="刷新批次状态" :disabled="busy" @click="refreshStatus">
          <RefreshCw :size="14" aria-hidden="true" />刷新状态
        </button>
        <button type="button" class="btn" aria-label="重试失败项" :disabled="busy || !result || result.failed === 0" @click="retryFailed">
          <RotateCw :size="14" aria-hidden="true" />重试失败项
        </button>
        <button type="button" class="btn primary" aria-label="完成批量导入" :disabled="busy" @click="requestClose">完成</button>
      </template>
    </template>
  </AppModal>
</template>
