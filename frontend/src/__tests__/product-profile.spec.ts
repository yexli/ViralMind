import { describe, expect, it, vi } from "vitest"
import type { CreativeProfile } from "../types"
import { bodyText, clickAria, fail, installBridge, makeProduct, mountApp, ok } from "./helpers/harness"

const axisDefs = [
  ["pain_contrast", "痛点与反差"],
  ["immersive_quality", "沉浸与质感"],
  ["real_life", "真实生活"],
  ["story_twist", "故事与反转"],
  ["challenge_experiment", "挑战与实验"],
  ["humor_persona", "幽默与拟人"],
] as const

function makeProfile(overrides: Partial<CreativeProfile> = {}): CreativeProfile {
  return {
    productId: "product-1",
    productName: "测试产品",
    dictionaryVersion: "analysis-dict-1",
    totalCases: 10,
    analyzedCases: 6,
    pendingCases: 2,
    failedCases: 2,
    unclassifiedCases: 1,
    otherCases: 1,
    coveragePercent: 60,
    scaleMax: 3,
    axes: [
      { code: "pain_contrast", label: "痛点与反差", count: 3, share: 50, isGap: false },
      { code: "immersive_quality", label: "沉浸与质感", count: 2, share: 33.3, isGap: false },
      { code: "real_life", label: "真实生活", count: 1, share: 16.7, isGap: false },
      { code: "story_twist", label: "故事与反转", count: 0, share: 0, isGap: true },
      { code: "challenge_experiment", label: "挑战与实验", count: 0, share: 0, isGap: true },
      { code: "humor_persona", label: "幽默与拟人", count: 0, share: 0, isGap: true },
    ],
    gaps: [
      { code: "story_twist", label: "故事与反转", count: 0, share: 0, isGap: true },
      { code: "challenge_experiment", label: "挑战与实验", count: 0, share: 0, isGap: true },
      { code: "humor_persona", label: "幽默与拟人", count: 0, share: 0, isGap: true },
    ],
    computedAt: "2026-05-05T08:00:00Z",
    ...overrides,
  }
}

const norm = (value: string): string => value.replace(/\s+/g, " ")

describe("可选：产品详情 · ProfileGet 动态创意画像", () => {
  it("用真实 ProfileGet 展示六类画像、覆盖分母与未分析/未分类/失败/空白，百分比全部来自后端", async () => {
    const profileGet = vi.fn(() => ok(makeProfile()))
    installBridge({ ProductGet: () => ok(makeProduct()), ProfileGet: profileGet })
    const { wrapper } = await mountApp("/products/product-1")

    await vi.waitFor(() => expect(profileGet).toHaveBeenCalledWith("product-1"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("覆盖 6 / 10 条"))
    const text = norm(wrapper.text())
    expect(text).toContain("覆盖率 60%（已分析 ÷ 全部案例）")
    expect(text).toContain("覆盖分母：全部案例 10 条")
    expect(text).toContain("未分析 4")
    expect(text).toContain("待分析 2")
    expect(text).toContain("失败 2")
    expect(text).toContain("已分析但未分类 1")
    expect(text).toContain("其他 1")
    for (const [, label] of axisDefs) expect(text).toContain(label)
    expect(text).toContain("3 条 · 占已分析 50%")
    expect(text).toContain("2 条 · 占已分析 33.3%")
    expect(text).toContain("1 条 · 占已分析 16.7%")
    expect((text.match(/空白 · 0 条/g) || []).length).toBe(3)
    expect(text).toContain("空白类目：")
    expect(text).toContain("字典 analysis-dict-1")
    expect(text).not.toContain("暂无有效分析")
  })

  it("ProfileGet 空数据如实显示 0/0 和六类空白，不画假分布", async () => {
    const zeroAxes = axisDefs.map(([code, label]) => ({ code, label, count: 0, share: 0, isGap: true }))
    installBridge({
      ProductGet: () => ok(makeProduct()),
      ProfileGet: () => ok(makeProfile({
        totalCases: 0,
        analyzedCases: 0,
        pendingCases: 0,
        failedCases: 0,
        unclassifiedCases: 0,
        otherCases: 0,
        coveragePercent: 0,
        scaleMax: 0,
        axes: zeroAxes,
        gaps: zeroAxes,
      })),
    })
    const { wrapper } = await mountApp("/products/product-1")
    await vi.waitFor(() => expect(wrapper.text()).toContain("覆盖 0 / 0 条"))
    expect(wrapper.text()).toContain("还没有案例")
    expect(wrapper.text()).toContain("未分析 0")
    expect(wrapper.text()).toContain("空白类目：")
    expect(wrapper.text()).not.toContain("覆盖率 0%")
  })

  it("ProfileGet 失败显示后端错误，重试后展示真实结果", async () => {
    const profileGet = vi.fn()
      .mockReturnValueOnce(fail("产品不存在或已删除。", "NOT_FOUND"))
      .mockReturnValue(ok(makeProfile({ totalCases: 1, analyzedCases: 1, pendingCases: 0, failedCases: 0, unclassifiedCases: 0, otherCases: 0, coveragePercent: 100 })))
    installBridge({ ProductGet: () => ok(makeProduct()), ProfileGet: profileGet })
    const { wrapper } = await mountApp("/products/product-1")
    await vi.waitFor(() => expect(wrapper.text()).toContain("产品不存在或已删除。"))
    await clickAria("重试读取创意画像")
    await vi.waitFor(() => expect(wrapper.text()).toContain("覆盖 1 / 1 条"))
  })
})
