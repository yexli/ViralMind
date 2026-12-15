import { describe, expect, it, vi } from "vitest"
import {
  clickAria,
  fail,
  findByAriaLabel,
  installBridge,
  makeAsset,
  makeProduct,
  mountApp,
  ok,
  setField,
  settle,
} from "./helpers/harness"

describe("产品库空态", () => {
  it("空库显示真实空态、统计与新增入口，不含示例业务数据", async () => {
    installBridge({ ProductList: () => ok([]) })
    const { wrapper } = await mountApp("/products")

    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有产品"))
    expect(wrapper.text()).toContain("产品库")
    expect(wrapper.text()).toContain("0 个产品 · 0 条原始案例")
    expect(findByAriaLabel("新增第一个产品")).toBeTruthy()
    expect(findByAriaLabel("新增产品")).toBeTruthy()
    expect(document.body.textContent).not.toMatch(/演示|原型|示例数据|WeKnora/)

    await clickAria("新增第一个产品")
    await vi.waitFor(() => expect(document.body.textContent).toContain("产品白底图"))
    expect(document.body.querySelector('[role="dialog"]')).toBeTruthy()
  })

  it("列表读取失败时展示真实错误并可重试", async () => {
    let call = 0
    installBridge({
      ProductList: () => {
        call += 1
        return call === 1 ? fail("数据库暂时不可用。") : ok([])
      },
    })

    const { wrapper } = await mountApp("/products")
    await vi.waitFor(() => expect(wrapper.text()).toContain("产品列表读取失败"))
    expect(wrapper.text()).toContain("数据库暂时不可用。")

    await clickAria("重试加载产品")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有产品"))
    expect(call).toBe(2)
  })

  it("通过 URL 的 new=1 直接打开新增表单", async () => {
    installBridge({ ProductList: () => ok([]) })
    const { wrapper, router } = await mountApp("/products?new=1")
    await vi.waitFor(() => expect(document.body.querySelector('[role="dialog"]')).toBeTruthy())
    expect(document.body.textContent).toContain("新增产品")
    expect(router.currentRoute.value.query.new).toBeUndefined()
    expect(wrapper.text()).toContain("还没有产品")
  })
})

describe("产品库列表、搜索与标签筛选", () => {
  async function mountList() {
    const first = makeProduct({
      id: "p-1",
      name: "晨光水杯",
      description: "通勤饮水杯",
      tags: [{ id: "t-1", name: "户外" }, { id: "t-2", name: "饮水" }],
    })
    const second = makeProduct({
      id: "p-2",
      name: "桌面收纳盒",
      description: "办公桌整理",
      imageAssetId: "asset-2",
      image: makeAsset({ id: "asset-2" }),
      tags: [{ id: "t-3", name: "居家" }],
      caseCount: 3,
    })
    const bridge = installBridge({ ProductList: () => ok([first, second]) })
    const mounted = await mountApp("/products")
    await vi.waitFor(() => expect(mounted.wrapper.text()).toContain("晨光水杯"))
    return { ...mounted, bridge, first, second }
  }

  it("渲染真实产品卡片、数量统计和图片", async () => {
    const { wrapper } = await mountList()
    expect(wrapper.text()).toContain("2 个产品 · 3 条原始案例")
    expect(wrapper.text()).toContain("桌面收纳盒")
    expect(wrapper.text()).toContain("3 条案例")
    expect(wrapper.findAll("a.product-card")).toHaveLength(2)
    const card = wrapper.findAll("a.product-card")[0]
    expect(card.attributes("href")).toContain("/products/p-1")
    await vi.waitFor(() => expect(wrapper.findAll(".pimg img")).toHaveLength(2))
    expect(wrapper.text()).toContain("显示 2 / 2 个产品")
  })

  it("按关键词搜索并可按标签筛选、清除", async () => {
    const { wrapper } = await mountList()
    const input = findByAriaLabel("搜索产品") as HTMLInputElement
    setField(input, "水杯")
    await settle()
    expect(wrapper.text()).toContain("晨光水杯")
    expect(wrapper.text()).not.toContain("桌面收纳盒")
    expect(wrapper.text()).toContain("显示 1 / 2 个产品")

    await clickAria("清除筛选条件")
    await settle()
    expect(wrapper.text()).toContain("桌面收纳盒")

    await clickAria("按标签 居家 筛选")
    expect(wrapper.text()).toContain("桌面收纳盒")
    expect(wrapper.text()).not.toContain("晨光水杯")
    expect(findByAriaLabel("按标签 居家 筛选").getAttribute("aria-pressed")).toBe("true")

    setField(findByAriaLabel("搜索产品") as HTMLInputElement, "完全不存在")
    await settle()
    expect(wrapper.text()).toContain("没有找到匹配的产品")
    await clickAria("清除筛选条件")
    await settle()
    expect(wrapper.text()).toContain("晨光水杯")
    expect(wrapper.text()).toContain("桌面收纳盒")
  })
})
