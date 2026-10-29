<script setup lang="ts">
// The download button for the visitor's system, the other systems below it
import { computed } from 'vue'

type File = { os: 'windows' | 'mac' | 'linux'; label: string; note: string; url: string; mb: number }
const props = defineProps<{ files: File[] }>()

function system(): File['os'] | 'mobile' | null {
  const nav = navigator as Navigator & { userAgentData?: { platform: string } }
  const p = nav.userAgentData?.platform ?? navigator.platform ?? ''
  const ua = navigator.userAgent
  if (/Android|iPhone|iPad/.test(ua) || (/mac/i.test(p) && navigator.maxTouchPoints > 1)) return 'mobile' // an iPad says Mac
  if (/win/i.test(p)) return 'windows'
  if (/mac/i.test(p)) return 'mac'
  if (/linux/i.test(p)) return 'linux'
  return null
}

const os = system()
const main = computed(() => props.files.find((f) => f.os === os))
const rest = computed(() => props.files.filter((f) => f !== main.value))
const about = (f: File) => f.note + (f.mb ? `, ${f.mb} МБ` : '')
</script>

<template>
  <div v-if="main" class="dl-main">
    <a class="btn btn-big" :href="main.url">Скачать для {{ main.label }}</a>
    <span>{{ about(main) }}</span>
    <p class="others">
      Для других систем:
      <template v-for="(f, i) in rest" :key="f.os"><a :href="f.url" :title="about(f)">{{ f.label }}</a>{{ i < rest.length - 1 ? ', ' : '' }}</template>
    </p>
  </div>
  <template v-else>
    <p v-if="os === 'mobile'" class="others">Mediasorter работает на компьютере. Скачай для своей системы:</p>
    <ul class="dl">
      <li v-for="f in props.files" :key="f.os"><a class="btn" :href="f.url">Скачать для {{ f.label }}</a><span>{{ about(f) }}</span></li>
    </ul>
  </template>
</template>
