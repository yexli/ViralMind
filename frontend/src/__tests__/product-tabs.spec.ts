import { describe, expect, it, vi } from "vitest"
import {
  bodyText,
  clickAria,
  installBridge,
  makeCaseDetail,
  makeCaseListItem,
  makeCreative,
  makeDetail,
  makeProduct,
  makeWikiDetail,
  makeWikiListItem,
  mountApp,
  ok,
} from "./helpers/harness"

function installProductTabs(overrides: Record<string, unknown> = {}) {
  installBridge({
    ProductList: () => ok([makeProduct()]),
    ProductGet: () => ok(makeProduct({ caseCount: 1, experienceCount: 1, creativeCount: 1 })),
    ...overrides,
  })
}

describe("P4.3 产品详情 · 历史提示词 / 相关经验 / 创作记录", () => {
  it("历史提示词 tab 用 CaseList(productId)，点击真实案例跳知识库并打开案例详情", async () => {
    const caseList = vi.fn(() => ok([makeCaseListItem()]))
    const caseGet = vi.fn(() => ok(makeCaseDetail()))
    installProductTabs({ CaseList: caseList, CaseGet: caseGet })
    const { wrapper, router } = await mountApp("/products/product-1")
    await vi.waitFor(() => expect(wrapper.text()).toContain("产品概览"))
    expect(document.getElementById("detail-tab-cases")?.textContent).toContain("1")

    await clickAria("历史提示词")
    await vi.waitFor(() => expect(caseList).toHaveBeenCalledWith(expect.objectContaining({ productId: "product-1", limit: 100, offset: 0 })))
    await vi.waitFor(() => expect(wrapper.text()).toContain("桌面折叠挑战"))
    expect(wrapper.text()).toContain("修订 v2")

    await clickAria("打开案例：桌面折叠挑战")
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe("/knowledge"))
    expect(router.currentRoute.value.query.case).toBe("case-1")
    expect(router.currentRoute.value.query.tab).toBe("cases")
    await vi.waitFor(() => expect(caseGet).toHaveBeenCalledWith("case-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("案例详情"))
  })

  it("相关经验 tab 用 WikiList(productId)，点击真实经验跳知识库并打开经验详情", async () => {
    const wikiList = vi.fn(() => ok([makeWikiListItem()]))
    const wikiGet = vi.fn(() => ok(makeWikiDetail()))
    installProductTabs({ WikiList: wikiList, WikiGet: wikiGet })
    const { wrapper, router } = await mountApp("/products/product-1")
    await vi.waitFor(() => expect(wrapper.text()).toContain("产品概览"))

    await clickAria("相关经验")
    await vi.waitFor(() => expect(wikiList).toHaveBeenCalledWith(expect.objectContaining({ productId: "product-1", limit: 100, offset: 0 })))
    await vi.waitFor(() => expect(wrapper.text()).toContain("结果先行的开场"))
    expect(wrapper.text()).toContain("有效")

    await clickAria("打开创作经验：结果先行的开场")
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe("/knowledge"))
    expect(router.currentRoute.value.query.wiki).toBe("wiki-1")
    expect(router.currentRoute.value.query.tab).toBe("wiki")
    await vi.waitFor(() => expect(wikiGet).toHaveBeenCalledWith("wiki-1", 0))
    await vi.waitFor(() => expect(bodyText()).toContain("创作经验详情"))
  })

  it("创作记录 tab 用 StudioCreativeVersions(productId)，点击打开对应会话并进入工作台", async () => {
    const creative = makeCreative()
    const detail = makeDetail()
    const versions = vi.fn(() => ok([creative]))
    const detailFn = vi.fn(() => ok(detail))
    installProductTabs({ StudioCreativeVersions: versions, StudioSession: detailFn })
    const { wrapper, router } = await mountApp("/products/product-1")
    await vi.waitFor(() => expect(wrapper.text()).toContain("产品概览"))

    await clickAria("创作记录")
    await vi.waitFor(() => expect(versions).toHaveBeenCalledWith(expect.objectContaining({ productId: "product-1" })))
    await vi.waitFor(() => expect(wrapper.text()).toContain("先让结果出现"))
    expect(wrapper.text()).toContain("V1")

    await clickAria("打开创作记录：先让结果出现")
    await vi.waitFor(() => expect(detailFn).toHaveBeenCalledWith("session-1"))
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe("/"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("先让结果出现"))
  })

  it("三个 tab 空列表时显示真实空态，不再出现尚未接入口径", async () => {
    installProductTabs({ CaseList: () => ok([]), WikiList: () => ok([]), StudioCreativeVersions: () => ok([]) })
    const { wrapper } = await mountApp("/products/product-1")
    await vi.waitFor(() => expect(wrapper.text()).toContain("产品概览"))
    expect(wrapper.text()).not.toContain("尚未接入")

    await clickAria("历史提示词")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有历史提示词"))
    await clickAria("相关经验")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有相关创作经验"))
    await clickAria("创作记录")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有创作记录"))
    expect(wrapper.text()).not.toContain("尚未接入")
  })
})
