<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue"
import AppModal from "./AppModal.vue"
import { api, errorMessage } from "../services/api"
import { useProductsStore } from "../stores/products"
import type {
  ReviewPreview,
  ReviewReport,
  ReviewRunDetail,
  ReviewRunSummary,
  ReviewScopeRequest,
} from "../types"
import { emptyCaseFilter, REVIEW_POLL_MS } from "../utils/knowledge"
import { formatDateTime } from "../utils/format"

const emit = defineEmits<{ (e: "close"): void }>()

interface ScopeDraft {
  productId: string
  productTags: string[]
  caseTags: string[]
  title: string
}

const products = useProductsStore()
const pane = ref<"new" | "list" | "detail">("new")
const scope = reactive<ScopeDraft>({ productId: "", productTags: [], caseTags: [], title: "" })

const preview = ref<ReviewPreview | null>(null)
const previewLoading = ref(false)
const previewError = ref("")
const starting = ref(false)
const caseTagOptions = ref<string[]>([])
const caseTagOptionsError = ref("")

const runs = ref<ReviewRunSummary[]>([])
const listLoading = ref(false)
const listError = ref("")

const detail = ref<ReviewRunDetail | null>(null)
const detailId = ref("")
const detailLoading = ref(false)
const detailError = ref("")
const pollError = ref("")
const actionError = ref("")
const actionBusy = ref<string | null>(null)

let pollTimer: number | null = null
let detailSeq = 0
let unmounted = false

const productTagOptions = computed(() => {
  const names = new Set<string>()
  for (const product of products.items) for (const tag of product.tags ?? []) names.add(tag.name)
  return Array.from(names).sort((a, b) => a.localeCompare(b, "zh-Hans-CN"))
})

const stateLabels: Record<string, string> = {
  running: "运行中",
  paused: "已暂停",
  completed: "已完成",
  partial: "部分完成",
  cancelled: "已取消",
  failed: "失败",
}

function stateToneFor(state: string): string {
  if (state === "completed") return "green"
  if (state === "failed") return "rose"
  if (state === "running" || state === "partial") return "amber"
  return "neutral"
}

const stateLabel = computed(() => stateLabels[detail.value?.summary.state || ""] || detail.value?.summary.state || "")
const stateTone = computed(() => {
  const state = detail.value?.summary.state
  if (state === "completed") return "green"
  if (state === "failed") return "rose"
  if (state === "running" || state === "partial") return "amber"
  return "neutral"
})
const isReallyComplete = computed(() => Boolean(detail.value?.summary.complete) && !detail.value?.summary.isStale)
const report = computed<ReviewReport | null>(() => detail.value?.report ?? null)
const detailItems = computed(() => detail.value?.items ?? [])
const isRunning = computed(() => detail.value?.summary.state === "running")
const isPaused = computed(() => detail.value?.summary.state === "paused")
const isPartial = computed(() => detail.value?.summary.state === "partial")
const canRetry = computed(() => isPartial.value && (detail.value?.summary.failed ?? 0) > 0)

function buildScope(): ReviewScopeRequest {
  const out: ReviewScopeRequest = {}
  if (scope.productId) out.productId = scope.productId
  if (scope.productTags.length) out.productTags = [...scope.productTags]
  if (scope.caseTags.length) out.caseTags = [...scope.caseTags]
  if (scope.title.trim()) out.title = scope.title.trim()
  return out
}

function clearScope(): void {
  scope.productId = ""
  scope.productTags = []
  scope.caseTags = []
  scope.title = ""
}

watch(
  () => [scope.productId, scope.title, scope.productTags.join("\u0001"), scope.caseTags.join("\u0001")].join("\u0002"),
  () => {
    preview.value = null
    previewError.value = ""
  },
)

function stopPoll(): void {
  if (pollTimer !== null) {
    window.clearTimeout(pollTimer)
    pollTimer = null
  }
}

function schedulePoll(): void {
  stopPoll()
  if (unmounted || pane.value !== "detail") return
  if (detail.value?.summary.state !== "running") return
  pollTimer = window.setTimeout(() => {
    pollTimer = null
    void pollDetail()
  }, REVIEW_POLL_MS)
}

