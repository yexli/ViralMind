<script setup lang="ts">
import { computed } from "vue"
import { Trash, TriangleExclamationPoint } from "@lucide/vue"
import AppModal from "./AppModal.vue"
import type { ProductDeleteImpact } from "../types"

const props = defineProps<{
  impact: ProductDeleteImpact
  mode: "blocked" | "confirm"
  busy?: boolean
  error?: string
}>()

const emit = defineEmits<{ (e: "close"): void; (e: "confirm"): void; (e: "view-cases"): void }>()

const reason = computed(() => {
  if (props.impact.reason && props.impact.reason.trim()) return props.impact.reason
  return "此产品关联 " + props.impact.caseCount + " 条原始案例。请先重新关联或处理这些案例后再删除。"
})
</script>

<template>
  <AppModal
    v-if="mode === 'blocked'"
    key="blocked"
    title="暂时无法删除产品"
    :locked="busy"
    @close="emit('close')"
  >
    <div class="stack">
      <div class="notice amber" role="alert">
        <TriangleExclamationPoint :size="17" aria-hidden="true" />
        <span>{{ reason }}</span>
      </div>
      <div class="impact-list">
        <div class="line"><span>产品</span><b>{{ impact.name }}</b></div>
        <div class="line"><span>关联原始案例</span><b>{{ impact.caseCount }} 条</b></div>
      </div>
      <p>为了避免产生孤立案例，当前不能删除该产品。请先重新关联或处理这些案例。</p>
      <p class="sub">历史创意会保留当时的产品资料与版本。</p>
    </div>

    <template #footer>
      <button type="button" class="btn" aria-label="关闭无法删除提示" @click="emit('close')">关闭</button>
      <button type="button" class="btn" aria-label="查看关联案例" @click="emit('view-cases')">查看关联案例</button>
    </template>
  </AppModal>

  <AppModal
    v-else
    key="confirm"
    title="确认删除产品"
    :locked="busy"
    @close="emit('close')"
  >
    <div class="stack">
      <div class="notice amber">
        <TriangleExclamationPoint :size="17" aria-hidden="true" />
        <span>此操作不可撤销。删除后会移除产品「{{ impact.name }}」及其标签、卖点与白底图。</span>
      </div>
      <p>已检查关联依赖：该产品当前没有关联的原始案例。</p>
      <div v-if="error" class="notice rose" role="alert">{{ error }}</div>
    </div>

    <template #footer>
      <button
        type="button"
        class="btn"
        :disabled="busy"
        aria-label="取消删除"
        autofocus
        @click="emit('close')"
      >
        取消
      </button>
      <button
        type="button"
        class="btn danger-solid"
        :disabled="busy"
        aria-label="确认删除产品"
        @click="emit('confirm')"
      >
        <Trash :size="16" aria-hidden="true" />{{ busy ? "正在删除…" : "确认删除" }}
      </button>
    </template>
  </AppModal>
</template>
