<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { Pencil, RefreshCw, RotateCw, Trash, TriangleExclamationPoint } from "@lucide/vue"
import AppModal from "../AppModal.vue"
import EmptyState from "../EmptyState.vue"
import CaseAnalysisPanel from "./CaseAnalysisPanel.vue"
import { api, ApiError, errorMessage } from "../../services/api"
import { useUiStore } from "../../stores/ui"
import type { AnalysisCategory, CaseAnalysisView, CaseDetail } from "../../types"
import { caseStatusLabel, caseStatusTone } from "../../utils/knowledge"
import { formatDateTime } from "../../utils/format"

const props = defineProps<{ caseId: string; analysisCategories: AnalysisCategory[] }>()
const emit = defineEmits<{
  (e: "close"): void
  (e: "changed"): void
  (e: "deleted"): void
  (e: "edit", detail: CaseDetail): void
}>()

const ui = useUiStore()
const detail = ref<CaseDetail | null>(null)
const loading = ref(true)
const error = ref("")

const analysis = ref<CaseAnalysisView | null>(null)
const analysisState = ref<"idle" | "loading" | "ready" | "missing" | "error">("idle")
const analysisError = ref("")
const analyzeBusy = ref(false)
const analyzeNotice = ref("")
const analyzeError = ref("")

const deleteConfirm = ref(false)
const deleting = ref(false)
const deleteError = ref("")

const revisionView = ref<CaseDetail | null>(null)
const revisionLoading = ref<number | null>(null)
const revisionError = ref("")
const restoreConfirm = ref<number | null>(null)
const restoreBusy = ref(false)
const restoreError = ref("")

let loadSeq = 0

const revisions = computed(() => (Array.isArray(detail.value?.revisions) ? detail.value!.revisions : []))
const tags = computed(() => (Array.isArray(detail.value?.tags) ? detail.value!.tags : []))
const hasValidAnalysis = computed(() => analysisState.value === "ready" && analysis.value !== null)
const needsReanalysis = computed(() => {
  const status = detail.value?.analysisStatus
  return status === "analyzed" || status === "failed" || status === "stale"
})
const analyzeActionLabel = computed(() =>
  needsReanalysis.value ? "重新分析案例" : "开始分析案例",
)

function tagSourceLabel(source: string): string {
  return source === "analyzed" ? "AI 分析" : "手动"
}

async function loadAnalysis(seq: number): Promise<void> {
  analysisState.value = "loading"
  analysisError.value = ""
  try {
    const result = await api.caseAnalysisGet(props.caseId)
    if (seq !== loadSeq) return
    analysis.value = result
    analysisState.value = "ready"
  } catch (cause) {
    if (seq !== loadSeq) return
    analysis.value = null
    if (cause instanceof ApiError && cause.code === "NOT_FOUND") {
      analysisState.value = "missing"
      analysisError.value = ""
    } else {
      analysisState.value = "error"
      analysisError.value = errorMessage(cause, "读取有效分析失败。")
    }
  }
}

