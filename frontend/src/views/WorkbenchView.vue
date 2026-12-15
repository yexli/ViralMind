<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from "vue"
import type { Component } from "vue"
import { RouterLink, useRoute, useRouter } from "vue-router"
import { CircleExclamationPoint, Layers, Repeat2, Shuffle } from "@lucide/vue"
import HeroPlane from "../components/HeroPlane.vue"
import ChatComposer from "../components/ChatComposer.vue"
import ChatTurn from "../components/ChatTurn.vue"
import ReferencePanel from "../components/ReferencePanel.vue"
import ReferenceDrawer from "../components/ReferenceDrawer.vue"
import ProductPickerModal from "../components/ProductPickerModal.vue"
import BriefModal from "../components/BriefModal.vue"
import CreativeOutlineModal from "../components/CreativeOutlineModal.vue"
import EvidenceModal from "../components/EvidenceModal.vue"
import ReferenceQuoteModal from "../components/ReferenceQuoteModal.vue"
import CreativeIterateModal from "../components/CreativeIterateModal.vue"
import CreativeCompareModal from "../components/CreativeCompareModal.vue"
import CreativeFeedbackModal from "../components/CreativeFeedbackModal.vue"
import EmptyState from "../components/EmptyState.vue"
import { ApiError, errorMessage } from "../services/api"
import { useProductsStore } from "../stores/products"
import { useSettingsStore } from "../stores/settings"
import { useStudioStore } from "../stores/studio"
import { useUiStore } from "../stores/ui"
import { useWorkspaceStore } from "../stores/workspace"
import type {
  ComposerError,
  CreativeVersionView,
  Product,
  ProductFact,
  StudioScope,
  StudioStrength,
  TurnReferenceView,
} from "../types"
import { briefHasContent } from "../utils/labels"

interface ComposerIntent {
  key: string
  title: string
  subtitle: string
  icon: Component
  markClass: string
  prompt: string
  strength: StudioStrength
  scope?: StudioScope
}

const intents: ComposerIntent[] = [
  {
    key: "summary",
    title: "总结历史创意",
    subtitle: "归纳高频手法与空白",
    icon: Layers,
    markClass: "",
    prompt: "请总结我的历史创意：归纳反复出现的开场、结构和表达手法，指出仍未被覆盖的方向。",
    strength: "smart",
    scope: "all",
  },
  {
    key: "transfer",
    title: "迁移优秀经验",
    subtitle: "复用可迁移的创作方法",
    icon: Repeat2,
    markClass: "violet",
    prompt: "请从我的历史案例与创作经验中，找出可以迁移到当前产品的创作方法。说明保留什么、替换什么，以及为什么适合当前产品。",
    strength: "reuse",
  },
  {
    key: "explore",
    title: "探索全新创意",
    subtitle: "尝试不同视角",
    icon: Shuffle,
    markClass: "teal",
    prompt: "请为当前产品探索一个与历史创意明显不同的新方向：先指出常见套路，再给出新的视角或机制，并说明创新点。",
    strength: "breakthrough",
  },
]

const route = useRoute()
const router = useRouter()
const products = useProductsStore()
const studio = useStudioStore()
const workspace = useWorkspaceStore()
const settings = useSettingsStore()
const ui = useUiStore()

const stageEl = ref<HTMLElement | null>(null)
const composerRef = ref<InstanceType<typeof ChatComposer> | null>(null)
const pickerOpen = ref(false)
const briefOpen = ref(false)
const sendError = ref<ComposerError | null>(null)
const outlineTarget = ref<{ creative: CreativeVersionView; facts: ProductFact[] } | null>(null)
const evidenceTarget = ref<CreativeVersionView | null>(null)
const referenceTarget = ref<TurnReferenceView | null>(null)
const iterateTarget = ref<CreativeVersionView | null>(null)
const compareTarget = ref<CreativeVersionView | null>(null)
const feedbackTarget = ref<CreativeVersionView | null>(null)

const hasProducts = computed(() => products.items.length > 0)
const isChat = computed(() => Boolean(studio.currentSessionId))
const busy = computed(() => studio.sending || Boolean(studio.activeTurnId))
const settingsReady = computed(() => settings.loaded || Boolean(settings.error))

