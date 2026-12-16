<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue"
import type { Component } from "vue"
import { RouterLink, useRoute, useRouter } from "vue-router"
import {
  ArrowLeft,
  Ban,
  BookOpen,
  Check,
  CheckCheck,
  CircleExclamationPoint,
  FileText,
  MessageSquare,
  Pencil,
  ScanSearch,
  Sparkles,
  Trash,
} from "@lucide/vue"
import ProductImage from "../components/ProductImage.vue"
import ProductFormModal from "../components/ProductFormModal.vue"
import DeleteProductDialog from "../components/DeleteProductDialog.vue"
import EmptyState from "../components/EmptyState.vue"
import { api, errorMessage } from "../services/api"
import { useProductsStore } from "../stores/products"
import { useStudioStore } from "../stores/studio"
import { useUiStore } from "../stores/ui"
import type {
  CaseListItem,
  CreativeProfile,
  CreativeVersionView,
  Product,
  ProductDeleteImpact,
  WikiListItem,
} from "../types"
import { formatDateTime } from "../utils/format"
import {
  caseStatusLabel,
  caseStatusTone,
  confidenceLabel,
  emptyCaseFilter,
  wikiStateLabel,
  wikiStateTone,
} from "../utils/knowledge"

type DetailTab = "overview" | "cases" | "experience" | "creative"

const tabDefs: { key: DetailTab; label: string }[] = [
  { key: "overview", label: "产品概览" },
  { key: "cases", label: "历史提示词" },
  { key: "experience", label: "相关经验" },
  { key: "creative", label: "创作记录" },
]

const route = useRoute()
const router = useRouter()
const products = useProductsStore()
const studio = useStudioStore()
const ui = useUiStore()

const product = ref<Product | null>(null)
const loading = ref(true)
const error = ref("")
let loadSeq = 0
const activeTab = ref<DetailTab>("overview")
const formOpen = ref(false)

const deleteImpact = ref<ProductDeleteImpact | null>(null)
const deleteStage = ref<"none" | "blocked" | "confirm">("none")
const deleteBusy = ref(false)
const deleteError = ref("")

const profile = ref<CreativeProfile | null>(null)
const profileLoading = ref(false)
const profileError = ref("")
let profileSeq = 0

const productId = computed(() => {
  const raw = route.params.id
  return Array.isArray(raw) ? raw[0] || "" : String(raw || "")
})

const unanalyzedCases = computed(() =>
  Math.max(0, (profile.value?.totalCases ?? 0) - (profile.value?.analyzedCases ?? 0)),
)
const profileAxes = computed(() => profile.value?.axes ?? [])
const profileGaps = computed(() => profile.value?.gaps ?? [])


const confirmedFacts = computed(() => (product.value?.facts ?? []).filter((fact) => fact.kind === "confirmed"))
const forbiddenFacts = computed(() => (product.value?.facts ?? []).filter((fact) => fact.kind === "forbidden"))

const caseItems = ref<CaseListItem[]>([])
const wikiItems = ref<WikiListItem[]>([])
const creativeItems = ref<CreativeVersionView[]>([])
const casesLoaded = ref(false)
const wikiLoaded = ref(false)
const creativesLoaded = ref(false)
const tabLoading = ref<DetailTab | null>(null)
const tabError = ref("")
let tabSeq = 0

function tabCount(key: DetailTab): number {
  const current = product.value
  if (!current) return 0
  if (key === "cases") return current.caseCount
  if (key === "experience") return current.experienceCount
  if (key === "creative") return current.creativeCount
  return 0
}

async function loadProfile(): Promise<void> {
  const seq = ++profileSeq
  profileLoading.value = true
  profileError.value = ""
  try {
    const result = await api.profileGet(productId.value)
    if (seq === profileSeq) profile.value = result
  } catch (cause) {
    if (seq === profileSeq) {
      profile.value = null
      profileError.value = errorMessage(cause, "无法读取创意画像。")
    }
  } finally {
    if (seq === profileSeq) profileLoading.value = false
  }
}