async function load(): Promise<void> {
  const seq = ++loadSeq
  loading.value = true
  error.value = ""
  revisionView.value = null
  restoreConfirm.value = null
  try {
    const result = await api.caseGet(props.caseId)
    if (seq !== loadSeq) return
    detail.value = result
    void loadAnalysis(seq)
  } catch (cause) {
    if (seq !== loadSeq) return
    detail.value = null
    error.value = errorMessage(cause, "无法读取案例。")
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

watch(
  () => props.caseId,
  () => {
    deleteConfirm.value = false
    deleteError.value = ""
    analyzeNotice.value = ""
    analyzeError.value = ""
    revisionError.value = ""
    restoreError.value = ""
    void load()
  },
  { immediate: true },
)

async function refresh(): Promise<void> {
  await load()
}

async function startAnalysis(): Promise<void> {
  if (!detail.value || analyzeBusy.value) return
  analyzeBusy.value = true
  analyzeError.value = ""
  analyzeNotice.value = ""
  try {
    const force = needsReanalysis.value
    const result = await api.caseAnalyzeStart(props.caseId, force)
    analyzeNotice.value =
      "已创建分析任务 " + result.jobId + "。任务将会异步执行，完成后点击刷新查看最新状态。" +
      (force ? "本次为明确重算（force=true）。" : "")
  } catch (cause) {
    analyzeError.value = errorMessage(cause, "无法开始分析。")
  } finally {
    analyzeBusy.value = false
  }
}

async function viewRevision(revision: number): Promise<void> {
  if (revisionLoading.value !== null) return
  revisionLoading.value = revision
  revisionError.value = ""
  restoreConfirm.value = null
  restoreError.value = ""
  try {
    revisionView.value = await api.caseGetRevision(props.caseId, revision)
  } catch (cause) {
    revisionError.value = errorMessage(cause, "无法读取历史版本。")
  } finally {
    revisionLoading.value = null
  }
}

async function restoreRevision(revision: number): Promise<void> {
  if (restoreBusy.value) return
  restoreBusy.value = true
  restoreError.value = ""
  try {
    const restored = await api.caseRestore(props.caseId, revision)
    restoreBusy.value = false
    restoreConfirm.value = null
    revisionView.value = null
    await load()
    detail.value = restored
    emit("changed")
    ui.notify("已恢复案例版本 v" + revision + "，并生成新的修订。", "success")
  } catch (cause) {
    restoreError.value = errorMessage(cause, "恢复历史版本失败。")
  } finally {
    restoreBusy.value = false
  }
}

async function confirmDelete(): Promise<void> {
  if (deleting.value) return
  deleting.value = true
  deleteError.value = ""
  try {
    await api.caseDelete(props.caseId, true)
    deleting.value = false
    ui.notify("案例已删除。", "success")
    emit("deleted")
    emit("close")
  } catch (cause) {
    deleting.value = false
    deleteError.value = errorMessage(cause, "删除案例失败。")
  }
}
</script>

<template>
  <AppModal title="案例详情" :wide="true" @close="emit('close')">
    <div v-if="loading" class="panel state-panel" role="status" aria-live="polite">正在读取案例…</div>

    <div v-else-if="error" class="panel state-panel">
      <EmptyState :icon="TriangleExclamationPoint" title="无法读取案例" :description="error">
        <button type="button" class="btn primary" aria-label="重试读取案例" @click="load">重试</button>
      </EmptyState>
    </div>

    <div v-else-if="detail" class="stack case-detail">
      <header class="stack case-detail-head">
        <div class="between wrap">
          <div class="stack">
            <h2 class="case-detail-title">{{ detail.title || "未命名案例" }}</h2>
            <div class="row wrap">
              <span class="badge neutral">修订 v{{ detail.revision }}</span>
              <span class="badge" :class="caseStatusTone(detail.analysisStatus)">
                {{ caseStatusLabel(detail.analysisStatus) }}
              </span>
              <span class="chip neutral">{{ detail.productName || "未关联产品" }}</span>
              <small>版本数 {{ detail.revisionCount }} · 更新于 {{ formatDateTime(detail.updatedAt) }}</small>
            </div>
            <div class="row wrap">
              <span v-for="tag in tags" :key="tag.id || tag.name" class="chip case-tag" :class="'tag-' + tag.source">
                {{ tag.name }}<span class="tag-source">{{ tagSourceLabel(tag.source) }}</span>
              </span>
              <span v-if="!tags.length" class="sub">还没有创意标签</span>
            </div>
          </div>
          <div class="row wrap case-detail-actions">
            <button type="button" class="btn" aria-label="编辑案例" @click="emit('edit', detail)">
              <Pencil :size="15" aria-hidden="true" />编辑
            </button>
            <button type="button" class="btn danger" aria-label="删除案例" @click="deleteConfirm = true">
              <Trash :size="15" aria-hidden="true" />删除
            </button>
          </div>
        </div>
      </header>

      <div v-if="deleteConfirm" class="notice rose" role="alert">
        <div class="stack grow">
          <span>确认删除这个案例？删除后它会从列表和检索中移除，历史版本仍可由后端保留。</span>
          <div class="row wrap">
            <button type="button" class="btn danger-solid" aria-label="确认删除案例" :disabled="deleting" @click="confirmDelete">
              {{ deleting ? "正在删除…" : "确认删除" }}
            </button>
            <button type="button" class="btn" aria-label="取消删除案例" :disabled="deleting" @click="deleteConfirm = false">取消</button>
          </div>
          <p v-if="deleteError" role="alert">{{ deleteError }}</p>
        </div>
      </div>

      <section class="case-section">
        <div class="between wrap">
          <h3>原文</h3>
          <button type="button" class="link" aria-label="刷新案例详情" @click="refresh">
            <RefreshCw :size="14" aria-hidden="true" />刷新
          </button>
        </div>
        <div class="case-raw">{{ detail.rawText }}</div>
      </section>

      <div class="grid case-meta-grid">
        <section class="mini">
          <h4>来源链接</h4>
          <a v-if="detail.sourceUrl" :href="detail.sourceUrl" target="_blank" rel="noopener noreferrer" class="case-source-link">
            {{ detail.sourceUrl }}
          </a>
          <p v-else class="inline-empty">未填写来源链接</p>
        </section>
        <section class="mini">
          <h4>备注</h4>
          <p v-if="detail.note" class="case-note">{{ detail.note }}</p>
          <p v-else class="inline-empty">未填写备注</p>
        </section>
      </div>

      <section class="case-analysis-section">
        <div class="between wrap">
          <div class="row wrap">
            <h3>有效分析</h3>
            <span class="badge" :class="caseStatusTone(detail.analysisStatus)">{{ caseStatusLabel(detail.analysisStatus) }}</span>
          </div>
          <div class="row wrap">
            <button
              type="button"
              class="btn"
              :aria-label="analyzeActionLabel"
              :disabled="analyzeBusy"
              @click="startAnalysis"
            >
              {{ analyzeBusy ? "正在提交…" : analyzeActionLabel }}
            </button>
          </div>
        </div>

        <p v-if="analyzeNotice" class="notice amber" role="status">{{ analyzeNotice }}</p>
        <p v-if="analyzeError" class="notice rose" role="alert">{{ analyzeError }}</p>

        <div v-if="analysisState === 'loading'" class="state-inline" role="status">正在读取有效分析…</div>
        <div v-else-if="analysisState === 'error'" class="notice rose" role="alert">
          <span class="grow">{{ analysisError }}</span>
          <button type="button" class="link" aria-label="重试读取有效分析" @click="load">重试</button>
        </div>
        <CaseAnalysisPanel
          v-else-if="hasValidAnalysis && analysis"
          :analysis="analysis"
          :categories="analysisCategories"
        />
        <div v-else class="notice">
          暂无有效分析。当前状态：{{ caseStatusLabel(detail.analysisStatus) }}。可以点击上方按钮开始分析；任务异步完成后请刷新查看。
        </div>
      </section>

      <section class="case-section">
        <h3>版本历史</h3>
        <p v-if="revisionError" class="notice rose" role="alert">{{ revisionError }}</p>
        <div class="revision-list">
          <div v-for="rev in revisions" :key="rev.revision" class="revision-row">
            <span class="badge" :class="rev.revision === detail.revision ? 'green' : 'neutral'">
              v{{ rev.revision }}<template v-if="rev.revision === detail.revision"> · 当前</template>
            </span>
            <span class="grow revision-copy">
              <b>{{ rev.title || "未命名案例" }}</b>
              <small>{{ formatDateTime(rev.createdAt) }}</small>
            </span>
            <button
              type="button"
              class="link"
              :aria-label="'查看历史版本 v' + rev.revision"
              :disabled="revisionLoading === rev.revision"
              @click="viewRevision(rev.revision)"
            >
              {{ revisionLoading === rev.revision ? "读取中…" : "查看此版本" }}
            </button>
          </div>
          <p v-if="!revisions.length" class="inline-empty">还没有历史版本记录。</p>
        </div>

        <div v-if="revisionView" class="revision-preview">
          <div class="between wrap">
            <b>历史版本 v{{ revisionView.revision }} 原文</b>
            <button type="button" class="link" aria-label="关闭历史版本预览" @click="revisionView = null">收起</button>
          </div>
          <p class="sub">标题：{{ revisionView.title || "未命名案例" }} · {{ formatDateTime(revisionView.createdAt) }}</p>
          <div class="case-raw">{{ revisionView.rawText }}</div>
          <div v-if="revisionView.revision !== detail.revision" class="stack">
            <div v-if="restoreConfirm === revisionView.revision" class="notice amber">
              <span class="grow">确认恢复版本 v{{ revisionView.revision }}？恢复会生成新的修订，并重新进行分析。</span>
              <button
                type="button"
                class="btn primary"
                aria-label="确认恢复历史版本"
                :disabled="restoreBusy"
                @click="restoreRevision(revisionView.revision)"
              >
                {{ restoreBusy ? "正在恢复…" : "确认恢复" }}
              </button>
              <button type="button" class="btn" aria-label="取消恢复历史版本" @click="restoreConfirm = null">取消</button>
            </div>
            <button v-else type="button" class="btn" aria-label="恢复此历史版本" @click="restoreConfirm = revisionView.revision">
              <RotateCw :size="14" aria-hidden="true" />恢复此版本
            </button>
            <p v-if="restoreError" class="notice rose" role="alert">{{ restoreError }}</p>
          </div>
        </div>
      </section>
    </div>
  </AppModal>
</template>
