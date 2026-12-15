<script setup lang="ts">
import { computed } from "vue"
import AppModal from "./AppModal.vue"
import type { CreativeVersionView } from "../types"
import { sourceKindLabel, sourceRoleLabel } from "../utils/labels"

const props = defineProps<{ creative: CreativeVersionView }>()
const emit = defineEmits<{ (e: "close"): void }>()

const evidence = computed(() => (Array.isArray(props.creative.evidence) ? props.creative.evidence : []))
const title = computed(() => props.creative.outline.title || "未命名创意")
</script>

<template>
  <AppModal title="来源与借鉴依据" :wide="true" @close="emit('close')">
    <div class="stack evidence-modal">
      <div class="between wrap">
        <div>
          <b>{{ title }}</b>
          <small>V{{ creative.versionNo }} · 共 {{ evidence.length }} 条来源证据</small>
        </div>
        <span class="badge neutral">可回读来源</span>
      </div>

      <p v-if="!evidence.length" class="notice">这个版本没有记录可回读的来源证据。</p>

      <article v-for="item in evidence" :key="item.id" class="evidence-card">
        <div class="between wrap evidence-head">
          <b>{{ item.sourceTitle || item.sourceId || "未命名来源" }}</b>
          <span class="row wrap evidence-badges">
            <span class="badge neutral">{{ sourceKindLabel(item.evidenceType) }}</span>
            <span class="badge neutral">修订 v{{ item.revision }}</span>
          </span>
        </div>
        <div class="quote">{{ item.quote || "没有可回读的摘录。" }}</div>
        <div class="row wrap evidence-meta">
          <span class="chip neutral">{{ sourceRoleLabel(item.sourceRole) }}</span>
          <span class="sub">用途：{{ item.purpose || item.field || "—" }}</span>
          <span class="sub">字段：{{ item.field || "—" }}</span>
          <span class="sub">Chunk：{{ item.chunkId || "—" }}</span>
          <span class="sub">字符范围：{{ item.startRune }}–{{ item.endRune }}</span>
        </div>
        <small class="mono evidence-id">evidenceId：{{ item.id }}</small>
      </article>
    </div>

    <template #footer>
      <button type="button" class="btn" aria-label="关闭来源与借鉴依据" @click="emit('close')">关闭</button>
    </template>
  </AppModal>
</template>
