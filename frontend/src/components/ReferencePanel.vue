<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { RouterLink } from "vue-router"
import { BookOpen, FileText, Package, Plus, ScanSearch, X } from "@lucide/vue"
import CreativeProfileRail from "./CreativeProfileRail.vue"
import PinPickerModal from "./PinPickerModal.vue"
import { errorMessage } from "../services/api"
import { useProductsStore } from "../stores/products"
import { useStudioStore } from "../stores/studio"
import { sourceKindLabel, sourceRoleLabel } from "../utils/labels"
import ProductImage from "./ProductImage.vue"
import type { SessionPinView, TurnReferenceView } from "../types"

withDefaults(defineProps<{ showTitle?: boolean }>(), { showTitle: true })
const emit = defineEmits<{
  (e: "choose"): void
  (e: "open-reference", reference: TurnReferenceView): void
}>()

const products = useProductsStore()
const studio = useStudioStore()

const product = computed(() => {
  if (studio.currentSessionId) return studio.sessionProduct ?? products.selectedProduct
  return products.selectedProduct
})

const productLoading = computed(() => {
  if (studio.currentSessionId) return !product.value && studio.sessionProductLoading
  return products.loading && !products.loaded
})

const referenceTurn = computed<{ number: number; references: TurnReferenceView[] } | null>(() => {
  for (let index = studio.turns.length - 1; index >= 0; index -= 1) {
    const references = studio.turns[index].references
    if (Array.isArray(references) && references.length > 0) {
      return { number: index + 1, references }
    }
  }
  return null
})
const references = computed<TurnReferenceView[]>(() => referenceTurn.value?.references ?? [])
const usedCount = computed(() => references.value.filter((item) => item.used).length)

const pinPickerOpen = ref(false)
const pinError = ref("")

watch(
  () => studio.currentSessionId,
  () => {
    pinError.value = ""
    pinPickerOpen.value = false
  },
)

function samePin(a: SessionPinView, b: SessionPinView): boolean {
  return a.sourceKind === b.sourceKind && a.sourceId === b.sourceId
}

async function removePin(pin: SessionPinView): Promise<void> {
  if (studio.pinsBusy) return
  pinError.value = ""
  try {
    await studio.setPins(
      studio.pins
        .filter((item) => !samePin(item, pin))
        .map((item) => ({ sourceKind: item.sourceKind, sourceId: item.sourceId })),
    )
  } catch (cause) {
    pinError.value = errorMessage(cause, "移除指定参考失败。")
  }
}

function onPinsSaved(): void {
  pinPickerOpen.value = false
  pinError.value = ""
}

function retryLoad(): void {
  void products.load()
}
</script>

