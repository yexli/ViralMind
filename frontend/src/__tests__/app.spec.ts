import { describe, expect, it } from "vitest"
import { mount } from "@vue/test-utils"
import App from "../App.vue"

describe("application smoke", () => {
  it("renders the independent ViralMind shell without sample data", () => {
    const wrapper = mount(App)
    expect(wrapper.text()).toContain("ViralMind AI")
    expect(wrapper.text()).toContain("创意工作台")
    expect(wrapper.text()).not.toContain("折叠手持风扇")
  })
})
