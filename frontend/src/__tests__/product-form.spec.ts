import { describe, expect, it, vi } from "vitest"
import type { ProductInput } from "../types"
import {
  bodyText,
  byId,
  clickAria,
  fail,
  findByAriaLabel,
  installBridge,
  makeAsset,
  makeProduct,
  mountApp,
  ok,
  setField,
  settle,
} from "./helpers/harness"

async function openCreateModal() {
  installBridge({
    ProductList: () => ok([]),
    AssetImportImage: () => ok(makeAsset({ id: "asset-new" })),
    ProductSave: () => ok(makeProduct({ id: "p-new", name: "新产品" })),
    ProductGet: (id: string) => ok(makeProduct({ id, name: "新产品" })),
  })
  const mounted = await mountApp("/products")
  await vi.waitFor(() => expect(mounted.wrapper.text()).toContain("还没有产品"))
  await clickAria("新增产品")
  await vi.waitFor(() => expect(document.getElementById("product-name")).toBeTruthy())
  return mounted
}

function addKeydown(el: HTMLElement, key: string): void {
  el.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true }))
}

describe("新增产品表单校验", () => {
  it("空提交显示必填校验且不调用 ProductSave", async () => {
    const save = vi.fn((_input: ProductInput) => ok(makeProduct({ id: "unused" })))
    installBridge({ ProductList: () => ok([]), ProductSave: save })
    const { wrapper } = await mountApp("/products")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有产品"))

    await clickAria("新增产品")
    await vi.waitFor(() => expect(document.getElementById("product-name")).toBeTruthy())
    const unlabeled = Array.from(document.querySelectorAll("button")).filter(
      (button) => !(button.getAttribute("aria-label") || "").trim(),
    )
    expect(unlabeled).toHaveLength(0)
    await clickAria("保存产品")

    expect(save).not.toHaveBeenCalled()
    expect(bodyText()).toContain("请填写产品名称。")
    expect(bodyText()).toContain("请先选择产品白底图。")
    expect(bodyText()).toContain("请至少添加一个产品标签。")
    expect(document.body.querySelector('[role="dialog"]')).toBeTruthy()

    setField(byId<HTMLInputElement>("product-name"), "测试产品")
    await settle()
    await clickAria("保存产品")
    expect(save).not.toHaveBeenCalled()
    expect(bodyText()).toContain("请先选择产品白底图。")
  })

  it("导入图片后才要求白底确认，未确认仍不能提交", async () => {
    const save = vi.fn((_input: ProductInput) => ok(makeProduct({ id: "unused" })))
    installBridge({
      ProductList: () => ok([]),
      AssetImportImage: () => ok(makeAsset({ id: "asset-new" })),
      ProductSave: save,
    })
    const { wrapper } = await mountApp("/products")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有产品"))
    await clickAria("新增产品")
    await vi.waitFor(() => expect(document.getElementById("product-name")).toBeTruthy())

    setField(byId<HTMLInputElement>("product-name"), "测试产品")
    const tagInput = byId<HTMLInputElement>("product-tags")
    setField(tagInput, "户外")
    addKeydown(tagInput, "Enter")
    await settle()

    const fileInput = document.body.querySelector<HTMLInputElement>('input[type="file"]')
    expect(fileInput).toBeTruthy()
    const file = new File(["fake-image"], "cup.png", { type: "image/png" })
    Object.defineProperty(fileInput, "files", { value: [file], configurable: true })
    fileInput?.dispatchEvent(new Event("change", { bubbles: true }))
    await vi.waitFor(() => expect(document.body.querySelector("img.form-preview")).toBeTruthy())

    await clickAria("保存产品")
    expect(save).not.toHaveBeenCalled()
    expect(bodyText()).toContain("请先确认产品图片为白底图。")

    byId<HTMLInputElement>("product-white-confirm").click()
    await settle()
    expect(bodyText()).not.toContain("请先确认产品图片为白底图。")
  })
})

