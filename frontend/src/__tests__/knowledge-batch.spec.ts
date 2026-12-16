import { describe, expect, it, vi } from "vitest"
import type { BatchCommitResult, BatchPreview } from "../types"
import {
  bodyText,
  byId,
  clickAria,
  installBridge,
  makeProduct,
  mountApp,
  ok,
  fail,
  setField,
  settle,
} from "./helpers/harness"

const preview: BatchPreview = {
  productId: "product-1",
  productName: "测试产品",
  mode: "delimiter",
  delimiter: "---",
  total: 3,
  newCount: 1,
  duplicateCount: 1,
  sameSourceCount: 1,
  invalidCount: 1,
  items: [
    { ordinal: 1, rawText: "第一条原文", excerptHead: "第一条原文", excerptTail: "第一条原文", length: 5, rawSha256: "h1", state: "new", message: "可新增" },
    { ordinal: 2, rawText: "第一条原文", excerptHead: "第一条原文", excerptTail: "第一条原文", length: 5, rawSha256: "h1", state: "exact_duplicate", message: "与本批次第 1 条完全重复", duplicateOrdinal: 1 },
    { ordinal: 3, rawText: "", excerptHead: "", excerptTail: "", length: 0, rawSha256: "h3", state: "invalid", message: "原文不能为空。" },
  ],
}

function result(overrides: Partial<BatchCommitResult> = {}): BatchCommitResult {
  return {
    batchId: "batch-1",
    productId: "product-1",
    total: 3,
    created: 1,
    skipped: 1,
    failed: 1,
    invalid: 0,
    pending: 0,
    items: [
      { ordinal: 1, state: "created", caseId: "case-new" },
      { ordinal: 2, state: "skipped" },
      { ordinal: 3, state: "failed", error: "写入失败，请重试。" },
    ],
    ...overrides,
  }
}

