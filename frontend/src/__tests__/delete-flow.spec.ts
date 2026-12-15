import { describe, expect, it, vi } from "vitest"
import {
  bodyText,
  clickAria,
  fail,
  installBridge,
  makeProduct,
  mountApp,
  ok,
  queryByAriaLabel,
} from "./helpers/harness"

describe("产品删除：先检查影响，再二次确认", () => {
  it("有关联案例时显示阻止依据且不能强删", async () => {
    const product = makeProduct({ id: "p-del", name: "被引用的产品" })
    const impact = {
      productId: "p-del",
      name: product.name,
      caseCount: 2,
      canDelete: false,
      reason: "此产品关联 2 条原始案例。请先重新关联或处理这些案例后再删除。",
    }
    const impactFn = vi.fn((_id: string) => ok(impact))
    const deleteFn = vi.fn((_id: string, _confirmed: boolean) => ok(null))
    installBridge({
      ProductList: () => ok([product]),
      ProductGet: () => ok(product),
      ProductDeleteImpact: impactFn,
      ProductDelete: deleteFn,
    })

    const { wrapper, router } = await mountApp("/products/p-del")
    await vi.waitFor(() => expect(wrapper.text()).toContain("被引用的产品"))
    await clickAria("删除产品")
    await vi.waitFor(() => expect(bodyText()).toContain("暂时无法删除产品"))

    expect(impactFn).toHaveBeenCalledWith("p-del")
    expect(bodyText()).toContain(impact.reason)
    expect(bodyText()).toContain("关联原始案例")
    expect(bodyText()).toContain("2 条")
    expect(queryByAriaLabel("确认删除产品")).toBeNull()
    expect(deleteFn).not.toHaveBeenCalled()
    expect(router.currentRoute.value.path).toBe("/products/p-del")

    await clickAria("关闭无法删除提示")
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()
  })

  it("无案例时要求确认，确认后调用 ProductDelete(id, true) 并返回产品库", async () => {
    const product = makeProduct({ id: "p-del", name: "待删除产品" })
    let list = [product]
    const impactFn = vi.fn((_id: string) =>
      ok({ productId: "p-del", name: product.name, caseCount: 0, canDelete: true, reason: "" }),
    )
    const deleteFn = vi.fn((_id: string, _confirmed: boolean) => {
      list = []
      return ok(null)
    })
    installBridge({
      ProductList: () => ok(list),
      ProductGet: () => ok(product),
      ProductDeleteImpact: impactFn,
      ProductDelete: deleteFn,
    })

    const { wrapper, router } = await mountApp("/products/p-del")
    await vi.waitFor(() => expect(wrapper.text()).toContain("待删除产品"))

    await clickAria("删除产品")
    await vi.waitFor(() => expect(bodyText()).toContain("确认删除产品"))
    expect(deleteFn).not.toHaveBeenCalled()
    expect(bodyText()).toContain("已检查关联依赖：该产品当前没有关联的原始案例。")

    await clickAria("确认删除产品")
    await vi.waitFor(() => expect(deleteFn).toHaveBeenCalledWith("p-del", true))
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe("/products"))
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有产品"))
    expect(impactFn).toHaveBeenCalledTimes(1)
  })

  it("确认删除时后端仍然拒绝，会展示后端真实错误", async () => {
    const product = makeProduct({ id: "p-del", name: "待删除产品" })
    installBridge({
      ProductList: () => ok([product]),
      ProductGet: () => ok(product),
      ProductDeleteImpact: () =>
        ok({ productId: "p-del", name: product.name, caseCount: 0, canDelete: true, reason: "" }),
      ProductDelete: () =>
        fail("此产品关联 2 条原始案例。请先重新关联或处理这些案例后再删除。", "IN_USE"),
    })

    const { wrapper, router } = await mountApp("/products/p-del")
    await vi.waitFor(() => expect(wrapper.text()).toContain("待删除产品"))
    await clickAria("删除产品")
    await vi.waitFor(() => expect(bodyText()).toContain("确认删除产品"))
    await clickAria("确认删除产品")

    await vi.waitFor(() =>
      expect(bodyText()).toContain("此产品关联 2 条原始案例。请先重新关联或处理这些案例后再删除。"),
    )
    expect(document.body.querySelector('[role="dialog"]')).toBeTruthy()
    expect(router.currentRoute.value.path).toBe("/products/p-del")
  })
})