<template>
  <div class="reference-panel">
    <template v-if="showTitle">
      <div class="between"><h3>创意参考</h3></div>
      <div class="hr"></div>
    </template>

    <div v-if="productLoading" class="rail-empty" role="status">
      <p>正在加载产品…</p>
    </div>

    <div v-else-if="products.error && products.items.length === 0 && !product" class="rail-empty">
      <p>产品列表读取失败</p>
      <small role="alert">{{ products.error }}</small>
      <button type="button" class="btn" aria-label="重试加载产品" @click="retryLoad">重试</button>
    </div>

    <template v-else-if="!product">
      <div class="rail-empty rail-empty-left">
        <h3>尚未选择产品</h3>
        <p v-if="products.items.length === 0">添加产品后，可查看它的创意画像和参考资料。</p>
        <p v-else>从产品库选择一个产品，或为本次创作指定产品。</p>
        <button
          v-if="products.items.length > 0"
          type="button"
          class="btn"
          aria-label="选择当前产品"
          @click="emit('choose')"
        >
          <Package :size="16" aria-hidden="true" />选择产品
        </button>
        <RouterLink
          v-else
          class="btn"
          :to="{ path: '/products', query: { new: '1' } }"
          aria-label="新增产品"
        >
          <Plus :size="16" aria-hidden="true" />新增产品
        </RouterLink>
        <RouterLink v-if="products.items.length > 0" class="link" to="/products" aria-label="前往产品库">
          前往产品库
        </RouterLink>
      </div>
    </template>

    <template v-else>
      <div class="between">
        <b>当前产品</b>
        <button type="button" class="link" aria-label="切换当前产品" @click="emit('choose')">切换</button>
      </div>
      <RouterLink
        class="row rail-product"
        :to="{ name: 'product-detail', params: { id: product.id } }"
        :aria-label="'查看产品 ' + product.name"
      >
        <ProductImage :asset-id="product.imageAssetId || product.image?.id" :name="product.name" variant="thumb" />
        <div class="grow rail-product-text">
          <b class="ellipsis">{{ product.name }}</b>
          <small>{{ product.caseCount }} 条案例 · {{ product.experienceCount }} 条经验</small>
        </div>
      </RouterLink>

      <div class="hr"></div>
      <div class="between"><b>历史创意画像</b></div>
      <CreativeProfileRail :product-id="product.id" />

      <div class="hr"></div>
      <div class="between">
        <b>指定参考</b>
        <span class="badge neutral">{{ studio.pins.length }} / 6</span>
      </div>
      <p class="sub pin-hint">manual（手动指定）参考会带入之后每一轮；是否被采用看下方「本轮参考」。</p>
      <div v-if="pinError" class="notice rose" role="alert">{{ pinError }}</div>
      <div v-if="studio.pins.length" class="pin-list">
        <div v-for="pin in studio.pins" :key="pin.sourceKind + ':' + pin.sourceId" class="pin-row">
          <span class="grow pin-copy">
            <b class="ellipsis">{{ pin.title || pin.sourceId }}</b>
            <small>{{ sourceKindLabel(pin.sourceKind) }} · 修订 v{{ pin.revision }} · manual</small>
          </span>
          <button
            type="button"
            class="tool pin-remove"
            :disabled="studio.pinsBusy"
            :aria-label="'移除指定参考：' + (pin.title || pin.sourceId)"
            @click="removePin(pin)"
          >
            <X :size="14" aria-hidden="true" />
          </button>
        </div>
      </div>
      <div v-else-if="studio.currentSessionId" class="rail-empty">
        <p>还没有指定参考</p>
        <small>可为当前会话手动指定案例或 ready 的创作经验。</small>
      </div>
      <div v-else class="rail-empty">
        <p>发送首轮消息后，可为该会话指定参考。</p>
      </div>
      <button
        v-if="studio.currentSessionId"
        type="button"
        class="btn"
        :disabled="studio.pinsBusy"
        aria-label="添加指定参考"
        @click="pinPickerOpen = true; pinError = ''"
      >
        <Plus :size="15" aria-hidden="true" />添加指定参考
      </button>

      <div class="hr"></div>
      <div class="between">
        <b>本轮参考</b>
        <span v-if="references.length > 0" class="badge neutral">已采用 {{ usedCount }} / {{ references.length }}</span>
      </div>

      <template v-if="referenceTurn">
        <small class="reference-source">来自第 {{ referenceTurn.number }} 轮</small>
        <div class="reference-list">
          <button
            v-for="reference in references"
            :key="reference.id"
            type="button"
            class="ref-row"
            :aria-label="'查看参考来源：' + (reference.title || reference.sourceId)"
            @click="emit('open-reference', reference)"
          >
            <span class="mark" :class="reference.sourceKind === 'wiki' ? 'violet' : ''" aria-hidden="true">
              <BookOpen v-if="reference.sourceKind === 'wiki'" :size="16" />
              <FileText v-else :size="16" />
            </span>
            <span class="grow ref-copy">
              <b class="ellipsis">{{ reference.title || reference.sourceId }}</b>
              <small class="ellipsis">{{ sourceKindLabel(reference.sourceKind) }} · 修订 v{{ reference.revision }}</small>
              <span class="row wrap ref-chips">
                <span class="badge" :class="reference.used ? 'green' : 'neutral'">
                  {{ reference.used ? "已采用" : "未采用" }}
                </span>
                <span class="badge neutral">{{ sourceRoleLabel(reference.sourceRole) }}<template v-if="reference.sourceRole === 'manual'"> · manual</template></span>
              </span>
              <small v-if="!reference.used && reference.unusedReason" class="ref-unused">
                {{ reference.unusedReason }}
              </small>
            </span>
          </button>
        </div>
      </template>

      <div v-else class="rail-empty">
        <p>本轮还没有参考知识</p>
        <small v-if="studio.currentSessionId">本轮没有可回读的案例或经验参考，不显示任何参考计数。</small>
        <small v-else>发送创作后，本轮采用的案例与经验会显示在这里。</small>
      </div>
    </template>

    <PinPickerModal
      v-if="pinPickerOpen && studio.currentSessionId && product"
      :product-id="product.id"
      :current-pins="studio.pins"
      @close="pinPickerOpen = false"
      @saved="onPinsSaved"
    />
  </div>
</template>
