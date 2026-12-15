<script setup lang="ts">
import { reactive } from "vue"
import AppModal from "./AppModal.vue"
import { useWorkspaceStore } from "../stores/workspace"
import type { CreativeBrief } from "../types"
import { cloneBrief } from "../utils/labels"

const emit = defineEmits<{ (e: "close"): void }>()
const workspace = useWorkspaceStore()

const restrictions = ["不露脸", "无口播", "单人拍摄", "仅手机拍摄"]
const durations = [15, 20, 30, 45, 60]

const draft = reactive<CreativeBrief>(cloneBrief(workspace.brief))

function toggleRestriction(label: string): void {
  const index = draft.restrictions.indexOf(label)
  if (index >= 0) draft.restrictions.splice(index, 1)
  else draft.restrictions.push(label)
}

function apply(): void {
  workspace.applyBrief(cloneBrief(draft))
  emit("close")
}

function clearDraft(): void {
  draft.durationSec = 0
  draft.audience = ""
  draft.restrictions.splice(0)
  draft.notes = ""
}
</script>

<template>
  <AppModal title="本次创作要求" @close="emit('close')">
    <div class="stack">
      <p>以下内容均可选，仅应用于本次创作及后续迭代。</p>
      <div class="grid">
        <label class="field" for="brief-duration">
          <strong>视频时长</strong>
          <select id="brief-duration" v-model.number="draft.durationSec" class="input">
            <option :value="0">不限定时长</option>
            <option v-for="seconds in durations" :key="seconds" :value="seconds">{{ seconds }} 秒</option>
          </select>
        </label>
        <label class="field" for="brief-audience">
          <strong>目标受众</strong>
          <input id="brief-audience" v-model="draft.audience" class="input" type="text" placeholder="选填" />
        </label>
      </div>

      <div class="field">
        <strong>拍摄限制</strong>
        <div class="row wrap">
          <button
            v-for="item in restrictions"
            :key="item"
            type="button"
            class="chip restriction-chip"
            :class="{ on: draft.restrictions.includes(item) }"
            :aria-pressed="draft.restrictions.includes(item)"
            :aria-label="'拍摄限制：' + item"
            @click="toggleRestriction(item)"
          >
            {{ item }}
          </button>
        </div>
      </div>

      <label class="field" for="brief-notes">
        <strong>补充要求</strong>
        <textarea
          id="brief-notes"
          v-model="draft.notes"
          class="textarea"
          rows="4"
          placeholder="可填写镜头偏好或需要避开的内容"
        ></textarea>
      </label>
    </div>

    <template #footer>
      <button type="button" class="link" aria-label="清空本次创作要求" @click="clearDraft">清空</button>
      <span class="grow"></span>
      <button type="button" class="btn" aria-label="取消编辑创作要求" @click="emit('close')">取消</button>
      <button type="button" class="btn primary" aria-label="应用创作要求" @click="apply">应用要求</button>
    </template>
  </AppModal>
</template>
