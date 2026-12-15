import { defineStore } from "pinia"

export type ToastKind = "success" | "error" | "info"

export interface ToastItem {
  id: number
  kind: ToastKind
  message: string
}

interface UiState {
  referenceOpen: boolean
  navOpen: boolean
  toasts: ToastItem[]
  toastSeq: number
  modalCount: number
}

export const useUiStore = defineStore("ui", {
  state: (): UiState => ({
    referenceOpen: false,
    navOpen: false,
    toasts: [],
    toastSeq: 0,
    modalCount: 0,
  }),
  actions: {
    notify(message: string, kind: ToastKind = "info"): void {
      const id = ++this.toastSeq
      this.toasts.push({ id, kind, message })
      const delay = kind === "error" ? 8000 : 4500
      if (typeof window !== "undefined") {
        window.setTimeout(() => this.dismissToast(id), delay)
      }
    },
    dismissToast(id: number): void {
      this.toasts = this.toasts.filter((toast) => toast.id !== id)
    },
    openReference(): void {
      this.referenceOpen = true
    },
    closeReference(): void {
      this.referenceOpen = false
    },
    openNav(): void {
      this.navOpen = true
    },
    closeNav(): void {
      this.navOpen = false
    },
    modalOpened(): void {
      this.modalCount += 1
    },
    modalClosed(): void {
      this.modalCount = Math.max(0, this.modalCount - 1)
    },
  },
})
