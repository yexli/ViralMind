<script setup lang="ts">
import type { Component } from "vue"

defineProps<{ icon?: Component; title: string; description?: string }>()
</script>

<template>
  <div class="empty-state">
    <div v-if="icon" class="empty-icon" aria-hidden="true">
      <component :is="icon" :size="27" />
    </div>
    <h3>{{ title }}</h3>
    <p v-if="description">{{ description }}</p>
    <div v-if="$slots.default" class="empty-actions">
      <slot />
    </div>
  </div>
</template>
