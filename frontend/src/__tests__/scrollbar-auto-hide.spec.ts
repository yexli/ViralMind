import { afterEach, describe, expect, it, vi } from "vitest"
import { installAutoHideScrollbars, SCROLLBAR_ACTIVE_MS } from "../composables/useAutoHideScrollbars"

describe("auto-hide scrollbars", () => {
  afterEach(() => {
    vi.useRealTimers()
    document.body.innerHTML = ""
  })

  it("reveals the scrolling element briefly, then hides it again", () => {
    vi.useFakeTimers()
    const stop = installAutoHideScrollbars()
    const target = document.createElement("div")
    document.body.appendChild(target)
    target.dispatchEvent(new Event("scroll"))
    expect(target.getAttribute("data-scrolling")).toBe("true")
    expect(document.documentElement.getAttribute("data-scrolling")).toBe("true")
    vi.advanceTimersByTime(SCROLLBAR_ACTIVE_MS - 1)
    expect(target.getAttribute("data-scrolling")).toBe("true")
    vi.advanceTimersByTime(1)
    expect(target.hasAttribute("data-scrolling")).toBe(false)
    stop()
  })

  it("keeps the thumb revealed while scrolling continues", () => {
    vi.useFakeTimers()
    const stop = installAutoHideScrollbars()
    const target = document.createElement("div")
    document.body.appendChild(target)
    target.dispatchEvent(new Event("scroll"))
    vi.advanceTimersByTime(SCROLLBAR_ACTIVE_MS - 200)
    target.dispatchEvent(new Event("scroll"))
    vi.advanceTimersByTime(SCROLLBAR_ACTIVE_MS - 1)
    expect(target.getAttribute("data-scrolling")).toBe("true")
    vi.advanceTimersByTime(1)
    expect(target.hasAttribute("data-scrolling")).toBe(false)
    stop()
  })

  it("cleans pending timers/attributes and removes the listener on dispose", () => {
    vi.useFakeTimers()
    const stop = installAutoHideScrollbars()
    const target = document.createElement("div")
    document.body.appendChild(target)
    target.dispatchEvent(new Event("scroll"))
    expect(target.hasAttribute("data-scrolling")).toBe(true)
    stop()
    expect(target.hasAttribute("data-scrolling")).toBe(false)
    target.dispatchEvent(new Event("scroll"))
    expect(target.hasAttribute("data-scrolling")).toBe(false)
  })
})
