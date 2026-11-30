<script setup lang="ts">
// The download button for the visitor's system, the other systems below it
import { computed } from 'vue'
import { detect, type File } from './os'
import { t } from './i18n'

const props = defineProps<{ files: File[] }>()

const os = detect()
const main = computed(() => props.files.find((f) => f.os === os))
const rest = computed(() => props.files.filter((f) => f !== main.value))
const about = (f: File) => f.note + (f.mb ? `, ${f.mb} ${t('МБ')}` : '')
</script>

<template>
  <div v-if="main" class="dl-main">
    <a class="btn primary big" :href="main.url">{{ t('Скачать для') }} {{ main.label }}</a>
    <span>{{ about(main) }}</span>
    <p class="others">
      {{ t('Для других систем:') }}
      <template v-for="(f, i) in rest" :key="f.os"><a :href="f.url" :title="about(f)">{{ f.label }}</a>{{ i < rest.length - 1 ? ', ' : '' }}</template>
    </p>
  </div>
  <template v-else>
    <p v-if="os === 'mobile'" class="others">{{ t('Mediasorter работает на компьютере, не на телефоне. Скачай для своей системы:') }}</p>
    <ul class="dl">
      <li v-for="f in props.files" :key="f.os"><a class="btn primary" :href="f.url">{{ t('Скачать для') }} {{ f.label }}</a><span>{{ about(f) }}</span></li>
    </ul>
  </template>
</template>
