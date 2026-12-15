import { describe, expect, it, vi } from "vitest"
import type { CompareReport, CreativeVersionView, PinInput, SessionDetail, SessionPinView } from "../types"
import { useStudioStore } from "../stores/studio"
import {
  TEST_ANALYSIS_CATEGORIES,
  TEST_ITERATION_DIRECTIONS,
  bodyText,
  byId,
  clickAria,
  fail,
  findByAriaLabel,
  installBridge,
  makeCreative,
  makeCreativeProfile,
  makeDetail,
  makeOutline,
  makeProduct,
  makeSession,
  makeTurn,
  mountApp,
  ok,
  queryByAriaLabel,
  setField,
  settle,
} from "./helpers/harness"

const SESSION_TITLE = "桌面折叠创意"

function detailWithCreative(creative = makeCreative()): SessionDetail {
  const turn = makeTurn({ id: "turn-1", sessionId: "session-1", creatives: [creative], references: [] })
  return makeDetail({ session: makeSession({ title: SESSION_TITLE }), turns: [turn], pins: [] })
}

async function openSession(detail: SessionDetail, extra: Record<string, unknown> = {}) {
  installBridge({
    ProductList: () => ok([makeProduct()]),
    ProductGet: () => ok(makeProduct()),
    StudioSessions: () => ok([detail.session]),
    StudioSession: () => ok(detail),
    ...extra,
  })
  const result = await mountApp("/")
  await vi.waitFor(() => expect(result.wrapper.text()).toContain(SESSION_TITLE))
  await clickAria("打开会话：" + SESSION_TITLE)
  await vi.waitFor(() => expect(bodyText()).toContain("先让结果出现"))
  return result
}

