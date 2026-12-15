<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from "vue"
import { RouterLink } from "vue-router"
import { ChevronRight, CircleExclamationPoint, FileText, Files, Plus, Search } from "@lucide/vue"
import CaseDetailModal from "./CaseDetailModal.vue"
import CaseFormModal from "./CaseFormModal.vue"
import BatchImportModal from "./BatchImportModal.vue"
import EmptyState from "../EmptyState.vue"
import { api, errorMessage } from "../../services/api"
import { useProductsStore } from "../../stores/products"
import { useUiStore } from "../../stores/ui"
import type { AnalysisCategory, CaseDetail, CaseListItem } from "../../types"
import { caseStatusLabel, caseStatusTone, emptyCaseFilter } from "../../utils/knowledge"
import { formatDateTime } from "../../utils/format"

const props = defineProps<{ query: string; analysisCategories: AnalysisCategory[]; initialCaseId?: string }>()
const emit = defineEmits<{ (e: "consume-initial"): void }>()

const products = useProductsStore()
const ui = useUiStore()
const items = ref<CaseListItem[]>([])
const loading = ref(false)
const loaded = ref(false)
const error = ref("")
const knownCaseTags = ref<string[]>([])
const filters = reactive({ productId: "", productTag: "", caseTag: "", status: "" })
const selectedCaseId = ref<string | null>(props.initialCaseId || null)
const formOpen = ref(false)
const editingDetail = ref<CaseDetail | null>(null)
const batchOpen = ref(false)

let requestSeq = 0

const productTagOptions = computed(() => {
  const names = new Set<string>()
  for (const product of products.items) for (const tag of product.tags) names.add(tag.name)
  return Array.from(names).sort((a, b) => a.localeCompare(b, "zh-Hans-CN"))
})
const productOptions = computed(() => products.items)
const hasFilters = computed(
  () => Boolean(filters.productId || filters.productTag || filters.caseTag || filters.status || props.query.trim()),
)
const visibleCount = computed(() => items.value.length)

function addKnownCaseTags(list: CaseListItem[]): void {
  const set = new Set(knownCaseTags.value)
  for (const item of list) for (const tag of item.tags ?? []) set.add(tag.name)
  knownCaseTags.value = Array.from(set).sort((a, b) => a.localeCompare(b, "zh-Hans-CN"))
}

