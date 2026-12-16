<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue"
import { RouterView, useRoute } from "vue-router"
import AppSidebar from "./components/AppSidebar.vue"
import AppTopbar from "./components/AppTopbar.vue"
import ToastHost from "./components/ToastHost.vue"
import MobileNavDrawer from "./components/MobileNavDrawer.vue"
import { useHealthStore } from "./stores/health"
import { useSettingsStore } from "./stores/settings"
import { useStudioStore } from "./stores/studio"
import { useUiStore } from "./stores/ui"
import { installAutoHideScrollbars } from "./composables/useAutoHideScrollbars"

const route = useRoute()
const health = useHealthStore()
const settings = useSettingsStore()
const studio = useStudioStore()
const ui = useUiStore()

let stopAutoHideScrollbars: (() => void) | null = null
const mainScroll = ref<HTMLElement | null>(null)

onMounted(() => {
  stopAutoHideScrollbars = installAutoHideScrollbars()
  void health.load()
  void settings.load()
  studio.bindEvents()
  void studio.ensureSessions()
})

onBeforeUnmount(() => {
  stopAutoHideScrollbars?.()
  stopAutoHideScrollbars = null
  studio.dispose()
})

watch(
  () => route.fullPath,
  () => {
    ui.closeNav()
    ui.closeReference()
    if (mainScroll.value) mainScroll.value.scrollTop = 0
  },
)
</script>

<template>
  <a class="skip-link" href="#main-content" :inert="ui.modalCount > 0">跳到主要内容</a>
  <div class="app-frame" :inert="ui.modalCount > 0">
    <AppSidebar />
    <div id="main-content" class="app-main">
      <AppTopbar />
      <div id="main-scroll" ref="mainScroll" class="app-scroll">
        <RouterView />
      </div>
    </div>
  </div>
  <MobileNavDrawer v-if="ui.navOpen" />
  <ToastHost />
</template>