const heroTitle = computed(() => (hasProducts.value ? "今天，想创造什么？" : "开始你的第一次创作"))
const heroSubtitle = computed(() =>
  hasProducts.value
    ? "从过往案例中汲取灵感，为产品找到新的表达。"
    : "先建立产品档案，再添加案例或直接构思。",
)
const sessionTitle = computed(() => studio.session?.title || "新创意")
const sessionProductName = computed(() => studio.session?.productName || studio.sessionProduct?.name || "")
const fatalSessionError = computed(() => Boolean(studio.sessionError) && !studio.session)

function applyDefaultsIfNeeded(): void {
  if (workspace.defaultsApplied || !settingsReady.value) return
  workspace.applyDefaults(settings.current)
}

watch(
  [() => settings.loaded, () => settings.error],
  () => applyDefaultsIfNeeded(),
  { immediate: true },
)

onMounted(() => {
  applyDefaultsIfNeeded()
  void products.load()
  void studio.ensureSessions()
  if (!settings.loaded && !settings.loading) void settings.load()
})

function scrollToBottom(): void {
  const element = stageEl.value
  if (element) element.scrollTop = element.scrollHeight
}

watch(
  () => [studio.currentSessionId, studio.turns.length, studio.turns[studio.turns.length - 1]?.state || "", studio.activeTurnId || ""],
  async () => {
    await nextTick()
    scrollToBottom()
  },
)

watch(
  () => studio.currentSessionId,
  () => {
    sendError.value = null
    iterateTarget.value = null
    compareTarget.value = null
    feedbackTarget.value = null
  },
)

function openPicker(): void {
  ui.closeReference()
  pickerOpen.value = true
}

function onDrawerChoose(): void {
  openPicker()
}

function switchProductContext(productId: string): void {
  const previousProductId = studio.session?.productId ?? products.selectedId
  const hadContent = workspace.prompt.trim().length > 0 || briefHasContent(workspace.brief)

  if (previousProductId === productId) {
    products.selectProduct(productId)
    return
  }

  if (previousProductId) workspace.saveDraft(previousProductId)
  if (studio.currentSessionId) studio.leaveSession()
  products.selectProduct(productId)

  if (previousProductId === null && hadContent) {
    // A product chosen after typing must not delete what the user already wrote.
    return
  }

  workspace.applyDefaults(settings.current)
  workspace.loadDraft(productId)
  sendError.value = null
}

function clearProductQuery(): void {
  if (!route.query.product) return
  const nextQuery = { ...route.query }
  delete nextQuery.product
  void router.replace({ path: route.path, query: nextQuery })
}

function consumeProductQuery(): void {
  const raw = route.query.product
  if (typeof raw !== "string" || !raw || !products.loaded || !settingsReady.value) return
  const found = products.items.find((product) => product.id === raw)
  if (!found) return

  if (studio.currentSessionId) {
    if (studio.session?.productId !== found.id) switchProductContext(found.id)
    else products.selectProduct(found.id)
  } else if (products.selectedId !== found.id) {
    switchProductContext(found.id)
  } else {
    products.selectProduct(found.id)
  }
  clearProductQuery()
}

watch(
  [() => route.query.product, () => products.loaded, () => settings.loaded, () => settings.error],
  () => consumeProductQuery(),
  { immediate: true },
)

function handlePickSelect(product: Product): void {
  pickerOpen.value = false
  if (product.id === products.selectedId) return
  switchProductContext(product.id)
}

function handlePickClear(): void {
  pickerOpen.value = false
  if (studio.currentSessionId) return
  workspace.saveDraft(products.selectedId)
  products.selectProduct(null)
  sendError.value = null
}

async function submitChat(): Promise<void> {
  const productId = products.selectedId
  if (!productId) return
  const request = workspace.buildChatRequest(studio.currentSessionId || "", productId)
  try {
    await studio.startChat(request)
    workspace.prompt = ""
    sendError.value = null
  } catch (error) {
    sendError.value = {
      message: errorMessage(error, "无法开始生成。"),
      code: error instanceof ApiError ? error.code : undefined,
      retryable: error instanceof ApiError ? error.retryable : undefined,
    }
  }
}

function handleSend(): void {
  const prompt = workspace.prompt.trim()
  if (!prompt && !briefHasContent(workspace.brief)) {
    sendError.value = { message: "请描述你的创作想法，或填写本次创作要求。" }
    composerRef.value?.focusPrompt()
    return
  }
  if (!products.selectedId) {
    sendError.value = { message: "请先选择产品。" }
    openPicker()
    return
  }
  if (busy.value) {
    sendError.value = { message: "当前会话正在生成，请先取消或等待完成。" }
    return
  }
  sendError.value = null
  void submitChat()
}

