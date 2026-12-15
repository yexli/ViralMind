import { describe, expect, it, vi } from "vitest"
import {
  bodyText,
  byId,
  clickAria,
  installBridge,
  makeAnalysisView,
  makeCaseDetail,
  makeCaseListItem,
  makeProduct,
  mountApp,
  queryByAriaLabel,
  ok,
  setField,
  fail,
} from "./helpers/harness"

describe("P4.1 原始案例：列表、详情、分析与版本", () => {
  it("列表 → 详情 → 有效分析结构与证据 → 明确强制重新分析", async () => {
    const detail = makeCaseDetail()
    const analysis = makeAnalysisView()
    const get = vi.fn(() => ok(detail))
    const analysisGet = vi.fn(() => ok(analysis))
    const analyzeStart = vi.fn(() => ok({ jobId: "job-analyze-1", caseId: "case-1" }))
    installBridge({
      ProductList: () => ok([makeProduct()]),
      CaseList: () => ok([makeCaseListItem()]),
      CaseGet: get,
      CaseAnalysisGet: analysisGet,
      CaseAnalyzeStart: analyzeStart,
    })
    const { wrapper } = await mountApp("/knowledge")

    await vi.waitFor(() => expect(wrapper.text()).toContain("桌面折叠挑战"))
    expect(wrapper.text()).toContain("修订 v2")
    expect(wrapper.text()).toContain("待分析")
    expect(wrapper.text()).toContain("已分析")
    expect(wrapper.text()).toContain("手动")
    expect(wrapper.text()).toContain("AI 分析")
    expect(wrapper.text()).toContain("先让杯子稳稳落在桌面")

    await clickAria("查看案例：桌面折叠挑战")
    await vi.waitFor(() => expect(get).toHaveBeenCalledWith("case-1"))
    await vi.waitFor(() => expect(bodyText()).toContain(detail.rawText))
    await vi.waitFor(() => expect(bodyText()).toContain(analysis.structured.summary))

    expect(analysisGet).toHaveBeenCalledWith("case-1")
    expect(bodyText()).toContain("逐条证据原文")
    expect(bodyText()).toContain(analysis.structured.evidence[0].quote)
    expect(bodyText()).toContain("痛点与反差")
    expect(bodyText()).toContain("故事与反转")
    expect(bodyText()).toContain(analysis.structured.shots[1])
    expect(bodyText()).toContain(analysis.structured.limitations)
    expect(bodyText()).toContain("版本历史")
    expect(bodyText()).toContain("https://example.com/videos/1")
    expect(bodyText()).toContain("来自收藏夹")

    await clickAria("重新分析案例")
    await vi.waitFor(() => expect(analyzeStart).toHaveBeenCalledWith("case-1", true))
    await vi.waitFor(() => expect(bodyText()).toContain("job-analyze-1"))
    expect(bodyText()).toContain("异步")
  })

  it("无有效分析时明确待分析，不伪造内容；开始分析走 force=false", async () => {
    const detail = makeCaseDetail({ analysisStatus: "pending" })
    const analysisGet = vi.fn(() => fail("尚无有效分析。", "NOT_FOUND"))
    const analyzeStart = vi.fn(() => ok({ jobId: "job-pending-1", caseId: "case-1" }))
    installBridge({
      ProductList: () => ok([makeProduct()]),
      CaseList: () => ok([makeCaseListItem({ analysisStatus: "pending" })]),
      CaseGet: () => ok(detail),
      CaseAnalysisGet: analysisGet,
      CaseAnalyzeStart: analyzeStart,
    })
    const { wrapper } = await mountApp("/knowledge")

    await vi.waitFor(() => expect(wrapper.text()).toContain("待分析"))
    await clickAria("查看案例：桌面折叠挑战")
    await vi.waitFor(() => expect(analysisGet).toHaveBeenCalledWith("case-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("暂无有效分析"))
    expect(bodyText()).toContain("待分析")
    expect(bodyText()).not.toContain("逐条证据原文")
    expect(bodyText()).not.toContain("用结果先行的方式展示折叠的便携性。")

    await clickAria("开始分析案例")
    await vi.waitFor(() => expect(analyzeStart).toHaveBeenCalledWith("case-1", false))
    await vi.waitFor(() => expect(bodyText()).toContain("job-pending-1"))
  })

  it("编辑案例经 CaseSave 保存并回显新标题与版本", async () => {
    let current = makeCaseDetail()
    const save = vi.fn((input: { id: string; title: string; rawText: string; productId: string; sourceUrl: string; note: string; tags: string[]; confirmDuplicate: boolean }) => {
      current = {
        ...current,
        title: input.title,
        rawText: input.rawText,
        sourceUrl: input.sourceUrl,
        note: input.note,
        revision: 3,
        revisionCount: 3,
        analysisStatus: "stale",
      }
      return ok(current)
    })
    installBridge({
      ProductList: () => ok([makeProduct()]),
      CaseList: () => ok([makeCaseListItem()]),
      CaseGet: () => ok(current),
      CaseAnalysisGet: () => fail("尚无有效分析。", "NOT_FOUND"),
      CaseSave: save,
    })
    const { wrapper } = await mountApp("/knowledge")
    await vi.waitFor(() => expect(wrapper.text()).toContain("桌面折叠挑战"))
    await clickAria("查看案例：桌面折叠挑战")
    await vi.waitFor(() => expect(queryByAriaLabel("编辑案例")).toBeTruthy())

    await clickAria("编辑案例")
    await vi.waitFor(() => expect(byId<HTMLInputElement>("case-title")).toBeTruthy())
    expect(byId<HTMLInputElement>("case-title").value).toBe("桌面折叠挑战")
    expect(byId<HTMLTextAreaElement>("case-raw-text").value).toBe(current.rawText)
    setField(byId<HTMLInputElement>("case-title"), "编辑后的标题")

    await clickAria("保存案例")
    await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(1))
    const input = save.mock.calls[0][0]
    expect(input).toEqual(expect.objectContaining({
      id: "case-1",
      productId: "product-1",
      title: "编辑后的标题",
      rawText: current.rawText,
      sourceUrl: "https://example.com/videos/1",
      note: "来自收藏夹",
      confirmDuplicate: false,
    }))
    expect(input.tags).toEqual(["折叠", "开箱"])
    await vi.waitFor(() => expect(bodyText()).toContain("编辑后的标题"))
    await vi.waitFor(() => expect(bodyText()).toContain("待更新"))
  })

  it("查看历史版本后确认恢复 CaseRestore，生成新的修订", async () => {
    let current = makeCaseDetail()
    const oldText = "这是第一版原文，只有一句话。"
    const oldDetail = makeCaseDetail({
      revision: 1,
      title: "旧版桌面挑战",
      rawText: oldText,
      analysisStatus: "pending",
      revisionCount: 1,
    })
    const restore = vi.fn(() => {
      current = makeCaseDetail({
        revision: 4,
        revisionCount: 4,
        title: "旧版桌面挑战",
        rawText: oldText,
        analysisStatus: "pending",
      })
      return ok(current)
    })
    installBridge({
      ProductList: () => ok([makeProduct()]),
      CaseList: () => ok([makeCaseListItem()]),
      CaseGet: () => ok(current),
      CaseGetRevision: vi.fn(() => ok(oldDetail)),
      CaseAnalysisGet: () => fail("尚无有效分析。", "NOT_FOUND"),
      CaseRestore: restore,
    })
    const { wrapper } = await mountApp("/knowledge")
    await vi.waitFor(() => expect(wrapper.text()).toContain("桌面折叠挑战"))
    await clickAria("查看案例：桌面折叠挑战")
    await vi.waitFor(() => expect(bodyText()).toContain("版本历史"))

    await clickAria("查看历史版本 v1")
    await vi.waitFor(() => expect(bodyText()).toContain(oldText))
    await clickAria("恢复此历史版本")
    await vi.waitFor(() => expect(bodyText()).toContain("确认恢复版本 v1"))
    await clickAria("确认恢复历史版本")
    await vi.waitFor(() => expect(restore).toHaveBeenCalledWith("case-1", 1))
    await vi.waitFor(() => expect(bodyText()).toContain("修订 v4"))
  })

  it("删除需二次确认，CaseDelete(id, true) 成功后关闭详情并刷新列表为空态", async () => {
    let list = [makeCaseListItem()]
    const del = vi.fn(() => {
      list = []
      return ok(null)
    })
    installBridge({
      ProductList: () => ok([makeProduct()]),
      CaseList: () => ok(list),
      CaseGet: () => ok(makeCaseDetail()),
      CaseAnalysisGet: () => fail("尚无有效分析。", "NOT_FOUND"),
      CaseDelete: del,
    })
    const { wrapper } = await mountApp("/knowledge")
    await vi.waitFor(() => expect(wrapper.text()).toContain("桌面折叠挑战"))
    await clickAria("查看案例：桌面折叠挑战")
    await vi.waitFor(() => expect(queryByAriaLabel("删除案例")).toBeTruthy())

    await clickAria("删除案例")
    await vi.waitFor(() => expect(bodyText()).toContain("确认删除这个案例？"))
    expect(del).not.toHaveBeenCalled()
    await clickAria("确认删除案例")
    await vi.waitFor(() => expect(del).toHaveBeenCalledWith("case-1", true))
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有原始案例"))
  })
})
