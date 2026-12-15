import { describe, expect, it, vi } from "vitest"
import type { ChatRequest, CreativeVersionView, SessionDetail, TurnView } from "../types"
import { useStudioStore } from "../stores/studio"
import { useWorkspaceStore } from "../stores/workspace"
import {
  bodyText,
  byId,
  clickAria,
  fail,
  findByAriaLabel,
  getRuntimeBus,
  installBridge,
  installRuntimeBus,
  makeBrief,
  makeCreative,
  makeDetail,
  makeEvidence,
  makeOutline,
  makeProduct,
  makeReference,
  makeSession,
  makeSettings,
  makeTurn,
  mountApp,
  ok,
  queryByAriaLabel,
  setField,
  settle,
} from "./helpers/harness"

function selectByLabel(label: string): HTMLSelectElement {
  return findByAriaLabel(label) as HTMLSelectElement
}

function streamingTurn(overrides: Partial<TurnView> = {}): TurnView {
  return makeTurn({
    id: "turn-live",
    sessionId: "session-live",
    state: "streaming",
    reply: "",
    creatives: [],
    references: [],
    ...overrides,
  })
}

function succeededTurn(creatives: CreativeVersionView[], overrides: Partial<TurnView> = {}): TurnView {
  return makeTurn({
    id: "turn-live",
    sessionId: "session-live",
    state: "succeeded",
    creatives,
    ...overrides,
  })
}

