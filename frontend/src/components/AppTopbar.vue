<script setup lang="ts">
import { computed } from "vue"
import { useRoute } from "vue-router"
import { Menu, PanelRight } from "@lucide/vue"
import { useHealthStore } from "../stores/health"
import { useUiStore } from "../stores/ui"
import WindowControls from "./WindowControls.vue"

const route = useRoute()
const health = useHealthStore()
const ui = useUiStore()

const title = computed(() => (typeof route.meta.title === "string" ? route.meta.title : "ViralMind"))
const isWorkbench = computed(() => route.name === "workbench")
</script>

<template>
  <header class="app-topbar">
    <div class="between topbar-inner">
      <div class="row topbar-left">
        <button type="button" class="tool nav-trigger" aria-label="打开导航菜单" @click="ui.openNav()">
          <Menu :size="20" aria-hidden="true" />
        </button>
        <b class="topbar-title">{{ title }}</b>
      </div>
      <div class="row topbar-right">
        <button
          v-if="isWorkbench"
          type="button"
          class="btn ref-trigger"
          aria-label="打开创意参考"
          :aria-expanded="ui.referenceOpen"
          @click="ui.openReference()"
        >
          <PanelRight :size="16" aria-hidden="true" /> 参考
        </button>
        <span class="row sub topstatus" role="status" aria-live="polite">
          <span class="dot" :class="health.tone" aria-hidden="true"></span>{{ health.label }}
        </span>
        <WindowControls />
      </div>
    </div>
  </header>
</template>
