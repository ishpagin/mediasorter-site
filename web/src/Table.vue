<script setup lang="ts">
// The hero: prints lie scattered on the table, then sort themselves into piles and the best shot of the series
// gets circled, the way the app does it. The server already drew the sorted table, this only adds the motion.
import { onBeforeUnmount, onMounted, ref } from 'vue'

type Tile = { pile: number; x: number; y: number; rot: number; best: boolean; photo: string }
type Pile = { name: string; x: number }
const props = defineProps<{ tiles: Tile[]; piles: Pile[] }>()

const still = matchMedia('(prefers-reduced-motion: reduce)').matches
const sorted = ref(true)
const moving = ref(false) // transitions on only once the scattered state has been painted
const scatter = ref<{ x: number; y: number; rot: number }[]>([])
let timer = 0

function mess() {
  scatter.value = props.tiles.map(() => ({ x: 4 + Math.random() * 72, y: 6 + Math.random() * 58, rot: Math.random() * 36 - 18 }))
  sorted.value = false
}

function play(animatedMess: boolean) {
  clearTimeout(timer)
  moving.value = animatedMess
  mess()
  requestAnimationFrame(() => requestAnimationFrame(() => {
    moving.value = true
    timer = window.setTimeout(() => { sorted.value = true }, animatedMess ? 900 : 500)
  }))
}

function place(t: Tile, i: number) {
  const s = sorted.value ? t : scatter.value[i] ?? t
  // later prints of a pile land a bit later, like being put down one by one
  const delay = sorted.value && moving.value ? (t.pile * 5 + (i % 5)) * 45 : 0
  return { left: `${s.x}%`, top: `${s.y}%`, transform: `rotate(${s.rot}deg)`, transitionDelay: `${delay}ms` }
}

onMounted(() => { if (!still) play(false) })
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div class="table-in" :class="{ sorted, moving }" role="img"
       aria-label="Снимки раскладываются по стопкам: Мама, Море, Документы, Серия. В серии обведён лучший кадр.">
    <span v-for="p in piles" :key="p.name" class="pile-name" :style="{ left: `${p.x}%` }">{{ p.name }}</span>
    <div v-for="(t, i) in tiles" :key="i" class="print" :class="{ best: t.best }" :style="place(t, i)">
      <span v-html="t.photo" />
      <svg v-if="t.best" class="loop" viewBox="19 1 30 30" preserveAspectRatio="none" aria-hidden="true">
        <path d="M44.2 9C47.2 15.6 43.4 23.6 35.6 25.8C28 28 21.2 23.4 21.4 16.2C21.6 8.6 28.6 3.6 36.4 4.4C41.8 5 45.6 8.6 46.4 13.8" pathLength="100" />
      </svg>
    </div>
  </div>
  <button v-if="!still" type="button" class="again" @click="play(true)">Рассыпать ещё раз</button>
</template>
