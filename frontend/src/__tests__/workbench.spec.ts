import { describe, expect, it, vi } from "vitest"
import {
  bodyText,
  clickAria,
  fail,
  findByAriaLabel,
  installBridge,
  makeProduct,
  mountApp,
  ok,
  setField,
  settle,
} from "./helpers/harness"

describe("应用壳与默认创意工作台", () => {
  it("默认进入空态工作台，三栏完整，右栏常驻且没有关闭按钮", async () => {
    installBridge({ ProductList: () => ok([]) })
    const { wrapper } = await mountApp("/")

    await vi.waitFor(() => expect(wrapper.text()).toContain("开始你的第一次创作"))
    expect(wrapper.text()).toContain("创意工作台")
    expect(wrapper.text()).toContain("产品库")
    expect(wrapper.text()).toContain("创意知识库")
    await vi.waitFor(() => expect(wrapper.text()).toContain("暂无创作记录"))
    expect(wrapper.text()).toContain("系统设置")

    expect(wrapper.find(".stage").exists()).toBe(true)
    expect(wrapper.find(".desk-rail").exists()).toBe(true)
    expect(wrapper.find(".desk-rail").attributes("aria-label")).toBe("创意参考")
    expect(wrapper.find(".desk-rail").text()).toContain("创意参考")
    for (const button of wrapper.find(".desk-rail").findAll("button")) {
      expect(button.attributes("aria-label") || "").not.toContain("关闭")
    }

    for (const label of [
      "快捷入口：总结历史创意，归纳高频手法与空白",
      "快捷入口：迁移优秀经验，复用可迁移的创作方法",
      "快捷入口：探索全新创意，尝试不同视角",
    ]) {
      expect(findByAriaLabel(label)).toBeTruthy()
    }

    const buttons = Array.from(document.querySelectorAll("button"))
    expect(buttons.length).toBeGreaterThan(0)
    for (const button of buttons) {
      expect((button.getAttribute("aria-label") || "").trim().length).toBeGreaterThan(0)
    }
    expect(document.body.textContent).not.toMatch(/演示|原型|示例数据|WeKnora/)

    await vi.waitFor(() => expect(wrapper.text()).toContain("本地数据已就绪"))
  })

  it("未配置模型时显示真实错误与前往设置入口，并保留已填写的创作要求", async () => {
    const product = makeProduct({ id: "p-one", name: "通勤水杯" })
    const chatStart = vi.fn((_req: unknown) =>
      fail("尚未为所需能力分配模型。请前往系统设置完成模型配置。", "NOT_CONFIGURED"),
    )
    installBridge({ ProductList: () => ok([product]), StudioChatStart: chatStart })
    const { wrapper, router } = await mountApp("/?product=p-one")
    await vi.waitFor(() => expect(findByAriaLabel("当前产品：通勤水杯，点击切换")).toBeTruthy())

    await clickAria("发送创作要求")
    expect(bodyText()).toContain("请描述你的创作想法，或填写本次创作要求。")
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()

    const textarea = findByAriaLabel("创作想法") as HTMLTextAreaElement
    setField(textarea, "给通勤水杯写 3 条 15 秒创意")
    await settle()
    await clickAria("发送创作要求")

    await vi.waitFor(() => expect(chatStart).toHaveBeenCalledTimes(1))
    await vi.waitFor(() => expect(bodyText()).toContain("尚未为所需能力分配模型。请前往系统设置完成模型配置。"))
    expect(document.body.querySelector('[role="alert"]')).toBeTruthy()
    expect(findByAriaLabel("前往系统设置")).toBeTruthy()
    expect((findByAriaLabel("创作想法") as HTMLTextAreaElement).value).toBe("给通勤水杯写 3 条 15 秒创意")
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()
    expect(document.body.querySelector("[data-turn-id]")).toBeNull()

    await clickAria("前往系统设置")
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe("/settings"))
    expect(router.currentRoute.value.query.tab).toBe("models")
    await vi.waitFor(() => expect(wrapper.text()).toContain("模型管理"))
  })

  it("带 product 查询参数进入时在右栏展示真实当前产品和未分析状态", async () => {
    const product = makeProduct({ id: "p-one", name: "通勤水杯", caseCount: 1, experienceCount: 0 })
    installBridge({ ProductList: () => ok([product]) })
    const { wrapper, router } = await mountApp("/?product=p-one")

    await vi.waitFor(() => expect(wrapper.find(".desk-rail").text()).toContain("通勤水杯"))
    const railText = wrapper.find(".desk-rail").text()
    expect(railText).toContain("暂无有效分析")
    expect(railText).toContain("1 条案例 · 0 条经验")
    expect(railText).toContain("当前产品")
    expect(findByAriaLabel("当前产品：通勤水杯，点击切换")).toBeTruthy()
    await vi.waitFor(() => expect(router.currentRoute.value.query.product).toBeUndefined())
  })

  it("从选择产品弹窗中可选真实产品并更新工作台参考栏", async () => {
    const product = makeProduct({ id: "p-one", name: "通勤水杯" })
    installBridge({ ProductList: () => ok([product]) })
    const { wrapper } = await mountApp("/")
    await vi.waitFor(() => expect(wrapper.text()).toContain("尚未选择产品"))

    await clickAria("选择产品")
    await vi.waitFor(() => expect(bodyText()).toContain("选择产品"))
    await clickAria("选择产品 通勤水杯")

    await vi.waitFor(() => expect(wrapper.find(".desk-rail").text()).toContain("通勤水杯"))
    expect(wrapper.find(".desk-rail").text()).toContain("暂无有效分析")
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()
  })

  it("窄屏参考抽屉可以从顶部参考按钮打开并关闭", async () => {
    installBridge({ ProductList: () => ok([]) })
    const { wrapper } = await mountApp("/")
    await vi.waitFor(() => expect(wrapper.text()).toContain("开始你的第一次创作"))

    await clickAria("打开创意参考")
    expect(document.body.querySelector('[role="dialog"][aria-label="创意参考"]')).toBeTruthy()

    await clickAria("关闭创意参考")
    expect(document.body.querySelector('[role="dialog"][aria-label="创意参考"]')).toBeNull()
  })

  it("侧边导航可切换到产品库", async () => {
    installBridge({ ProductList: () => ok([]) })
    const { wrapper, router } = await mountApp("/")
    await vi.waitFor(() => expect(wrapper.text()).toContain("开始你的第一次创作"))

    await clickAria("产品库")
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe("/products"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有产品"))
  })
})
