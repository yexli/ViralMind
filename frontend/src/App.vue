<script setup lang="ts">
import { onBeforeUnmount, onMounted, watch } from "vue"
import { RouterView, useRoute } from "vue-router"
import AppSidebar from "./components/AppSidebar.vue"
import AppTopbar from "./components/AppTopbar.vue"
import ToastHost from "./components/ToastHost.vue"
import MobileNavDrawer from "./components/MobileNavDrawer.vue"
import { useHealthStore } from "./stores/health"
import { useSettingsStore } from "./stores/settings"
import { useStudioStore } from "./stores/studio"
import { useUiStore } from "./stores/ui"

const route = useRoute()
const health = useHealthStore()
const settings = useSettingsStore()
const studio = useStudioStore()
const ui = useUiStore()

onMounted(() => {
  void health.load()
  void settings.load()
  studio.bindEvents()
  void studio.ensureSessions()
})

onBeforeUnmount(() => {
  studio.dispose()
})

watch(
  () => route.fullPath,
  () => {
    ui.closeNav()
    ui.closeReference()
  },
)
</script>

<template>
  <a class="skip-link" href="#main-content" :inert="ui.modalCount > 0">跳到主要内容</a>
  <div class="app-frame" :inert="ui.modalCount > 0">
    <AppSidebar />
    <div id="main-content" class="app-main">
      <AppTopbar />
      <RouterView />
    </div>
  </div>
  <MobileNavDrawer v-if="ui.navOpen" />
  <ToastHost />
</template>
