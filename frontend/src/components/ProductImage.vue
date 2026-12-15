<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { useAssetsStore } from "../stores/assets"

const props = withDefaults(
  defineProps<{
    assetId?: string | null
    name: string
    variant?: "card" | "thumb" | "hero" | "picker"
  }>(),
  { variant: "card" },
)

const assets = useAssetsStore()
const failed = ref(false)

const id = computed(() => props.assetId || "")
const url = computed(() => (id.value ? assets.urls[id.value] || "" : ""))
const loadError = computed(() => (id.value ? assets.errors[id.value] || "" : ""))
const showImage = computed(() => Boolean(url.value) && !failed.value)

watch(
  id,
  (next) => {
    failed.value = false
    if (next) void assets.ensure(next)
  },
  { immediate: true },
)

watch(url, () => {
  failed.value = false
})

const hue = computed(() => {
  let value = 0
  for (const char of props.name) value = (value * 31 + (char.codePointAt(0) || 0)) % 360
  return value
})
const placeholderStyle = computed(() => ({
  background:
    "linear-gradient(135deg, hsl(" + hue.value + " 80% 96%), hsl(" + hue.value + " 62% 88%))",
}))
const initial = computed(() => Array.from(props.name.trim())[0] || "品")
</script>

<template>
  <div
    class="pimg"
    :class="['pimg-' + variant, { 'pimg-empty': !showImage }]"
    :style="showImage ? undefined : placeholderStyle"
  >
    <img v-if="showImage" :src="url" :alt="name + ' 产品图'" @error="failed = true" />
    <div v-else class="pimg-fallback" aria-hidden="true">
      <span class="pimg-initial">{{ initial }}</span>
      <span v-if="loadError" class="pimg-error" :title="loadError">图片读取失败</span>
    </div>
  </div>
</template>
