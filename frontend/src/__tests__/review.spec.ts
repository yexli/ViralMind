import { describe, expect, it, vi } from "vitest"
import type { ReviewReport, ReviewRunDetail, ReviewRunSummary, ReviewScopeRequest } from "../types"
import {
  bodyText,
  clickAria,
  fail,
  installBridge,
  makeCaseListItem,
  makeProduct,
  mountApp,
  ok,
  queryByAriaLabel,
} from "./helpers/harness"

function makeReviewSummary(overrides: Partial<ReviewRunSummary> = {}): ReviewRunSummary {
  return {
    id: "review-1",
    title: "深度复盘 · 2 条案例",
    state: "running",
    total: 2,
    processed: 1,
    failed: 0,
    stale: 0,
    pending: 1,
    coveragePercent: 50,
    complete: false,
    isStale: false,
    scope: { productId: "product-1" },
    createdAt: "2026-05-06T08:00:00Z",
    updatedAt: "2026-05-06T08:00:01Z",
    ...overrides,
  }
}

function makeReviewReport(overrides: Partial<ReviewReport> = {}): ReviewReport {
  return {
    generatedAt: "2026-05-06T08:05:00Z",
    summary: "冻结快照共 2 条有效案例；已处理 2 条（覆盖率 100.0%），失败 0 条，陈旧 0 条。",
    total: 2,
    processed: 2,
    failed: 0,
    stale: 0,
    coveragePercent: 100,
    categoryFrequency: [{ key: "pain_contrast", label: "痛点与反差", count: 2, share: 100 }],
    unclassifiedCount: 1,
    creativeTags: [{ key: "result-first", label: "结果先行", count: 1, share: 50 }],
    topHooks: [{ caseId: "case-1", caseTitle: "桌面折叠挑战", text: "先让结果出现，再揭晓产品。" }],
    topStructures: [{ caseId: "case-1", caseTitle: "桌面折叠挑战", text: "结果先行 → 动作演示 → 定格收尾" }],
    gaps: [{ key: "immersive_quality", label: "沉浸与质感", count: 0, share: 0 }],
    failures: [{ caseId: "case-2", title: "失败案例", state: "failed", error: "模型超时" }],
    notes: ["本次覆盖来自冻结快照。"],
    modelSynthesis: {
      status: "completed",
      summary: "模型综合：生活场景是最常见的结构线索。",
      keyFindings: ["模型发现：生活场景出现 2 次。", "模型发现：仍有 1 条未分类。"],
      recommendations: ["模型建议：优先补充未分类案例的依据。"],
      model: "fake · review-test",
      templateVersion: "review-synthesis-v1",
      generatedAt: "2026-05-06T08:05:00Z",
      limitations: "模型综合仅基于冻结聚合。",
    },
    ...overrides,
  }
}

function makeReviewDetail(overrides: Partial<ReviewRunDetail> = {}): ReviewRunDetail {
  return {
    summary: makeReviewSummary(),
    items: [],
    ...overrides,
  }
}

async function openReviewCenter(): Promise<Awaited<ReturnType<typeof mountApp>>> {
  const result = await mountApp("/knowledge")
  await vi.waitFor(() => expect(result.wrapper.text()).toContain("创意知识库"))
  await clickAria("深度复盘")
  await vi.waitFor(() => expect(bodyText()).toContain("选择复盘范围"))
  return result
}