describe("P3.1 历史会话恢复与真实来源", () => {
  it("StudioSessions 加载历史；打开后恢复 turns、回显控制项、显示引用与大纲/来源/收藏", async () => {
    const product = makeProduct({ id: "product-1", name: "折叠水杯" })
    const referenceUsed = makeReference({ id: "ref-1", title: "结果先行的开场案例", sourceRole: "manual", used: true, revision: 2 })
    const referenceUnused = makeReference({
      id: "ref-2",
      title: "桌面动作经验",
      sourceKind: "wiki",
      sourceId: "wiki-1",
      revision: 1,
      sourceRole: "auto",
      used: false,
      unusedReason: "模型未在大纲中采用",
      quote: "用连续动作串联场景。",
      chunkId: "chunk-wiki-1",
    })
    const creative = makeCreative({
      id: "creative-1",
      outline: makeOutline({ claimRefs: ["fact-1"], evidenceIds: ["ev-1"] }),
      evidence: [makeEvidence()],
    })
    const turn = makeTurn({
      id: "turn-1",
      sessionId: "session-1",
      mode: "quick",
      scope: "current",
      strengthRequested: "reuse",
      strengthUsed: "reuse",
      userText: "给折叠水杯写一个桌面动作创意",
      reply: "围绕桌面动作给出一个可拍的创意。",
      references: [referenceUsed, referenceUnused],
      creatives: [creative],
    })
    const session = makeSession({ id: "session-1", title: "桌面折叠创意", turnCount: 1 })
    const detail: SessionDetail = { session, turns: [turn] }

    const listFn = vi.fn(() => ok([session]))
    const detailFn = vi.fn((_id: string) => ok(detail))
    const productGetFn = vi.fn((_id: string) => ok(product))
    const saveFn = vi.fn((_id: string, saved: boolean) => ok({ ...creative, saved }))

    installBridge({
      ProductList: () => ok([product]),
      ProductGet: productGetFn,
      StudioSessions: listFn,
      StudioSession: detailFn,
      StudioCreativeSetSaved: saveFn,
    })
    const { wrapper } = await mountApp("/")

    await vi.waitFor(() => expect(wrapper.text()).toContain("桌面折叠创意"))
    const historyButton = findByAriaLabel("打开会话：桌面折叠创意")
    expect(historyButton.textContent).toContain("测试产品")
    expect(historyButton.textContent).toContain("围绕桌面动作给出一个可拍的创意。")

    await clickAria("打开会话：桌面折叠创意")
    await vi.waitFor(() => expect(bodyText()).toContain("先让结果出现"))
    expect(detailFn).toHaveBeenCalledWith("session-1")
    expect(productGetFn).toHaveBeenCalledWith("product-1")
    expect(bodyText()).not.toContain("暂无创作记录")

    // 控件回显最近一轮的选择
    expect(selectByLabel("工作模式").value).toBe("quick")
    expect(selectByLabel("知识范围").value).toBe("current")
    expect(selectByLabel("创新强度").value).toBe("reuse")
    expect(selectByLabel("生成条数").value).toBe("1")

    // 右栏只显示真实引用
    await vi.waitFor(() => expect(wrapper.find(".desk-rail").text()).toContain("本轮参考"))
    const railText = wrapper.find(".desk-rail").text()
    expect(railText).toContain("已采用 1 / 2")
    expect(railText).toContain("结果先行的开场案例")
    expect(railText).toContain("桌面动作经验")
    expect(railText).toContain("手动指定")
    expect(railText).toContain("自动检索")
    expect(railText).toContain("已采用")
    expect(railText).toContain("未采用")
    expect(railText).toContain("修订 v2")
    expect(railText).toContain("暂无有效分析")

    await clickAria("查看参考来源：结果先行的开场案例")
    expect(bodyText()).toContain("本轮参考来源")
    expect(bodyText()).toContain("先让结果出现，再揭晓产品。")
    await clickAria("关闭参考来源")
    await clickAria("查看参考来源：桌面动作经验")
    expect(bodyText()).toContain("模型未在大纲中采用")
    await clickAria("关闭参考来源")

    // 大纲与全部要求字段
    await clickAria("查看大纲：先让结果出现")
    const outlineText = bodyText()
    for (const label of ["开场", "展开", "收尾", "画面说明", "产品适配点", "借鉴与创新说明", "不确定项", "逐段时长", "产品事实（claimRefs）", "证据引用（evidenceIds）"]) {
      expect(outlineText).toContain(label)
    }
    expect(outlineText).toContain("0–3 秒")
    expect(outlineText).toContain("杯子已经停在桌面。")
    expect(outlineText).toContain("可折叠，方便收纳")
    expect(outlineText).toContain("结果先行的开场案例")
    expect(outlineText).toContain("ev-1")
    await clickAria("关闭创意大纲")

    // 来源证据 modal
    await clickAria("查看来源：先让结果出现")
    const evidenceText = bodyText()
    expect(evidenceText).toContain("来源与借鉴依据")
    expect(evidenceText).toContain("先让结果出现，再揭晓产品。")
    expect(evidenceText).toContain("结果先行的开场案例")
    expect(evidenceText).toContain("修订 v2")
    expect(evidenceText).toContain("手动指定")
    expect(evidenceText).toContain("chunk-1")
    expect(evidenceText).toContain("开场借鉴")
    await clickAria("关闭来源与借鉴依据")

    // P4.3：继续优化、查重与效果反馈已从占位变为真实入口
    const optimize = findByAriaLabel("继续优化：先让结果出现") as HTMLButtonElement
    expect(optimize.disabled).toBe(false)
    expect(findByAriaLabel("查重：先让结果出现")).toBeTruthy()
    expect(findByAriaLabel("效果反馈：先让结果出现")).toBeTruthy()

    // 收藏调用 StudioCreativeSetSaved 并用真实返回更新
    await clickAria("收藏：先让结果出现")
    await vi.waitFor(() => expect(saveFn).toHaveBeenCalledWith("creative-1", true))
    await vi.waitFor(() => expect(queryByAriaLabel("取消收藏：先让结果出现")).toBeTruthy())
  })
})

