import { afterEach, describe, expect, it, vi } from "vitest"
import { ApiError, api, errorMessage, unwrapResult } from "../services/api"
import type { ProductInput } from "../types"
import { clearBridge, fail, installBridge, makeProduct, ok } from "./helpers/harness"

const sampleInput: ProductInput = {
  name: "测试产品",
  description: "",
  imageAssetId: "asset-1",
  tags: ["户外"],
  facts: [],
}

afterEach(() => {
  clearBridge()
})

describe("APIResult 解包", () => {
  it("ok=true 时返回 data", async () => {
    const product = makeProduct()
    installBridge({ ProductList: () => ok([product]) })
    await expect(api.productList()).resolves.toEqual([product])
  })

  it("ok=false 时抛出后端真实 message", async () => {
    installBridge({ ProductSave: () => fail("请填写产品名称。", "INVALID_INPUT") })
    await expect(api.productSave(sampleInput)).rejects.toMatchObject({
      name: "ApiError",
      message: "请填写产品名称。",
      code: "INVALID_INPUT",
      retryable: false,
    })
  })

  it("保留 retryable，并在 message 为空时使用兜底文案", () => {
    let caught: unknown
    try {
      unwrapResult({ ok: false, error: { code: "INTERNAL", message: "  ", retryable: true } })
    } catch (error) {
      caught = error
    }
    expect(caught).toBeInstanceOf(ApiError)
    expect((caught as ApiError).message).toBe("操作未完成，请稍后重试。")
    expect((caught as ApiError).retryable).toBe(true)
    expect((caught as ApiError).code).toBe("INTERNAL")
  })

  it("缺少 Wails 桥时给出可操作的提示", async () => {
    clearBridge()
    await expect(api.productList()).rejects.toMatchObject({ code: "BRIDGE_UNAVAILABLE" })
    await expect(api.productList()).rejects.toThrow("无法连接本地服务")
  })

  it("桥接抛错时保留错误 message", async () => {
    installBridge({
      ProductList: () => {
        throw new Error("进程通信失败")
      },
    })
    await expect(api.productList()).rejects.toThrow("进程通信失败")
  })

  it("响应结构异常时拒绝继续", async () => {
    installBridge({ ProductList: () => ({ data: [] }) })
    await expect(api.productList()).rejects.toThrow("无法识别的响应")
  })

  it("ProductList 的 data 不是数组时抛出格式错误", async () => {
    installBridge({ ProductList: () => ok({ nope: true }) })
    await expect(api.productList()).rejects.toMatchObject({ code: "INVALID_RESPONSE" })
  })
})

describe("具体桥接方法", () => {
  it("GetHealth 直接返回状态对象并规范化字段", async () => {
    installBridge({
      GetHealth: () => ({ status: "ready", version: "1.3.1", schemaVersion: 4, dataDir: "D:/vm" }),
    })
    await expect(api.getHealth()).resolves.toEqual({
      status: "ready",
      version: "1.3.1",
      schemaVersion: 4,
      dataDir: "D:/vm",
      error: undefined,
    })
  })

  it("AssetDataURL 解包 data URL，并透传 assetId", async () => {
    const handler = vi.fn((_id: string) => ok("data:image/png;base64,AAAA"))
    installBridge({ AssetDataURL: handler })
    await expect(api.assetDataURL("asset-9")).resolves.toBe("data:image/png;base64,AAAA")
    expect(handler).toHaveBeenCalledWith("asset-9")
  })

  it("ProductDelete 调用时传入 confirmed=true", async () => {
    const handler = vi.fn((_id: string, _confirmed: boolean) => ok(null))
    installBridge({ ProductDelete: handler })
    await api.productDelete("p-1", true)
    expect(handler).toHaveBeenCalledWith("p-1", true)
  })

  it("AssetImportImage 的错误会原样展示", async () => {
    installBridge({
      AssetImportImage: () => fail("仅支持 PNG、JPG 或 WebP 图片，已按文件内容校验。", "INVALID_IMAGE"),
    })
    await expect(api.assetImportImage("data:image/png;base64,AAAA")).rejects.toThrow(
      "仅支持 PNG、JPG 或 WebP 图片，已按文件内容校验。",
    )
  })

  it("errorMessage 能从 Error、字符串和对象中提取消息", () => {
    expect(errorMessage(new Error("错误A"))).toBe("错误A")
    expect(errorMessage("错误B")).toBe("错误B")
    expect(errorMessage({ message: "错误C" })).toBe("错误C")
    expect(errorMessage(null, "兜底")).toBe("兜底")
  })
})
