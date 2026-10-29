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
// the panel animates only on a switch, not when the page opens
const moved = ref(false)

// arrows move between systems, as in any tab list
function key(e: KeyboardEvent, i: number) {
  const n = props.files.length
  const to = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: n - 1 }[e.key]
  if (to === undefined) return
  e.preventDefault()
  const f = props.files[(to + n) % n]
  if (!f) return
  pick(f.os)
  tabs.value[(to + n) % n]?.focus()
}

function pick(os: File['os']) {
  if (os !== cur.value) moved.value = true
  cur.value = os
}
</script>

<template>
  <div class="picker">
    <div class="seg" role="tablist" aria-label="Система">
      <button v-for="(f, i) in files" :key="f.os" ref="tabs" type="button" role="tab" :id="`tab-${f.os}`"
              :aria-selected="f.os === cur" :aria-controls="`panel-${f.os}`" :tabindex="f.os === cur ? 0 : -1"
              @click="pick(f.os)" @keydown="key($event, i)">{{ f.label }}</button>
    </div>
    <span v-if="auto" class="hint">Выбрали по вашему браузеру</span>
  </div>
  <div v-if="file" :id="`panel-${file.os}`" :key="file.os" class="platform" :class="{ moved }" role="tabpanel"
       :aria-labelledby="`tab-${file.os}`">
    <div class="get">
      <a class="btn btn-big" :href="file.url">Скачать для {{ file.label }}{{ file.mb ? `, ${file.mb} МБ` : '' }}</a>
      <dl class="spec"><div><dt>Система</dt><dd>{{ file.sys }}</dd></div></dl>
    </div>
    <div class="need">
      <div class="mem">
        <p class="mem-head"><b>Память</b> <span class="key">первый разбор держит в ней нейросети, это 5-6 ГБ</span></p>
        <div v-for="gb in [8, 16]" :key="gb" class="mem-row" :class="{ ok: gb === 16 }">
          <b>{{ gb }} ГБ</b>
          <span class="cells" aria-hidden="true"><i v-for="n in gb" :key="n"></i></span>
          <span class="say">{{ gb === 8 ? file.mem : 'Хватит с запасом, разбор идёт в полную силу' }}</span>
        </div>
      </div>
      <dl class="spec">
        <div v-for="r in file.reqs" :key="r.what"><dt>{{ r.what }}</dt><dd>{{ r.min }}</dd><dd v-if="r.good" class="fast"><b>Быстрее:</b> {{ r.good }}</dd></div>
      </dl>
    </div>
  </div>
</template>