async function pollDetail(): Promise<void> {
  if (unmounted || pane.value !== "detail" || !detail.value) return
  const id = detail.value.summary.id
  try {
    const next = await api.reviewGet(id)
    if (unmounted || pane.value !== "detail" || detail.value?.summary.id !== id) return
    detail.value = next
    pollError.value = ""
    if (next.summary.state === "running") schedulePoll()
    else void loadRuns()
  } catch (cause) {
    if (unmounted) return
    pollError.value = errorMessage(cause, "刷新复盘进度失败。")
    if (detail.value?.summary.state === "running") schedulePoll()
  }
}

async function loadRuns(): Promise<void> {
  listLoading.value = true
  listError.value = ""
  try {
    runs.value = await api.reviewList(50)
  } catch (cause) {
    listError.value = errorMessage(cause, "无法读取复盘记录。")
  } finally {
    listLoading.value = false
  }
}

function retryDetail(): void {
  if (detailId.value) void loadDetail(detailId.value)
}

async function loadDetail(id: string): Promise<void> {
  detailId.value = id
  const seq = ++detailSeq
  detailLoading.value = true
  detailError.value = ""
  pollError.value = ""
  try {
    const next = await api.reviewGet(id)
    if (seq !== detailSeq || unmounted) return
    detail.value = next
    schedulePoll()
  } catch (cause) {
    if (seq === detailSeq) detailError.value = errorMessage(cause, "无法读取复盘详情。")
  } finally {
    if (seq === detailSeq) detailLoading.value = false
  }
}

function showNew(): void {
  stopPoll()
  pane.value = "new"
  detail.value = null
  actionError.value = ""
}

function showList(): void {
  stopPoll()
  pane.value = "list"
  detail.value = null
  actionError.value = ""
  void loadRuns()
}

function openDetail(id: string): void {
  stopPoll()
  detailId.value = id
  pane.value = "detail"
  detail.value = null
  actionError.value = ""
  void loadDetail(id)
}

async function runPreview(): Promise<void> {
  if (previewLoading.value) return
  previewLoading.value = true
  previewError.value = ""
  try {
    preview.value = await api.reviewPreview(buildScope())
  } catch (cause) {
    preview.value = null
    previewError.value = errorMessage(cause, "无法预览复盘范围。")
  } finally {
    previewLoading.value = false
  }
}

async function startReview(): Promise<void> {
  if (starting.value || !preview.value) return
  starting.value = true
  previewError.value = ""
  try {
    const result = await api.reviewStart(buildScope())
    detail.value = result
    detailId.value = result.summary.id
    pane.value = "detail"
    detailSeq += 1
    preview.value = null
    actionError.value = ""
    schedulePoll()
    void loadRuns()
  } catch (cause) {
    previewError.value = errorMessage(cause, "开始深度复盘失败。")
  } finally {
    starting.value = false
  }
}

async function doAction(kind: "pause" | "resume" | "cancel" | "retry"): Promise<void> {
  if (actionBusy.value || !detail.value) return
  const id = detail.value.summary.id
  actionBusy.value = kind
  actionError.value = ""
  stopPoll()
  try {
    if (kind === "pause") await api.reviewPause(id)
    else if (kind === "resume") await api.reviewResume(id)
    else if (kind === "cancel") await api.reviewCancel(id)
    else {
      const updated = await api.reviewRetryFailed(id)
      detail.value = updated
      schedulePoll()
      void loadRuns()
      return
    }
    await loadDetail(id)
  } catch (cause) {
    actionError.value = errorMessage(cause, "复盘操作失败。")
    if (detail.value?.summary.state === "running") schedulePoll()
  } finally {
    actionBusy.value = null
  }
}

onMounted(() => {
  void loadRuns()
  if (!products.loaded && !products.loading) void products.load()
  void (async () => {
    try {
      const list = await api.caseList(emptyCaseFilter(""))
      const names = new Set<string>()
      for (const item of list) for (const tag of item.tags ?? []) names.add(tag.name)
      caseTagOptions.value = Array.from(names).sort((a, b) => a.localeCompare(b, "zh-Hans-CN"))
    } catch (cause) {
      caseTagOptionsError.value = errorMessage(cause, "无法读取创意标签选项。")
    }
  })()
})

