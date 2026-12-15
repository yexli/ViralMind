<script setup lang="ts">
import type { ModelTestReport } from "../../types"
import { CAPABILITY_LABELS } from "../../utils/knowledge"
import { checkStatusLabel, checkStatusTone } from "../../utils/knowledge"
import { formatDateTime } from "../../utils/format"

defineProps<{ report: ModelTestReport }>()
</script>

<template>
  <div class="stack model-report">
    <div class="between wrap">
      <div class="row wrap">
        <span class="badge" :class="report.ok ? 'green' : 'rose'">{{ report.ok ? "检测通过" : "检测未通过" }}</span>
        <span class="badge neutral">{{ report.protocol }}</span>
        <small v-if="report.testedAt">检测于 {{ formatDateTime(report.testedAt) }}</small>
      </div>
      <small v-if="report.retryAfterMs && report.retryAfterMs > 0">
        建议等待 {{ Math.ceil(report.retryAfterMs / 1000) }} 秒后重试
      </small>
    </div>

    <div v-if="report.errorMessage" class="notice rose" role="alert">
      <b v-if="report.errorCode">{{ report.errorCode }} · </b>{{ report.errorMessage }}
    </div>

    <div class="row wrap capability-list">
      <span
        v-for="cap in CAPABILITY_LABELS"
        :key="cap.key"
        class="chip"
        :class="report.capabilities[cap.key] ? 'green' : 'neutral'"
      >
        {{ cap.label }} {{ report.capabilities[cap.key] ? "可用" : "未通过" }}
      </span>
      <span v-if="report.dimension > 0" class="chip neutral">向量维度 {{ report.dimension }}</span>
    </div>

    <ul v-if="report.checks.length" class="check-list">
      <li v-for="check in report.checks" :key="check.key" class="check-row-item" :data-status="check.status">
        <span class="badge" :class="checkStatusTone(check.status)">{{ checkStatusLabel(check.status) }}</span>
        <span class="grow check-copy">
          <b>{{ check.label || check.key }}</b>
          <small>{{ check.detail || "（无详情）" }}</small>
        </span>
        <small class="check-latency">{{ check.latencyMs }} ms</small>
      </li>
    </ul>
    <p v-else class="inline-empty">未返回逐项检测结果。</p>

    <small v-if="report.fingerprint" class="mono model-fingerprint">配置指纹：{{ report.fingerprint }}</small>
  </div>
</template>