describe("P3.1 真实发送、流式与事件恢复", () => {
  it("SettingsGet 默认项回显到新会话控件，StudioChatStart 入参包含 brief 与四组控件", async () => {
    const product = makeProduct({ id: "product-1", name: "通勤水杯" })
    const settings = makeSettings({ defaultMode: "quick", defaultScope: "current", defaultStrength: "reuse", defaultQuantity: 2 })
    const detail = makeDetail({
      session: makeSession({ id: "session-live", title: "通勤水杯创意", productId: "product-1" }),
      turns: [streamingTurn({ userText: "给通勤水杯写 3 条 15 秒创意" })],
    })
    const chatStart = vi.fn((_req: ChatRequest) => ok({ turnId: "turn-live", sessionId: "session-live" }))
    const detailFn = vi.fn((_id: string) => ok(detail))

    installBridge({
      ProductList: () => ok([product]),
      SettingsGet: () => ok(settings),
      StudioChatStart: chatStart,
      StudioSession: detailFn,
      StudioSessions: () => ok([]),
    })
    const { wrapper } = await mountApp("/?product=product-1")

    await vi.waitFor(() => expect(selectByLabel("工作模式").value).toBe("quick"))
    await vi.waitFor(() => expect(queryByAriaLabel("当前产品：通勤水杯，点击切换")).toBeTruthy())
    expect(selectByLabel("知识范围").value).toBe("current")
    expect(selectByLabel("创新强度").value).toBe("reuse")
    expect(selectByLabel("生成条数").value).toBe("2")

    await clickAria("设置本次创作要求")
    setField(byId<HTMLSelectElement>("brief-duration"), "15")
    setField(byId<HTMLInputElement>("brief-audience"), "通勤人群")
    await clickAria("拍摄限制：不露脸")
    await clickAria("拍摄限制：无口播")
    setField(byId<HTMLTextAreaElement>("brief-notes"), "只用手机拍摄")
    await clickAria("应用创作要求")

    const workspace = useWorkspaceStore()
    expect(workspace.brief).toEqual({
      durationSec: 15,
      audience: "通勤人群",
      restrictions: ["不露脸", "无口播"],
      notes: "只用手机拍摄",
    })

    setField(findByAriaLabel("创作想法") as HTMLTextAreaElement, "给通勤水杯写 3 条 15 秒创意")
    await clickAria("发送创作要求")

    await vi.waitFor(() => expect(chatStart).toHaveBeenCalledTimes(1))
    const request = chatStart.mock.calls[0][0]
    expect(request).toMatchObject({
      sessionId: "",
      productId: "product-1",
      message: "给通勤水杯写 3 条 15 秒创意",
      mode: "quick",
      scope: "current",
      strength: "reuse",
      count: 2,
    })
    expect(request.brief).toEqual({
      durationSec: 15,
      audience: "通勤人群",
      restrictions: ["不露脸", "无口播"],
      notes: "只用手机拍摄",
    })
    expect(detailFn).toHaveBeenCalledWith("session-live")
    await vi.waitFor(() => expect(bodyText()).toContain("正在构思…"))
    expect(bodyText()).toContain("已接收 0 字")
    expect(findByAriaLabel("停止生成")).toBeTruthy()
    expect(document.querySelectorAll(".creative-card")).toHaveLength(0)
    // 发送成功后清空输入，但仍在同一会话
    expect((findByAriaLabel("创作想法") as HTMLTextAreaElement).value).toBe("")
  })

  it("chat:delta/chat:state 事件驱动流式到 succeeded，只把正式版本渲染为创意卡", async () => {
    const bus = installRuntimeBus()
    const product = makeProduct({ id: "product-1", name: "通勤水杯" })
    const settings = makeSettings()
    const baseSession = makeSession({ id: "session-live", title: "通勤水杯创意", productId: "product-1", productName: "通勤水杯" })
    const userText = "写一个能看见折叠动作的 15 秒创意"
    const live = streamingTurn({ userText, sessionId: "session-live" })
    let currentDetail: SessionDetail = { session: baseSession, turns: [live] }
    const chatStart = vi.fn((_req: ChatRequest) => ok({ turnId: "turn-live", sessionId: "session-live" }))
    const detailFn = vi.fn((_id: string) => ok(currentDetail))
    const turnFn = vi.fn((_id: string) => ok(live))

    installBridge({
      ProductList: () => ok([product]),
      SettingsGet: () => ok(settings),
      StudioChatStart: chatStart,
      StudioSession: detailFn,
      StudioSessions: () => ok([]),
      StudioTurn: turnFn,
    })
    const { wrapper } = await mountApp("/?product=product-1")
    await vi.waitFor(() => expect(queryByAriaLabel("当前产品：通勤水杯，点击切换")).toBeTruthy())
    expect(selectByLabel("生成条数").value).toBe("3")
    await vi.waitFor(() => expect(bus.listenerCount("chat:delta")).toBe(1))
    expect(bus.listenerCount("chat:state")).toBe(1)

    setField(findByAriaLabel("创作想法") as HTMLTextAreaElement, userText)
    await clickAria("发送创作要求")
    await vi.waitFor(() => expect(chatStart).toHaveBeenCalledTimes(1))
    await vi.waitFor(() => expect(bodyText()).toContain("正在构思…"))
    expect(document.querySelectorAll(".creative-card")).toHaveLength(0)

    bus.emit("chat:delta", { turnId: "turn-live", sessionId: "session-live", delta: "{\"title\":\"x\"", length: 37 })
    await settle()
    expect(bodyText()).toContain("已接收 37 字")

    bus.emit("chat:state", { turnId: "turn-live", sessionId: "session-live", state: "streaming", message: "正在核对产品事实与引用…" })
    await settle()
    expect(bodyText()).toContain("正在核对产品事实与引用…")
    // delta 不是正文，也不应生成任何创意卡
    expect(bodyText()).not.toContain("title")
    expect(document.querySelectorAll(".creative-card")).toHaveLength(0)

    const creatives = [
      makeCreative({ id: "cv-1", turnId: "turn-live", sessionId: "session-live", outline: makeOutline({ title: "先让结果出现" }) }),
      makeCreative({ id: "cv-2", turnId: "turn-live", sessionId: "session-live", outline: makeOutline({ title: "一镜到底的折叠挑战" }) }),
    ]
    const success = succeededTurn(creatives, { userText, sessionId: "session-live" })
    currentDetail = { session: baseSession, turns: [success] }
    bus.emit("chat:state", { turnId: "turn-live", sessionId: "session-live", state: "succeeded" })

    await vi.waitFor(() => expect(bodyText()).toContain("先让结果出现"))
    await vi.waitFor(() => expect(bodyText()).toContain("一镜到底的折叠挑战"))
    expect(document.querySelectorAll(".creative-card")).toHaveLength(2)
    expect(document.querySelectorAll(".thinking-panel")).toHaveLength(0)
    expect(queryByAriaLabel("停止生成")).toBeNull()
    expect(detailFn.mock.calls.length).toBeGreaterThanOrEqual(2)
    // 成功终态后 composer 再次可用
    expect((findByAriaLabel("发送创作要求") as HTMLButtonElement).disabled).toBe(false)
    // 未完成片段没有写入正文
    expect(bodyText()).not.toContain("{\"title\"")
  })

  it("事件丢失时 700ms 轮询 StudioTurn 作为兜底，终态后刷新 StudioSession", async () => {
    const bus = installRuntimeBus()
    const product = makeProduct({ id: "product-1", name: "通勤水杯" })
    const baseSession = makeSession({ id: "session-live", title: "通勤水杯创意", productId: "product-1", productName: "通勤水杯" })
    const userText = "用 StudioTurn 兜底恢复的创意"
    const live = streamingTurn({ userText, sessionId: "session-live" })
    const success = succeededTurn([makeCreative({ id: "cv-poll", turnId: "turn-live", sessionId: "session-live", outline: makeOutline({ title: "轮询兜底成功" }) })], { userText, sessionId: "session-live" })
    let currentDetail: SessionDetail = { session: baseSession, turns: [live] }
    const chatStart = vi.fn((_req: ChatRequest) => ok({ turnId: "turn-live", sessionId: "session-live" }))
    const turnFn = vi.fn((_id: string) => {
      if (turnFn.mock.calls.length === 1) {
        currentDetail = { session: baseSession, turns: [success] }
      }
      return ok(success)
    })

    installBridge({
      ProductList: () => ok([product]),
      StudioChatStart: chatStart,
      StudioSession: () => ok(currentDetail),
      StudioSessions: () => ok([]),
      StudioTurn: turnFn,
    })
    const { wrapper } = await mountApp("/?product=product-1")
    await vi.waitFor(() => expect(queryByAriaLabel("当前产品：通勤水杯，点击切换")).toBeTruthy())
    setField(findByAriaLabel("创作想法") as HTMLTextAreaElement, userText)
    await clickAria("发送创作要求")
    await vi.waitFor(() => expect(bodyText()).toContain("正在构思…"))
    expect(document.querySelectorAll(".creative-card")).toHaveLength(0)

    await vi.waitFor(() => expect(bodyText()).toContain("轮询兜底成功"), { timeout: 3500 })
    expect(turnFn).toHaveBeenCalledWith("turn-live")
    expect(document.querySelectorAll(".creative-card")).toHaveLength(1)
    expect(queryByAriaLabel("停止生成")).toBeNull()
    expect(bus.listenerCount("chat:state")).toBe(1)
    expect(wrapper.find(".chat-title").text()).toBe("通勤水杯创意")
  })
})