async function loadCases(): Promise<void> {
  const seq = ++requestSeq
  loading.value = true
  error.value = ""
  try {
    const filter = emptyCaseFilter(props.query.trim())
    filter.productId = filters.productId
    filter.productTags = filters.productTag ? [filters.productTag] : []
    filter.caseTags = filters.caseTag ? [filters.caseTag] : []
    filter.status = filters.status
    const result = await api.caseList(filter)
    if (seq !== requestSeq) return
    items.value = result
    loaded.value = true
    addKnownCaseTags(result)
  } catch (cause) {
    if (seq === requestSeq) error.value = errorMessage(cause, "案例列表读取失败。")
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

watch(
  () => [props.query, filters.productId, filters.productTag, filters.caseTag, filters.status],
  () => {
    void loadCases()
  },
  { immediate: true },
)

onMounted(() => {
  if (!products.loaded && !products.loading) void products.load()
  if (props.initialCaseId) emit("consume-initial")
})

function clearFilters(): void {
  filters.productId = ""
  filters.productTag = ""
  filters.caseTag = ""
  filters.status = ""
}

function openCase(id: string): void {
  selectedCaseId.value = id
}

function openNewCase(): void {
  editingDetail.value = null
  formOpen.value = true
}

function onCaseFormSaved(detail: CaseDetail): void {
  formOpen.value = false
  editingDetail.value = null
  selectedCaseId.value = detail.id
  void loadCases()
}

function onEditRequested(detail: CaseDetail): void {
  selectedCaseId.value = null
  editingDetail.value = detail
  formOpen.value = true
}

function onCaseDeleted(): void {
  selectedCaseId.value = null
  void loadCases()
}

function onBatchCommitted(): void {
  void loadCases()
}

function retry(): void {
  void loadCases()
}

function tagSourceLabel(source: string): string {
  return source === "analyzed" ? "AI 分析" : "手动"
}
</script>

<template>
  <div class="knowledge-panel cases-panel">
    <div class="between wrap panel-toolbar">
      <div class="row wrap toolbar-summary">
        <b>原始案例</b>
        <small>共 {{ visibleCount }} 条{{ props.query ? "（已按搜索筛选）" : "" }}</small>
      </div>
      <div class="row wrap">
        <button type="button" class="btn" aria-label="录入原始案例" @click="openNewCase">
          <Plus :size="16" aria-hidden="true" />录入案例
        </button>
        <button type="button" class="btn primary" aria-label="批量录入案例" @click="batchOpen = true">
          <Files :size="16" aria-hidden="true" />批量录入
        </button>
      </div>
    </div>

    <div class="row wrap filter-bar">
      <label class="filter-field">
        <span>产品</span>
        <select v-model="filters.productId" aria-label="按产品筛选案例">
          <option value="">全部产品</option>
          <option v-for="product in productOptions" :key="product.id" :value="product.id">{{ product.name }}</option>
        </select>
      </label>
      <label class="filter-field">
        <span>产品标签</span>
        <select v-model="filters.productTag" aria-label="按产品标签筛选案例">
          <option value="">全部产品标签</option>
          <option v-for="name in productTagOptions" :key="name" :value="name">{{ name }}</option>
        </select>
      </label>
      <label class="filter-field">
        <span>创意标签</span>
        <select v-model="filters.caseTag" aria-label="按创意标签筛选案例">
          <option value="">全部创意标签</option>
          <option v-for="name in knownCaseTags" :key="name" :value="name">{{ name }}</option>
        </select>
      </label>
      <label class="filter-field">
        <span>分析状态</span>
        <select v-model="filters.status" aria-label="按分析状态筛选案例">
          <option value="">全部状态</option>
          <option value="pending">待分析</option>
          <option value="analyzed">已分析</option>
          <option value="failed">分析失败</option>
          <option value="stale">待更新</option>
        </select>
      </label>
      <button v-if="hasFilters" type="button" class="link filter-clear" aria-label="清除案例筛选" @click="clearFilters">
        清除筛选
      </button>
    </div>

    <div v-if="loading && !loaded" class="panel state-panel" role="status" aria-live="polite">正在读取案例…</div>

    <div v-else-if="error && items.length === 0" class="panel state-panel">
      <EmptyState :icon="CircleExclamationPoint" title="案例列表读取失败" :description="error">
        <button type="button" class="btn primary" aria-label="重试读取案例列表" @click="retry">重试</button>
      </EmptyState>
    </div>

    <template v-else>
      <div v-if="error" class="notice rose" role="alert">
        <span class="grow">{{ error }}</span>
        <button type="button" class="link" aria-label="重试读取案例列表" @click="retry">重试</button>
      </div>

      <div v-if="items.length === 0" class="panel cases-empty">
        <EmptyState
          :icon="hasFilters ? Search : FileText"
          :title="hasFilters ? '没有找到匹配的案例' : '还没有原始案例'"
          :description="
            hasFilters
              ? '调整顶部搜索词或清除筛选后再试。'
              : '录入一条提示词原文，或批量导入 TXT / Markdown 文本，开始积累创作资料。'
          "
        >
          <template v-if="!hasFilters">
            <button type="button" class="btn primary" aria-label="录入第一条原始案例" @click="openNewCase">
              <Plus :size="16" aria-hidden="true" />录入案例
            </button>
            <button type="button" class="btn" aria-label="批量录入原始案例" @click="batchOpen = true">
              <Files :size="16" aria-hidden="true" />批量录入
            </button>
          </template>
          <template v-else>
            <button type="button" class="btn" aria-label="清除全部案例筛选" @click="clearFilters">清除筛选</button>
          </template>
          <RouterLink v-if="!products.items.length" class="link" to="/products" aria-label="前往产品库建立产品">
            还没有产品？去产品库建立产品档案
          </RouterLink>
        </EmptyState>
      </div>

      <div v-else class="case-list">
        <button
          v-for="item in items"
          :key="item.id"
          type="button"
          class="case-row"
          :aria-label="'查看案例：' + (item.title || '未命名案例')"
          @click="openCase(item.id)"
        >
          <span class="grow case-row-main">
            <span class="case-row-title-row">
              <b class="case-title">{{ item.title || "未命名案例" }}</b>
              <span class="badge neutral">修订 v{{ item.revision }}</span>
              <span class="badge" :class="caseStatusTone(item.analysisStatus)">{{ caseStatusLabel(item.analysisStatus) }}</span>
            </span>
            <span class="row wrap case-meta">
              <span class="chip neutral">{{ item.productName || "未关联产品" }}</span>
              <span v-for="tag in item.tags" :key="tag.id || tag.name" class="chip case-tag" :class="'tag-' + tag.source">
                {{ tag.name }}<span class="tag-source">{{ tagSourceLabel(tag.source) }}</span>
              </span>
              <small>版本 {{ item.revisionCount }} · 更新于 {{ formatDateTime(item.updatedAt) }}</small>
            </span>
            <span class="case-excerpt">{{ item.rawPreview || "（暂无原文摘要）" }}</span>
          </span>
          <ChevronRight :size="17" class="row-chevron" aria-hidden="true" />
        </button>
      </div>

      <p v-if="items.length >= 100" class="sub result-hint">
        当前最多显示 100 条案例；请用搜索或筛选缩小范围。
      </p>
    </template>

    <CaseDetailModal
      v-if="selectedCaseId"
      :case-id="selectedCaseId"
      :analysis-categories="props.analysisCategories"
      @close="selectedCaseId = null"
      @changed="loadCases"
      @deleted="onCaseDeleted"
      @edit="onEditRequested"
    />
    <CaseFormModal
      v-if="formOpen"
      :case-detail="editingDetail"
      :default-product-id="filters.productId || undefined"
      @close="formOpen = false"
      @saved="onCaseFormSaved"
    />
    <BatchImportModal
      v-if="batchOpen"
      :default-product-id="filters.productId || undefined"
      @close="batchOpen = false"
      @committed="onBatchCommitted"
    />
  </div>
</template>
