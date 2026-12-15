<script setup lang="ts">
import { ChevronRight } from "@lucide/vue"
import { RouterLink } from "vue-router"
import type { Product } from "../types"
import ProductImage from "./ProductImage.vue"

defineProps<{ product: Product }>()
</script>

<template>
  <RouterLink
    class="product product-card"
    :to="{ name: 'product-detail', params: { id: product.id } }"
    :aria-label="'查看产品：' + product.name"
  >
    <ProductImage :asset-id="product.imageAssetId || product.image?.id" :name="product.name" variant="card" />
    <div class="cap">
      <div class="between">
        <h3 class="ellipsis">{{ product.name }}</h3>
        <ChevronRight :size="17" class="card-chevron" aria-hidden="true" />
      </div>
      <div v-if="product.tags.length" class="row wrap cap-tags">
        <span v-for="tag in product.tags" :key="tag.id || tag.name" class="chip neutral">{{ tag.name }}</span>
      </div>
      <small>{{ product.caseCount }} 条案例　·　{{ product.experienceCount }} 条经验</small>
    </div>
  </RouterLink>
</template>