function clearComposerError(): void {
  if (sendError.value) sendError.value = null
}

function applyIntent(intent: ComposerIntent): void {
  if (busy.value) {
    ui.notify("当前会话正在生成，请先取消或等待完成。", "info")
    return
  }
  workspace.prompt = intent.prompt
  workspace.strength = intent.strength
  if (intent.scope) workspace.scope = intent.scope
  sendError.value = null
  handleSend()
}

function startNewCreative(): void {
  studio.startNewCreative()
  sendError.value = null
  void nextTick(() => composerRef.value?.focusPrompt())
}

async function cancelGeneration(turnId: string): Promise<void> {
  if (studio.activeTurnId !== turnId) return
  try {
    await studio.cancelActive()
  } catch (error) {
    ui.notify(errorMessage(error, "取消生成失败。"), "error")
  }
}

async function retryGeneration(turnId: string): Promise<void> {
  try {
    sendError.value = null
    await studio.retryTurn(turnId)
  } catch (error) {
    ui.notify(errorMessage(error, "重试生成失败。"), "error")
  }
}

async function toggleSaved(creative: CreativeVersionView): Promise<void> {
  const next = !creative.saved
  try {
    await studio.setSaved(creative.id, next)
    ui.notify(next ? "已收藏创意。" : "已取消收藏。", "success")
  } catch (error) {
    ui.notify(errorMessage(error, "收藏状态保存失败。"), "error")
  }
}

function openOutline(creative: CreativeVersionView): void {
  const turn = studio.turns.find((item) => item.id === creative.turnId)
  outlineTarget.value = { creative, facts: turn?.factsSnapshot ?? [] }
}

function openEvidence(creative: CreativeVersionView): void {
  evidenceTarget.value = creative
}

function openReferenceDetail(reference: TurnReferenceView): void {
  ui.closeReference()
  referenceTarget.value = reference
}

function openIterate(creative: CreativeVersionView): void {
  if (busy.value) return
  iterateTarget.value = creative
}

function openCompare(creative: CreativeVersionView): void {
  if (busy.value) return
  compareTarget.value = creative
}

function openFeedback(creative: CreativeVersionView): void {
  if (busy.value) return
  feedbackTarget.value = creative
}

function retryLoadSession(): void {
  if (studio.currentSessionId) void studio.openSession(studio.currentSessionId)
}

function reloadSessionDetail(): void {
  if (!studio.currentSessionId) return
  void studio.reloadDetail(studio.currentSessionId)
}

function goSettings(): void {
  sendError.value = null
  void router.push({ path: "/settings", query: { tab: "models" } })
}
</script>

