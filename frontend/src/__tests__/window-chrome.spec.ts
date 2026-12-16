import { describe, expect, it, vi } from "vitest"
import { mountApp } from "./helpers/harness"

describe("frameless window controls", () => {
  it("renders minimize/close at the right of the topbar and calls Wails runtime", async () => {
    const { wrapper } = await mountApp("/")
    const minimise = vi.fn()
    const quit = vi.fn()
    window.runtime = { WindowMinimise: minimise, Quit: quit }
    const min = wrapper.find('[aria-label="最小化窗口"]')
    const close = wrapper.find('[aria-label="关闭窗口"]')
    expect(min.exists()).toBe(true)
    expect(close.exists()).toBe(true)
    expect(min.element.closest(".app-topbar")).not.toBeNull()
    expect(min.element.getAttribute("type")).toBe("button")
    await min.trigger("click")
    expect(minimise).toHaveBeenCalledTimes(1)
    expect(quit).not.toHaveBeenCalled()
    await close.trigger("click")
    expect(quit).toHaveBeenCalledTimes(1)
    expect(document.querySelector(".topbar-right > .window-controls")).not.toBeNull()
    expect(wrapper.find(".window-controls").element.lastElementChild?.getAttribute("aria-label")).toBe("关闭窗口")
  })

  it("does not throw when window runtime is absent in browser preview", async () => {
    const { wrapper } = await mountApp("/")
    await expect(async () => {
      await wrapper.find('[aria-label="最小化窗口"]').trigger("click")
      await wrapper.find('[aria-label="关闭窗口"]').trigger("click")
    }).not.toThrow()
  })
})
