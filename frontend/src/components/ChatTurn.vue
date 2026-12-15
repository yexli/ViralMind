<script setup lang="ts">
import { computed } from "vue"
import { CircleExclamationPoint, RotateCw, Square, TriangleExclamationPoint } from "@lucide/vue"
import CreativeCard from "./CreativeCard.vue"
import type { CreativeVersionView, TurnView } from "../types"
import { isPendingTurnState } from "../stores/studio"
import { modeLabel, scopeLabel, strengthLabel, turnStateLabel } from "../utils/labels"

const props = defineProps<{
  turn: TurnView
  index: number
  isActive: boolean
  receivedLength: number
  stageMessage: string
  cancelling: boolean
  retrying: boolean
  actionsDisabled: boolean
  savingIds: string[]
}>()

const emit = defineEmits<{
  (e: "open-outline", creative: CreativeVersionView): void
  (e: "open-evidence", creative: CreativeVersionView): void
  (e: "toggle-saved", creative: CreativeVersionView): void
  (e: "open-iterate", creative: CreativeVersionView): void
  (e: "open-compare", creative: CreativeVersionView): void
  (e: "open-feedback", creative: CreativeVersionView): void
  (e: "cancel", turnId: string): void
  (e: "retry", turnId: string): void
  (e: "go-settings"): void
}>()

const isPending = computed(() => isPendingTurnState(props.turn.state))
const isSucceeded = computed(() => props.turn.state === "succeeded")
const isFailure = computed(() => props.turn.state === "failed" || props.turn.state === "interrupted")
const isCancelled = computed(() => props.turn.state === "cancelled")
const creatives = computed(() =>
  props.turn.state === "succeeded" && Array.isArray(props.turn.creatives) ? props.turn.creatives : [],
)
const needsSettings = computed(() =>
  ["NOT_CONFIGURED", "UNAUTHORIZED", "MODEL_ERROR"].includes(props.turn.errorCode || ""),
)
const strength = computed(() => props.turn.strengthUsed || props.turn.strengthRequested)
const thinkingText = computed(() => {
  if (props.turn.state === "queued") return "已加入生成队列，等待开始…"
  return props.stageMessage || "正在构思…"
})
const problemMessage = computed(() => {
  if (props.turn.error) return props.turn.error
  if (isCancelled.value) return "已取消生成，未写入正式版本。"
  return "生成失败，请稍后重试。"
})
</script>

<template>
  <article class="turn" :data-turn-id="turn.id" :aria-label="'第 ' + index + ' 轮对话'">
    <div class="bubble-row">
      <div class="bubble">{{ turn.userText }}</div>
    </div>

    <div class="row wrap turn-meta">
      <span class="logo turn-logo" aria-hidden="true">
        <svg viewBox="0 0 32 32" aria-hidden="true">
          <path d="M18 2 5 19h10l-2 11 14-18H17z" fill="white" />
        </svg>
      </span>
      <b>ViralMind</b>
      <span class="chip">{{ strengthLabel(strength) }}</span>
      <span class="chip neutral">{{ modeLabel(turn.mode) }}</span>
      <span class="sub turn-scope">{{ scopeLabel(turn.scope) }}</span>
    </div>

    <template v-if="isPending">
      <section class="panel thinking-panel" role="status" aria-live="polite">
        <div class="between wrap">
          <div class="row">
            <span class="thinking-spinner" aria-hidden="true"></span>
            <b>{{ thinkingText }}</b>
          </div>
          <span class="sub thinking-count">已接收 {{ receivedLength }} 字</span>
        </div>
        <div class="thinking-bar" aria-hidden="true"><i></i></div>
        <div class="between wrap thinking-foot">
          <small v-if="turn.state === 'queued'">等待模型开始响应。</small>
          <small v-else>正在接收模型片段；通过校验后才会显示正式创意。</small>
          <button
            v-if="isActive"
            type="button"
            class="btn"
            aria-label="停止生成"
            :disabled="cancelling"
            @click="emit('cancel', turn.id)"
          >
            <Square :size="14" aria-hidden="true" />{{ cancelling ? "正在停止…" : "停止生成" }}
          </button>
        </div>
      </section>
    </template>

    <template v-else-if="isSucceeded">
      <p v-if="turn.reply" class="turn-reply">{{ turn.reply }}</p>
      <div v-if="creatives.length" class="creative-list">
        <CreativeCard
          v-for="(creative, creativeIndex) in creatives"
          :key="creative.id"
          :creative="creative"
          :index="creativeIndex + 1"
          :saved-busy="savingIds.includes(creative.id)"
          :actions-disabled="actionsDisabled"
          @open-outline="emit('open-outline', creative)"
          @open-evidence="emit('open-evidence', creative)"
          @toggle-saved="emit('toggle-saved', creative)"
          @open-iterate="emit('open-iterate', creative)"
          @open-compare="emit('open-compare', creative)"
          @open-feedback="emit('open-feedback', creative)"
        />
      </div>
      <div v-else class="notice">本轮没有生成可展示的创意版本。</div>
    </template>

    <template v-else-if="isFailure || isCancelled">
      <div class="stack turn-problem">
        <div class="notice" :class="isFailure ? 'rose' : 'amber'" role="alert">
          <CircleExclamationPoint v-if="isFailure" :size="17" aria-hidden="true" />
          <TriangleExclamationPoint v-else :size="17" aria-hidden="true" />
          <span class="grow">{{ problemMessage }}</span>
          <span v-if="turn.errorCode" class="badge neutral">{{ turn.errorCode }}</span>
        </div>
        <div class="row wrap turn-problem-actions">
          <button
            v-if="turn.retryable"
            type="button"
            class="btn"
            aria-label="重试生成"
            :disabled="actionsDisabled || retrying"
            @click="emit('retry', turn.id)"
          >
            <RotateCw :size="15" aria-hidden="true" />{{ retrying ? "正在重试…" : "重试生成" }}
          </button>
          <button
            v-if="needsSettings"
            type="button"
            class="btn"
            aria-label="前往系统设置检查模型配置"
            @click="emit('go-settings')"
          >
            前往系统设置
          </button>
          <small v-if="isFailure && !turn.retryable">此错误不可重试。</small>
          <small v-if="!turn.retryable && !isFailure">已停止，可重新发送新的创作需求。</small>
          <small class="sub">本轮未写入正式创意，当前状态：{{ turnStateLabel(turn.state) }}。</small>
        </div>
      </div>
    </template>
  </article>
</template>
