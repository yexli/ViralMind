import { describe, expect, it, vi } from "vitest"
import { installBridge, makeProduct, mountApp, ok, settle } from "./helpers/harness"

describe("ProductDetailView load race", () => {
  it("ignores an older ProductGet response that arrives after the newer product", async () => {
    const pending: Record<string, Array<(value: unknown) => void>> = {}
    const productGet = vi.fn((id: string) => new Promise((resolve) => {
      ;(pending[id] ??= []).push(resolve)
    }))
    installBridge({ ProductGet: productGet })
    const { wrapper, router } = await mountApp("/products/product-old")
    await vi.waitFor(() => expect(pending["product-old"]?.length).toBeGreaterThan(0))
    await router.push("/products/product-new")
    await vi.waitFor(() => expect(pending["product-new"]?.length).toBeGreaterThan(0))
    pending["product-new"].shift()!(ok(makeProduct({ id: "product-new", name: "新产品" })))
    await vi.waitFor(() => expect(wrapper.text()).toContain("新产品"))
    pending["product-old"].shift()!(ok(makeProduct({ id: "product-old", name: "旧产品" })))
    await settle(3)
    expect(wrapper.text()).toContain("新产品")
    expect(wrapper.text()).not.toContain("旧产品")
  })
})