<template>
  <div class="desk">
    <section ref="stageEl" class="stage" aria-label="创意工作台">
      <template v-if="isChat">
        <div class="talk">
          <div v-if="studio.sessionLoading && !studio.session" class="panel state-panel" role="status" aria-live="polite">
            <p>正在恢复会话…</p>
          </div>

          <div v-else-if="fatalSessionError" class="panel state-panel">
            <EmptyState :icon="CircleExclamationPoint" title="无法恢复这个会话" :description="studio.sessionError || ''">
              <button type="button" class="btn primary" aria-label="重试读取会话" @click="retryLoadSession">重试</button>
              <button type="button" class="btn" aria-label="开始新的创意" @click="startNewCreative">新建创意</button>
            </EmptyState>
          </div>

          <template v-else>
            <header class="between wrap chat-head">
              <div>
                <small class="chat-kicker">当前会话</small>
                <h1 class="chat-title">{{ sessionTitle }}</h1>
                <div class="row wrap chat-meta">
                  <span v-if="sessionProductName" class="chip neutral">{{ sessionProductName }}</span>
                  <small>{{ studio.turns.length }} 轮对话</small>
                </div>
              </div>
              <button type="button" class="btn" aria-label="新建创意：清空当前会话并开始新输入" @click="startNewCreative">
                新建创意
              </button>
            </header>

            <div v-if="studio.sessionError" class="notice amber" role="alert">
              <span class="grow">{{ studio.sessionError }}</span>
              <button type="button" class="link" aria-label="重新加载当前会话详情" @click="reloadSessionDetail">
                重新载入
              </button>
            </div>

            <div v-if="studio.turns.length === 0" class="panel chat-empty">
              <p>这个会话还没有消息，从下方输入开始描述创作需求。</p>
            </div>

            <ChatTurn
              v-for="(turn, turnIndex) in studio.turns"
              :key="turn.id"
              :turn="turn"
              :index="turnIndex + 1"
              :is-active="studio.activeTurnId === turn.id"
              :received-length="studio.activeTurnId === turn.id ? studio.receivedLength : 0"
              :stage-message="studio.activeTurnId === turn.id ? studio.stageMessage : ''"
              :cancelling="studio.cancelling && studio.activeTurnId === turn.id"
              :retrying="studio.retryingTurnId === turn.id"
              :actions-disabled="busy || studio.retryingTurnId !== null"
              :saving-ids="studio.savingIds"
              @open-outline="openOutline"
              @open-evidence="openEvidence"
              @toggle-saved="toggleSaved"
              @open-iterate="openIterate"
              @open-compare="openCompare"
              @open-feedback="openFeedback"
              @cancel="cancelGeneration"
              @retry="retryGeneration"
              @go-settings="goSettings"
            />

            <div class="chat-composer-dock">
              <ChatComposer
                ref="composerRef"
                :busy="busy"
                :error="sendError"
                placeholder="继续完善创意，或尝试新的方向…"
                @send="handleSend"
                @pick-product="openPicker"
                @edit-brief="briefOpen = true"
                @edit="clearComposerError"
                @go-settings="goSettings"
              />
            </div>
          </template>
        </div>
      </template>

      <div v-else class="home">
        <div class="hero">
          <HeroPlane />
          <h1>{{ heroTitle }}</h1>
          <p>{{ heroSubtitle }}</p>
        </div>

        <ChatComposer
          ref="composerRef"
          :busy="busy"
          :error="sendError"
          @send="handleSend"
          @pick-product="openPicker"
          @edit-brief="briefOpen = true"
          @edit="clearComposerError"
          @go-settings="goSettings"
        />

        <div class="shortcuts">
          <button
            v-for="intent in intents"
            :key="intent.key"
            type="button"
            class="tile"
            :aria-label="'快捷入口：' + intent.title + '，' + intent.subtitle"
            @click="applyIntent(intent)"
          >
            <span class="mark" :class="intent.markClass" aria-hidden="true">
              <component :is="intent.icon" :size="18" />
            </span>
            <span class="tile-text"><b>{{ intent.title }}</b><small>{{ intent.subtitle }}</small></span>
          </button>
        </div>

        <p class="hint">
          <template v-if="!hasProducts">
            还没有产品？先到
            <RouterLink class="link" to="/products" aria-label="前往产品库建立产品档案">产品库</RouterLink>
            建立产品档案。
          </template>
          <template v-else>产品与案例保存在本机</template>
        </p>
      </div>
    </section>

    <aside class="desk-rail rail" aria-label="创意参考">
      <ReferencePanel @choose="openPicker" @open-reference="openReferenceDetail" />
    </aside>
  </div>

  <ReferenceDrawer
    v-if="ui.referenceOpen"
    @close="ui.closeReference()"
    @choose="onDrawerChoose"
    @open-reference="openReferenceDetail"
  />
  <ProductPickerModal
    v-if="pickerOpen"
    @close="pickerOpen = false"
    @select="handlePickSelect"
    @clear="handlePickClear"
  />
  <BriefModal v-if="briefOpen" @close="briefOpen = false" />
  <CreativeOutlineModal
    v-if="outlineTarget"
    :creative="outlineTarget.creative"
    :facts="outlineTarget.facts"
    @close="outlineTarget = null"
  />
  <EvidenceModal v-if="evidenceTarget" :creative="evidenceTarget" @close="evidenceTarget = null" />
  <ReferenceQuoteModal v-if="referenceTarget" :reference="referenceTarget" @close="referenceTarget = null" />
  <CreativeIterateModal
    v-if="iterateTarget"
    :creative="iterateTarget"
    :actions-disabled="busy"
    @close="iterateTarget = null"
  />
  <CreativeCompareModal v-if="compareTarget" :creative="compareTarget" @close="compareTarget = null" />
  <CreativeFeedbackModal v-if="feedbackTarget" :creative="feedbackTarget" @close="feedbackTarget = null" />
</template>