describe("P5 深度复盘", () => {
  it("范围预览（产品/产品标签/创意标签/标题）→ 确认 ReviewStart → 约 1.2s 轮询 ReviewGet → report 展示", async () => {
    const sampleCase = makeCaseListItem({
      id: "case-1",
      title: "桌面折叠挑战",
      tags: [{ id: "ct-1", name: "折叠", source: "manual" }],
    })
    const previewCall = vi.fn((_scope: ReviewScopeRequest) => ok({
      total: 2,
      samples: [
        { caseId: "case-1", caseRevision: 2, title: "桌面折叠挑战", productName: "测试产品" },
        { caseId: "case-2", caseRevision: 1, title: "第二条样本", productName: "测试产品" },
      ],
      scope: {},
    }))
    const running = makeReviewDetail({ summary: makeReviewSummary({ state: "running" }) })
    const completed = makeReviewDetail({
      summary: makeReviewSummary({ state: "completed", processed: 2, pending: 0, coveragePercent: 100, complete: true }),
      report: makeReviewReport(),
    })
    const reviewStart = vi.fn((_scope: ReviewScopeRequest) => ok(running))
    const reviewGet = vi.fn(() => ok(completed))
    const reviewList = vi.fn(() => ok([]))
    installBridge({
      ProductList: () => ok([makeProduct()]),
      CaseList: () => ok([sampleCase]),
      ReviewPreview: previewCall,
      ReviewStart: reviewStart,
      ReviewList: reviewList,
      ReviewGet: reviewGet,
    })
    const { wrapper } = await openReviewCenter()
    await vi.waitFor(() => expect(document.querySelectorAll("#review-product option").length).toBeGreaterThan(1))
    await vi.waitFor(() => expect(document.querySelector('[aria-label="产品标签：户外"]')).toBeTruthy())
    await vi.waitFor(() => expect(document.querySelector('[aria-label="创意标签：折叠"]')).toBeTruthy())

    const productSelect = document.getElementById("review-product") as HTMLSelectElement
    productSelect.value = "product-1"
    productSelect.dispatchEvent(new Event("change", { bubbles: true }))
    const titleInput = document.getElementById("review-title") as HTMLInputElement
    titleInput.value = "季度复盘"
    titleInput.dispatchEvent(new Event("input", { bubbles: true }))
    await clickAria("产品标签：户外")
    await clickAria("创意标签：折叠")
    await clickAria("预览复盘范围")
    await vi.waitFor(() => expect(previewCall).toHaveBeenCalledTimes(1))
    expect(previewCall.mock.calls[0][0]).toEqual({ productId: "product-1", productTags: ["户外"], caseTags: ["折叠"], title: "季度复盘" })
    await vi.waitFor(() => expect(bodyText()).toContain("冻结总样本 2 条"))
    expect(bodyText()).toContain("桌面折叠挑战")
    expect(bodyText()).toContain("第二条样本")
    expect(bodyText()).toContain("只读预览")
    expect(reviewStart).not.toHaveBeenCalled()

    await clickAria("开始深度复盘")
    await vi.waitFor(() => expect(reviewStart).toHaveBeenCalledTimes(1))
    expect(reviewStart.mock.calls[0][0]).toEqual({ productId: "product-1", productTags: ["户外"], caseTags: ["折叠"], title: "季度复盘" })
    await vi.waitFor(() => expect(bodyText()).toContain("运行中"))
    expect(queryByAriaLabel("暂停复盘")).toBeTruthy()
    expect(queryByAriaLabel("取消复盘")).toBeTruthy()
    expect(queryByAriaLabel("继续复盘")).toBeNull()
    expect(bodyText()).not.toContain("复盘报告")
    expect(bodyText()).toContain("报告尚未生成")

    await vi.waitFor(() => expect(reviewGet).toHaveBeenCalledWith("review-1"), { timeout: 3000 })
    await vi.waitFor(() => expect(bodyText()).toContain("复盘报告"))
    expect(bodyText()).toContain("冻结快照共 2 条有效案例")
    expect(bodyText()).toContain("痛点与反差")
    expect(bodyText()).toContain("结果先行")
    expect(bodyText()).toContain("先让结果出现，再揭晓产品。")
    expect(bodyText()).toContain("结果先行 → 动作演示 → 定格收尾")
    expect(bodyText()).toContain("沉浸与质感")
    expect(bodyText()).toContain("模型超时")
    expect(bodyText()).toContain("本次覆盖来自冻结快照。")
    expect(bodyText()).toContain("模型综合复盘")
    expect(bodyText()).toContain("模型综合：生活场景是最常见的结构线索。")
    expect(bodyText()).toContain("模型发现：生活场景出现 2 次。")
    expect(bodyText()).toContain("模型建议：优先补充未分类案例的依据。")
    expect(bodyText()).toContain("fake · review-test")
    expect(bodyText()).toContain("模型综合仅基于冻结聚合。")
    expect(bodyText()).toContain("未分类 1")
    expect(bodyText()).toContain("后端 complete=true")
    expect(queryByAriaLabel("暂停复盘")).toBeNull()
    expect(queryByAriaLabel("继续复盘")).toBeNull()
    expect(queryByAriaLabel("取消复盘")).toBeNull()
    expect(queryByAriaLabel("重试失败项")).toBeNull()
    expect(wrapper.text()).toContain("创意知识库")
  })

  it("running 显示暂停/取消；暂停→继续→取消 均调用 API 并按新状态更新按钮", async () => {
    let state = "running"
    const currentDetail = (): ReviewRunDetail =>
      makeReviewDetail({
        summary: makeReviewSummary({
          state,
          processed: 1,
          pending: state === "running" || state === "paused" ? 1 : 0,
          coveragePercent: 50,
          complete: false,
        }),
      })
    const reviewGet = vi.fn(() => ok(currentDetail()))
    const pause = vi.fn(() => { state = "paused"; return ok(null) })
    const resume = vi.fn(() => { state = "running"; return ok(null) })
    const cancel = vi.fn(() => { state = "cancelled"; return ok(null) })
    installBridge({
      ProductList: () => ok([makeProduct()]),
      ReviewList: () => ok([currentDetail().summary]),
      ReviewGet: reviewGet,
      ReviewPause: pause,
      ReviewResume: resume,
      ReviewCancel: cancel,
    })
    await openReviewCenter()
    await clickAria("复盘记录")
    await vi.waitFor(() => expect(queryByAriaLabel("查看复盘：深度复盘 · 2 条案例")).toBeTruthy())
    await clickAria("查看复盘：深度复盘 · 2 条案例")
    await vi.waitFor(() => expect(reviewGet).toHaveBeenCalledWith("review-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("运行中"))
    expect(queryByAriaLabel("暂停复盘")).toBeTruthy()
    expect(queryByAriaLabel("取消复盘")).toBeTruthy()
    expect(queryByAriaLabel("继续复盘")).toBeNull()

    await clickAria("暂停复盘")
    await vi.waitFor(() => expect(pause).toHaveBeenCalledWith("review-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("已暂停"))
    expect(queryByAriaLabel("继续复盘")).toBeTruthy()
    expect(queryByAriaLabel("暂停复盘")).toBeNull()
    expect(queryByAriaLabel("取消复盘")).toBeTruthy()

    await clickAria("继续复盘")
    await vi.waitFor(() => expect(resume).toHaveBeenCalledWith("review-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("运行中"))
    expect(queryByAriaLabel("暂停复盘")).toBeTruthy()

    await clickAria("取消复盘")
    await vi.waitFor(() => expect(cancel).toHaveBeenCalledWith("review-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("已取消"))
    expect(queryByAriaLabel("暂停复盘")).toBeNull()
    expect(queryByAriaLabel("继续复盘")).toBeNull()
    expect(queryByAriaLabel("取消复盘")).toBeNull()
    expect(queryByAriaLabel("重试失败项")).toBeNull()
  })

  it("partial 且有失败项才显示重试失败项；ReviewRetryFailed 返回的 detail 被采用", async () => {
    const partial = makeReviewDetail({
      summary: makeReviewSummary({ state: "partial", processed: 1, failed: 1, pending: 0, coveragePercent: 50, complete: false }),
      items: [{ ordinal: 2, caseId: "case-2", caseRevision: 1, title: "失败案例", state: "failed", error: "模型超时" }],
    })
    const retried = makeReviewDetail({ summary: makeReviewSummary({ state: "running", failed: 0, pending: 1 }) })
    const retry = vi.fn(() => ok(retried))
    installBridge({
      ProductList: () => ok([makeProduct()]),
      ReviewList: () => ok([partial.summary]),
      ReviewGet: () => ok(partial),
      ReviewRetryFailed: retry,
    })
    await openReviewCenter()
    await clickAria("复盘记录")
    await vi.waitFor(() => expect(queryByAriaLabel("查看复盘：深度复盘 · 2 条案例")).toBeTruthy())
    await clickAria("查看复盘：深度复盘 · 2 条案例")
    await vi.waitFor(() => expect(bodyText()).toContain("部分完成"))
    expect(queryByAriaLabel("重试失败项")).toBeTruthy()
    expect(queryByAriaLabel("暂停复盘")).toBeNull()
    expect(queryByAriaLabel("继续复盘")).toBeNull()
    expect(queryByAriaLabel("取消复盘")).toBeNull()
    expect(bodyText()).toContain("模型超时")

    await clickAria("重试失败项")
    await vi.waitFor(() => expect(retry).toHaveBeenCalledWith("review-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("运行中"))
    expect(queryByAriaLabel("暂停复盘")).toBeTruthy()
    expect(queryByAriaLabel("重试失败项")).toBeNull()
  })

  it("isStale / complete=false 不标完整，staleAt 显眼提示；列表同样显示未完整与已过期", async () => {
    const staleSummary = makeReviewSummary({
      state: "completed",
      processed: 2,
      pending: 0,
      coveragePercent: 100,
      complete: false,
      isStale: true,
      staleAt: "2026-05-07T08:00:00Z",
    })
    const staleDetail = makeReviewDetail({
      summary: staleSummary,
      report: makeReviewReport(),
    })
    installBridge({
      ProductList: () => ok([makeProduct()]),
      ReviewList: () => ok([staleSummary]),
      ReviewGet: () => ok(staleDetail),
    })
    await openReviewCenter()
    await clickAria("复盘记录")
    await vi.waitFor(() => expect(bodyText()).toContain("已过期"))
    expect(bodyText()).toContain("未完整")
    await clickAria("查看复盘：深度复盘 · 2 条案例")
    await vi.waitFor(() => expect(bodyText()).toContain("结果已过期（isStale=true）"))
    expect(bodyText()).toContain("2026-05-07T08:00:00Z")
    expect(bodyText()).toContain("后端 complete=false：未标为完整")
    expect(document.querySelector(".review-summary")?.textContent).toContain("未完整")
    expect(document.querySelector(".review-summary")?.textContent).not.toContain("完整（")
    expect(queryByAriaLabel("暂停复盘")).toBeNull()
  })

  it("ReviewGet 失败显示真实错误，重试按钮会重新请求详情", async () => {
    const summary = makeReviewSummary({ state: "running" })
    const get = vi
      .fn()
      .mockReturnValueOnce(fail("复盘任务不存在。", "NOT_FOUND"))
      .mockReturnValue(ok(makeReviewDetail({ summary })))
    installBridge({ ProductList: () => ok([makeProduct()]), ReviewList: () => ok([summary]), ReviewGet: get })
    await openReviewCenter()
    await clickAria("复盘记录")
    await vi.waitFor(() => expect(queryByAriaLabel("查看复盘：深度复盘 · 2 条案例")).toBeTruthy())
    await clickAria("查看复盘：深度复盘 · 2 条案例")
    await vi.waitFor(() => expect(bodyText()).toContain("复盘任务不存在。"))
    expect(queryByAriaLabel("重试读取复盘详情")).toBeTruthy()
    await clickAria("重试读取复盘详情")
    await vi.waitFor(() => expect(get).toHaveBeenCalledTimes(2))
    await vi.waitFor(() => expect(bodyText()).toContain("运行中"))
  })

  it("ReviewPreview 的后端错误原样展示，不创建 ReviewStart", async () => {
    const preview = vi.fn(() => fail("当前范围内没有可复盘的有效案例。", "INVALID_INPUT"))
    const start = vi.fn(() => ok(makeReviewDetail()))
    installBridge({ ProductList: () => ok([]), ReviewList: () => ok([]), ReviewPreview: preview, ReviewStart: start })
    await openReviewCenter()
    await clickAria("预览复盘范围")
    await vi.waitFor(() => expect(preview).toHaveBeenCalledWith({}))
    await vi.waitFor(() => expect(bodyText()).toContain("当前范围内没有可复盘的有效案例。"))
    expect(start).not.toHaveBeenCalled()
    expect(bodyText()).not.toContain("冻结总样本")
  })
})