describe("P4.1 批量录入", () => {
  it("粘贴文本 → 预览首尾/长度/计数 → 明确允许重复 → 提交 → BatchStatus → 重试失败项", async () => {
    const previewCall = vi.fn((_req: unknown) => ok(preview))
    let commitResult = result()
    const statusResult = result()
    let retryResult = result({ failed: 0, created: 2, skipped: 1, items: [{ ordinal: 1, state: "created", caseId: "case-new" }, { ordinal: 2, state: "skipped" }, { ordinal: 3, state: "created", caseId: "case-retry" }] })
    const commit = vi.fn((_req: unknown) => ok(commitResult))
    const status = vi.fn((_id: string) => ok(statusResult))
    const retry = vi.fn((_id: string) => ok(retryResult))
    installBridge({
      ProductList: () => ok([makeProduct()]),
      BatchPreview: previewCall,
      BatchCommit: commit,
      BatchStatus: status,
      BatchRetry: retry,
    })
    const { wrapper } = await mountApp("/knowledge")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有原始案例"))

    await clickAria("批量录入案例")
    await vi.waitFor(() => expect(bodyText()).toContain("批量录入案例"))
    setField(byId<HTMLSelectElement>("batch-product"), "product-1")
    setField(byId<HTMLTextAreaElement>("batch-text"), "第一条原文\n---\n第一条原文\n---\n")
    setField(byId<HTMLInputElement>("batch-source-url"), "https://example.com/source")
    setField(byId<HTMLInputElement>("batch-note"), "批量测试")
    await settle()

    await clickAria("生成批量导入预览")
    await vi.waitFor(() => expect(previewCall).toHaveBeenCalledTimes(1))
    expect(previewCall.mock.calls[0][0]).toEqual({
      productId: "product-1",
      text: "第一条原文\n---\n第一条原文\n---\n",
      mode: "delimiter",
      delimiter: "---",
      sourceUrl: "https://example.com/source",
      note: "批量测试",
    })
    await vi.waitFor(() => expect(bodyText()).toContain("预览结果"))
    expect(bodyText()).toContain("完全重复 1")
    expect(bodyText()).toContain("同源 1")
    expect(bodyText()).toContain("无效 1")
    expect(bodyText()).toContain("5 字")
    expect(bodyText()).toContain("与本批次第 1 条完全重复")
    expect(bodyText()).toContain("原文不能为空。")
    const allow = byId<HTMLInputElement>("batch-allow-duplicates")
    expect(allow.checked).toBe(false)

    allow.click()
    await settle()
    await clickAria("确认批量导入")
    await vi.waitFor(() => expect(commit).toHaveBeenCalledTimes(1))
    const commitArg = commit.mock.calls[0][0] as Record<string, unknown>
    expect(commitArg).toEqual(expect.objectContaining({
      productId: "product-1",
      mode: "delimiter",
      delimiter: "---",
      sourceKind: "paste",
      allowDuplicates: true,
    }))
    expect(typeof commitArg.batchId).toBe("string")
    expect(String(commitArg.batchId).length).toBeGreaterThan(8)
    const batchId = String(commitArg.batchId)

    await vi.waitFor(() => expect(bodyText()).toContain("导入结果"))
    expect(bodyText()).toContain("已创建 1")
    expect(bodyText()).toContain("失败 1")
    expect(bodyText()).toContain("写入失败，请重试。")

    await clickAria("刷新批次状态")
    await vi.waitFor(() => expect(status).toHaveBeenCalledWith(batchId))
    await vi.waitFor(() => expect(bodyText()).toContain("失败 1"))

    await clickAria("重试失败项")
    await vi.waitFor(() => expect(retry).toHaveBeenCalledWith(batchId))
    await vi.waitFor(() => expect(bodyText()).toContain("已创建 2"))
    expect(bodyText()).toContain("已重试失败项并刷新批次状态。")
  })

  it("通过 FileReader 读取本地 .md 文本，提交 sourceKind=markdown；预览错误原样展示", async () => {
    const markdown = "第一条 markdown 原文\n---\n第二条 markdown 原文"
    const previewCall = vi.fn((_req: unknown) => ok({ ...preview, total: 2, newCount: 2, duplicateCount: 0, sameSourceCount: 0, invalidCount: 0, items: preview.items.slice(0, 2) }))
    const commit = vi.fn((_req: unknown) => ok(result({ total: 2, created: 2, skipped: 0, failed: 0, invalid: 0, items: [{ ordinal: 1, state: "created", caseId: "c1" }, { ordinal: 2, state: "created", caseId: "c2" }] })))
    installBridge({ ProductList: () => ok([makeProduct()]), BatchPreview: previewCall, BatchCommit: commit })
    const { wrapper } = await mountApp("/knowledge")
    await clickAria("批量录入案例")
    await vi.waitFor(() => expect(document.querySelector('input[type="file"]')).toBeTruthy())

    const fileInput = document.querySelector('input[type="file"]') as HTMLInputElement
    const file = new File([markdown], "prompts.md", { type: "text/markdown" })
    Object.defineProperty(fileInput, "files", { value: [file], configurable: true })
    fileInput.dispatchEvent(new Event("change", { bubbles: true }))
    await vi.waitFor(() => expect((byId<HTMLTextAreaElement>("batch-text")).value).toBe(markdown))
    expect(bodyText()).toContain("已读取本地文件 prompts.md")
    expect(bodyText()).toContain("当前来源类型：markdown")

    setField(byId<HTMLSelectElement>("batch-product"), "product-1")
    await settle()
    await clickAria("生成批量导入预览")
    await vi.waitFor(() => expect(previewCall).toHaveBeenCalledTimes(1))
    expect(previewCall.mock.calls[0][0]).toEqual(expect.objectContaining({ text: markdown }))
    await vi.waitFor(() => expect(bodyText()).toContain("预览结果"))
    await clickAria("确认批量导入")
    await vi.waitFor(() => expect(commit).toHaveBeenCalledTimes(1))
    expect(commit.mock.calls[0][0]).toEqual(expect.objectContaining({ sourceKind: "markdown" }))
    await vi.waitFor(() => expect(bodyText()).toContain("导入结果"))
  })

  it("BatchPreview 校验失败时留在编辑步骤并展示后端错误", async () => {
    const previewCall = vi.fn(() => fail("分隔符必须独占一行且不能包含换行。", "INVALID_INPUT"))
    installBridge({ ProductList: () => ok([makeProduct()]), BatchPreview: previewCall })
    const { wrapper } = await mountApp("/knowledge")
    await clickAria("批量录入案例")
    setField(byId<HTMLTextAreaElement>("batch-text"), "文本")
    setField(byId<HTMLInputElement>("batch-delimiter"), "bad\nline")
    await settle()
    await clickAria("生成批量导入预览")
    await vi.waitFor(() => expect(previewCall).toHaveBeenCalled())
    await vi.waitFor(() => expect(bodyText()).toContain("分隔符必须独占一行且不能包含换行。"))
    expect(bodyText()).not.toContain("预览结果")
    expect(wrapper.text()).toContain("批量录入")
  })

  it("预览请求挂起时修改的文本/来源不会进入确认提交（commit 使用已预览快照）", async () => {
    let resolvePreview!: (value: unknown) => void
    const previewCall = vi.fn(() => new Promise((resolve) => { resolvePreview = resolve }))
    const commit = vi.fn((_req: unknown) => ok(result()))
    installBridge({ ProductList: () => ok([makeProduct()]), BatchPreview: previewCall, BatchCommit: commit })
    await mountApp("/knowledge")
    await clickAria("批量录入案例")
    await vi.waitFor(() => expect(bodyText()).toContain("批量录入案例"))
    setField(byId<HTMLSelectElement>("batch-product"), "product-1")
    setField(byId<HTMLTextAreaElement>("batch-text"), "预览时的旧文本")
    setField(byId<HTMLInputElement>("batch-source-url"), "https://example.com/old")
    await settle()
    await clickAria("生成批量导入预览")
    expect(previewCall).toHaveBeenCalledTimes(1)
    expect(byId<HTMLTextAreaElement>("batch-text").disabled).toBe(true)
    // Even a programmatic edit while the preview request is in flight must not leak into commit.
    setField(byId<HTMLTextAreaElement>("batch-text"), "预览之后才改的新文本")
    setField(byId<HTMLInputElement>("batch-source-url"), "https://example.com/new")
    await settle()
    resolvePreview(ok(preview))
    await vi.waitFor(() => expect(bodyText()).toContain("预览结果"))
    await clickAria("确认批量导入")
    await vi.waitFor(() => expect(commit).toHaveBeenCalledTimes(1))
    const arg = commit.mock.calls[0][0] as Record<string, unknown>
    expect(arg.text).toBe("预览时的旧文本")
    expect(arg.sourceUrl).toBe("https://example.com/old")
    expect(arg.productId).toBe("product-1")
  })

  it("结果步骤刷新/重试进行中，“完成”按钮不得绕过 busy 锁关闭弹窗", async () => {
    let resolveStatus!: (value: unknown) => void
    const status = vi.fn(() => new Promise((resolve) => { resolveStatus = resolve }))
    installBridge({
      ProductList: () => ok([makeProduct()]),
      BatchPreview: () => ok(preview),
      BatchCommit: () => ok(result()),
      BatchStatus: status,
    })
    await mountApp("/knowledge")
    await clickAria("批量录入案例")
    setField(byId<HTMLSelectElement>("batch-product"), "product-1")
    setField(byId<HTMLTextAreaElement>("batch-text"), "第一条原文")
    await settle()
    await clickAria("生成批量导入预览")
    await vi.waitFor(() => expect(bodyText()).toContain("预览结果"))
    await clickAria("确认批量导入")
    await vi.waitFor(() => expect(bodyText()).toContain("导入结果"))
    await clickAria("刷新批次状态")
    expect(status).toHaveBeenCalledTimes(1)
    const done = document.body.querySelector<HTMLButtonElement>('[aria-label="完成批量导入"]')!
    expect(done.disabled).toBe(true)
    done.click()
    await settle()
    expect(bodyText()).toContain("导入结果")
    resolveStatus(ok(result()))
    await vi.waitFor(() => expect(done.disabled).toBe(false))
    done.click()
    await settle()
    expect(bodyText()).not.toContain("导入结果")
  })

})
