import { nextTick, onBeforeUnmount, onMounted } from "vue"
import type { Ref } from "vue"

const FOCUSABLE_SELECTOR = [
  "a[href]",
  "button:not([disabled])",
  "textarea:not([disabled])",
  'input:not([disabled]):not([type="hidden"])',
  "select:not([disabled])",
  '[tabindex]:not([tabindex="-1"])',
].join(", ")

/**
 * Keeps keyboard focus inside a dialog-like container while it is mounted.
 * Escape invokes the supplied close callback. Focus is restored afterwards.
 */
export function useFocusTrap(container: Ref<HTMLElement | null>, onEscape?: () => void): void {
  let previousFocus: HTMLElement | null = null
  let active = true

  function handleKeydown(event: KeyboardEvent): void {
    if (event.key === "Escape") {
      if (onEscape) {
        event.preventDefault()
        event.stopPropagation()
        onEscape()
      }
      return
    }
    if (event.key !== "Tab") return
    const root = container.value
    if (!root) return
    const items = Array.from(root.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)).filter(
      (el) =>
        el.tabIndex >= 0 &&
        !el.hasAttribute("hidden") &&
        el.getAttribute("aria-hidden") !== "true" &&
        !el.closest("[inert]"),
    )
    if (items.length === 0) {
      event.preventDefault()
      root.focus({ preventScroll: true })
      return
    }
    const first = items[0]
    const last = items[items.length - 1]
    const current = document.activeElement
    if (!root.contains(current)) {
      // A click on non-focusable modal text can blur the active control and leave
      // focus on <body>. Trap Tab before it reaches the background skip-link.
      event.preventDefault()
      ;(event.shiftKey ? last : first).focus()
      return
    }
    if (event.shiftKey) {
      if (current === first || current === root) {
        event.preventDefault()
        last.focus()
      }
    } else if (current === last || current === root) {
      event.preventDefault()
      first.focus()
    }
  }

  onMounted(() => {
    previousFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
    window.addEventListener("keydown", handleKeydown)
    void nextTick(() => {
      const root = container.value
      if (!root || !active) return
      const auto = root.querySelector<HTMLElement>("[autofocus]")
      ;(auto || root).focus({ preventScroll: true })
    })
  })

  onBeforeUnmount(() => {
    active = false
    window.removeEventListener("keydown", handleKeydown)
    const target = previousFocus
    void nextTick(() => {
      if (target && document.contains(target) && !target.closest("[inert]")) {
        target.focus({ preventScroll: true })
      }
    })
  })
}
