import { describe, expect, it, vi } from "vitest"
import { installBridge, mountApp, ok } from "./helpers/harness"

describe("application smoke", () => {
  it("renders the independent ViralMind shell without sample data", async () => {
    installBridge({ ProductList: () => ok([]) })
    const { wrapper } = await mountApp("/")
    await vi.waitFor(() => expect(wrapper.text()).toContain("开始你的第一次创作"))
    expect(wrapper.text()).toContain("ViralMind")
    expect(wrapper.text()).toContain("创意工作台")
    expect(wrapper.text()).not.toContain("折叠手持风扇")
  })
})
