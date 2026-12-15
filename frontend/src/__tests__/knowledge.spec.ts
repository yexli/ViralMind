import { describe, expect, it, vi } from "vitest"
import { clickAria, installBridge, mountApp, ok } from "./helpers/harness"

describe("创意知识库占位页", () => {
  it("页签可切换，原始案例和创作经验显示真实空态", async () => {
    installBridge({ ProductList: () => ok([]) })
    const { wrapper, router } = await mountApp("/knowledge")

    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有原始案例数据"))
    expect(wrapper.text()).toContain("创意知识库")
    expect(wrapper.text()).toContain("原始案例")
    expect(wrapper.text()).toContain("创作经验")
    expect(wrapper.text()).toContain("尚未接入")

    await clickAria("创作经验")
    await vi.waitFor(() => expect(router.currentRoute.value.query.tab).toBe("wiki"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有创作经验数据"))
    expect(router.currentRoute.value.path).toBe("/knowledge")
  })
})
