import { describe, expect, it, vi } from "vitest"
import { clickAria, findByAriaLabel, installBridge, mountApp, ok, setField, settle } from "./helpers/harness"

describe("创意知识库真实入口", () => {
  it("默认显示原始案例真实空态，可切到创作经验；不再出现占位字样", async () => {
    installBridge({ ProductList: () => ok([]) })
    const { wrapper, router } = await mountApp("/knowledge")

    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有原始案例"))
    expect(wrapper.text()).toContain("创意知识库")
    expect(wrapper.text()).toContain("原始案例")
    expect(wrapper.text()).toContain("创作经验")
    expect(wrapper.text()).toContain("批量录入")
    expect(wrapper.text()).not.toContain("功能尚未接入")
    expect(wrapper.text()).not.toContain("还没有原始案例数据")

    await clickAria("创作经验")
    await vi.waitFor(() => expect(router.currentRoute.value.query.tab).toBe("wiki"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有创作经验"))
    expect(router.currentRoute.value.path).toBe("/knowledge")
    expect(wrapper.text()).toContain("修复失效")
    expect(wrapper.text()).toContain("开始归纳")
  })

  it("顶部统一搜索把 query 同时传原始案例与创作经验，并支持清除", async () => {
    const caseList = vi.fn((_f: unknown) => ok([]))
    const wikiList = vi.fn((_f: unknown) => ok([]))
    installBridge({ ProductList: () => ok([]), CaseList: caseList, WikiList: wikiList })
    const { wrapper, router } = await mountApp("/knowledge")

    await vi.waitFor(() => expect(caseList).toHaveBeenCalled())
    expect(caseList.mock.calls[0][0]).toEqual(expect.objectContaining({ query: "", limit: 100, offset: 0 }))

    const input = findByAriaLabel("搜索知识库") as HTMLInputElement
    setField(input, "开场钩子")
    await settle()
    await clickAria("提交知识库搜索")
    await vi.waitFor(() => expect(router.currentRoute.value.query.q).toBe("开场钩子"))
    await vi.waitFor(() => expect(caseList).toHaveBeenLastCalledWith(expect.objectContaining({ query: "开场钩子" })))
    expect(wrapper.text()).toContain("正在同时筛选原始案例与创作经验")

    await clickAria("创作经验")
    await vi.waitFor(() => expect(wikiList).toHaveBeenLastCalledWith(expect.objectContaining({ query: "开场钩子" })))
    await clickAria("清空知识库搜索")
    await vi.waitFor(() => expect(router.currentRoute.value.query.q).toBeUndefined())
    await vi.waitFor(() => expect(wikiList).toHaveBeenLastCalledWith(expect.objectContaining({ query: "" })))
  })
})