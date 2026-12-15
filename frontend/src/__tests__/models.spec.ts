import { describe, expect, it, vi } from "vitest"
import type {
  EmbeddingGeneration,
  ModelAssignments,
  ModelProfile,
  ModelProfileInput,
} from "../types"
import {
  bodyText,
  byId,
  clickAria,
  fail,
  installBridge,
  makeAssignments,
  makeCapabilities,
  makeEmbeddingGeneration,
  makeModelProfile,
  makeTestReport,
  mountApp,
  ok,
  queryByAriaLabel,
  queryDialog,
  setField,
  settle,
} from "./helpers/harness"

describe("P4.2 设置 · 模型管理", () => {
  it("ModelList 真实空态：不编造任何模型，并显示检测费用提示", async () => {
    const modelList = vi.fn(() => ok([]))
    installBridge({ ModelList: modelList, ModelAssignments: () => ok(makeAssignments()), EmbeddingGenerations: () => ok([]) })
    const { wrapper } = await mountApp("/settings?tab=models")

    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有模型连接"))
    expect(modelList).toHaveBeenCalled()
    expect(wrapper.text()).toContain("模型管理")
    expect(wrapper.text()).toContain("检测会向所选服务发送合成测试内容与请求，可能产生少量费用。")
    expect(wrapper.text()).toContain("还没有向量索引代际")
    expect(wrapper.text()).not.toMatch(/gpt-4|text-embedding|连接正常|已添加的模型/)
  })

  it("新增模型：ModelTest → ModelSave → ModelVerify，显示逐项报告，完成后显示掩码且不回显 APIKey", async () => {
    let stored: ModelProfile[] = []
    const sequence: string[] = []
    const newProfile = makeModelProfile({
      id: "model-new",
      displayName: "新建对话模型",
      baseUrl: "https://new.example.com/v1",
      model: "new-chat-model",
      credentialMask: "sk-new-••••••••",
      capabilities: makeCapabilities({ chat: true, streaming: true }),
      verifiedAt: "2026-05-04T09:00:00Z",
      assignedRoles: [],
    })
    const report = makeTestReport({
      baseUrl: "https://new.example.com/v1",
      model: "new-chat-model",
      capabilities: makeCapabilities({ chat: true, streaming: true }),
    })
    const modelTest = vi.fn((_input: ModelProfileInput) => {
      sequence.push("test")
      return ok(report)
    })
    const modelSave = vi.fn((_input: ModelProfileInput) => {
      sequence.push("save")
      stored = [newProfile]
      return ok(newProfile)
    })
    const modelVerify = vi.fn((_id: string) => {
      sequence.push("verify")
      return ok(report)
    })
    installBridge({
      ModelList: () => ok(stored),
      ModelAssignments: () => ok(makeAssignments()),
      EmbeddingGenerations: () => ok([]),
      ModelTest: modelTest,
      ModelSave: modelSave,
      ModelVerify: modelVerify,
    })

    const { wrapper } = await mountApp("/settings?tab=models")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有模型连接"))
    await clickAria("添加模型")
    await vi.waitFor(() => expect(byId<HTMLInputElement>("model-display-name")).toBeTruthy())
    expect(bodyText()).toContain("检测会向该服务发送合成测试内容与请求，可能产生少量费用。")

    setField(byId<HTMLInputElement>("model-display-name"), "新建对话模型")
    setField(byId<HTMLInputElement>("model-base-url"), "https://new.example.com/v1")
    setField(byId<HTMLInputElement>("model-model"), "new-chat-model")
    setField(byId<HTMLInputElement>("model-api-key"), "sk-new-secret")
    await settle()

    await clickAria("保存并检测模型连接")
    await vi.waitFor(() => expect(modelTest).toHaveBeenCalledTimes(1))
    expect(modelTest.mock.calls[0][0]).toEqual({
      id: "",
      displayName: "新建对话模型",
      protocol: "openai",
      baseUrl: "https://new.example.com/v1",
      model: "new-chat-model",
      apiKey: "sk-new-secret",
      allowLoopbackHttp: false,
    })
    await vi.waitFor(() => expect(modelSave).toHaveBeenCalledTimes(1))
    expect(modelSave.mock.calls[0][0]).toEqual(expect.objectContaining({ id: "" }))
    await vi.waitFor(() => expect(modelVerify).toHaveBeenCalledWith("model-new"))
    expect(sequence).toEqual(["test", "save", "verify"])

    await vi.waitFor(() => expect(bodyText()).toContain("检测通过"))
    expect(bodyText()).toContain("合成内容返回正常。")
    expect(bodyText()).toContain("跳过")
    expect(document.querySelectorAll(".check-row-item").length).toBeGreaterThanOrEqual(4)
    expect(document.querySelectorAll('.check-row-item[data-status="passed"]').length).toBe(2)
    expect(document.querySelectorAll('.check-row-item[data-status="skipped"]').length).toBe(2)

    await vi.waitFor(() => expect(queryByAriaLabel("完成模型连接设置")).toBeTruthy())
    await clickAria("完成模型连接设置")
    await vi.waitFor(() => expect(document.getElementById("model-display-name")).toBeNull())
    await vi.waitFor(() => expect(wrapper.text()).toContain("新建对话模型"))
    expect(wrapper.text()).toContain("https://new.example.com/v1")
    expect(wrapper.text()).toContain("new-chat-model")
    expect(wrapper.text()).toContain("sk-new-••••••••")
    expect(wrapper.text()).not.toContain("sk-new-secret")
    expect(queryByAriaLabel("为 新建对话模型 分配角色：对话与创作")).toBeTruthy()
    expect(queryByAriaLabel("为 新建对话模型 分配角色：视觉")).toBeNull()

    await clickAria("编辑模型连接：新建对话模型")
    await vi.waitFor(() => expect(byId<HTMLInputElement>("model-api-key")).toBeTruthy())
    expect(byId<HTMLInputElement>("model-api-key").value).toBe("")
    await clickAria("取消模型连接编辑")
    await vi.waitFor(() => expect(queryDialog()).toBeNull())
  })

  it("编辑时改地址/模型但留空密钥会被本地阻止；401 报告原样展示且不调用 ModelSave", async () => {
    const profile = makeModelProfile({
      capabilities: makeCapabilities({ chat: true }),
      baseUrl: "https://old.example.com/v1",
      model: "old-chat-model",
    })
    const authFailure = makeTestReport({
      ok: false,
      capabilities: makeCapabilities(),
      checks: [
        { key: "chat", label: "对话", status: "failed", detail: "HTTP 401：API Key 被拒绝。", latencyMs: 35 },
        { key: "streaming", label: "流式", status: "skipped", detail: "前置对话检测失败，跳过。", latencyMs: 0 },
        { key: "vision", label: "视觉", status: "failed", detail: "未能验证视觉能力。", latencyMs: 12 },
      ],
      errorCode: "UNAUTHORIZED",
      errorMessage: "API Key 被拒绝（HTTP 401）。",
    })
    const modelTest = vi.fn((_input: ModelProfileInput) => ok(authFailure))
    const modelSave = vi.fn(() => ok(profile))
    installBridge({
      ModelList: () => ok([profile]),
      ModelAssignments: () => ok(makeAssignments()),
      EmbeddingGenerations: () => ok([]),
      ModelTest: modelTest,
      ModelSave: modelSave,
    })
    const { wrapper } = await mountApp("/settings?tab=models")
    await vi.waitFor(() => expect(wrapper.text()).toContain("日常创作"))

    await clickAria("编辑模型连接：日常创作")
    await vi.waitFor(() => expect(byId<HTMLInputElement>("model-base-url")).toBeTruthy())
    expect(byId<HTMLInputElement>("model-api-key").value).toBe("")
    setField(byId<HTMLInputElement>("model-model"), "new-chat-model")
    await settle()
    await clickAria("保存并检测模型连接")
    await vi.waitFor(() => expect(bodyText()).toContain("服务地址、协议或模型已变更，请重新输入 API Key；旧密钥不会发送到新地址。"))
    expect(modelTest).not.toHaveBeenCalled()

    setField(byId<HTMLInputElement>("model-api-key"), "sk-bad")
    await settle()
    await clickAria("保存并检测模型连接")
    await vi.waitFor(() => expect(modelTest).toHaveBeenCalledTimes(1))
    expect(modelTest.mock.calls[0][0]).toEqual(expect.objectContaining({ model: "new-chat-model", apiKey: "sk-bad", id: profile.id }))
    await vi.waitFor(() => expect(bodyText()).toContain("UNAUTHORIZED"))
    expect(bodyText()).toContain("API Key 被拒绝（HTTP 401）。")
    expect(bodyText()).toContain("检测未通过，尚未保存，已有配置保持不变。")
    expect(document.querySelectorAll('.check-row-item[data-status="failed"]').length).toBeGreaterThan(0)
    expect(document.querySelectorAll('.check-row-item[data-status="skipped"]').length).toBeGreaterThan(0)
    expect(modelSave).not.toHaveBeenCalled()

    await clickAria("取消模型连接编辑")
    await vi.waitFor(() => expect(queryDialog()).toBeNull())
    expect(wrapper.text()).toContain("https://old.example.com/v1")
    expect(wrapper.text()).toContain("old-chat-model")
  })

  it("只显示通过的能力可分配；embedding 返回 building 时提示重建；删除被分配连接原样展示后端拒绝", async () => {
    const verified = makeModelProfile({
      id: "model-1",
      displayName: "日常创作",
      capabilities: makeCapabilities({ chat: true, streaming: true, embedding: true }),
      assignedRoles: [],
    })
    const unverified = makeModelProfile({
      id: "model-2",
      displayName: "未验证模型",
      verifiedAt: "",
      capabilities: makeCapabilities(),
      assignedRoles: [],
    })
    let assignments: ModelAssignments = makeAssignments()
    let gens: EmbeddingGeneration[] = []
    const building = makeEmbeddingGeneration({ id: "gen-1", state: "building", model: "embed-model", dimension: 1024 })
    const listModels = () =>
      [verified, unverified].map((profile) => ({
        ...profile,
        assignedRoles: (["chat", "embedding", "vision", "rerank"] as const).filter((role) => assignments[role] === profile.id),
      }))
    const modelAssign = vi.fn((role: string, profileId: string) => {
      if (role === "embedding") {
        assignments = { ...assignments, embedding: profileId }
        gens = [building]
        return ok({ status: "building", generation: building, jobId: "job-embed-1", note: "新向量索引正在构建；验证完成前旧索引与关键词检索保持可用。" })
      }
      if (role === "chat") assignments = { ...assignments, chat: profileId }
      return ok(null)
    })
    const deleteModel = vi.fn(() => fail("此模型仍承担模型角色，请先改绑或解绑后再移除。", "IN_USE"))
    installBridge({
      ModelList: () => ok(listModels()),
      ModelAssignments: () => ok({ ...assignments }),
      EmbeddingGenerations: () => ok(gens),
      ModelAssign: modelAssign,
      ModelDelete: deleteModel,
    })
    const { wrapper } = await mountApp("/settings?tab=models")
    await vi.waitFor(() => expect(wrapper.text()).toContain("日常创作"))
    expect(queryByAriaLabel("为 日常创作 分配角色：对话与创作")).toBeTruthy()
    expect(queryByAriaLabel("为 日常创作 分配角色：向量检索")).toBeTruthy()
    expect(queryByAriaLabel("为 日常创作 分配角色：视觉")).toBeNull()
    expect(wrapper.text()).toContain("尚未通过能力检测，不能分配角色")
    expect(queryByAriaLabel("为 未验证模型 分配角色：对话与创作")).toBeNull()

    await clickAria("为 日常创作 分配角色：对话与创作")
    await vi.waitFor(() => expect(modelAssign).toHaveBeenCalledWith("chat", "model-1"))
    await vi.waitFor(() => expect((queryByAriaLabel("为 日常创作 分配角色：对话与创作") as HTMLButtonElement).disabled).toBe(true))
    await vi.waitFor(() => expect(document.querySelector('[aria-label="模型角色分配"]')?.textContent).toContain("日常创作"))

    await clickAria("为 日常创作 分配角色：向量检索")
    await vi.waitFor(() => expect(modelAssign).toHaveBeenCalledWith("embedding", "model-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("向量索引正在重建"))
    expect(bodyText()).toContain("job-embed-1")
    expect(bodyText()).toContain("构建中")
    expect(bodyText()).toContain("gen-1")

    await clickAria("删除模型连接：日常创作")
    await vi.waitFor(() => expect(queryDialog()).not.toBeNull())
    await clickAria("确认删除模型连接")
    await vi.waitFor(() => expect(deleteModel).toHaveBeenCalledWith("model-1"))
    await vi.waitFor(() => expect(bodyText()).toContain("此模型仍承担模型角色，请先改绑或解绑后再移除。"))
    expect(queryDialog()).not.toBeNull()
    await clickAria("取消删除模型连接")
    await vi.waitFor(() => expect(queryDialog()).toBeNull())
  })
})
