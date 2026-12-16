import { describe, expect, it } from "vitest"
import { installBridge, mountApp, settle } from "./helpers/harness"

describe("app scroll container", () => {
  it("keeps the topbar outside the page scroll region and resets page scroll on navigation", async () => {
    installBridge()
    const { router } = await mountApp("/")
    const scroller = document.getElementById("main-scroll")
    expect(scroller).not.toBeNull()
    expect(scroller?.classList.contains("app-scroll")).toBe(true)
    expect(scroller?.querySelector(".app-topbar")).toBeNull()
    expect(document.querySelector(".app-main > .app-topbar")).not.toBeNull()
    if (scroller) scroller.scrollTop = 140
    expect(scroller?.scrollTop).toBe(140)
    await router.push("/knowledge")
    await settle()
    expect(scroller?.scrollTop).toBe(0)
  })
})
