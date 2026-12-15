import { describe, expect, it, vi } from "vitest"
import {
  TEST_WIKI_CATEGORIES,
  bodyText,
  clickAria,
  fail,
  findByAriaLabel,
  installBridge,
  makeCaseDetail,
  makeProduct,
  makeWikiDetail,
  makeWikiListItem,
  mountApp,
  ok,
  queryByAriaLabel,
  setField,
  settle,
} from "./helpers/harness"

describe("P4.1 创作经验（Wiki）", () => {
  it("列表三态清晰；六类/状态/产品筛选；修复失效与开始归纳都调真实 API", async () => {
    const items = [
      makeWikiListItem(),
      makeWikiListItem({ id: "wiki-stale", title: "失效经验", state: "stale", confidenceKind: "single_case" }),
      makeWikiListItem({ id: "wiki-archived", title: "已归档经验", state: "archived" }),
    ]
    const wikiList = vi.fn(() => ok(items))
    const repair = vi.fn(() => ok({ repaired: 2, archived: 1 }))
    const merge = vi.fn(() => ok({ jobId: "merge-job-9" }))
    installBridge({
      ProductList: () => ok([makeProduct()]),
      WikiList: wikiList,
      WikiRepairStale: repair,
      WikiMergeNow: merge,
    })
    const { wrapper } = await mountApp("/knowledge?tab=wiki")

    await vi.waitFor(() => expect(wrapper.text()).toContain("结果先行的开场"))
    expect(wrapper.text()).toContain("有效")
    expect(wrapper.text()).toContain("待修复")
    expect(wrapper.text()).toContain("已归档")
    expect(wrapper.text()).toContain("多案例观察")
    expect(wrapper.text()).toContain("单案例观察")

    const categorySelect = findByAriaLabel("按经验类目筛选") as HTMLSelectElement
    await vi.waitFor(() => expect(categorySelect.options.length).toBe(TEST_WIKI_CATEGORIES.length + 1))
    expect(Array.from(categorySelect.options).map((option) => option.textContent?.trim())).toContain("开场钩子")

    setField(categorySelect, TEST_WIKI_CATEGORIES[0].code)
    await settle()
    await vi.waitFor(() => expect(wikiList).toHaveBeenLastCalledWith(expect.objectContaining({ category: TEST_WIKI_CATEGORIES[0].code })))
    setField(findByAriaLabel("按经验状态筛选") as HTMLSelectElement, "stale")
    await settle()
    await vi.waitFor(() => expect(wikiList).toHaveBeenLastCalledWith(expect.objectContaining({ state: "stale" })))
    setField(findByAriaLabel("按关联产品筛选经验") as HTMLSelectElement, "product-1")
    await settle()
    await vi.waitFor(() => expect(wikiList).toHaveBeenLastCalledWith(expect.objectContaining({ productId: "product-1" })))
    expect(wrapper.text()).toContain("清除筛选")

    const beforeRepair = wikiList.mock.calls.length
    await clickAria("修复失效创作经验")
    await vi.waitFor(() => expect(repair).toHaveBeenCalledTimes(1))
    await vi.waitFor(() => expect(bodyText()).toContain("已修复 2 条，归档 1 条失效经验。"))
    await vi.waitFor(() => expect(wikiList.mock.calls.length).toBeGreaterThan(beforeRepair))

    await clickAria("开始归纳创作经验")
    await vi.waitFor(() => expect(merge).toHaveBeenCalledWith(true))
    await vi.waitFor(() => expect(bodyText()).toContain("merge-job-9"))
    expect(bodyText()).toContain("异步")
  })

  it("详情展示方法/条件/迁移/局限、来源 quote 可回读 CaseGetRevision、切换版本并跳转关联冲突", async () => {
    const detail = makeWikiDetail({
      links: [{ targetId: "wiki-2", targetTitle: "冲突经验：慢动作开场", targetRevision: 1, targetState: "stale", relation: "conflicts" }],
    })
    const oldDetail = makeWikiDetail({ currentRevision: 1, title: "旧版经验", method: "旧版方法内容" })
    const wiki2 = makeWikiDetail({ id: "wiki-2", title: "冲突经验：慢动作开场", state: "stale", method: "冲突方法：把最慢的镜头放最前。" })
    const wikiGet = vi.fn((id: string, revision: number) => {
      if (id === "wiki-2") return ok(wiki2)
      if (revision === 1) return ok(oldDetail)
      return ok(detail)
    })
    const caseRevision = vi.fn(() => ok(makeCaseDetail({ rawText: "来源修订原文：先让结果出现。", revision: 2 })))
    installBridge({
      ProductList: () => ok([makeProduct()]),
      WikiList: () => ok([makeWikiListItem()]),
      WikiGet: wikiGet,
      CaseGetRevision: caseRevision,
    })
    const { wrapper } = await mountApp("/knowledge?tab=wiki")
    await vi.waitFor(() => expect(wrapper.text()).toContain("结果先行的开场"))

    await clickAria("查看创作经验：结果先行的开场")
    await vi.waitFor(() => expect(wikiGet).toHaveBeenCalledWith("wiki-1", 0))
    await vi.waitFor(() => expect(bodyText()).toContain(detail.method))
    expect(bodyText()).toContain(detail.conditions)
    expect(bodyText()).toContain(detail.transfer)
    expect(bodyText()).toContain(detail.limitations)
    expect(bodyText()).toContain("不等同于已验证效果")
    expect(bodyText()).toContain(detail.sources[0].quote)
    expect(bodyText()).toContain("冲突")

    await clickAria("查看来源案例修订：桌面折叠挑战 v2")
    await vi.waitFor(() => expect(caseRevision).toHaveBeenCalledWith("case-1", 2))
    await vi.waitFor(() => expect(bodyText()).toContain("来源修订原文：先让结果出现。"))

    await clickAria("查看经验版本 v1")
    await vi.waitFor(() => expect(wikiGet).toHaveBeenCalledWith("wiki-1", 1))
    await vi.waitFor(() => expect(bodyText()).toContain("旧版方法内容"))
    expect(bodyText()).toContain("正在查看历史版本 v1")
    await clickAria("返回当前经验版本")
    await vi.waitFor(() => expect(bodyText()).toContain("先用可见结果制造疑问，再让产品入镜回应。"))

    await clickAria("打开关联经验：冲突经验：慢动作开场")
    await vi.waitFor(() => expect(wikiGet).toHaveBeenCalledWith("wiki-2", 0))
    await vi.waitFor(() => expect(bodyText()).toContain("冲突方法：把最慢的镜头放最前。"))
  })

  it("回滚需确认并调用 WikiRollback；后端校验错误原样展示", async () => {
    const detail = makeWikiDetail()
    const rolled = makeWikiDetail({ currentRevision: 3, method: "回滚后的方法", title: "回滚后的经验" })
    const rollback = vi.fn(() => ok(rolled))
    installBridge({
      ProductList: () => ok([makeProduct()]),
      WikiList: () => ok([makeWikiListItem()]),
      WikiGet: () => ok(detail),
      WikiRollback: rollback,
    })
    await mountApp("/knowledge?tab=wiki")
    await vi.waitFor(() => expect(bodyText()).toContain("结果先行的开场"))
    await clickAria("查看创作经验：结果先行的开场")
    await vi.waitFor(() => expect(bodyText()).toContain("回滚"))

    await clickAria("回滚经验到版本 v1")
    await vi.waitFor(() => expect(bodyText()).toContain("确认回滚到版本 v1？"))
    expect(rollback).not.toHaveBeenCalled()
    await clickAria("确认回滚经验版本")
    await vi.waitFor(() => expect(rollback).toHaveBeenCalledWith("wiki-1", 1))
    await vi.waitFor(() => expect(bodyText()).toContain("回滚后的方法"))
    await vi.waitFor(() => expect(bodyText()).toContain("已回滚经验并生成新版本 v3。"))
  })

  it("回滚失败原样展示后端校验错误，不假装成功", async () => {
    installBridge({
      ProductList: () => ok([makeProduct()]),
      WikiList: () => ok([makeWikiListItem()]),
      WikiGet: () => ok(makeWikiDetail()),
      WikiRollback: () => fail("旧证据不在当前原文中，回滚未执行。", "UNVERIFIED"),
    })
    await mountApp("/knowledge?tab=wiki")
    await vi.waitFor(() => expect(bodyText()).toContain("结果先行的开场"))
    await clickAria("查看创作经验：结果先行的开场")
    await vi.waitFor(() => expect(queryByAriaLabel("回滚经验到版本 v1")).toBeTruthy())
    await clickAria("回滚经验到版本 v1")
    await clickAria("确认回滚经验版本")
    await vi.waitFor(() => expect(bodyText()).toContain("旧证据不在当前原文中，回滚未执行。"))
    expect(bodyText()).not.toContain("已回滚经验并生成新版本")
  })

  it("stale / archived 详情均可见且有显眼状态告警", async () => {
    const stale = makeWikiDetail({ id: "wiki-stale", title: "待修复经验", state: "stale" })
    const archived = makeWikiDetail({ id: "wiki-archived", title: "已归档经验", state: "archived" })
    installBridge({
      ProductList: () => ok([makeProduct()]),
      WikiList: () => ok([
        makeWikiListItem({ id: "wiki-stale", title: "待修复经验", state: "stale" }),
        makeWikiListItem({ id: "wiki-archived", title: "已归档经验", state: "archived" }),
      ]),
      WikiGet: (id: string) => ok(id === "wiki-stale" ? stale : archived),
    })
    const { wrapper } = await mountApp("/knowledge?tab=wiki")
    await vi.waitFor(() => expect(wrapper.text()).toContain("待修复经验"))
    await clickAria("查看创作经验：待修复经验")
    await vi.waitFor(() => expect(bodyText()).toContain("来源案例已变化"))
    expect(bodyText()).toContain("不会作为有效经验使用")
    await clickAria("关闭弹窗")
    await vi.waitFor(() => expect(bodyText()).not.toContain("来源案例已变化"))
    await clickAria("查看创作经验：已归档经验")
    await vi.waitFor(() => expect(bodyText()).toContain("不应作为有效经验使用"))
    expect(bodyText()).toContain("已归档")
  })
})