function axisBarWidth(count: number): string {
  const max = profile.value?.scaleMax ?? 0
  if (max <= 0 || count <= 0) return "0%"
  return Math.max(3, Math.round((count / max) * 100)) + "%"
}

async function load(): Promise<void> {
  const seq = ++loadSeq
  // The route id may change while the previous request is in flight. Invalidate
  // both that product response and any still-running profile load so a slow old
  // response cannot overwrite the newly selected product.
  profileSeq += 1
  loading.value = true
  error.value = ""
  profile.value = null
  profileError.value = ""
  try {
    const data = await api.productGet(productId.value)
    if (seq !== loadSeq) return
    product.value = data
    products.upsert(data)
    if (typeof document !== "undefined") document.title = data.name + " · ViralMind"
    void loadProfile()
  } catch (cause) {
    if (seq !== loadSeq) return
    product.value = null
    error.value = errorMessage(cause, "无法读取该产品。")
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

onMounted(() => {
  void load()
})

function resetTabData(): void {
  tabSeq += 1
  caseItems.value = []
  wikiItems.value = []
  creativeItems.value = []
  casesLoaded.value = false
  wikiLoaded.value = false
  creativesLoaded.value = false
  tabLoading.value = null
  tabError.value = ""
}

watch(productId, () => {
  activeTab.value = "overview"
  resetTabData()
  void load()
})

async function loadTab(key: DetailTab, force = false): Promise<void> {
  if (key === "overview" || !product.value) return
  if (key === "cases" && casesLoaded.value && !force) return
  if (key === "experience" && wikiLoaded.value && !force) return
  if (key === "creative" && creativesLoaded.value && !force) return
  const seq = ++tabSeq
  tabLoading.value = key
  tabError.value = ""
  try {
    if (key === "cases") {
      const filter = emptyCaseFilter()
      filter.productId = productId.value
      const list = await api.caseList(filter)
      if (seq !== tabSeq) return
      caseItems.value = list
      casesLoaded.value = true
    } else if (key === "experience") {
      const list = await api.wikiList({ productId: productId.value, limit: 100, offset: 0 })
      if (seq !== tabSeq) return
      wikiItems.value = list
      wikiLoaded.value = true
    } else {
      const list = await api.studioCreativeVersions({ productId: productId.value, sessionId: "", savedOnly: false, query: "" })
      if (seq !== tabSeq) return
      creativeItems.value = list
      creativesLoaded.value = true
    }
  } catch (cause) {
    if (seq === tabSeq) {
      const label = key === "cases" ? "历史提示词" : key === "experience" ? "相关经验" : "创作记录"
      tabError.value = errorMessage(cause, "无法读取" + label + "。")
    }
  } finally {
    if (seq === tabSeq) tabLoading.value = null
  }
}

function selectTab(key: DetailTab): void {
  activeTab.value = key
  tabError.value = ""
  if (key !== "overview") void loadTab(key)
}

function openCase(item: CaseListItem): void {
  void router.push({ name: "knowledge", query: { tab: "cases", case: item.id } })
}

function openWiki(item: WikiListItem): void {
  void router.push({ name: "knowledge", query: { tab: "wiki", wiki: item.id } })
}

async function openCreative(item: CreativeVersionView): Promise<void> {
  if (!item.sessionId) {
    startCreative()
    return
  }
  try {
    await studio.openSession(item.sessionId)
  } catch (cause) {
    tabError.value = errorMessage(cause, "无法打开这条创作记录的会话。")
    return
  }
  if (studio.sessionError || studio.currentSessionId !== item.sessionId) {
    tabError.value = studio.sessionError || "无法打开这条创作记录的会话。"
    return
  }
  void router.push({ name: "workbench" })
}

function startCreative(): void {
  if (!product.value) return
  void router.push({ name: "workbench", query: { product: product.value.id } })
}

function onSaved(saved: Product): void {
  product.value = saved
  products.upsert(saved)
  formOpen.value = false
  ui.notify("产品已更新。", "success")
}

async function requestDelete(): Promise<void> {
  if (!product.value || deleteBusy.value) return
  deleteBusy.value = true
  deleteError.value = ""
  try {
    const impact = await products.deleteImpact(product.value.id)
    deleteImpact.value = impact
    deleteStage.value = impact.canDelete ? "confirm" : "blocked"
  } catch (cause) {
    ui.notify(errorMessage(cause, "无法检查产品的关联依赖。"), "error")
  } finally {
    deleteBusy.value = false
  }
}

function closeDelete(): void {
  if (deleteBusy.value) return
  deleteStage.value = "none"
  deleteImpact.value = null
  deleteError.value = ""
}

async function confirmDelete(): Promise<void> {
  if (!product.value || deleteBusy.value) return
  const removedName = product.value.name
  deleteBusy.value = true
  deleteError.value = ""
  try {
    await products.remove(product.value.id)
    deleteStage.value = "none"
    deleteImpact.value = null
    ui.notify("已删除产品「" + removedName + "」。", "success")
    await router.replace({ name: "products" })
  } catch (cause) {
    deleteError.value = errorMessage(cause, "删除产品失败。")
  } finally {
    deleteBusy.value = false
  }
}

function viewCases(): void {
  const id = product.value?.id || ""
  deleteStage.value = "none"
  deleteImpact.value = null
  void router.push({ name: "knowledge", query: { tab: "cases", product: id } })
}
</script>

<template>
  <div class="page detail-page">
    <RouterLink class="link back-link" to="/products" aria-label="返回产品库">
      <ArrowLeft :size="16" aria-hidden="true" />返回产品库
    </RouterLink>

    <div v-if="loading" class="panel state-panel mt" role="status" aria-live="polite">正在读取产品…</div>

    <div v-else-if="error" class="panel state-panel mt">
      <EmptyState :icon="CircleExclamationPoint" title="无法读取该产品" :description="error">
        <button type="button" class="btn primary" aria-label="重试读取产品" @click="load">重试</button>
        <RouterLink class="btn" to="/products" aria-label="返回产品库">返回产品库</RouterLink>
      </EmptyState>
    </div>

    <template v-else-if="product">
      <section class="panel detail-summary mt" aria-label="产品头部信息">
        <div class="between detail-summary-top">
          <div class="row detail-identity">
            <div class="detail-thumb">
              <ProductImage
                :asset-id="product.imageAssetId || product.image?.id"
                :name="product.name"
                variant="hero"
              />
            </div>
            <div class="grow detail-identity-text">
              <div class="row wrap detail-name-row">
                <h1>{{ product.name }}</h1>
                <span class="badge neutral">修订 v{{ product.revision }}</span>
              </div>
              <div class="row wrap detail-tags">
                <span v-for="tag in product.tags" :key="tag.id || tag.name" class="chip neutral">{{ tag.name }}</span>
                <span v-if="!product.tags.length" class="sub">还没有标签</span>
              </div>
              <small>更新于 {{ formatDateTime(product.updatedAt) }} · 创建于 {{ formatDateTime(product.createdAt) }}</small>
            </div>
          </div>

          <div class="row wrap detail-actions">
            <button type="button" class="btn" aria-label="编辑产品" @click="formOpen = true">
              <Pencil :size="16" aria-hidden="true" />编辑产品
            </button>
            <button type="button" class="btn primary" aria-label="开始创意" @click="startCreative">
              <Sparkles :size="16" aria-hidden="true" />开始创意
            </button>
            <button
              type="button"
              class="btn danger"
              aria-label="删除产品"
              :disabled="deleteBusy"
              @click="requestDelete"
            >
              <Trash :size="16" aria-hidden="true" />删除
            </button>
          </div>
        </div>

        <div class="hr"></div>
        <div class="tri detail-stats">
          <div class="mini"><b>{{ product.caseCount }}</b><small>历史提示词</small></div>
          <div class="mini"><b>{{ product.experienceCount }}</b><small>相关经验</small></div>
          <div class="mini"><b>{{ product.creativeCount }}</b><small>创作记录</small></div>
        </div>
      </section>

      <div class="tabs detail-tabs" role="tablist" aria-label="产品档案页签">
        <button
          v-for="tab in tabDefs"
          :id="'detail-tab-' + tab.key"
          :key="tab.key"
          type="button"
          role="tab"
          class="tab"
          :class="{ active: activeTab === tab.key }"
          :aria-selected="activeTab === tab.key"
          :aria-controls="'detail-panel-' + tab.key"
          :aria-label="tab.label"
          @click="selectTab(tab.key)"
        >
          {{ tab.label }}<span v-if="tab.key !== 'overview'" class="tab-count">{{ tabCount(tab.key) }}</span>
        </button>
      </div>

      <section
        :id="'detail-panel-' + activeTab"
        class="detail-panel"
        role="tabpanel"
        :aria-labelledby="'detail-tab-' + activeTab"
        tabindex="0"
      >
        <div v-if="activeTab === 'overview'" class="stack">
          <div class="grid overview-grid">
            <section class="panel fact-panel" aria-label="已确认卖点">
              <div class="row panel-title-row">
                <span class="mark" aria-hidden="true"><CheckCheck :size="18" /></span>
                <div>
                  <h3>已确认卖点</h3>
                  <p>只有已确认信息才可支持能力、材质、认证与量化参数。</p>
                </div>
              </div>
              <ul v-if="confirmedFacts.length" class="fact-list">
                <li v-for="fact in confirmedFacts" :key="fact.id">
                  <Check :size="16" aria-hidden="true" />
                  <span>{{ fact.text }}</span>
                </li>
              </ul>
              <p v-else class="inline-empty">还没有已确认卖点。</p>
            </section>

            <section class="panel fact-panel" aria-label="禁用说法">
              <div class="row panel-title-row">
                <span class="mark violet" aria-hidden="true"><Ban :size="18" /></span>
                <div>
                  <h3>禁用说法</h3>
                  <p>禁用说法优先级最高，创作时不会写入这些承诺。</p>
                </div>
              </div>
              <ul v-if="forbiddenFacts.length" class="fact-list fact-list-forbidden">
                <li v-for="fact in forbiddenFacts" :key="fact.id">
                  <Ban :size="16" aria-hidden="true" />
                  <span>{{ fact.text }}</span>
                </li>
              </ul>
              <p v-else class="inline-empty">还没有禁用说法。</p>
            </section>
          </div>

          <section class="panel" aria-label="产品说明">
            <h3>产品说明</h3>
            <p v-if="product.description" class="detail-description">{{ product.description }}</p>
            <p v-else class="inline-empty">还没有填写产品说明。</p>
          </section>

          <section class="panel" aria-label="动态创意画像">
            <div class="row panel-title-row">
              <span class="mark violet" aria-hidden="true"><ScanSearch :size="18" /></span>
              <div>
                <h3>动态创意画像</h3>
                <p>根据当前有效案例的分析结果统计六类创作方向。</p>
              </div>
            </div>

            <div v-if="profileLoading" class="state-inline" role="status">正在读取创意画像…</div>
            <div v-else-if="profileError" class="notice rose" role="alert">
              <span class="grow">{{ profileError }}</span>
              <button type="button" class="link" aria-label="重试读取创意画像" @click="loadProfile">重试</button>
            </div>
            <template v-else-if="profile">
              <div class="stack profile-summary">
                <div class="row wrap profile-stat-chips">
                  <span class="badge">覆盖 {{ profile.analyzedCases }} / {{ profile.totalCases }} 条</span>
                  <span v-if="profile.totalCases > 0" class="badge neutral">覆盖率 {{ profile.coveragePercent }}%（已分析 ÷ 全部案例）</span>
                  <span class="chip neutral">未分析 {{ unanalyzedCases }}</span>
                  <span class="chip neutral">待分析 {{ profile.pendingCases }}</span>
                  <span class="chip neutral">失败 {{ profile.failedCases }}</span>
                  <span class="chip neutral">已分析但未分类 {{ profile.unclassifiedCases }}</span>
                  <span v-if="profile.otherCases > 0" class="chip neutral">其他 {{ profile.otherCases }}</span>
                </div>
                <p class="sub">覆盖分母：全部案例 {{ profile.totalCases }} 条。未分析、失败与未分类的案例不按 0 标签处理，也不会被算作任何一类。</p>
              </div>

              <div v-if="profile.totalCases === 0" class="profile-empty">
                <b>还没有案例</b>
                <small>这个产品还没有历史提示词。录入并分析案例后，这里会按真实统计显示六类画像。</small>
              </div>

              <div class="profile-axes" aria-label="六类创作方向统计">
                <div v-for="axis in profileAxes" :key="axis.code" class="profile-axis">
                  <div class="between wrap">
                    <b>{{ axis.label }}</b>
                    <span class="profile-axis-value">
                      <template v-if="axis.isGap">空白 · 0 条</template>
                      <template v-else>{{ axis.count }} 条<template v-if="profile.analyzedCases > 0"> · 占已分析 {{ axis.share }}%</template></template>
                    </span>
                  </div>
                  <div class="profile-bar" aria-hidden="true"><span :style="{ width: axisBarWidth(axis.count) }"></span></div>
                  <small>已分析案例中出现 {{ axis.count }} 条</small>
                </div>
              </div>

              <div v-if="profileGaps.length" class="row wrap profile-gaps">
                <span class="sub">空白类目：</span>
                <span v-for="gap in profileGaps" :key="gap.code" class="chip neutral">{{ gap.label }}</span>
              </div>
              <p v-else class="sub">六类画像均已有案例覆盖，没有空白类目。</p>
              <small class="profile-foot">字典 {{ profile.dictionaryVersion }} · 更新于 {{ formatDateTime(profile.computedAt) }}</small>
            </template>
          </section>
        </div>

        <div v-else-if="activeTab === 'cases'" class="stack product-tab-panel">
          <div class="between wrap">
            <div>
              <h3>历史提示词</h3>
              <p>来自 CaseList 的真实原始案例（productId={{ product.id }}）。</p>
            </div>
            <span class="badge neutral">共 {{ caseItems.length }} 条</span>
          </div>
          <div v-if="tabLoading === 'cases' && !caseItems.length" class="state-inline" role="status">正在读取历史提示词…</div>
          <template v-else>
            <div v-if="tabError" class="notice rose" role="alert">
              <span class="grow">{{ tabError }}</span>
              <button type="button" class="link" aria-label="重试读取历史提示词" @click="loadTab('cases', true)">重试</button>
            </div>
            <div v-if="caseItems.length" class="product-tab-list">
              <button
                v-for="item in caseItems"
                :key="item.id"
                type="button"
                class="product-tab-row"
                :aria-label="'打开案例：' + (item.title || '未命名案例')"
                @click="openCase(item)"
              >
                <span class="grow product-tab-copy">
                  <span class="row wrap">
                    <b>{{ item.title || "未命名案例" }}</b>
                    <span class="badge neutral">修订 v{{ item.revision }}</span>
                    <span class="badge" :class="caseStatusTone(item.analysisStatus)">{{ caseStatusLabel(item.analysisStatus) }}</span>
                  </span>
                  <small>{{ item.rawPreview || "（无原文摘要）" }}</small>
                  <small>更新于 {{ formatDateTime(item.updatedAt) }}</small>
                </span>
                <span class="link">查看案例</span>
              </button>
            </div>
            <div v-else-if="!tabError" class="panel state-panel">
              <EmptyState title="还没有历史提示词" description="这个产品还没有关联案例。可到创意知识库录入原文并开始分析。">
                <RouterLink class="btn primary" :to="{ name: 'knowledge', query: { tab: 'cases' } }" aria-label="去知识库录入案例">
                  去知识库录入案例
                </RouterLink>
              </EmptyState>
            </div>
          </template>
        </div>

        <div v-else-if="activeTab === 'experience'" class="stack product-tab-panel">
          <div class="between wrap">
            <div>
              <h3>相关经验</h3>
              <p>来自 WikiList 的创作经验（productId={{ product.id }}）。</p>
            </div>
            <span class="badge neutral">共 {{ wikiItems.length }} 条</span>
          </div>
          <div v-if="tabLoading === 'experience' && !wikiItems.length" class="state-inline" role="status">正在读取相关经验…</div>
          <template v-else>
            <div v-if="tabError" class="notice rose" role="alert">
              <span class="grow">{{ tabError }}</span>
              <button type="button" class="link" aria-label="重试读取相关经验" @click="loadTab('experience', true)">重试</button>
            </div>
            <div v-if="wikiItems.length" class="product-tab-list">
              <button
                v-for="item in wikiItems"
                :key="item.id"
                type="button"
                class="product-tab-row"
                :aria-label="'打开创作经验：' + (item.title || '未命名经验')"
                @click="openWiki(item)"
              >
                <span class="grow product-tab-copy">
                  <span class="row wrap">
                    <b>{{ item.title || "未命名经验" }}</b>
                    <span class="badge" :class="wikiStateTone(item.state)">{{ wikiStateLabel(item.state) }}</span>
                    <span class="chip neutral">{{ item.categoryLabel || item.category }}</span>
                    <span class="badge neutral">{{ confidenceLabel(item.confidenceKind) }}</span>
                    <span class="badge neutral">v{{ item.currentRevision }}</span>
                  </span>
                  <small>{{ item.preview || item.method || "（无摘要）" }}</small>
                  <small>更新于 {{ formatDateTime(item.updatedAt) }}</small>
                </span>
                <span class="link">查看经验</span>
              </button>
            </div>
            <div v-else-if="!tabError" class="panel state-panel">
              <EmptyState title="还没有相关创作经验" description="只有当这个产品的有效案例归纳出创作经验后，这里才会出现记录。">
                <RouterLink class="btn" :to="{ name: 'knowledge', query: { tab: 'wiki' } }" aria-label="去知识库查看创作经验">
                  去知识库查看创作经验
                </RouterLink>
              </EmptyState>
            </div>
          </template>
        </div>

        <div v-else class="stack product-tab-panel">
          <div class="between wrap">
            <div>
              <h3>创作记录</h3>
              <p>来自 StudioCreativeVersions 的真实创意版本（productId={{ product.id }}）。</p>
            </div>
            <span class="badge neutral">共 {{ creativeItems.length }} 条</span>
          </div>
          <div v-if="tabLoading === 'creative' && !creativeItems.length" class="state-inline" role="status">正在读取创作记录…</div>
          <template v-else>
            <div v-if="tabError" class="notice rose" role="alert">
              <span class="grow">{{ tabError }}</span>
              <button type="button" class="link" aria-label="重试读取创作记录" @click="loadTab('creative', true)">重试</button>
            </div>
            <div v-if="creativeItems.length" class="product-tab-list">
              <button
                v-for="item in creativeItems"
                :key="item.id"
                type="button"
                class="product-tab-row"
                :aria-label="'打开创作记录：' + (item.outline?.title || '未命名创意')"
                @click="openCreative(item)"
              >
                <span class="grow product-tab-copy">
                  <span class="row wrap">
                    <b>{{ item.outline?.title || "未命名创意" }}</b>
                    <span class="badge neutral">V{{ item.versionNo }}</span>
                    <span v-if="item.saved" class="badge green">已收藏</span>
                  </span>
                  <small>{{ item.outline?.hook || item.outline?.development || "（无简述）" }}</small>
                  <small>创建于 {{ formatDateTime(item.createdAt) }}<template v-if="item.model"> · {{ item.model }}</template></small>
                </span>
                <span class="link">打开创作记录</span>
              </button>
            </div>
            <div v-else-if="!tabError" class="panel state-panel">
              <EmptyState title="还没有创作记录" description="用这个产品生成创意后，各版本会显示在这里。">
                <button type="button" class="btn primary" aria-label="用这个产品开始创意" @click="startCreative">开始创意</button>
              </EmptyState>
            </div>
          </template>
        </div>
      </section>

      <ProductFormModal v-if="formOpen" :product="product" @close="formOpen = false" @saved="onSaved" />

      <DeleteProductDialog
        v-if="deleteStage !== 'none' && deleteImpact"
        :impact="deleteImpact"
        :mode="deleteStage === 'blocked' ? 'blocked' : 'confirm'"
        :busy="deleteBusy"
        :error="deleteError"
        @close="closeDelete"
        @confirm="confirmDelete"
        @view-cases="viewCases"
      />
    </template>
  </div>
</template>