describe("新增产品提交流程", () => {
  it("读取文件→AssetImportImage→预览；标签回车/逗号添加；事实可增删；提交 ProductSave", async () => {
    const asset = makeAsset({ id: "asset-new", mime: "image/png", width: 1024, height: 1024, size: 4096 })
    const imported = vi.fn((_dataURL: string) => ok(asset))
    const save = vi.fn((_input: ProductInput) =>
      ok(
        makeProduct({
          id: "p-new",
          name: "轻量折叠杯",
          imageAssetId: "asset-new",
          facts: [
            { id: "nf-1", kind: "confirmed", text: "可折叠收纳" },
            { id: "nf-2", kind: "forbidden", text: "永久保温" },
            { id: "nf-3", kind: "forbidden", text: "零甲醛" },
          ],
        }),
      ),
    )
    installBridge({
      ProductList: () => ok([]),
      AssetImportImage: imported,
      ProductSave: save,
      ProductGet: () => ok(makeProduct({ id: "p-new", name: "轻量折叠杯", imageAssetId: "asset-new" })),
    })

    const { wrapper, router } = await mountApp("/products")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有产品"))
    await clickAria("新增产品")
    await vi.waitFor(() => expect(document.getElementById("product-name")).toBeTruthy())

    setField(byId<HTMLInputElement>("product-name"), "轻量折叠杯")
    setField(byId<HTMLTextAreaElement>("product-description"), "适合通勤与户外。")

    const tagInput = byId<HTMLInputElement>("product-tags")
    setField(tagInput, "户外")
    addKeydown(tagInput, "Enter")
    await settle()
    setField(tagInput, "饮水,通勤")
    await settle()
    expect(bodyText()).toContain("户外")
    expect(findByAriaLabel("移除标签 户外")).toBeTruthy()
    expect(findByAriaLabel("移除标签 饮水")).toBeTruthy()
    expect(findByAriaLabel("移除标签 通勤")).toBeTruthy()

    const fileInput = document.body.querySelector<HTMLInputElement>('input[type="file"]')
    const file = new File(["fake-image-bytes"], "cup.png", { type: "image/png" })
    Object.defineProperty(fileInput, "files", { value: [file], configurable: true })
    fileInput?.dispatchEvent(new Event("change", { bubbles: true }))

    await vi.waitFor(() => expect(document.body.querySelector("img.form-preview")).toBeTruthy(), { timeout: 3000 })
    expect(imported).toHaveBeenCalledTimes(1)
    expect(imported.mock.calls[0][0].startsWith("data:image/png;base64,")).toBe(true)
    expect(bodyText()).toContain("PNG · 1024 × 1024 px · 4 KB")

    byId<HTMLInputElement>("product-white-confirm").click()
    await settle()

    setField(findByAriaLabel("已确认卖点 1") as HTMLInputElement, "可折叠收纳")
    await clickAria("添加已确认卖点")
    setField(findByAriaLabel("已确认卖点 2") as HTMLInputElement, "一次装 500 毫升")
    await clickAria("删除已确认卖点 2")

    await clickAria("添加禁用说法")
    setField(findByAriaLabel("禁用说法 1") as HTMLInputElement, "永久保温")
    setField(findByAriaLabel("禁用说法 2") as HTMLInputElement, "零甲醛")
    await settle()

    await clickAria("保存产品")
    await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(1))

    const payload = save.mock.calls[0][0]
    expect(payload).toMatchObject({
      name: "轻量折叠杯",
      description: "适合通勤与户外。",
      imageAssetId: "asset-new",
      tags: ["户外", "饮水", "通勤"],
    })
    expect(payload.id).toBeUndefined()
    expect(payload.facts).toEqual([
      { kind: "confirmed", text: "可折叠收纳" },
      { kind: "forbidden", text: "永久保温" },
      { kind: "forbidden", text: "零甲醛" },
    ])

    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe("/products/p-new"))
    expect(bodyText()).toContain("产品概览")
  })

  it("图片导入的后端错误会展示在表单内", async () => {
    installBridge({
      ProductList: () => ok([]),
      AssetImportImage: () => fail("仅支持 PNG、JPG 或 WebP 图片，已按文件内容校验。", "INVALID_IMAGE"),
    })
    const { wrapper } = await mountApp("/products")
    await vi.waitFor(() => expect(wrapper.text()).toContain("还没有产品"))
    await clickAria("新增产品")
    await vi.waitFor(() => expect(document.getElementById("product-name")).toBeTruthy())

    const fileInput = document.body.querySelector<HTMLInputElement>('input[type="file"]')
    const file = new File(["not-an-image"], "bad.png", { type: "image/png" })
    Object.defineProperty(fileInput, "files", { value: [file], configurable: true })
    fileInput?.dispatchEvent(new Event("change", { bubbles: true }))

    await vi.waitFor(() =>
      expect(bodyText()).toContain("仅支持 PNG、JPG 或 WebP 图片，已按文件内容校验。"),
    )
    expect(document.body.querySelector("img.form-preview")).toBeNull()
  })
})

