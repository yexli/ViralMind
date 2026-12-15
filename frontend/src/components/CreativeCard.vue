<script setup lang="ts">
import { computed } from "vue"
import { Bookmark, ListVideo, Quote, RefreshCw, ScanSearch, ChartNoAxesColumn } from "@lucide/vue"
import type { CreativeVersionView } from "../types"

const props = defineProps<{ creative: CreativeVersionView; index: number; savedBusy?: boolean; actionsDisabled?: boolean }>()
const emit = defineEmits<{
  (e: "open-outline"): void
  (e: "open-evidence"): void
  (e: "toggle-saved"): void
  (e: "open-iterate"): void
  (e: "open-compare"): void
  (e: "open-feedback"): void
}>()

const outline = computed(() => props.creative.outline)
const title = computed(() => outline.value.title || "未命名创意")
const tags = computed(() => (Array.isArray(outline.value.tags) ? outline.value.tags : []))
const numberText = computed(() => String(props.index).padStart(2, "0"))
</script>

<template>
  <article class="panel creative-card">
    <div class="between creative-card-head">
      <div class="row creative-card-title">
        <span class="creative-no" aria-hidden="true">{{ numberText }}</span>
        <h3>{{ title }}</h3>
      </div>
      <button
        type="button"
        class="tool saved-btn"
        :class="{ saved: creative.saved }"
        :aria-pressed="creative.saved"
        :aria-label="(creative.saved ? '取消收藏：' : '收藏：') + title"
        :disabled="savedBusy"
        @click="emit('toggle-saved')"
      >
        <Bookmark :size="18" :fill="creative.saved ? 'currentColor' : 'none'" aria-hidden="true" />
      </button>
    </div>

    <p class="creative-hook">{{ outline.hook || outline.development || "（未填写简述）" }}</p>

    <div class="row wrap creative-tags">
      <span class="badge neutral">V{{ creative.versionNo }}</span>
      <span v-if="outline.type" class="chip">{{ outline.type }}</span>
      <span v-for="tag in tags" :key="tag" class="chip neutral">{{ tag }}</span>
    </div>

    <div class="row wrap creative-actions">
      <button type="button" class="link action-link" :aria-label="'查看大纲：' + title" @click="emit('open-outline')">
        <ListVideo :size="15" aria-hidden="true" />查看大纲
      </button>
      <button
        type="button"
        class="link action-link"
        :disabled="actionsDisabled"
        :aria-label="'继续优化：' + title"
        @click="emit('open-iterate')"
      >
        <RefreshCw :size="15" aria-hidden="true" />继续优化
      </button>
      <button type="button" class="link action-link" :aria-label="'查看来源：' + title" @click="emit('open-evidence')">
        <Quote :size="15" aria-hidden="true" />来源
      </button>
      <button
        type="button"
        class="link action-link"
        :disabled="actionsDisabled"
        :aria-label="'查重：' + title"
        @click="emit('open-compare')"
      >
        <ScanSearch :size="15" aria-hidden="true" />查重
      </button>
      <button
        type="button"
        class="link action-link"
        :disabled="actionsDisabled"
        :aria-label="'效果反馈：' + title"
        @click="emit('open-feedback')"
      >
        <ChartNoAxesColumn :size="15" aria-hidden="true" />效果反馈
      </button>
    </div>
  </article>
</template>
