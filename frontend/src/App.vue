<script setup lang="ts">
import { ref } from "vue"
const ready = ref("准备就绪")
</script>

<template>
  <main class="boot">
    <div class="boot-card">
      <div class="boot-logo">V</div>
      <p class="eyebrow">ViralMind AI</p>
      <h1>创意工作台</h1>
      <p class="sub">独立桌面版正在初始化</p>
      <span class="pill">{{ ready }}</span>
    </div>
  </main>
</template>

<style>
:root { font-family: "Segoe UI", "Microsoft YaHei", sans-serif; color: #182b48; background: #f7f9fd; }
* { box-sizing: border-box; }
body { margin: 0; }
.boot { min-height: 100vh; display: grid; place-items: center; background: radial-gradient(ellipse at 50% 10%, #eaf2ff, transparent 58%), #f7f9fd; }
.boot-card { text-align: center; padding: 44px 64px; }
.boot-logo { width: 58px; height: 58px; margin: 0 auto 18px; border-radius: 18px; display: grid; place-items: center; color: #fff; font-weight: 700; font-size: 28px; background: linear-gradient(142deg, #6494ff, #2458ed 70%); box-shadow: 0 8px 22px #2759ed33; }
.eyebrow { margin: 0; color: #285feb; letter-spacing: 2px; font-weight: 600; font-size: 12px; }
h1 { margin: 6px 0 8px; font-size: 30px; letter-spacing: -0.6px; }
.sub { margin: 0; color: #64758e; }
.pill { display: inline-block; margin-top: 18px; padding: 4px 12px; border-radius: 20px; background: #eaf2ff; color: #285feb; font-size: 12px; }
</style>
