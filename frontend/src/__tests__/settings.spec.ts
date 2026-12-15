import { describe, expect, it, vi } from "vitest"
import type { AppSettings } from "../types"
import {
  bodyText,
  byId,
  clickAria,
  installBridge,
  makeSettings,
  mountApp,
  ok,
  setField,
  settle,
} from "./helpers/harness"

describe("系统设置", () => {
  it("数据安全页展示 GetHealth 真实状态，并接入真实备份恢复区", async () => {
    const getHealth = vi.fn(() => ({
      status: "ready",
      version: "0.9.9",
      schemaVersion: 7,
      dataDir: "D:/ViralMind/data",
    }))
    installBridge({ GetHealth: getHealth, ProductList: () => ok([]) })
    const { wrapper } = await mountApp("/settings?tab=data")

    await vi.waitFor(() => expect(wrapper.text()).toContain("软件版本"))
    expect(wrapper.text()).toContain("0.9.9")
    expect(wrapper.text()).toContain("D:/ViralMind/data")
    expect(wrapper.text()).toContain("数据库结构版本")
    expect(wrapper.text()).toContain("本地服务状态")
    expect(wrapper.text()).toContain("正常")
    await vi.waitFor(() => expect(wrapper.text()).toContain("备份与恢复"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("当前没有待生效的恢复。"))
    expect(wrapper.text()).toContain("还没有备份文件")
    expect(wrapper.text()).not.toContain("备份、恢复、导出与图片上传授权尚未接入。")
    expect(getHealth).toHaveBeenCalled()

    await clickAria("刷新本地服务状态")
    expect(getHealth).toHaveBeenCalledTimes(2)
  })

  it("页签可切换：模型管理与知识任务均显示真实空态", async () => {
    installBridge({ GetHealth: () => ({ status: "ready", version: "1.3.1", schemaVersion: 1, dataDir: "D:/vm" }), ProductList: () => ok([]) })
    const { wrapper, router } = await mountApp("/settings")

    await vi.waitFor(() => expect(wrapper.text()).toContain("模型管理"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有模型连接"))
    expect(wrapper.text()).toContain("检测会向所选服务发送合成测试内容与请求")
    expect(wrapper.text()).not.toContain("模型连接、能力检测与角色分配尚未接入。")
    expect(wrapper.text()).not.toMatch(/gpt-4|text-embedding|连接正常|已添加的模型/)

    await clickAria("知识任务")
    await vi.waitFor(() => expect(router.currentRoute.value.query.tab).toBe("tasks"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有知识任务"))
    expect(wrapper.text()).not.toContain("全文索引、向量索引与分析任务的进度、失败原因和重试尚未接入。")

    await clickAria("数据安全")
    await vi.waitFor(() => expect(router.currentRoute.value.query.tab).toBe("data"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("软件版本"))
    expect(router.currentRoute.value.path).toBe("/settings")
  })

  it("创作默认项读取 SettingsGet，并通过 SettingsSave 保存真实设置", async () => {
    const stored = makeSettings({
      defaultMode: "quick",
      defaultScope: "current",
      defaultStrength: "reuse",
      defaultQuantity: 2,
      autoAnalyze: true,
      autoWiki: false,
      visionUploadEnabled: true,
    })
    const save = vi.fn((input: AppSettings) => ok(input))
    installBridge({ SettingsGet: () => ok(stored), SettingsSave: save, ProductList: () => ok([]) })
    const { wrapper, router } = await mountApp("/settings?tab=defaults")

    await vi.waitFor(() => expect(wrapper.text()).toContain("新建创意"))
    await vi.waitFor(() => expect((byId<HTMLSelectElement>("default-mode")).value).toBe("quick"))
    expect((byId<HTMLSelectElement>("default-scope")).value).toBe("current")
    expect((byId<HTMLSelectElement>("default-strength")).value).toBe("reuse")
    expect((byId<HTMLSelectElement>("default-quantity")).value).toBe("2")
    expect((byId<HTMLInputElement>("default-auto-analyze")).checked).toBe(true)
    expect(router.currentRoute.value.query.tab).toBe("defaults")

    setField(byId<HTMLSelectElement>("default-mode"), "smart")
    setField(byId<HTMLSelectElement>("default-strength"), "breakthrough")
    setField(byId<HTMLSelectElement>("default-quantity"), "1")
    byId<HTMLInputElement>("default-auto-wiki").click()
    await settle()

    await clickAria("保存创作默认项")
    await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(1))
    expect(save.mock.calls[0][0]).toEqual({
      ...stored,
      defaultMode: "smart",
      defaultStrength: "breakthrough",
      defaultQuantity: 1,
      autoWiki: true,
    })
    await vi.waitFor(() => expect(bodyText()).toContain("创作默认项已保存。"))
  })

  it("SettingsSave 失败时显示真实错误", async () => {
    installBridge({
      ProductList: () => ok([]),
      SettingsSave: () => ({ ok: false, error: { code: "INVALID_INPUT", message: "一次生成数量只能为 1–3 条。", retryable: false } }),
    })
    const { wrapper } = await mountApp("/settings?tab=defaults")
    await vi.waitFor(() => expect(wrapper.text()).toContain("新建创意"))
    await clickAria("保存创作默认项")
    await vi.waitFor(() => expect(bodyText()).toContain("一次生成数量只能为 1–3 条。"))
  })
})