describe("P4.3 工作台右栏：ProfileGet 与指定参考", () => {
  it("右栏用真实 ProfileGet 显示覆盖分母、六类柱与未分类/待分析/失败", async () => {
    const zero = makeCreativeProfile()
    const axes = zero.axes.map((axis, index) => {
      if (index === 0) return { ...axis, count: 3, share: 50, isGap: false }
      if (index === 1) return { ...axis, count: 2, share: 33.3, isGap: false }
      if (index === 2) return { ...axis, count: 1, share: 16.7, isGap: false }
      return axis
    })
    const profile = makeCreativeProfile({
      totalCases: 10,
      analyzedCases: 6,
      pendingCases: 2,
      failedCases: 2,
      unclassifiedCases: 1,
      coveragePercent: 60,
      scaleMax: 3,
      axes,
      gaps: axes.filter((axis) => axis.isGap),
    })
    const profileGet = vi.fn(() => ok(profile))
    installBridge({ ProductList: () => ok([makeProduct()]), ProfileGet: profileGet })
    const { wrapper } = await mountApp("/?product=product-1")
    await vi.waitFor(() => expect(profileGet).toHaveBeenCalledWith("product-1"))
    const rail = () => wrapper.find(".desk-rail").text()
    await vi.waitFor(() => expect(rail()).toContain("已分析 6 / 10"))
    expect(rail()).toContain("覆盖分母：全部案例 10 条")
    expect(rail()).toContain("未分类 1")
    expect(rail()).toContain("待分析 2")
    expect(rail()).toContain("失败 2")
    for (const category of TEST_ANALYSIS_CATEGORIES) expect(rail()).toContain(category.label)
    expect(rail()).toContain("3 条 · 50%")
    expect(rail()).toContain("2 条 · 33.3%")
    expect(rail()).not.toContain("暂无有效分析")
  })

  it("ProfileGet total=0 时如实显示 0/0 空态，不造数字", async () => {
    const profileGet = vi.fn(() => ok(makeCreativeProfile()))
    installBridge({ ProductList: () => ok([makeProduct()]), ProfileGet: profileGet })
    const { wrapper } = await mountApp("/?product=product-1")
    await vi.waitFor(() => expect(profileGet).toHaveBeenCalledWith("product-1"))
    const rail = () => wrapper.find(".desk-rail").text()
    await vi.waitFor(() => expect(rail()).toContain("覆盖 0 / 0"))
    expect(rail()).toContain("暂无有效分析")
    expect(rail()).toContain("还没有案例")
    expect(rail()).not.toContain("50%")
  })

  it("ProfileGet 失败显示真实错误，可重试恢复", async () => {
    const profileGet = vi
      .fn()
      .mockReturnValueOnce(fail("画像读取失败，请稍后重试。", "INTERNAL"))
      .mockReturnValue(ok(makeCreativeProfile({ totalCases: 1, analyzedCases: 1, coveragePercent: 100, scaleMax: 1 })))
    installBridge({ ProductList: () => ok([makeProduct()]), ProfileGet: profileGet })
    const { wrapper } = await mountApp("/?product=product-1")
    await vi.waitFor(() => expect(wrapper.find(".desk-rail").text()).toContain("画像读取失败，请稍后重试。"))
    await clickAria("重试读取创意画像")
    await vi.waitFor(() => expect(wrapper.find(".desk-rail").text()).toContain("已分析 1 / 1"))
  })

  it("指定参考：选案例 + ready Wiki → StudioSetPins 整体替换；移除时提交完整剩余列表", async () => {
    const detail = detailWithCreative()
    const caseList = vi.fn(() => ok([makeCaseListItemForPin()]))
    const wikiList = vi.fn(() => ok([makeWikiForPin()]))
    const toView = (pins: PinInput[]): SessionPinView[] =>
      pins.map((pin) =>
        pin.sourceKind === "case"
          ? { sourceKind: "case", sourceId: pin.sourceId, revision: 2, title: "桌面折叠挑战" }
          : { sourceKind: "wiki", sourceId: pin.sourceId, revision: 2, title: "结果先行的开场" },
      )
    const setPins = vi.fn((_sid: string, pins: PinInput[]) => ok(toView(pins)))
    const { wrapper } = await openSession(detail, {
      CaseList: caseList,
      WikiList: wikiList,
      StudioSetPins: setPins,
    })
    const rail = () => wrapper.find(".desk-rail").text()
    await vi.waitFor(() => expect(rail()).toContain("指定参考"))
    expect(rail()).toContain("还没有指定参考")

    await clickAria("添加指定参考")
    await vi.waitFor(() => expect(queryByAriaLabel("选择案例：桌面折叠挑战")).toBeTruthy())
    expect(caseList).toHaveBeenCalledWith(expect.objectContaining({ productId: "product-1" }))
    expect(wikiList).toHaveBeenCalledWith(expect.objectContaining({ productId: "product-1", state: "ready" }))
    await clickAria("选择案例：桌面折叠挑战")
    await clickAria("指定创作经验参考")
    await vi.waitFor(() => expect(queryByAriaLabel("选择创作经验：结果先行的开场")).toBeTruthy())
    await clickAria("选择创作经验：结果先行的开场")
    await clickAria("保存指定参考")
    await vi.waitFor(() => expect(setPins).toHaveBeenCalledTimes(1))
    expect(setPins.mock.calls[0][0]).toBe("session-1")
    expect(setPins.mock.calls[0][1]).toEqual([
      { sourceKind: "case", sourceId: "case-1" },
      { sourceKind: "wiki", sourceId: "wiki-1" },
    ])
    await vi.waitFor(() => expect(rail()).toContain("桌面折叠挑战"))
    expect(rail()).toContain("结果先行的开场")
    expect(rail()).toContain("manual")
    expect(queryByAriaLabel("保存指定参考")).toBeNull()

    await clickAria("移除指定参考：桌面折叠挑战")
    await vi.waitFor(() => expect(setPins).toHaveBeenCalledTimes(2))
    expect(setPins.mock.calls[1][1]).toEqual([{ sourceKind: "wiki", sourceId: "wiki-1" }])
    await vi.waitFor(() => expect(rail()).not.toContain("桌面折叠挑战"))
    expect(rail()).toContain("结果先行的开场")
  })

  it("StudioSetPins 的后端校验错误原样显示在指定参考区", async () => {
    const detail = detailWithCreative()
    installBridge({
      ProductList: () => ok([makeProduct()]),
      ProductGet: () => ok(makeProduct()),
      StudioSessions: () => ok([detail.session]),
      StudioSession: () => ok(detail),
      CaseList: () => ok([makeCaseListItemForPin()]),
      WikiList: () => ok([]),
      StudioSetPins: () => fail("指定案例不存在、已删除或没有当前版本。", "CONFLICT"),
    })
    const { wrapper } = await mountApp("/")
    await vi.waitFor(() => expect(wrapper.text()).toContain(SESSION_TITLE))
    await clickAria("打开会话：" + SESSION_TITLE)
    await vi.waitFor(() => expect(bodyText()).toContain("先让结果出现"))
    await clickAria("添加指定参考")
    await vi.waitFor(() => expect(queryByAriaLabel("选择案例：桌面折叠挑战")).toBeTruthy())
    await clickAria("选择案例：桌面折叠挑战")
    await clickAria("保存指定参考")
    await vi.waitFor(() => expect(bodyText()).toContain("指定案例不存在、已删除或没有当前版本。"))
    expect(queryByAriaLabel("保存指定参考")).toBeTruthy()
  })

  it("切换到另一产品的无会话上下文后，旧 pins 状态被清空", async () => {
    const detail = detailWithCreative()
    detail.pins = [{ sourceKind: "case", sourceId: "case-1", revision: 2, title: "桌面折叠挑战" }]
    const second = makeProduct({ id: "product-2", name: "桌面风扇" })
    const { wrapper } = await openSession(detail, { ProductList: () => ok([makeProduct(), second]) })
    await vi.waitFor(() => expect(wrapper.find(".desk-rail").text()).toContain("桌面折叠挑战"))
    await clickAria("当前产品：测试产品，点击切换")
    await vi.waitFor(() => expect(bodyText()).toContain("选择产品"))
    await clickAria("选择产品 桌面风扇")
    await vi.waitFor(() => expect(wrapper.find(".desk-rail").text()).toContain("桌面风扇"))
    expect(wrapper.find(".desk-rail").text()).toContain("发送首轮消息后，可为该会话指定参考。")
    expect(wrapper.find(".desk-rail").text()).not.toContain("桌面折叠挑战")
    expect(useStudioStore().pins).toEqual([])
    expect(bodyText()).not.toContain("桌面折叠挑战")
  })
})

