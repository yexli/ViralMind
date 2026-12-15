<script setup lang="ts">
import { computed, ref } from "vue"
import { ArrowUp, ChevronDown, Layers, Orbit, Package, ScanSearch, SlidersHorizontal, Sparkles } from "@lucide/vue"
import { useProductsStore } from "../stores/products"
import { useWorkspaceStore } from "../stores/workspace"
import { MODE_OPTIONS, QUANTITY_OPTIONS, SCOPE_OPTIONS, STRENGTH_OPTIONS } from "../utils/labels"
import type { ComposerError } from "../types"

const props = withDefaults(
  defineProps<{
    busy?: boolean
    error?: ComposerError | null
    placeholder?: string
    compact?: boolean
  }>(),
  { placeholder: "描述你的想法，或选一个下方的创作方向…" },
)

const emit = defineEmits<{
  (e: "send"): void
  (e: "pick-product"): void
  (e: "edit-brief"): void
  (e: "edit"): void
  (e: "go-settings"): void
}>()

const products = useProductsStore()
const workspace = useWorkspaceStore()
const promptInput = ref<HTMLTextAreaElement | null>(null)

const selectedProduct = computed(() => products.selectedProduct)

function focusPrompt(): void {
  promptInput.value?.focus()
}

defineExpose({ focusPrompt })
</script>

<template>
  <div class="composer-wrap">
    <div class="composer" :class="{ 'composer-busy': props.busy }">
      <div class="between composer-top">
        <div class="row wrap composer-picks">
          <button
            type="button"
            class="choice product-choice"
            :aria-label="selectedProduct ? '当前产品：' + selectedProduct.name + '，点击切换' : '选择产品'"
            @click="emit('pick-product')"
          >
            <Package :size="16" aria-hidden="true" />
            <span class="ellipsis product-choice-name">{{ selectedProduct ? selectedProduct.name : "选择产品" }}</span>
            <ChevronDown :size="13" aria-hidden="true" />
          </button>
        </div>
        <button type="button" class="link brief-link" aria-label="设置本次创作要求" @click="emit('edit-brief')">
          <SlidersHorizontal :size="15" aria-hidden="true" />
          <span class="ellipsis">{{ workspace.briefSummary || "创作要求" }}</span>
        </button>
      </div>

      <textarea
        ref="promptInput"
        v-model="workspace.prompt"
        class="composer-input"
        rows="3"
        maxlength="5000"
        :placeholder="props.placeholder"
        aria-label="创作想法"
        @input="emit('edit')"
        @keydown.ctrl.enter.prevent="emit('send')"
        @keydown.meta.enter.prevent="emit('send')"
      ></textarea>

      <div class="between composer-bottom">
        <div class="row wrap composer-controls">
          <label class="choice native-choice">
            <Sparkles :size="16" aria-hidden="true" />
            <select v-model="workspace.mode" aria-label="工作模式">
              <option v-for="option in MODE_OPTIONS" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
            <ChevronDown :size="13" class="select-chevron" aria-hidden="true" />
          </label>

          <label class="choice native-choice">
            <ScanSearch :size="16" aria-hidden="true" />
            <select v-model="workspace.scope" aria-label="知识范围">
              <option v-for="option in SCOPE_OPTIONS" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
            <ChevronDown :size="13" class="select-chevron" aria-hidden="true" />
          </label>

          <label class="choice native-choice">
            <Orbit :size="16" aria-hidden="true" />
            <select v-model="workspace.strength" aria-label="创新强度">
              <option v-for="option in STRENGTH_OPTIONS" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
            <ChevronDown :size="13" class="select-chevron" aria-hidden="true" />
          </label>

          <label class="choice native-choice">
            <Layers :size="16" aria-hidden="true" />
            <select v-model.number="workspace.count" aria-label="生成条数">
              <option v-for="option in QUANTITY_OPTIONS" :key="option" :value="option">
                {{ option }} 条
              </option>
            </select>
            <ChevronDown :size="13" class="select-chevron" aria-hidden="true" />
          </label>
        </div>

        <button
          type="button"
          class="send"
          aria-label="发送创作要求"
          :disabled="props.busy"
          @click="emit('send')"
        >
          <ArrowUp :size="21" aria-hidden="true" />
        </button>
      </div>
    </div>

    <div v-if="props.error" class="composer-error notice amber" role="alert">
      <span class="grow">{{ props.error.message }}</span>
      <button
        v-if="props.error.code"
        type="button"
        class="link"
        aria-label="前往系统设置"
        @click="emit('go-settings')"
      >
        前往系统设置
      </button>
    </div>
  </div>
</template>