describe("编辑产品表单", () => {
  async function mountEdit() {
    const product = makeProduct({
      id: "p-edit",
      name: "旧名称",
      imageAssetId: "asset-1",
      revision: 2,
      tags: [{ id: "tag-1", name: "户外" }],
      facts: [
        { id: "fact-1", kind: "confirmed", text: "可折叠，方便收纳" },
        { id: "fact-2", kind: "forbidden", text: "永久续航" },
      ],
      image: makeAsset({ id: "asset-1" }),
    })
    const save = vi.fn((input: ProductInput): unknown =>
      ok({
        ...product,
        name: input.name,
        description: input.description,
        imageAssetId: input.imageAssetId,
        tags: input.tags.map((name, index) => ({ id: "tag-" + (index + 1), name })),
        facts: input.facts.map((fact, index) => ({ ...fact, id: fact.id || "new-fact-" + index })),
        revision: 3,
        updatedAt: "2026-05-03T00:00:00Z",
      }),
    )
    installBridge({
      ProductList: () => ok([product]),
      ProductGet: () => ok(product),
      ProductSave: save,
    })
    const mounted = await mountApp("/products/p-edit")
    await vi.waitFor(() => expect(mounted.wrapper.text()).toContain("旧名称"))
    await clickAria("编辑产品")
    await vi.waitFor(() => expect(document.getElementById("product-name")).toBeTruthy())
    return { ...mounted, product, save }
  }

  it("回填字段并在 ProductSave 中保留已有 facts id", async () => {
    const { save, router } = await mountEdit()
    expect((byId<HTMLInputElement>("product-name") as HTMLInputElement).value).toBe("旧名称")
    expect((findByAriaLabel("已确认卖点 1") as HTMLInputElement).value).toBe("可折叠，方便收纳")
    expect((findByAriaLabel("禁用说法 1") as HTMLInputElement).value).toBe("永久续航")

    setField(byId<HTMLInputElement>("product-name"), "新名称")
    byId<HTMLInputElement>("product-white-confirm").click()
    await settle()

    await clickAria("保存产品")
    await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(1))

    const payload = save.mock.calls[0][0]
    expect(payload.id).toBe("p-edit")
    expect(payload.name).toBe("新名称")
    expect(payload.facts).toEqual([
      { id: "fact-1", kind: "confirmed", text: "可折叠，方便收纳" },
      { id: "fact-2", kind: "forbidden", text: "永久续航" },
    ])

    await vi.waitFor(() => expect(bodyText()).toContain("新名称"))
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()
    expect(router.currentRoute.value.path).toBe("/products/p-edit")
  })

  it("后端 ProductSave 校验错误会原样显示且弹窗保持打开", async () => {
    const { save } = await mountEdit()
    save.mockImplementation(() => fail("产品名称不能超过 80 个字符。", "INVALID_INPUT"))

    byId<HTMLInputElement>("product-white-confirm").click()
    await settle()
    await clickAria("保存产品")
    await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(1))

    await vi.waitFor(() => expect(bodyText()).toContain("产品名称不能超过 80 个字符。"))
    expect(document.body.querySelector('[role="dialog"]')).toBeTruthy()
    expect(bodyText()).toContain("产品名称")
  })
})
