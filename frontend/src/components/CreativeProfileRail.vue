<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { api, errorMessage } from "../services/api"
import type { CreativeProfile } from "../types"

const props = defineProps<{ productId: string }>()

const profile = ref<CreativeProfile | null>(null)
const loading = ref(false)
const error = ref("")
let requestSeq = 0

const axes = computed(() => (Array.isArray(profile.value?.axes) ? profile.value!.axes : []))
const totalIsZero = computed(() => (profile.value?.totalCases ?? 0) === 0)

function barWidth(count: number): string {
  const max = profile.value?.scaleMax ?? 0
  if (max <= 0 || count <= 0) return "0%"
  return Math.max(4, Math.round((count / max) * 100)) + "%"
}

async function load(): Promise<void> {
  if (!props.productId) return
  const seq = ++requestSeq
  loading.value = true
  error.value = ""
  try {
    const result = await api.profileGet(props.productId)
    if (seq !== requestSeq) return
    profile.value = result
  } catch (cause) {
    if (seq === requestSeq) {
      profile.value = null
      error.value = errorMessage(cause, "无法读取创意画像。")
    }
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

watch(
  () => props.productId,
  () => {
    profile.value = null
    void load()
  },
  { immediate: true },
)
</script>

<template>
  <div class="rail-profile" aria-label="历史创意画像">
    <div v-if="loading && !profile" class="state-inline" role="status">正在读取创意画像…</div>

    <div v-else-if="error" class="rail-profile-error" role="alert">
      <p>{{ error }}</p>
      <button type="button" class="link" aria-label="重试读取创意画像" @click="load">重试</button>
    </div>

    <template v-else-if="profile">
      <template v-if="totalIsZero">
        <div class="rail-empty rail-profile-empty">
          <p>暂无有效分析</p>
          <small>覆盖 0 / 0 · 已分析 0 · 待分析 0 · 失败 0 · 未分类 0</small>
          <small>还没有案例。六类画像暂无统计，不显示推测占比。</small>
        </div>
      </template>

      <template v-else>
        <div class="rail-profile-cover">
          <div class="between">
            <b>已分析 {{ profile.analyzedCases }} / {{ profile.totalCases }}</b>
            <span v-if="profile.totalCases > 0" class="badge neutral">{{ profile.coveragePercent }}%</span>
          </div>
          <small>覆盖分母：全部案例 {{ profile.totalCases }} 条 · 覆盖率来自 ProfileGet</small>
        </div>

        <div class="rail-profile-stats">
          <span>未分类 {{ profile.unclassifiedCases }}</span>
          <span>待分析 {{ profile.pendingCases }}</span>
          <span>失败 {{ profile.failedCases }}</span>
          <span v-if="profile.otherCases > 0">其他 {{ profile.otherCases }}</span>
          <span v-if="profile.analyzedCases === 0" class="rail-profile-no-analysis">暂无有效分析</span>
        </div>

        <div class="rail-profile-axes">
          <div v-for="axis in axes" :key="axis.code" class="rail-profile-axis">
            <div class="between rail-profile-axis-head">
              <span>{{ axis.label }}</span>
              <small>
                <template v-if="axis.isGap">空白</template>
                <template v-else>{{ axis.count }} 条 · {{ axis.share }}%</template>
              </small>
            </div>
            <div class="rail-profile-bar" aria-hidden="true"><i :style="{ width: barWidth(axis.count) }"></i></div>
          </div>
        </div>

        <small class="rail-profile-foot">计数来自当前有效分析；未分类、待分析与失败不按 0 标签处理。</small>
      </template>
    </template>
  </div>
</template>
