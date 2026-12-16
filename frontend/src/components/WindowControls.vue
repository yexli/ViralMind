<script setup lang="ts">
import { Minus, X } from "@lucide/vue"

function minimiseWindow(): void {
  window.runtime?.WindowMinimise?.()
}

function closeWindow(): void {
  window.runtime?.Quit?.()
}
</script>

<template>
  <div class="window-controls" role="group" aria-label="窗口控制">
    <button type="button" class="window-control window-control-min" aria-label="最小化窗口" title="最小化" @click="minimiseWindow">
      <Minus :size="18" aria-hidden="true" />
    </button>
    <button type="button" class="window-control window-control-close" aria-label="关闭窗口" title="关闭" @click="closeWindow">
      <X :size="18" aria-hidden="true" />
    </button>
  </div>
</template>
