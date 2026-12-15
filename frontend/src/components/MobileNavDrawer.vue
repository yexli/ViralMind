<script setup lang="ts">
import { ref } from "vue"
import { X } from "@lucide/vue"
import AppSidebar from "./AppSidebar.vue"
import { useFocusTrap } from "../composables/useFocusTrap"
import { useUiStore } from "../stores/ui"

const ui = useUiStore()
const panel = ref<HTMLElement | null>(null)
useFocusTrap(panel, () => ui.closeNav())
</script>

<template>
  <Teleport to="body">
    <div class="mobile-nav-layer" @mousedown.self="ui.closeNav()">
      <div ref="panel" class="mobile-nav-panel" role="dialog" aria-modal="true" aria-label="导航" tabindex="-1">
        <div class="between mobile-nav-head">
          <b>导航</b>
          <button type="button" class="tool" aria-label="关闭导航菜单" @click="ui.closeNav()">
            <X :size="18" aria-hidden="true" />
          </button>
        </div>
        <AppSidebar />
      </div>
    </div>
  </Teleport>
</template>
