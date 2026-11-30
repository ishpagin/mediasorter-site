<script setup lang="ts">
// System / light / dark. System is the default; a hand-picked theme is remembered in this browser only.
import { ref } from 'vue'
import { t } from './i18n'

type Mode = 'system' | 'light' | 'dark'

function saved(): Mode {
  try {
    const t = localStorage.getItem('theme')
    return t === 'light' || t === 'dark' ? t : 'system'
  } catch {
    return 'system'
  }
}

const mode = ref<Mode>(saved())

function pick(m: Mode) {
  mode.value = m
  const root = document.documentElement
  if (m === 'system') delete root.dataset.theme
  else root.dataset.theme = m
  try {
    if (m === 'system') localStorage.removeItem('theme')
    else localStorage.setItem('theme', m)
  } catch {
    // private mode: the choice lasts until the tab closes, that's fine
  }
}

const modes: { m: Mode; label: string }[] = [
  { m: 'system', label: t('Тема как в системе') },
  { m: 'light', label: t('Светлая тема') },
  { m: 'dark', label: t('Тёмная тема') },
]
</script>

<template>
  <div class="sw" role="group" :aria-label="t('Тема')">
    <button v-for="b in modes" :key="b.m" type="button" :aria-pressed="mode === b.m" :aria-label="b.label"
            :title="b.label" @click="pick(b.m)">
      <svg v-if="b.m === 'system'" viewBox="0 0 20 20" aria-hidden="true"><rect x="2.5" y="3.5" width="15" height="10" rx="1.5"/><path d="M7 17h6M10 13.5V17"/></svg>
      <svg v-else-if="b.m === 'light'" viewBox="0 0 20 20" aria-hidden="true"><circle cx="10" cy="10" r="3.5"/><path d="M10 2v2M10 16v2M2 10h2M16 10h2M4.3 4.3l1.4 1.4M14.3 14.3l1.4 1.4M15.7 4.3l-1.4 1.4M5.7 14.3l-1.4 1.4"/></svg>
      <svg v-else viewBox="0 0 20 20" aria-hidden="true"><path d="M13 3.2A7 7 0 1 0 17 13a5.6 5.6 0 0 1-4-9.8Z"/></svg>
    </button>
  </div>
</template>
