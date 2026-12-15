<script setup lang="ts">
import { computed } from "vue"
import { RouterLink, useRoute, useRouter } from "vue-router"
import { LibraryBig, MessageSquare, Package, PanelsTopLeft, Plus, Search, Settings2 } from "@lucide/vue"
import { useHealthStore } from "../stores/health"
import { useStudioStore } from "../stores/studio"
import { useUiStore } from "../stores/ui"

const route = useRoute()
const router = useRouter()
const health = useHealthStore()
const studio = useStudioStore()
const ui = useUiStore()

type NavGroup = "workbench" | "products" | "knowledge" | "settings"

function isActive(group: NavGroup): boolean {
  const name = String(route.name || "")
  if (group === "workbench") return name === "workbench"
  if (group === "products") return name === "products" || name === "product-detail"
  if (group === "knowledge") return name === "knowledge"
  return name === "settings"
}

const versionText = computed(() => "ViralMind  v" + (health.info?.version || "1.3.1"))

function onNewCreative(): void {
  studio.startNewCreative()
  ui.closeNav()
}

async function onOpenSession(id: string): Promise<void> {
  ui.closeNav()
  await studio.openSession(id)
  if (route.name !== "workbench") void router.push("/")
}

function retrySessions(): void {
  void studio.loadSessions()
}
</script>

<template>
  <aside class="app-sidebar" aria-label="侧边导航">
    <RouterLink class="brand" to="/" aria-label="ViralMind AI 创意工作台" @click="ui.closeNav()">
      <div class="logo" aria-hidden="true">
        <svg viewBox="0 0 32 32">
          <path d="M18 2 5 19h10l-2 11 14-18H17z" fill="white" />
        </svg>
      </div>
      <div>
        <b>ViralMind</b>
        <small>AI 创意工作台</small>
      </div>
    </RouterLink>

    <RouterLink class="btn primary new" to="/" aria-label="新建创意" @click="onNewCreative">
      <Plus :size="17" aria-hidden="true" />新建创意
    </RouterLink>

    <div class="label">工作空间</div>
    <nav aria-label="主导航">
      <RouterLink
        class="nav"
        :class="{ on: isActive('workbench') }"
        to="/"
        aria-label="创意工作台"
        :aria-current="isActive('workbench') ? 'page' : undefined"
        @click="ui.closeNav()"
      >
        <PanelsTopLeft :size="18" aria-hidden="true" />创意工作台
      </RouterLink>
      <RouterLink
        class="nav"
        :class="{ on: isActive('products') }"
        to="/products"
        aria-label="产品库"
        :aria-current="isActive('products') ? 'page' : undefined"
        @click="ui.closeNav()"
      >
        <Package :size="18" aria-hidden="true" />产品库
      </RouterLink>
      <RouterLink
        class="nav"
        :class="{ on: isActive('knowledge') }"
        to="/knowledge"
        aria-label="创意知识库"
        :aria-current="isActive('knowledge') ? 'page' : undefined"
        @click="ui.closeNav()"
      >
        <LibraryBig :size="18" aria-hidden="true" />创意知识库
      </RouterLink>
    </nav>

    <div class="label between">
      <span>创作历史</span>
      <span class="tool label-tool" aria-hidden="true"><Search :size="15" /></span>
    </div>
    <div class="hist" aria-label="创作历史">
      <div v-if="studio.sessionsLoading && !studio.sessionsLoaded" class="history-empty" role="status">
        <span>正在加载创作历史…</span>
      </div>
      <div v-else-if="studio.sessionsError" class="history-state">
        <p role="alert">{{ studio.sessionsError }}</p>
        <button type="button" class="link" aria-label="重试加载创作历史" @click="retrySessions">重试</button>
      </div>
      <div v-else-if="studio.sessions.length === 0" class="history-empty">
        <MessageSquare :size="15" aria-hidden="true" />
        <span>暂无创作记录</span>
      </div>
      <template v-else>
        <button
          v-for="session in studio.sessions"
          :key="session.id"
          type="button"
          class="nav hist-session"
          :class="{ on: studio.currentSessionId === session.id }"
          :aria-label="'打开会话：' + (session.title || '新创意')"
          :aria-current="studio.currentSessionId === session.id ? 'true' : undefined"
          :title="(session.title || '新创意') + ' · ' + session.productName"
          @click="onOpenSession(session.id)"
        >
          <MessageSquare :size="15" aria-hidden="true" />
          <span class="grow hist-copy">
            <b class="ellipsis">{{ session.title || "新创意" }}</b>
            <small class="ellipsis">
              {{ session.productName }}<template v-if="session.lastPreview"> · {{ session.lastPreview }}</template>
            </small>
          </span>
        </button>
      </template>
    </div>

    <RouterLink
      class="nav settings-link"
      :class="{ on: isActive('settings') }"
      to="/settings"
      aria-label="系统设置"
      :aria-current="isActive('settings') ? 'page' : undefined"
      @click="ui.closeNav()"
    >
      <Settings2 :size="18" aria-hidden="true" />系统设置
    </RouterLink>

    <div class="personal row">
      <div class="avatar" aria-hidden="true">V</div>
      <div>
        <b>个人工作空间</b>
        <small>{{ versionText }}</small>
      </div>
    </div>
  </aside>
</template>
