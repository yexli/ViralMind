<script setup lang="ts">
import { computed, ref, watch } from "vue"
import AppModal from "../AppModal.vue"
import EmptyState from "../EmptyState.vue"
import { api, errorMessage } from "../../services/api"
import { useUiStore } from "../../stores/ui"
import type { CaseDetail, WikiDetail, WikiLinkItem, WikiRevisionSummary, WikiSourceItem } from "../../types"
import { confidenceLabel, wikiStateLabel, wikiStateTone } from "../../utils/knowledge"
import { formatDateTime } from "../../utils/format"

const props = defineProps<{ wikiId: string }>()
const emit = defineEmits<{ (e: "close"): void; (e: "changed"): void }>()

const ui = useUiStore()
const activeId = ref(props.wikiId)
const detail = ref<WikiDetail | null>(null)
const loading = ref(true)
const error = ref("")

const viewingRevision = ref<number | null>(null)
const revisionDetail = ref<WikiDetail | null>(null)
const revisionLoading = ref<number | null>(null)
const revisionError = ref("")
const rollbackConfirm = ref<number | null>(null)
const rollbackBusy = ref(false)
const rollbackError = ref("")

const sourceView = ref<{ key: string; detail: CaseDetail } | null>(null)
const sourceLoadingKey = ref<string | null>(null)
const sourceError = ref("")

let loadSeq = 0

const viewDetail = computed<WikiDetail | null>(() => revisionDetail.value ?? detail.value)
const sources = computed<WikiSourceItem[]>(() => (Array.isArray(viewDetail.value?.sources) ? viewDetail.value!.sources : []))
const links = computed<WikiLinkItem[]>(() => (Array.isArray(viewDetail.value?.links) ? viewDetail.value!.links : []))
const revisions = computed<WikiRevisionSummary[]>(() =>
  Array.isArray(detail.value?.revisions) ? detail.value!.revisions : [],
)
const isViewingOld = computed(() => viewingRevision.value !== null)

function sourceKey(source: WikiSourceItem): string {
  return source.caseId + ":" + source.caseRevision + ":" + source.ordinal
}

function linkRelationLabel(relation: string): string {
  return relation === "conflicts" ? "冲突" : "关联"
}

function linkRelationTone(relation: string): string {
  return relation === "conflicts" ? "rose" : "neutral"
}

