<script setup lang="ts">
// Кадрик: follows the mouse around the page. A click knocks him over and he runs off to hide behind the
// header's "Скачать"; a click there gets him petted. He can be dragged around, and he loves it.
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

const art = import.meta.glob<string>('./kadrik/*.svg', { query: '?raw', import: 'default', eager: true })
const pose = (name: string) => art[`./kadrik/${name}.svg`] ?? ''

type Mode = 'follow' | 'sleep' | 'bonk' | 'fallen' | 'flee' | 'hide' | 'pet' | 'drag' | 'drop'

const W = 84
const H = Math.round((W * 150) / 132) // the pose files are 132 x 150
const GAP = 60 // how close he rolls up to the cursor
const IDLE = 10_000 // asleep after this long without the mouse moving

const still = matchMedia('(prefers-reduced-motion: reduce)').matches
const touch = matchMedia('(hover: none)').matches // no cursor to follow: he stays put and can be tapped or dragged

const mode = ref<Mode>('follow')
const x = ref(0)
const y = ref(0)
const left = ref(false) // facing left while driving left
const near = ref(false) // over a download button: waves
const moving = ref(false)

let mx = -1 // last pointer position in page coords, -1 until the mouse shows up
let my = -1
let lastMove = Date.now()
let lastBonk = 0
let frame = 0
let timers: number[] = []
let press: { px: number; py: number; ox: number; oy: number; dragged: boolean } | null = null

const name = computed(() => {
  switch (mode.value) {
    case 'sleep': return 'sleep'
    case 'bonk': return 'bonk'
    case 'fallen': return 'fallen'
    case 'flee': return 'flee'
    case 'hide': return 'peek'
    case 'pet': return 'pet'
    case 'drag': return 'drag'
    case 'drop': return 'wave'
    default: return near.value ? 'wave' : 'carry'
  }
})
const anim = computed(() => ({
  peek: mode.value === 'hide' && !still,
  bob: mode.value === 'follow' && moving.value,
  wiggle: mode.value === 'drag' || mode.value === 'pet',
  flop: mode.value === 'fallen',
  hop: mode.value === 'drop',
}))

function later(ms: number, fn: () => void) {
  timers.push(window.setTimeout(fn, ms))
}

function home() {
  // where he waits before the mouse shows up: under the contact sheet in the hero
  const s = document.querySelector('.sheet')?.getBoundingClientRect()
  if (s) {
    x.value = s.right + scrollX - W - 40
    y.value = s.bottom + scrollY + 8
  } else {
    x.value = innerWidth - W - 24
    y.value = scrollY + 140
  }
}

function hideout() {
  const b = document.getElementById('hideout')?.getBoundingClientRect()
  if (!b) return null
  // lens just above the button's top edge; the peek animation sinks him behind it now and then
  return { x: b.left + scrollX + b.width / 2 - W / 2, y: b.top + scrollY - H * 0.52 }
}

function tick() {
  frame = requestAnimationFrame(tick)
  if (mode.value === 'follow' && !still && !touch && mx >= 0) {
    const cx = x.value + W / 2
    const cy = y.value + H / 2
    const dx = mx - cx
    const dy = my - cy
    const d = Math.hypot(dx, dy)
    moving.value = d > GAP + 4
    if (moving.value) {
      const k = 0.07 // about 0.3 s of lag at 60 fps
      x.value += (dx - (dx / d) * GAP) * k
      y.value += (dy - (dy / d) * GAP) * k
      if (Math.abs(dx) > 8) left.value = dx < 0
    }
    if (Date.now() - lastMove > IDLE) mode.value = 'sleep'
  }
}

function onMove(e: PointerEvent) {
  mx = e.pageX
  my = e.pageY
  lastMove = Date.now()
  near.value = !!(e.target as Element | null)?.closest?.('.btn.primary')
  if (mode.value === 'sleep') mode.value = 'follow'
  if (press && mode.value !== 'drag' && Math.hypot(e.pageX - press.px, e.pageY - press.py) > 4) {
    press.dragged = true
    clearTimers()
    mode.value = 'drag'
  }
  if (press && mode.value === 'drag') {
    x.value = e.pageX - press.ox
    y.value = e.pageY - press.oy
  }
}

function onLeave(e: PointerEvent) {
  if (!e.relatedTarget && mode.value === 'follow') mode.value = 'sleep'
}

function onScroll() {
  if (mode.value === 'hide') toHideout()
}

function clearTimers() {
  timers.forEach(clearTimeout)
  timers = []
}

function toHideout() {
  const h = hideout()
  if (!h) return
  x.value = h.x
  y.value = h.y
}

function down(e: PointerEvent) {
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  // he is held by the antenna
  press = { px: e.pageX, py: e.pageY, ox: e.pageX - x.value, oy: e.pageY - y.value, dragged: false }
}

function up() {
  const p = press
  press = null
  if (!p) return
  if (p.dragged) {
    mode.value = 'drop'
    later(800, () => (mode.value = 'follow'))
    return
  }
  poked()
}

function poked() {
  if (mode.value === 'hide' || still || touch || Date.now() - lastBonk < 10_000) {
    pet()
    return
  }
  lastBonk = Date.now()
  clearTimers()
  mode.value = 'bonk'
  later(450, () => (mode.value = 'fallen'))
  later(2400, () => {
    mode.value = 'flee'
    left.value = false
    toHideout()
  })
  later(3300, () => (mode.value = 'hide'))
}

function pet() {
  clearTimers()
  if (mode.value === 'hide') {
    // comes out from behind the button first
    const b = document.getElementById('hideout')?.getBoundingClientRect()
    if (b) y.value = b.bottom + scrollY + 12
  }
  mode.value = 'pet'
  later(2200, () => (mode.value = 'follow'))
}

onMounted(() => {
  home()
  addEventListener('pointermove', onMove, { passive: true })
  document.documentElement.addEventListener('pointerleave', onLeave)
  addEventListener('scroll', onScroll, { passive: true })
  addEventListener('resize', onScroll, { passive: true })
  frame = requestAnimationFrame(tick)
})

onBeforeUnmount(() => {
  cancelAnimationFrame(frame)
  clearTimers()
  removeEventListener('pointermove', onMove)
  document.documentElement.removeEventListener('pointerleave', onLeave)
  removeEventListener('scroll', onScroll)
  removeEventListener('resize', onScroll)
})
</script>

<template>
  <div class="kadrik" :class="{ hiding: mode === 'hide' || mode === 'flee', dragging: mode === 'drag' }" aria-hidden="true"
       :style="{ transform: `translate(${Math.round(x)}px, ${Math.round(y)}px)` }"
       @pointerdown="down" @pointerup="up" @pointercancel="up">
    <div :style="left ? 'transform: scaleX(-1)' : ''"><div :class="anim" v-html="pose(name)"></div></div>
  </div>
</template>
