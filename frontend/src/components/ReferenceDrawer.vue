<script setup lang="ts">
import { ref } from "vue"
import { X } from "@lucide/vue"
import ReferencePanel from "./ReferencePanel.vue"
import { useFocusTrap } from "../composables/useFocusTrap"
import type { TurnReferenceView } from "../types"

const emit = defineEmits<{
  (e: "close"): void
  (e: "choose"): void
  (e: "open-reference", reference: TurnReferenceView): void
}>()
const panel = ref<HTMLElement | null>(null)

useFocusTrap(panel, () => emit("close"))

function forwardReference(reference: TurnReferenceView): void {
  emit("open-reference", reference)
}
</script>

<template>
  <Teleport to="body">
    <div class="drawer-layer" @mousedown.self="emit('close')">
      <aside
        ref="panel"
        class="drawer-panel"
        role="dialog"
        aria-modal="true"
        aria-label="创意参考"
        tabindex="-1"
      >
        <div class="between drawer-head">
          <h3>创意参考</h3>
          <button type="button" class="tool" aria-label="关闭创意参考" @click="emit('close')">
            <X :size="18" aria-hidden="true" />
          </button>
        </div>
        <ReferencePanel :show-title="false" @choose="emit('choose')" @open-reference="forwardReference" />
      </aside>
    </div>
  </Teleport>
</template>
