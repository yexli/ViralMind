<script setup lang="ts">
import type { Component } from "vue"
import { CircleCheck, CircleExclamationPoint, Info, X } from "@lucide/vue"
import { useUiStore, type ToastKind } from "../stores/ui"

const ui = useUiStore()

function toastIcon(kind: ToastKind): Component {
  if (kind === "success") return CircleCheck
  if (kind === "error") return CircleExclamationPoint
  return Info
}
</script>

<template>
  <Teleport to="body">
    <div class="toast-host" aria-live="polite" aria-atomic="false">
      <div v-for="toast in ui.toasts" :key="toast.id" class="toast" :class="'toast-' + toast.kind" role="status">
        <component :is="toastIcon(toast.kind)" :size="18" aria-hidden="true" />
        <span class="toast-message">{{ toast.message }}</span>
        <button type="button" class="tool toast-close" aria-label="关闭通知" @click="ui.dismissToast(toast.id)">
          <X :size="15" aria-hidden="true" />
        </button>
      </div>
    </div>
  </Teleport>
</template>