onBeforeUnmount(() => {
  unmounted = true
  stopPoll()
})
</script>

<template>
  <AppModal title="深度复盘" :wide="true" @close="emit('close')">
    <div class="stack review-center">
      <div class="row wrap review-nav">
        <button
          type="button"
          class="btn"
          :class="{ primary: pane === 'new' }"
          aria-label="新建复盘"
          @click="showNew"
        >
          新建复盘
        </button>
        <button
          type="button"
          class="btn"
          :class="{ primary: pane === 'list' }"
          aria-label="复盘记录"
          @click="showList"
        >
          复盘记录 {{ runs.length }}
        </button>
        <span class="grow"></span>
        <button v-if="pane === 'detail'" type="button" class="btn" aria-label="返回复盘记录" @click="showList">
          返回复盘记录
        </button>
      </div>

      <template v-if="pane === 'new'">
        <section class="panel review-scope-panel" aria-label="复盘范围">
          <div>
            <h3>选择复盘范围</h3>
            <p>范围会在开始时冻结为快照；预览只读，不会创建任务。</p>
          </div>
          <div class="grid form-two-col">
            <div class="field">
              <label class="field-label" for="review-product">产品（默认全库）</label>
              <select id="review-product" v-model="scope.productId" class="input" aria-label="复盘范围产品">
                <option value="">全库（不限制产品）</option>
                <option v-for="product in products.items" :key="product.id" :value="product.id">{{ product.name }}</option>
              </select>
            </div>
            <div class="field">
              <label class="field-label" for="review-title">复盘标题（可选）</label>
              <input id="review-title" v-model="scope.title" class="input" type="text" maxlength="120" aria-label="复盘标题" placeholder="留空则由后端生成" />
            </div>
          </div>

          <div class="field">
            <span class="field-label">产品标签（可选，组内 OR）</span>
            <div v-if="productTagOptions.length" class="row wrap review-tag-options">
              <label v-for="tag in productTagOptions" :key="tag" class="review-tag-option">
                <input v-model="scope.productTags" type="checkbox" :value="tag" :aria-label="'产品标签：' + tag" />
                <span>{{ tag }}</span>
              </label>
            </div>
            <small v-else class="sub">当前没有可选产品标签。</small>
          </div>

          <div class="field">
            <span class="field-label">创意标签（可选）</span>
            <div v-if="caseTagOptions.length" class="row wrap review-tag-options">
              <label v-for="tag in caseTagOptions" :key="tag" class="review-tag-option">
                <input v-model="scope.caseTags" type="checkbox" :value="tag" :aria-label="'创意标签：' + tag" />
                <span>{{ tag }}</span>
              </label>
            </div>
            <small v-else class="sub">暂无可选创意标签（创意标签来自已有案例）。</small>
            <small v-if="caseTagOptionsError" class="sub" role="alert">{{ caseTagOptionsError }}</small>
          </div>

          <div class="row wrap review-scope-actions">
            <button type="button" class="btn primary" aria-label="预览复盘范围" :disabled="previewLoading" @click="runPreview">
              {{ previewLoading ? "正在预览…" : "预览范围" }}
            </button>
            <button type="button" class="btn" aria-label="清空复盘范围" @click="clearScope">清空范围</button>
            <span v-if="!scope.productId && !scope.productTags.length && !scope.caseTags.length" class="badge neutral">当前为全库</span>
          </div>
        </section>

        <div v-if="previewError" class="notice rose" role="alert">{{ previewError }}</div>

        <section v-if="preview" class="panel review-preview" aria-label="范围预览">
          <div class="between wrap">
            <div>
              <h3>范围预览</h3>
              <p>只读预览，尚未创建复盘任务。</p>
            </div>
            <span class="badge">冻结总样本 {{ preview.total }} 条</span>
          </div>
          <div class="hr"></div>
          <div v-if="preview.samples.length">
            <h4>示例（前 {{ preview.samples.length }} 条，来自后端）</h4>
            <ul class="review-samples">
              <li v-for="sample in preview.samples" :key="sample.caseId">
                <b>{{ sample.title || "未命名案例" }}</b>
                <small>{{ sample.productName || "未关联产品" }} · 修订 v{{ sample.caseRevision }}</small>
              </li>
            </ul>
          </div>
          <p v-else class="inline-empty">预览没有返回案例示例。</p>
          <p v-if="preview.total === 0" class="notice amber" role="alert">当前范围没有可复盘的有效案例，不能开始复盘。</p>
          <div class="row wrap review-start-row">
            <button
              type="button"
              class="btn primary"
              aria-label="开始深度复盘"
              :disabled="starting || preview.total === 0"
              @click="startReview"
            >
              {{ starting ? "正在创建…" : "开始复盘（冻结快照并异步入队）" }}
            </button>
            <small class="sub">开始后创建冻结快照，任务在后台运行，可在此查看进度并暂停或取消。</small>
          </div>
        </section>
      </template>

      <template v-else-if="pane === 'list'">
        <div class="between wrap">
          <div>
            <h3>复盘记录</h3>
            <p>覆盖计数与状态均来自后端。</p>
          </div>
          <button type="button" class="btn" aria-label="刷新复盘记录" :disabled="listLoading" @click="loadRuns">
            {{ listLoading ? "正在刷新…" : "刷新" }}
          </button>
        </div>
        <div v-if="listError" class="notice rose" role="alert">
          <span class="grow">{{ listError }}</span>
          <button type="button" class="link" aria-label="重试读取复盘记录" @click="loadRuns">重试</button>
        </div>
        <div v-if="listLoading && !runs.length" class="state-inline" role="status">正在读取复盘记录…</div>
        <p v-else-if="!runs.length" class="state-inline">还没有深度复盘记录。</p>
        <div v-else class="review-run-list">
          <button
            v-for="run in runs"
            :key="run.id"
            type="button"
            class="review-run-row"
            :aria-label="'查看复盘：' + run.title"
            @click="openDetail(run.id)"
          >
            <span class="grow review-run-copy">
              <b>{{ run.title || run.id }}</b>
              <small>已处理 {{ run.processed }} / 共 {{ run.total }} · 失败 {{ run.failed }} · 待处理 {{ run.pending }} · 覆盖 {{ run.coveragePercent }}%</small>
              <small v-if="run.isStale" class="review-stale-text">已过期 · {{ formatDateTime(run.staleAt) || "staleAt 未返回" }}</small>
            </span>
            <span class="badge" :class="stateToneFor(run.state)">{{ stateLabels[run.state] || run.state }}</span>
            <span class="badge" :class="run.complete && !run.isStale ? 'green' : 'amber'">{{ run.complete && !run.isStale ? "完整" : "未完整" }}</span>
          </button>
        </div>
      </template>

      <template v-else-if="pane === 'detail'">
        <div v-if="detailLoading && !detail" class="state-inline" role="status">正在读取复盘详情…</div>
        <div v-else-if="detailError && !detail" class="notice rose" role="alert">
          <span class="grow">{{ detailError }}</span>
          <button type="button" class="link" aria-label="重试读取复盘详情" @click="retryDetail">重试</button>
        </div>
        <template v-else-if="detail">
          <section class="panel review-summary" aria-label="复盘状态">
            <div class="between wrap">
              <div class="stack">
                <h3>{{ detail.summary.title || detail.summary.id }}</h3>
                <div class="row wrap">
                  <span class="badge" :class="stateTone">{{ stateLabel }}（{{ detail.summary.state }}）</span>
                  <span class="badge" :class="isReallyComplete ? 'green' : 'amber'">{{ isReallyComplete ? "完整" : "未完整" }}</span>
                  <small>创建 {{ formatDateTime(detail.summary.createdAt) }} · 更新 {{ formatDateTime(detail.summary.updatedAt) }}</small>
                </div>
              </div>
              <div class="row wrap review-actions">
                <button v-if="isRunning" type="button" class="btn" aria-label="暂停复盘" :disabled="actionBusy !== null" @click="doAction('pause')">
                  {{ actionBusy === "pause" ? "暂停中…" : "暂停" }}
                </button>
                <button v-if="isPaused" type="button" class="btn" aria-label="继续复盘" :disabled="actionBusy !== null" @click="doAction('resume')">
                  {{ actionBusy === "resume" ? "继续中…" : "继续" }}
                </button>
                <button v-if="canRetry" type="button" class="btn primary" aria-label="重试失败项" :disabled="actionBusy !== null" @click="doAction('retry')">
                  {{ actionBusy === "retry" ? "正在重试…" : "重试失败项" }}
                </button>
                <button v-if="isRunning || isPaused" type="button" class="btn danger" aria-label="取消复盘" :disabled="actionBusy !== null" @click="doAction('cancel')">
                  {{ actionBusy === "cancel" ? "取消中…" : "取消复盘" }}
                </button>
              </div>
            </div>

            <div class="row wrap review-counts">
              <span class="chip">总数 {{ detail.summary.total }}</span>
              <span class="chip">已处理 {{ detail.summary.processed }}</span>
              <span class="chip">失败 {{ detail.summary.failed }}</span>
              <span class="chip">待处理 {{ detail.summary.pending }}</span>
              <span class="chip">过期 {{ detail.summary.stale }}</span>
              <span class="chip">覆盖率 {{ detail.summary.coveragePercent }}%</span>
            </div>
            <p class="sub">覆盖率、处理数与完成标记均来自 ReviewGet；complete 与 isStale 分开展示。</p>
            <p v-if="detail.summary.error" class="notice rose" role="alert">{{ detail.summary.error }}</p>
            <p v-if="actionError" class="notice rose" role="alert">{{ actionError }}</p>
            <p v-if="pollError" class="notice amber" role="alert">{{ pollError }}</p>
            <div v-if="detail.summary.isStale" class="notice amber" role="alert">
              结果已过期（isStale=true）：staleAt = {{ detail.summary.staleAt || "未返回" }}（{{ formatDateTime(detail.summary.staleAt) }}）。来源在快照后发生变化，这不是当前的完整结果。
            </div>
            <p v-if="detail.summary.complete" class="sub">后端 complete=true。</p>
            <p v-else class="sub">后端 complete=false：未标为完整。状态：{{ detail.summary.state }}。</p>
          </section>

          <section v-if="report" class="panel review-report" aria-label="复盘报告">
            <div class="between wrap">
              <div>
                <h3>复盘报告</h3>
                <p>{{ report.summary }}</p>
              </div>
              <small class="sub">生成于 {{ formatDateTime(report.generatedAt) }}</small>
            </div>

            <div v-if="report.modelSynthesis" class="review-ai-synthesis" aria-label="模型综合复盘">
              <div class="between wrap">
                <b>模型综合复盘</b>
                <span class="badge" :class="report.modelSynthesis.status === 'completed' ? 'green' : report.modelSynthesis.status === 'failed' ? 'rose' : 'neutral'">
                  {{ report.modelSynthesis.status === "completed" ? "已完成" : report.modelSynthesis.status === "unavailable" ? "未运行" : "未通过" }}
                </span>
              </div>
              <template v-if="report.modelSynthesis.status === 'completed'">
                <p>{{ report.modelSynthesis.summary }}</p>
                <h4>关键发现</h4>
                <ul v-if="report.modelSynthesis.keyFindings?.length" class="review-ai-list">
                  <li v-for="(item, index) in report.modelSynthesis.keyFindings" :key="index">{{ item }}</li>
                </ul>
                <h4>建议</h4>
                <ul v-if="report.modelSynthesis.recommendations?.length" class="review-ai-list">
                  <li v-for="(item, index) in report.modelSynthesis.recommendations" :key="index">{{ item }}</li>
                </ul>
                <p class="sub">模型：{{ report.modelSynthesis.model }} · {{ report.modelSynthesis.templateVersion }}。{{ report.modelSynthesis.limitations }}</p>
              </template>
              <p v-else class="sub">{{ report.modelSynthesis.error || report.modelSynthesis.limitations }}</p>
            </div>

            <div class="row wrap review-counts">
              <span class="chip">总数 {{ report.total }}</span>
              <span class="chip">已处理 {{ report.processed }}</span>
              <span class="chip">失败 {{ report.failed }}</span>
              <span class="chip">过期 {{ report.stale }}</span>
              <span class="chip">覆盖率 {{ report.coveragePercent }}%</span>
              <span class="chip">未分类 {{ report.unclassifiedCount }}</span>
            </div>

            <h4>六类画像频次</h4>
            <div v-if="report.categoryFrequency.length" class="review-freq-list">
              <div v-for="item in report.categoryFrequency" :key="item.key" class="review-freq-row">
                <div class="between"><b>{{ item.label }}</b><small>{{ item.count }} 条 · {{ item.share }}%</small></div>
                <div class="review-freq-bar" aria-hidden="true"><i :style="{ width: Math.min(100, item.share) + '%' }"></i></div>
              </div>
            </div>
            <p v-else class="inline-empty">报告没有类别频次。</p>

            <h4>创意标签</h4>
            <div v-if="report.creativeTags.length" class="row wrap">
              <span v-for="tag in report.creativeTags" :key="tag.key" class="chip neutral">{{ tag.label || tag.key }} · {{ tag.count }} 条 · {{ tag.share }}%</span>
            </div>
            <p v-else class="inline-empty">没有创意标签频次。</p>

            <h4>高频开场</h4>
            <ul v-if="report.topHooks.length" class="review-findings">
              <li v-for="(item, index) in report.topHooks" :key="index">
                <b>{{ item.caseTitle || item.caseId }}</b><p>{{ item.text }}</p>
              </li>
            </ul>
            <p v-else class="inline-empty">没有高频开场发现。</p>

            <h4>高频结构</h4>
            <ul v-if="report.topStructures.length" class="review-findings">
              <li v-for="(item, index) in report.topStructures" :key="index">
                <b>{{ item.caseTitle || item.caseId }}</b><p>{{ item.text }}</p>
              </li>
            </ul>
            <p v-else class="inline-empty">没有高频结构发现。</p>

            <h4>空白方向</h4>
            <div v-if="report.gaps.length" class="row wrap">
              <span v-for="item in report.gaps" :key="item.key" class="chip neutral">{{ item.label }} · {{ item.count }} 条 · {{ item.share }}%</span>
            </div>
            <p v-else class="inline-empty">没有空白方向。</p>

            <h4>失败项</h4>
            <div v-if="report.failures.length" class="review-failures">
              <div v-for="(item, index) in report.failures" :key="index" class="review-failure">
                <b>{{ item.title || item.caseId }}</b>
                <span class="badge rose">{{ item.state }}</span>
                <p>{{ item.error }}</p>
              </div>
            </div>
            <p v-else class="inline-empty">没有失败项。</p>

            <h4>备注</h4>
            <ul v-if="report.notes.length" class="review-notes">
              <li v-for="(note, index) in report.notes" :key="index">{{ note }}</li>
            </ul>
            <p v-else class="inline-empty">无备注。</p>
          </section>
          <p v-else class="state-inline">报告尚未生成。只展示后端返回的 report；当前没有 report。</p>

          <section v-if="detailItems.length" class="panel review-items" aria-label="复盘逐条项目">
            <h3>逐条项目（{{ detailItems.length }}）</h3>
            <div class="review-item-list">
              <div v-for="item in detailItems" :key="item.ordinal" class="review-item">
                <span class="badge neutral">#{{ item.ordinal }}</span>
                <span class="grow">{{ item.title || item.caseId }}</span>
                <span class="badge" :class="item.state === 'processed' || item.state === 'completed' ? 'green' : item.state === 'failed' ? 'rose' : 'neutral'">{{ item.state }}</span>
                <small v-if="item.error" class="review-item-error">{{ item.error }}</small>
              </div>
            </div>
          </section>
        </template>
      </template>
    </div>
  </AppModal>
</template>
