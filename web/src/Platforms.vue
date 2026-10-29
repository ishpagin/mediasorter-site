<script setup lang="ts">
// Pick a system: its requirements and the download. The visitor's own system is picked from the start.
import { computed, ref } from 'vue'
import { detect, type File } from './os'

const props = defineProps<{ files: File[] }>()

const seen = detect()
const auto = props.files.some((f) => f.os === seen)
const cur = ref(auto ? (seen as File['os']) : props.files[0]?.os)
const file = computed(() => props.files.find((f) => f.os === cur.value))
const tabs = ref<HTMLButtonElement[]>([])

// arrows move between systems, as in any tab list
function key(e: KeyboardEvent, i: number) {
  const n = props.files.length
  const to = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: n - 1 }[e.key]
  if (to === undefined) return
  e.preventDefault()
  const f = props.files[(to + n) % n]
  if (!f) return
  cur.value = f.os
  tabs.value[(to + n) % n]?.focus()
}
</script>

<template>
  <div class="picker">
    <div class="seg" role="tablist" aria-label="Система">
      <button v-for="(f, i) in files" :key="f.os" ref="tabs" type="button" role="tab" :id="`tab-${f.os}`"
              :aria-selected="f.os === cur" :aria-controls="`panel-${f.os}`" :tabindex="f.os === cur ? 0 : -1"
              @click="cur = f.os" @keydown="key($event, i)">{{ f.label }}</button>
    </div>
    <span v-if="auto" class="hint">Выбрали по вашему браузеру</span>
  </div>
  <div v-if="file" :id="`panel-${file.os}`" class="platform" role="tabpanel" :aria-labelledby="`tab-${file.os}`">
    <a class="btn btn-big" :href="file.url">Скачать для {{ file.label }}{{ file.mb ? `, ${file.mb} МБ` : '' }}</a>
    <table class="reqs">
      <thead><tr><th scope="col"></th><th scope="col">Запустится</th><th scope="col">Будет быстро</th></tr></thead>
      <tbody>
        <tr v-for="r in file.reqs" :key="r.what"><th scope="row">{{ r.what }}</th><td>{{ r.min }}</td><td>{{ r.good || 'то же' }}</td></tr>
      </tbody>
    </table>
  </div>
</template>