describe("P3.1 取消、失败与重试", () => {
  it("停止按钮调用 StudioChatCancel；取消后不显示创意卡，且可以重新发送", async () => {
    const bus = installRuntimeBus()
    const product = makeProduct({ id: "product-1", name: "通勤水杯" })
    const session = makeSession({ id: "session-live", title: "通勤水杯创意", productId: "product-1", productName: "通勤水杯" })
    const first = streamingTurn({ id: "turn-1", sessionId: "session-live", userText: "第一条创意需求" })
    const cancelled = makeTurn({
      ...first,
      state: "cancelled",
      error: "已取消生成，未写入正式版本。",
      errorCode: "CANCELLED",
      retryable: true,
      creatives: [],
      reply: "",
    })
    const second = streamingTurn({ id: "turn-2", sessionId: "session-live", userText: "换一个角度写" })
    let currentDetail: SessionDetail = { session, turns: [first] }

    const chatStart = vi.fn((_req: ChatRequest) => {
      const call = chatStart.mock.calls.length
      return ok({ turnId: call === 1 ? "turn-1" : "turn-2", sessionId: "session-live" })
    })
    const cancelFn = vi.fn((_turnId: string) => ok(null))

    installBridge({
      ProductList: () => ok([product]),
      StudioChatStart: chatStart,
      StudioChatCancel: cancelFn,
      StudioSession: () => ok(currentDetail),
      StudioSessions: () => ok([]),
    })
    const { wrapper } = await mountApp("/?product=product-1")
    await vi.waitFor(() => expect(queryByAriaLabel("当前产品：通勤水杯，点击切换")).toBeTruthy())
    setField(findByAriaLabel("创作想法") as HTMLTextAreaElement, "第一条创意需求")
    await clickAria("发送创作要求")
    await vi.waitFor(() => expect(bodyText()).toContain("停止生成"))

    await clickAria("停止生成")
    await vi.waitFor(() => expect(cancelFn).toHaveBeenCalledWith("turn-1"))

    currentDetail = { session, turns: [cancelled] }
    bus.emit("chat:state", { turnId: "turn-1", sessionId: "session-live", state: "cancelled", message: "已取消生成。" })
    await vi.waitFor(() => expect(bodyText()).toContain("已取消生成，未写入正式版本。"))
    expect(document.querySelectorAll(".creative-card")).toHaveLength(0)
    expect(findByAriaLabel("重试生成")).toBeTruthy()
    expect((findByAriaLabel("发送创作要求") as HTMLButtonElement).disabled).toBe(false)

    // 取消后再次发送，保持同一 sessionId
    currentDetail = { session, turns: [cancelled, second] }
    setField(findByAriaLabel("创作想法") as HTMLTextAreaElement, "换一个角度写")
    await clickAria("发送创作要求")
    await vi.waitFor(() => expect(chatStart).toHaveBeenCalledTimes(2))
    const secondRequest = chatStart.mock.calls[1][0]
    expect(secondRequest.sessionId).toBe("session-live")
    expect(secondRequest.message).toBe("换一个角度写")
    await vi.waitFor(() => expect(bodyText()).toContain("已接收 0 字"))
    expect(wrapper.find(".chat-title").text()).toBe("通勤水杯创意")
  })

  it("失败显示真实 error 与 NOT_CONFIGURED 设置入口；StudioChatRetry 创建新 turn 并在成功后显示卡片", async () => {
    const bus = installRuntimeBus()
    const product = makeProduct({ id: "product-1", name: "通勤水杯" })
    const session = makeSession({ id: "session-live", title: "通勤水杯创意", productId: "product-1", productName: "通勤水杯" })
    const userText = "先写一个失败后重试的创意"
    const first = streamingTurn({ id: "turn-1", sessionId: "session-live", userText })
    const failed = makeTurn({
      ...first,
      state: "failed",
      error: "尚未为所需能力分配模型。请前往系统设置完成模型配置。",
      errorCode: "NOT_CONFIGURED",
      retryable: true,
      creatives: [],
      reply: "",
    })
    const retried = streamingTurn({ id: "turn-retry", sessionId: "session-live", userText })
    const retriedSuccess = succeededTurn(
      [makeCreative({ id: "cv-retry", turnId: "turn-retry", sessionId: "session-live", outline: makeOutline({ title: "重试后的创意" }) })],
      { id: "turn-retry", userText, sessionId: "session-live" },
    )
    let currentDetail: SessionDetail = { session, turns: [first] }

    const chatStart = vi.fn((_req: ChatRequest) => ok({ turnId: "turn-1", sessionId: "session-live" }))
    const retryFn = vi.fn((_turnId: string) => ok({ turnId: "turn-retry", sessionId: "session-live" }))

    installBridge({
      ProductList: () => ok([product]),
      StudioChatStart: chatStart,
      StudioChatRetry: retryFn,
      StudioSession: () => ok(currentDetail),
      StudioSessions: () => ok([]),
    })
    const { wrapper } = await mountApp("/?product=product-1")
    await vi.waitFor(() => expect(queryByAriaLabel("当前产品：通勤水杯，点击切换")).toBeTruthy())
    setField(findByAriaLabel("创作想法") as HTMLTextAreaElement, userText)
    await clickAria("发送创作要求")
    await vi.waitFor(() => expect(bodyText()).toContain("正在构思…"))

    currentDetail = { session, turns: [failed] }
    bus.emit("chat:state", { turnId: "turn-1", sessionId: "session-live", state: "failed", message: failed.error || "" })
    await vi.waitFor(() => expect(bodyText()).toContain("尚未为所需能力分配模型。请前往系统设置完成模型配置。"))
    expect(bodyText()).toContain(userText)
    expect(findByAriaLabel("重试生成")).toBeTruthy()
    expect(findByAriaLabel("前往系统设置检查模型配置")).toBeTruthy()
    expect(document.querySelectorAll(".creative-card")).toHaveLength(0)
    expect(bodyText()).toContain("NOT_CONFIGURED")

    currentDetail = { session, turns: [failed, retried] }
    await clickAria("重试生成")
    await vi.waitFor(() => expect(retryFn).toHaveBeenCalledWith("turn-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("已接收 0 字"))

    currentDetail = { session, turns: [failed, retriedSuccess] }
    bus.emit("chat:state", { turnId: "turn-retry", sessionId: "session-live", state: "succeeded" })
    await vi.waitFor(() => expect(bodyText()).toContain("重试后的创意"))
    expect(document.querySelectorAll(".creative-card")).toHaveLength(1)
    expect(queryByAriaLabel("停止生成")).toBeNull()
    expect(wrapper.find(".chat-title").text()).toBe("通勤水杯创意")
  })
})

describe("P3.1 三个快捷意图与产品切换草稿", () => {
  const cases = [
    { title: "总结历史创意", strength: "smart", scope: "all", fragment: "总结我的历史创意" },
    { title: "迁移优秀经验", strength: "reuse", scope: "smart", fragment: "迁移到当前产品" },
    { title: "探索全新创意", strength: "breakthrough", scope: "smart", fragment: "探索一个与历史创意明显不同的新方向" },
  ]

  for (const item of cases) {
    it("快捷入口「" + item.title + "」填充要求并调用同一 StudioChatStart", async () => {
      const product = makeProduct({ id: "product-1", name: "通勤水杯" })
      const session = makeSession({ id: "session-live", title: "新会话", productId: "product-1", productName: "通勤水杯" })
      const chatStart = vi.fn((req: ChatRequest) => ok({ turnId: "turn-live", sessionId: "session-live" }))
      installBridge({
        ProductList: () => ok([product]),
        StudioChatStart: chatStart,
        StudioSession: () =>
          ok({ session, turns: [streamingTurn({ sessionId: "session-live", userText: chatStart.mock.calls[0]?.[0]?.message || "" })] }),
        StudioSessions: () => ok([]),
      })
      const { wrapper } = await mountApp("/?product=product-1")
      await vi.waitFor(() => expect(queryByAriaLabel("当前产品：通勤水杯，点击切换")).toBeTruthy())
      expect(selectByLabel("工作模式").value).toBe("smart")

      const tile = Array.from(document.querySelectorAll<HTMLButtonElement>("button.tile")).find((button) =>
        (button.textContent || "").includes(item.title),
      )
      expect(tile).toBeTruthy()
      tile!.click()
      await vi.waitFor(() => expect(chatStart).toHaveBeenCalledTimes(1))
      const request = chatStart.mock.calls[0][0]
      expect(request.strength).toBe(item.strength)
      expect(request.scope).toBe(item.scope)
      expect(request.message).toContain(item.fragment)
      expect(request.productId).toBe("product-1")
      expect(request.sessionId).toBe("")
      await vi.waitFor(() => expect(wrapper.find(".chat-title").exists()).toBe(true))
    })
  }

  it("切换产品保留按产品草稿、清除旧会话与旧引用，并按产品新开会话上下文", async () => {
    const productA = makeProduct({ id: "product-1", name: "测试产品" })
    const productB = makeProduct({ id: "product-2", name: "第二产品", imageAssetId: "asset-2", image: { ...makeProduct().image!, id: "asset-2" } })
    const reference = makeReference({ id: "ref-old", title: "旧产品参考标题", used: true })
    const oldTurn = makeTurn({ id: "turn-1", sessionId: "session-1", references: [reference] })
    const oldSession = makeSession({ id: "session-1", title: "旧产品会话", productId: "product-1", productName: "测试产品" })
    installBridge({
      ProductList: () => ok([productA, productB]),
      StudioSessions: () => ok([oldSession]),
      StudioSession: () => ok({ session: oldSession, turns: [oldTurn] }),
      ProductGet: (id: string) => ok(id === "product-1" ? productA : productB),
      StudioChatStart: () => fail("本测试不发送"),
    })
    const { wrapper } = await mountApp("/")
    await vi.waitFor(() => expect(bodyText()).toContain("旧产品会话"))
    await clickAria("打开会话：旧产品会话")
    await vi.waitFor(() => expect(wrapper.find(".desk-rail").text()).toContain("旧产品参考标题"))

    setField(findByAriaLabel("创作想法") as HTMLTextAreaElement, "还没发送的产品一草稿")
    await settle()
    const workspace = useWorkspaceStore()
    const studio = useStudioStore()

    await clickAria("当前产品：测试产品，点击切换")
    await vi.waitFor(() => expect(queryByAriaLabel("选择产品 第二产品")).toBeTruthy())
    await clickAria("选择产品 第二产品")

    await vi.waitFor(() => expect(queryByAriaLabel("当前产品：第二产品，点击切换")).toBeTruthy())
    expect(studio.currentSessionId).toBeNull()
    expect(studio.turns).toHaveLength(0)
    expect(workspace.drafts["product-1"]?.prompt).toBe("还没发送的产品一草稿")
    expect((findByAriaLabel("创作想法") as HTMLTextAreaElement).value).toBe("")
    const railAfter = wrapper.find(".desk-rail").text()
    expect(railAfter).not.toContain("旧产品参考标题")
    expect(railAfter).toContain("本轮还没有参考知识")
    expect(wrapper.find(".hero h1").exists()).toBe(true)

    // 切回产品一：恢复未发送草稿（旧会话不自动恢复）
    await clickAria("当前产品：第二产品，点击切换")
    await vi.waitFor(() => expect(queryByAriaLabel("选择产品 测试产品")).toBeTruthy())
    await clickAria("选择产品 测试产品")
    await vi.waitFor(() => expect(queryByAriaLabel("当前产品：测试产品，点击切换")).toBeTruthy())
    expect((findByAriaLabel("创作想法") as HTMLTextAreaElement).value).toBe("还没发送的产品一草稿")
    expect(studio.currentSessionId).toBeNull()
  })
})