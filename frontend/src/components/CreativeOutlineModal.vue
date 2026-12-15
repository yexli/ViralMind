<script setup lang="ts">
import { computed } from "vue"
import AppModal from "./AppModal.vue"
import type { CreativeVersionView, ProductFact } from "../types"
import { formatSec } from "../utils/labels"

const props = defineProps<{ creative: CreativeVersionView; facts: ProductFact[] }>()
const emit = defineEmits<{ (e: "close"): void }>()

const outline = computed(() => props.creative.outline)
const tags = computed(() => (Array.isArray(outline.value.tags) ? outline.value.tags : []))
const segments = computed(() => (Array.isArray(outline.value.segments) ? outline.value.segments : []))
const evidence = computed(() => (Array.isArray(props.creative.evidence) ? props.creative.evidence : []))
const claimRefs = computed(() => (Array.isArray(outline.value.claimRefs) ? outline.value.claimRefs : []))
const evidenceIds = computed(() => (Array.isArray(outline.value.evidenceIds) ? outline.value.evidenceIds : []))

const claims = computed(() => {
  const factsById = new Map((props.facts ?? []).map((fact) => [fact.id, fact]))
  return claimRefs.value.map((id) => ({ id, fact: factsById.get(id) ?? null }))
})

const evidenceRefs = computed(() => {
  const byId = new Map(evidence.value.map((item) => [item.id, item]))
  return evidenceIds.value.map((id) => ({ id, item: byId.get(id) ?? null }))
})
</script>

<template>
  <AppModal title="创意大纲" :wide="true" @close="emit('close')">
    <div class="stack outline-modal">
      <header class="outline-head">
        <div class="row wrap outline-badges">
          <span class="badge neutral">V{{ creative.versionNo }}</span>
          <span v-if="outline.type" class="chip">{{ outline.type }}</span>
          <span v-for="tag in tags" :key="tag" class="chip neutral">{{ tag }}</span>
        </div>
        <h2 class="outline-title">{{ outline.title || "未命名创意" }}</h2>
        <small v-if="creative.model">模型：{{ creative.model }}</small>
        <small v-else>模型信息未记录</small>
      </header>

      <div class="grid outline-grid">
        <section class="mini outline-block"><h4>开场</h4><p>{{ outline.hook || "未填写" }}</p></section>
        <section class="mini outline-block"><h4>展开</h4><p>{{ outline.development || "未填写" }}</p></section>
        <section class="mini outline-block"><h4>收尾</h4><p>{{ outline.ending || "未填写" }}</p></section>
        <section class="mini outline-block"><h4>画面说明</h4><p>{{ outline.visualNotes || "未填写" }}</p></section>
        <section class="mini outline-block"><h4>产品适配点</h4><p>{{ outline.productFit || "未填写" }}</p></section>
        <section class="mini outline-block"><h4>借鉴与创新说明</h4><p>{{ outline.innovationNotes || "未填写" }}</p></section>
        <section class="mini outline-block"><h4>不确定项</h4><p>{{ outline.uncertainty || "未填写" }}</p></section>
      </div>

      <section class="outline-section">
        <h4>逐段时长</h4>
        <div v-if="segments.length" class="outline-segments">
          <div v-for="(segment, index) in segments" :key="index" class="segment-row">
            <span class="segment-time">{{ formatSec(segment.startSec) }}–{{ formatSec(segment.endSec) }} 秒</span>
            <span class="segment-label">{{ segment.label || "段落" }}</span>
            <p>{{ segment.content }}</p>
          </div>
        </div>
        <p v-else class="inline-empty">未提供分段时长。</p>
      </section>

      <section class="outline-section">
        <h4>产品事实（claimRefs）</h4>
        <ul v-if="claims.length" class="outline-claims">
          <li v-for="claim in claims" :key="claim.id">
            <template v-if="claim.fact">
              <span class="badge" :class="claim.fact.kind === 'confirmed' ? 'green' : 'rose'">
                {{ claim.fact.kind === "confirmed" ? "已确认卖点" : "禁用说法" }}
              </span>
              <span>{{ claim.fact.text }}</span>
            </template>
            <template v-else>
              <span class="badge rose">未找到事实</span>
              <span class="mono">{{ claim.id }}</span>
            </template>
          </li>
        </ul>
        <p v-else class="inline-empty">未引用产品事实。</p>
      </section>

      <section class="outline-section">
        <h4>证据引用（evidenceIds）</h4>
        <ul v-if="evidenceRefs.length" class="outline-evidence-ids">
          <li v-for="entry in evidenceRefs" :key="entry.id">
            <span>{{ entry.item ? entry.item.sourceTitle || entry.item.sourceId : "未找到来源记录" }}</span>
            <code class="outline-id">{{ entry.id }}</code>
          </li>
        </ul>
        <p v-else class="inline-empty">未引用知识证据。</p>
      </section>
    </div>

    <template #footer>
      <button type="button" class="btn" aria-label="关闭创意大纲" @click="emit('close')">关闭</button>
    </template>
  </AppModal>
</template>
