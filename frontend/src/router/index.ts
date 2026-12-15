import { createRouter, createWebHashHistory } from "vue-router"
import type { RouteRecordRaw, RouterHistory } from "vue-router"
import WorkbenchView from "../views/WorkbenchView.vue"
import ProductsView from "../views/ProductsView.vue"
import ProductDetailView from "../views/ProductDetailView.vue"
import KnowledgeView from "../views/KnowledgeView.vue"
import SettingsView from "../views/SettingsView.vue"

export const appRoutes: RouteRecordRaw[] = [
  {
    path: "/",
    name: "workbench",
    component: WorkbenchView,
    meta: { title: "创意工作台" },
  },
  {
    path: "/products",
    name: "products",
    component: ProductsView,
    meta: { title: "产品库" },
  },
  {
    path: "/products/:id",
    name: "product-detail",
    component: ProductDetailView,
    meta: { title: "产品库" },
  },
  {
    path: "/knowledge",
    name: "knowledge",
    component: KnowledgeView,
    meta: { title: "创意知识库" },
  },
  {
    path: "/settings",
    name: "settings",
    component: SettingsView,
    meta: { title: "系统设置" },
  },
  { path: "/:pathMatch(.*)*", redirect: "/" },
]

export function createAppRouter(history: RouterHistory = createWebHashHistory()) {
  const router = createRouter({
    history,
    routes: appRoutes,
    scrollBehavior() {
      return { top: 0 }
    },
  })
  router.afterEach((to) => {
    if (typeof document === "undefined") return
    const title = typeof to.meta.title === "string" ? to.meta.title : "ViralMind"
    document.title = title + " · ViralMind"
  })
  return router
}

export const router = createAppRouter()
