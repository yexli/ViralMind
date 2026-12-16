import { createApp, defineComponent, h, nextTick, ref } from "vue"
import { afterEach, describe, expect, it } from "vitest"
import { useFocusTrap } from "../composables/useFocusTrap"

let host: HTMLElement | null = null
let app: ReturnType<typeof createApp> | null = null

const FocusHost = defineComponent({
  setup() {
    const root = ref<HTMLElement | null>(null)
    useFocusTrap(root, () => {})
    return () =>
      h("div", { ref: root, tabindex: -1, "data-testid": "trap" }, [
        h("button", { id: "first" }, "first"),
        h("input", { id: "hidden-file", type: "file", tabindex: -1 }),
        h("button", { id: "last" }, "last"),
      ])
  },
})

async function mountDialog() {
  host = document.createElement("div")
  document.body.appendChild(host)
  app = createApp(FocusHost)
  app.mount(host)
  await nextTick()
  await nextTick()
  return document.getElementById("trap")!
}

afterEach(() => {
  app?.unmount()
  app = null
  host?.remove()
  host = null
})

describe("useFocusTrap", () => {
  it("pulls focus back into the dialog when a click blurred the active control to body", async () => {
    await mountDialog()
    ;(document.activeElement as HTMLElement).blur()
    expect(document.activeElement).toBe(document.body)
    const event = new KeyboardEvent("keydown", { key: "Tab", bubbles: true, cancelable: true })
    window.dispatchEvent(event)
    expect(event.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(document.getElementById("first"))
  })

  it("wraps backwards from outside focus and skips tabindex=-1 file input", async () => {
    await mountDialog()
    ;(document.activeElement as HTMLElement).blur()
    const event = new KeyboardEvent("keydown", { key: "Tab", shiftKey: true, bubbles: true, cancelable: true })
    window.dispatchEvent(event)
    expect(event.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(document.getElementById("last"))
    expect(document.activeElement).not.toBe(document.getElementById("hidden-file"))
  })

  it("wraps forward from the last focusable back to the first", async () => {
    await mountDialog()
    ;(document.getElementById("last") as HTMLElement).focus()
    const event = new KeyboardEvent("keydown", { key: "Tab", bubbles: true, cancelable: true })
    window.dispatchEvent(event)
    expect(event.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(document.getElementById("first"))
  })
})