describe("P4.3 创意版本：继续优化 / 查重 / 效果反馈", () => {
  it("继续优化：预填 direction instruction，custom 必填，成功后轮询刷新新版本与产品修订提示", async () => {
    const creative = makeCreative()
    const oldTurn = makeTurn({ id: "turn-1", sessionId: "session-1", creatives: [creative], references: [] })
    const pendingTurn = makeTurn({ id: "turn-iter-1", sessionId: "session-1", state: "queued", userText: "强化开场钩子", reply: "", creatives: [], references: [] })
    const nextCreative: CreativeVersionView = makeCreative({
      id: "creative-2",
      creativeId: "family-1",
      parentVersionId: "creative-1",
      versionNo: 2,
      turnId: "turn-iter-1",
      outline: makeOutline({ title: "强化后的开场" }),
    })
    const finalTurn = { ...pendingTurn, state: "succeeded" as const, reply: "产品档案已从 v1 更新到 v2；本版已按当前卖点与禁用说法复核。", creatives: [nextCreative] }
    const base = makeDetail({ session: makeSession({ title: SESSION_TITLE }), turns: [oldTurn], pins: [] })
    let current = base
    const iterate = vi.fn((_vid: string, _direction: string, _instruction: string) => {
      current = makeDetail({ session: base.session, turns: [oldTurn, pendingTurn], pins: [] })
      return ok({ turnId: "turn-iter-1", sessionId: "session-1" })
    })
    const studioTurn = vi.fn((_id: string) => {
      current = makeDetail({ session: base.session, turns: [oldTurn, finalTurn], pins: [] })
      return ok(finalTurn)
    })
    const { wrapper } = await openSession(base, {
      StudioCreativeIterate: iterate,
      StudioTurn: studioTurn,
      StudioSession: () => ok(current),
    })
    await clickAria("继续优化：先让结果出现")
    await vi.waitFor(() => expect(byId<HTMLTextAreaElement>("iteration-instruction")).toBeTruthy())
    expect(byId<HTMLTextAreaElement>("iteration-instruction").value).toBe(TEST_ITERATION_DIRECTIONS[0].instruction)

    await clickAria("迭代方向：自定义调整")
    await settle()
    expect(byId<HTMLTextAreaElement>("iteration-instruction").value).toBe("")
    await clickAria("确认继续优化")
    expect(bodyText()).toContain("选择「自定义调整」时必须填写调整要求。")
    expect(iterate).not.toHaveBeenCalled()

    setField(byId<HTMLTextAreaElement>("iteration-instruction"), "换成第一人称视角。")
    await settle()
    await clickAria("确认继续优化")
    await vi.waitFor(() => expect(iterate).toHaveBeenCalledWith("creative-1", "custom", "换成第一人称视角。"))
    await vi.waitFor(() => expect(bodyText()).toContain("已加入生成队列"))
    expect(queryDialogEl()).toBeNull()
    await vi.waitFor(() => expect(studioTurn).toHaveBeenCalledWith("turn-iter-1"), { timeout: 2500 })
    await vi.waitFor(() => expect(wrapper.text()).toContain("强化后的开场"), { timeout: 2500 })
    await vi.waitFor(() => expect(wrapper.text()).toContain("产品档案已从 v1 更新到 v2"), { timeout: 2500 })
    expect(queryByAriaLabel("查看大纲：强化后的开场")).toBeTruthy()
  })

  it("当前 turn 生成中时，创意卡的继续优化按钮禁用", async () => {
    const creative = makeCreative()
    const succeeded = makeTurn({ id: "turn-1", sessionId: "session-1", state: "succeeded", creatives: [creative], references: [] })
    const pending = makeTurn({ id: "turn-2", sessionId: "session-1", state: "streaming", userText: "继续", reply: "", creatives: [], references: [] })
    const detail = makeDetail({ session: makeSession({ title: SESSION_TITLE }), turns: [succeeded, pending], pins: [] })
    const { wrapper } = await openSession(detail, { StudioTurn: () => ok(pending) })
    await vi.waitFor(() => expect(wrapper.find(".desk-rail").text()).toContain("本轮参考"))
    const optimize = findByAriaLabel("继续优化：先让结果出现") as HTMLButtonElement
    expect(optimize.disabled).toBe(true)
    expect((findByAriaLabel("查重：先让结果出现") as HTMLButtonElement).disabled).toBe(true)
  })

  it("查重：展示分组、四维 level/matches 与 method/limitations；无候选时如实空态", async () => {
    const report: CompareReport = {
      versionId: "creative-1",
      candidates: [
        {
          kind: "creative", id: "creative-2", title: "同批候选创意", group: "same_batch", excerpt: "同批候选的摘要文本",
          dimensions: [
            { key: "hook", label: "开场", level: "high", matches: ["先让杯子稳稳落在桌面"] },
            { key: "structure", label: "结构", level: "medium", matches: ["结果先行"] },
            { key: "visual", label: "画面", level: "none", matches: [] },
            { key: "marketing", label: "营销", level: "low", matches: [] },
          ],
          overall: "high", note: "同批比较注释",
        },
        {
          kind: "case", id: "case-7", title: "原始案例候选", group: "case", excerpt: "原始案例摘要",
          dimensions: [{ key: "hook", label: "开场", level: "low", matches: ["原始开场"] }],
          overall: "medium", note: "案例比较注释",
        },
      ],
      method: "本地结构特征与证据候选；不调用外部模型，不输出相似度百分比。",
      limitations: "二字符/词形重叠仅用于候选召回和四维解释，不是抄袭或重复率结论；未分析案例只能作为原文关键词候选。",
      generatedAt: "2026-05-06T08:00:00Z",
      counts: { same_batch: 1, case: 1 },
    }
    const compare = vi.fn().mockReturnValueOnce(ok(report)).mockReturnValue(ok({ ...report, candidates: [], counts: {} }))
    await openSession(detailWithCreative(), { StudioCreativeCompare: compare })
    await clickAria("查重：先让结果出现")
    await vi.waitFor(() => expect(compare).toHaveBeenCalledWith("creative-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("本地结构特征，不调用外部模型，不输出百分比。"))
    expect(bodyText()).toContain("同批生成")
    expect(bodyText()).toContain("原始案例")
    expect(bodyText()).toContain("同批候选创意")
    expect(bodyText()).toContain("先让杯子稳稳落在桌面")
    expect(bodyText()).toContain("整体：高")
    expect(bodyText()).toContain("同批比较注释")
    expect(bodyText()).toContain(report.method)
    expect(bodyText()).toContain(report.limitations)
    expect(bodyText()).toContain("开场")
    expect(bodyText()).toContain("画面")
    expect(bodyText()).toContain("未命中匹配片段")
    expect(document.querySelectorAll(".compare-dim").length).toBe(5)
    expect(bodyText()).not.toMatch(/\d+\s*%/)

    await clickAria("关闭结构比较")
    await vi.waitFor(() => expect(queryDialogEl()).toBeNull())
    await clickAria("查重：先让结果出现")
    await vi.waitFor(() => expect(bodyText()).toContain("当前没有可比较的候选项"))
  })

  it("效果反馈：空值不传、0 会传 0，列表按 observedAt 展示并支持删除", async () => {
    const initialFeedback = {
      id: "fb-blank",
      versionId: "creative-1",
      note: "旧观察",
      observedAt: "2026-05-01T10:00:00Z",
      createdAt: "2026-05-01T10:00:00Z",
    }
    let n = 0
    const add = vi.fn((input: Record<string, unknown>) => {
      n += 1
      return ok({
        id: "fb-new-" + n,
        versionId: "creative-1",
        ...input,
        note: input.note || "",
        observedAt: n === 1 ? "2026-05-08T09:00:00Z" : "2026-05-09T09:00:00Z",
        createdAt: "2026-05-09T09:00:00Z",
      })
    })
    const list = vi.fn(() => ok([initialFeedback]))
    const del = vi.fn(() => ok(null))
    await openSession(detailWithCreative(), {
      StudioCreativeFeedbackList: list,
      StudioCreativeFeedbackAdd: add,
      StudioCreativeFeedbackDelete: del,
    })
    await clickAria("效果反馈：先让结果出现")
    await vi.waitFor(() => expect(list).toHaveBeenCalledWith("creative-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("旧观察"))
    expect(document.querySelectorAll(".feedback-item").length).toBe(1)
    const blankText = document.querySelector(".feedback-item")?.textContent || ""
    expect(blankText).toContain("未填")
    expect(blankText).toContain("观察于")

    await clickAria("添加效果反馈观察")
    await vi.waitFor(() => expect(add).toHaveBeenCalledTimes(1))
    expect(add.mock.calls[0][0]).toEqual({ versionId: "creative-1" })
    await vi.waitFor(() => expect(document.querySelectorAll(".feedback-item").length).toBe(2))

    setField(byId<HTMLInputElement>("feedback-published-at"), "2026-05-09")
    setField(byId<HTMLInputElement>("feedback-views"), "0")
    setField(byId<HTMLInputElement>("feedback-transactions"), "0")
    setField(byId<HTMLInputElement>("feedback-note"), "二次观察")
    await settle()
    await clickAria("添加效果反馈观察")
    await vi.waitFor(() => expect(add).toHaveBeenCalledTimes(2))
    expect(add.mock.calls[1][0]).toEqual({ versionId: "creative-1", publishedAt: "2026-05-09", views: 0, transactions: 0, note: "二次观察" })
    await vi.waitFor(() => expect(bodyText()).toContain("二次观察"))
    expect(document.querySelectorAll(".feedback-item").length).toBe(3)
    const newest = document.querySelector(".feedback-item")?.textContent || ""
    expect(newest).toContain("二次观察")
    expect(newest).toContain("0")

    setField(byId<HTMLInputElement>("feedback-views"), "1.5")
    await settle()
    await clickAria("添加效果反馈观察")
    await vi.waitFor(() => expect(bodyText()).toContain("播放量必须是非负整数"))
    expect(add).toHaveBeenCalledTimes(2)
    setField(byId<HTMLInputElement>("feedback-views"), "")

    await clickAria("删除效果反馈：fb-blank")
    await vi.waitFor(() => expect(del).toHaveBeenCalledWith("fb-blank"))
    await vi.waitFor(() => expect(bodyText()).not.toContain("旧观察"))
    expect(document.querySelectorAll(".feedback-item").length).toBe(2)
  })

  it("查重：展示 AI 结构复核四维理由/建议/模型限制，不再显示不调用模型声明", async () => {
    const report: CompareReport = {
      versionId: "creative-1",
      candidates: [{
        kind: "creative", id: "creative-2", title: "同批候选创意", group: "same_batch", excerpt: "同批候选摘要",
        dimensions: [
          { key: "hook", label: "开场", level: "high", matches: ["本地匹配片段"] },
          { key: "structure", label: "结构", level: "medium", matches: [] },
          { key: "visual", label: "画面", level: "low", matches: [] },
          { key: "marketing", label: "营销", level: "none", matches: [] },
        ],
        overall: "high", note: "本地比较注释",
      }],
      method: "本地结构特征与证据候选。", limitations: "本地词形局限说明。", generatedAt: "2026-05-06T08:00:00Z", counts: { same_batch: 1 },
      aiAnalysis: {
        status: "completed", summary: "AI 总述：开场相近，结构可拉开差异。", model: "fake · chat-test", templateVersion: "compare-ai-v1", generatedAt: "2026-05-06T08:00:00Z", limitations: "AI 限制：不是重复率结论。",
        insights: [{
          candidateId: "creative-2", candidateKind: "creative", candidateTitle: "同批候选创意", summary: "AI 候选总结：结构可更大胆。", suggestions: ["AI 差异建议：把折叠动作放到结尾。"],
          dimensions: [
            { key: "hook", label: "开场", level: "high", reason: "AI 理由：两者都让纸带先动。" },
            { key: "structure", label: "结构", level: "medium", reason: "AI 理由：基准先演示折叠。" },
            { key: "visual", label: "画面", level: "low", reason: "AI 理由：候选缺少镜头细节。" },
            { key: "marketing", label: "营销", level: "low", reason: "AI 理由：候选未展开桌面放置。" },
          ],
        }],
      },
    }
    const compare = vi.fn().mockReturnValue(ok(report))
    await openSession(detailWithCreative(), { StudioCreativeCompare: compare })
    await clickAria("查重：先让结果出现")
    await vi.waitFor(() => expect(bodyText()).toContain("AI 结构复核"))
    expect(bodyText()).toContain("AI 总述：开场相近，结构可拉开差异。")
    expect(bodyText()).toContain("AI 理由：两者都让纸带先动。")
    expect(bodyText()).toContain("AI 差异建议：把折叠动作放到结尾。")
    expect(bodyText()).toContain("fake · chat-test")
    expect(bodyText()).toContain("AI 限制：不是重复率结论。")
    expect(bodyText()).not.toContain("本地结构特征，不调用外部模型，不输出百分比。")
    expect(bodyText()).not.toMatch(/\d+\s*%/)
  })
})

function makeCaseListItemForPin() {
  const c = makeCreative()
  void c
  return {
    id: "case-1",
    title: "桌面折叠挑战",
    productId: "product-1",
    productName: "测试产品",
    productTags: [],
    tags: [],
    rawPreview: "先让杯子稳稳落在桌面，再让手入镜。",
    rawSha256: "hash",
    sourceUrl: "",
    note: "",
    revision: 2,
    revisionCount: 2,
    analysisStatus: "analyzed",
    chunkState: "indexed",
    createdAt: "2026-05-01T08:00:00Z",
    updatedAt: "2026-05-02T08:00:00Z",
  }
}

function makeWikiForPin() {
  return {
    id: "wiki-1",
    title: "结果先行的开场",
    category: "hook",
    categoryLabel: "开场钩子",
    state: "ready",
    currentRevision: 2,
    method: "先用可见结果制造疑问。",
    preview: "先用可见结果制造疑问。",
    sourceCount: 1,
    confidenceKind: "multi_case_observation",
    createdAt: "2026-05-01T08:00:00Z",
    updatedAt: "2026-05-02T08:00:00Z",
  }
}

function queryDialogEl(): Element | null {
  return document.querySelector('[role="dialog"]')
}

function queryDialogText(): string {
  return queryDialogEl()?.textContent || ""
}
