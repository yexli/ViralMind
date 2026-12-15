<script setup lang="ts">
import AppModal from "./AppModal.vue"
import type { TurnReferenceView } from "../types"
import { sourceKindLabel, sourceRoleLabel } from "../utils/labels"

defineProps<{ reference: TurnReferenceView }>()
const emit = defineEmits<{ (e: "close"): void }>()
</script>

<template>
  <AppModal title="本轮参考来源" @close="emit('close')">
    <div class="stack reference-quote-modal">
      <div class="row wrap">
        <span class="badge neutral">{{ sourceKindLabel(reference.sourceKind) }}</span>
        <span class="badge neutral">修订 v{{ reference.revision }}</span>
        <span class="badge neutral">{{ sourceRoleLabel(reference.sourceRole) }}</span>
        <span class="badge" :class="reference.used ? 'green' : 'neutral'">
          {{ reference.used ? "已采用" : "未采用" }}
        </span>
        <span v-if="reference.pinned" class="badge purple">已指定</span>
      </div>
      <h3>{{ reference.title || reference.sourceId }}</h3>
      <div class="quote">{{ reference.quote || "没有可回读的摘录。" }}</div>
      <div v-if="!reference.used" class="notice amber">
        {{ reference.unusedReason || "模型未在大纲中采用这条参考。" }}
      </div>
      <dl class="reference-meta">
        <div class="line"><dt>来源角色</dt><dd>{{ sourceRoleLabel(reference.sourceRole) }}</dd></div>
        <div class="line"><dt>是否送入上下文</dt><dd>{{ reference.supplied ? "已送入" : "未送入" }}</dd></div>
        <div class="line"><dt>Chunk</dt><dd class="mono">{{ reference.chunkId || "—" }}</dd></div>
        <div class="line"><dt>字符范围</dt><dd>{{ reference.startRune }}–{{ reference.endRune }}</dd></div>
        <div class="line"><dt>来源 ID</dt><dd class="mono">{{ reference.sourceId }}</dd></div>
      </dl>
    </div>

    <template #footer>
      <button type="button" class="btn" aria-label="关闭参考来源" @click="emit('close')">关闭</button>
    </template>
  </AppModal>
</template>
