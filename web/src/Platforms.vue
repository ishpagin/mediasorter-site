<script setup lang="ts">
// Pick a system: its requirements and the download. The visitor's own system is picked from the start.
import { computed, ref } from 'vue'
import { detect, type File } from './os'
import { t } from './i18n'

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
    <div class="seg" role="tablist" :aria-label="t('Система')">
      <button v-for="(f, i) in files" :key="f.os" ref="tabs" type="button" role="tab" :id="`tab-${f.os}`"
              :aria-selected="f.os === cur" :aria-controls="`panel-${f.os}`" :tabindex="f.os === cur ? 0 : -1"
              @click="pick(f.os)" @keydown="key($event, i)">{{ f.label }}</button>
    </div>
    <span v-if="auto" class="hint">{{ t('у тебя') }} {{ files.find((f) => f.os === seen)?.label }}, {{ t('угадали по браузеру') }}</span>
  </div>
  <div v-if="file" :id="`panel-${file.os}`" :key="file.os" class="platform" :class="{ moved }" role="tabpanel"
       :aria-labelledby="`tab-${file.os}`">
    <div class="get">
      <h3>{{ file.label }}</h3>
      <a class="btn primary big" :href="file.url">{{ t('Скачать для') }} {{ file.label }}{{ file.mb ? `, ${file.mb} ${t('МБ')}` : '' }}</a>
      <p class="how">{{ file.how }} <span v-if="file.why" class="tip" tabindex="0">{{ t('Почему так?') }}<span class="tip-body" role="tooltip">{{ file.why }} <a :href="file.help" rel="noopener">{{ t(file.os === 'mac' ? 'Как это устроено, объясняет Apple' : 'Что это за фильтр, объясняет Microsoft') }}</a></span></span></p>
      <dl class="spec"><div><dt>{{ t('Система') }}</dt><dd>{{ file.sys }}</dd></div><div><dt>{{ t('Память') }}</dt><dd>8 {{ t('ГБ') }}: {{ file.mem.charAt(0).toLowerCase() + file.mem.slice(1) }}. {{ t('16 ГБ хватит с запасом.') }}</dd></div></dl>
    </div>
    <div class="need">
      <dl class="spec">
        <div v-for="r in file.reqs" :key="r.what"><dt>{{ r.what }}</dt><dd>{{ r.min }}</dd><dd v-if="r.good" class="fast"><b>{{ t('Быстрее:') }}</b> {{ r.good }}</dd></div>
      </dl>
    </div>
  </div>
</template>
