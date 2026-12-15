<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useId } from "vue"
import { X } from "@lucide/vue"
import { useFocusTrap } from "../composables/useFocusTrap"
import { useUiStore } from "../stores/ui"

const props = defineProps<{ title: string; wide?: boolean; locked?: boolean }>()
const emit = defineEmits<{ (e: "close"): void }>()

const modal = ref<HTMLElement | null>(null)
const titleId = useId()
const ui = useUiStore()

function requestClose(): void {
  if (!props.locked) emit("close")
}

useFocusTrap(modal, requestClose)

onMounted(() => ui.modalOpened())
onBeforeUnmount(() => ui.modalClosed())
</script>

<template>
  <Teleport to="body">
    <div class="scrim" @mousedown.self="requestClose">
      <section
        ref="modal"
        class="modal"
        :class="{ wide }"
        role="dialog"
        aria-modal="true"
        :aria-labelledby="titleId"
        tabindex="-1"
      >
        <div class="between mhead">
          <h2 :id="titleId">{{ title }}</h2>
          <button type="button" class="tool" aria-label="关闭弹窗" @click="requestClose">
            <X :size="18" aria-hidden="true" />
          </button>
        </div>
        <div class="inner"><slot /></div>
        <div v-if="$slots.footer" class="foot"><slot name="footer" /></div>
      </section>
    </div>
  </Teleport>
</template>
