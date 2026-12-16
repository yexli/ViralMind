/**
 * Marks the element that is actually scrolling so CSS can reveal its custom
 * scrollbar thumb briefly. Thumb:hover is handled by CSS (for grabbing it).
 * The class is set briefly on scroll events captured at the window.
 */
export const SCROLLBAR_ACTIVE_MS = 1100

function scrollOwner(target: EventTarget | null): Element | null {
  if (target === document || target === window) return document.scrollingElement
  return target instanceof Element ? target : null
}

export function installAutoHideScrollbars(): () => void {
  if (typeof window === "undefined") return () => {}
  const timers = new Map<Element, number>()

  function reveal(target: Element): void {
    target.setAttribute("data-scrolling", "true")
    const previous = timers.get(target)
    if (previous !== undefined) window.clearTimeout(previous)
    const timer = window.setTimeout(() => {
      target.removeAttribute("data-scrolling")
      timers.delete(target)
    }, SCROLLBAR_ACTIVE_MS)
    timers.set(target, timer)
  }

  function onScroll(event: Event): void {
    const target = scrollOwner(event.target)
    if (!target) return
    reveal(target)
    // In WebView2 a document-level scroll may target <body> instead of the
    // scrolling element. Reveal the root scrollbar explicitly as well so both
    // document scrolls and nested containers use the same auto-reveal rule.
    const root = document.documentElement
    if (root) reveal(root)
  }

  window.addEventListener("scroll", onScroll, true)
  return () => {
    window.removeEventListener("scroll", onScroll, true)
    for (const [target, timer] of timers) {
      window.clearTimeout(timer)
      target.removeAttribute("data-scrolling")
    }
    timers.clear()
  }
}
