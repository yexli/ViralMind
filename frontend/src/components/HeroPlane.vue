<template>
  <svg class="hero-plane" viewBox="0 0 260 126" aria-hidden="true">
    <defs>
      <linearGradient id="vm-wing" x2=".4" y2="1">
        <stop stop-color="#8ebcff" />
        <stop offset="1" stop-color="#3266fa" />
      </linearGradient>
      <linearGradient id="vm-face" x2=".8" y2=".9">
        <stop stop-color="#3978ff" />
        <stop offset="1" stop-color="#1848d4" />
      </linearGradient>
      <filter id="vm-soft"><feGaussianBlur stdDeviation="5" /></filter>
    </defs>
    <ellipse cx="136" cy="111" rx="44" ry="5" fill="#b1ccfd" opacity=".54" filter="url(#vm-soft)" />
    <path d="M16 92C43 111 84 92 74 74S34 85 72 97Q94 103 112 78" fill="none" stroke="#84acfa" stroke-width="2" stroke-dasharray="4 6" stroke-linecap="round" />
    <path d="M73 49 191 11 119 65Z" fill="url(#vm-wing)" />
    <path d="M119 65 191 11 123 94Z" fill="#1846c6" />
    <path d="M123 94 136 61 149 72Z" fill="#87aeff" />
    <path d="M130 66 191 11 163 91Z" fill="url(#vm-face)" />
    <path d="M73 49 119 65 191 11 130 66 163 91 133 66 190 12 119 66Z" fill="#fff" opacity=".87" />
    <path d="M54 29q10-1 11-12 1 11 11 12-10 1-11 12-1-11-11-12M202 76q9-1 10-11 1 10 10 11-9 1-10 11-1-10-10-11" fill="#669bff" />
    <circle cx="33" cy="54" r="3" fill="#bad3ff" />
    <circle cx="225" cy="45" r="4" fill="#a7c4ff" />
  </svg>
</template>