async function load(id = activeId.value): Promise<void> {
  const seq = ++loadSeq
  loading.value = true
  error.value = ""
  viewingRevision.value = null
  revisionDetail.value = null
  revisionError.value = ""
  rollbackConfirm.value = null
  rollbackError.value = ""
  sourceView.value = null
  sourceError.value = ""
  try {
    const result = await api.wikiGet(id, 0)
    if (seq !== loadSeq) return
    detail.value = result
  } catch (cause) {
    if (seq !== loadSeq) return
    detail.value = null
    error.value = errorMessage(cause, "无法读取创作经验。")
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

watch(
  () => props.wikiId,
  (id) => {
    activeId.value = id
    void load(id)
  },
  { immediate: true },
)

function openWiki(id: string): void {
  if (id === activeId.value) return
  activeId.value = id
  void load(id)
}

async function viewRevision(revision: number): Promise<void> {
  if (!detail.value || revisionLoading.value !== null) return
  revisionError.value = ""
  rollbackConfirm.value = null
  rollbackError.value = ""
  if (revision === detail.value.currentRevision) {
    viewingRevision.value = null
    revisionDetail.value = null
    return
  }
  revisionLoading.value = revision
  try {
    revisionDetail.value = await api.wikiGet(activeId.value, revision)
    viewingRevision.value = revision
  } catch (cause) {
    revisionError.value = errorMessage(cause, "无法读取经验历史版本。")
  } finally {
    revisionLoading.value = null
  }
}

function backToCurrent(): void {
  viewingRevision.value = null
  revisionDetail.value = null
  rollbackConfirm.value = null
  rollbackError.value = ""
}

async function doRollback(): Promise<void> {
  if (rollbackConfirm.value === null || rollbackBusy.value) return
  rollbackBusy.value = true
  rollbackError.value = ""
  try {
    const updated = await api.wikiRollback(activeId.value, rollbackConfirm.value)
    detail.value = updated
    viewingRevision.value = null
    revisionDetail.value = null
    rollbackConfirm.value = null
    emit("changed")
    ui.notify("已回滚经验并生成新版本 v" + updated.currentRevision + "。", "success")
  } catch (cause) {
    rollbackError.value = errorMessage(cause, "回滚经验失败。")
  } finally {
    rollbackBusy.value = false
  }
}

async function toggleSource(source: WikiSourceItem): Promise<void> {
  const key = sourceKey(source)
  if (sourceView.value?.key === key) {
    sourceView.value = null
    return
  }
  sourceError.value = ""
  sourceLoadingKey.value = key
  try {
    const result = await api.caseGetRevision(source.caseId, source.caseRevision)
    sourceView.value = { key, detail: result }
  } catch (cause) {
    sourceError.value = errorMessage(cause, "无法读取来源案例修订。")
  } finally {
    sourceLoadingKey.value = null
  }
}
</script>

<template>
  <AppModal title="创作经验详情" :wide="true" @close="emit('close')">
    <div v-if="loading" class="panel state-panel" role="status" aria-live="polite">正在读取创作经验…</div>

    <div v-else-if="error" class="panel state-panel">
      <EmptyState title="无法读取创作经验" :description="error">
        <button type="button" class="btn primary" aria-label="重试读取创作经验" @click="load()">重试</button>
      </EmptyState>
    </div>

    <div v-else-if="viewDetail" class="stack wiki-detail">
      <header class="stack">
        <div class="row wrap">
          <span class="badge" :class="wikiStateTone(viewDetail.state)">{{ wikiStateLabel(viewDetail.state) }}</span>
          <span class="chip neutral">{{ viewDetail.categoryLabel || viewDetail.category }}</span>
          <span class="badge neutral">v{{ viewDetail.currentRevision }}</span>
          <span class="badge neutral">{{ confidenceLabel(viewDetail.confidenceKind) }}</span>
        </div>
        <h2 class="wiki-detail-title">{{ viewDetail.title }}</h2>
        <div class="row wrap">
          <small>置信类型：{{ confidenceLabel(viewDetail.confidenceKind) }}，不等同于已验证效果。</small>
          <small v-if="viewDetail.model">模型：{{ viewDetail.model }}</small>
          <small v-if="viewDetail.templateVersion">模板：{{ viewDetail.templateVersion }}</small>
          <small>更新于 {{ formatDateTime(viewDetail.updatedAt) }}</small>
        </div>
      </header>

      <div v-if="viewDetail.state === 'stale'" class="notice amber" role="alert">
        来源案例已变化，这条经验被标记为「待修复」，不会作为有效经验使用。请回到列表执行「修复失效」。
      </div>
      <div v-else-if="viewDetail.state === 'archived'" class="notice rose" role="alert">
        这条创作经验已归档。归档经验仅供查看历史，不应作为有效经验使用。
      </div>

      <div v-if="isViewingOld" class="notice amber">
        <span class="grow">正在查看历史版本 v{{ viewingRevision }}（当前版本 v{{ detail?.currentRevision }}）。</span>
        <button type="button" class="link" aria-label="返回当前经验版本" @click="backToCurrent">返回当前版本</button>
      </div>

      <div class="grid wiki-content-grid">
        <section class="mini wiki-block"><h4>方法</h4><p>{{ viewDetail.method || "未填写" }}</p></section>
        <section class="mini wiki-block"><h4>适用条件</h4><p>{{ viewDetail.conditions || "未填写" }}</p></section>
        <section class="mini wiki-block"><h4>迁移方法</h4><p>{{ viewDetail.transfer || "未填写" }}</p></section>
        <section class="mini wiki-block"><h4>局限</h4><p>{{ viewDetail.limitations || "未填写" }}</p></section>
      </div>

      <section class="wiki-section">
        <h4>来源证据</h4>
        <p v-if="sourceError" class="notice rose" role="alert">{{ sourceError }}</p>
        <div v-if="!sources.length" class="inline-empty">还没有可回读的来源证据。</div>
        <div v-for="source in sources" :key="sourceKey(source)" class="wiki-source">
          <div class="between wrap">
            <div class="row wrap">
              <b>{{ source.caseTitle || source.caseId }}</b>
              <span class="badge neutral">来源修订 v{{ source.caseRevision }}</span>
            </div>
            <button
              type="button"
              class="link"
              :aria-label="'查看来源案例修订：' + (source.caseTitle || source.caseId) + ' v' + source.caseRevision"
              :disabled="sourceLoadingKey === sourceKey(source)"
              @click="toggleSource(source)"
            >
              {{ sourceLoadingKey === sourceKey(source) ? "读取中…" : sourceView?.key === sourceKey(source) ? "收起来源" : "查看来源原文" }}
            </button>
          </div>
          <div class="quote">{{ source.quote || "没有可回读的摘录。" }}</div>
          <small class="sub">字符范围 {{ source.startRune }}–{{ source.endRune }}</small>
          <div v-if="sourceView?.key === sourceKey(source)" class="wiki-source-raw">
            <b>{{ sourceView.detail.title || source.caseTitle || "来源案例" }}</b>
            <div class="case-raw">{{ sourceView.detail.rawText }}</div>
          </div>
        </div>
      </section>

      <section class="wiki-section">
        <h4>关联与冲突</h4>
        <p v-if="!links.length" class="inline-empty">暂无冲突或关联页。</p>
        <div v-else class="wiki-links">
          <button
            v-for="link in links"
            :key="link.targetId + link.relation + link.targetRevision"
            type="button"
            class="wiki-link-row"
            :aria-label="'打开关联经验：' + link.targetTitle"
            @click="openWiki(link.targetId)"
          >
            <span class="badge" :class="linkRelationTone(link.relation)">{{ linkRelationLabel(link.relation) }}</span>
            <span class="grow">{{ link.targetTitle || link.targetId }}</span>
            <small class="sub">v{{ link.targetRevision }} · {{ wikiStateLabel(link.targetState) }}</small>
          </button>
        </div>
      </section>

      <section class="wiki-section">
        <h4>历史修订</h4>
        <p v-if="revisionError" class="notice rose" role="alert">{{ revisionError }}</p>
        <div class="revision-list">
          <div v-for="revision in revisions" :key="revision.revision" class="revision-row">
            <span class="badge" :class="revision.revision === detail?.currentRevision ? 'green' : 'neutral'">
              v{{ revision.revision }}<template v-if="revision.revision === detail?.currentRevision"> · 当前</template>
            </span>
            <span class="grow revision-copy">
              <b>{{ revision.title || "未命名经验" }}</b>
              <small>{{ formatDateTime(revision.createdAt) }} · {{ confidenceLabel(revision.confidenceKind) }}</small>
            </span>
            <button
              v-if="revision.revision !== detail?.currentRevision"
              type="button"
              class="link"
              :aria-label="'查看经验版本 v' + revision.revision"
              :disabled="revisionLoading === revision.revision"
              @click="viewRevision(revision.revision)"
            >
              {{ revisionLoading === revision.revision ? "读取中…" : viewingRevision === revision.revision ? "正在查看" : "查看此版本" }}
            </button>
            <button
              v-if="revision.revision !== detail?.currentRevision"
              type="button"
              class="link"
              :aria-label="'回滚经验到版本 v' + revision.revision"
              :disabled="rollbackBusy"
              @click="rollbackConfirm = revision.revision; rollbackError = ''"
            >
              回滚
            </button>
          </div>
        </div>
      </section>

      <div v-if="rollbackConfirm !== null" class="notice amber">
        <div class="stack grow">
          <span>确认回滚到版本 v{{ rollbackConfirm }}？回滚会创建一个新版本并重新校验来源证据，不会改写历史。</span>
          <div class="row wrap">
            <button type="button" class="btn primary" aria-label="确认回滚经验版本" :disabled="rollbackBusy" @click="doRollback">
              {{ rollbackBusy ? "正在回滚…" : "确认回滚" }}
            </button>
            <button type="button" class="btn" aria-label="取消回滚经验版本" :disabled="rollbackBusy" @click="rollbackConfirm = null">取消</button>
          </div>
          <p v-if="rollbackError" role="alert">{{ rollbackError }}</p>
        </div>
      </div>
    </div>
  </AppModal>
</template>
