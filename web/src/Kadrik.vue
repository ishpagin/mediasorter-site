<script setup lang="ts">
// Кадрик: follows the mouse around the page. A click knocks him over and he runs off to hide behind the
// header's "Скачать". The header's edges cut him off, so only what fits beside the button shows; scared, he
// shivers and now and then peeks out from a side for a second. With the mouse on that button he pops out and
// waves. A click there gets him petted.
// He can be dragged around, and he loves it.
import { computed, onBeforeUnmount, onMounted, ref, watchEffect } from 'vue'

const art = import.meta.glob<string>('./kadrik/*.svg', { query: '?raw', import: 'default', eager: true })
const pose = (name: string) => art[`./kadrik/${name}.svg`] ?? ''

type Mode = 'follow' | 'sleep' | 'bonk' | 'fallen' | 'flee' | 'hide' | 'pet' | 'drag' | 'drop'
type Side = 'in' | 'top' | 'right' | 'bottom' | 'left'

const W = 84
const H = Math.round((W * 150) / 132) // the pose files are 132 x 150
const GAP = 60 // how close he rolls up to the cursor
const LEAN = 22 // px further out when he peeks
const IDLE = 10_000 // asleep after this long without the mouse moving

const still = matchMedia('(prefers-reduced-motion: reduce)').matches
const touch = matchMedia('(hover: none)').matches // no cursor to follow: he stays put and can be tapped or dragged

const mode = ref<Mode>('follow')
const side = ref<Side>('in')
const x = ref(0)
const y = ref(0)
const left = ref(false) // facing left while driving left
const near = ref(false) // over a download button: waves
const moving = ref(false)
const btn = ref({ w: 90, h: 38 }) // the hideout button's size, for how far to lean out
const cheer = ref(false) // the mouse is on his button while he hides there
const room = ref(40) // px above the button, the sticky header is thin once scrolled

let mx = -1 // last pointer position in page coords, -1 until the mouse shows up
let my = -1
let lastMove = Date.now()
let lastTick = performance.now()
let lastBonk = 0
let frame = 0
let timers: number[] = []
let lastSide: Side = 'in'
let press: { px: number; py: number; ox: number; oy: number; dragged: boolean } | null = null

const inDen = computed(() => mode.value === 'hide')
const name = computed(() => {
  switch (mode.value) {
    case 'sleep': return 'sleep'
    case 'bonk': return 'bonk'
    case 'fallen': return 'fallen'
    case 'flee': return 'flee'
    case 'hide': return cheer.value ? 'wave' : 'scared'
    case 'pet': return 'pet'
    case 'drag': return 'drag'
    case 'drop': return 'wave'
    default: return near.value ? 'wave' : 'carry'
  }
})
const anim = computed(() => ({
  bob: mode.value === 'follow' && moving.value,
  wiggle: mode.value === 'drag' || mode.value === 'pet',
  flop: mode.value === 'fallen',
  hop: mode.value === 'drop',
  cheer: cheer.value,
  shiver: mode.value === 'hide' && !cheer.value && side.value === 'in' && !still,
}))

const style = computed(() => {
  if (inDen.value) {
    // centred on the button; the header clips whatever sticks out past its edges. Peeking, he leans out past
    // one side of the button (upside down from below, sideways at the sides)
    const { w, h } = btn.value
    const lean = cheer.value ? LEAN * 1.6 : LEAN
    const [dx, dy, r] = {
      in: [0, H / 2 - h / 2 - 8, 0], // sunk down, only the lamp shows above the button
      top: [0, H / 2 - h / 2 - 8 - Math.min(lean + 22, room.value + 8), 0],
      bottom: [0, h / 2 + lean, 180],
      left: [-(w / 2 + 6), 8, -90],
      right: [w / 2 + 6, 8, 90],
    }[side.value]
    return { transform: `translate(-50%, -50%) translate(${dx}px, ${dy}px) rotate(${r}deg)` }
  }
  return { transform: `translate(${Math.round(x.value)}px, ${Math.round(y.value)}px)` }
})

// while he sits in, only the lamp may show above the button: no slivers below it or past the header edge.
// Peeking or cheering he is free to stick out anywhere; the clip comes back once he has ducked back in.
let clipTimer = 0
watchEffect(() => {
  const den = document.getElementById('kadrik-den')
  const header = document.querySelector('header.top')
  const out = inDen.value && (cheer.value || side.value !== 'in')
  clearTimeout(clipTimer)
  if (!den) return
  if (!inDen.value) {
    den.style.clipPath = 'none'
    header?.classList.remove('kadrik-out')
  } else if (out) {
    den.style.clipPath = 'none'
    header?.classList.add('kadrik-out')
  } else {
    clipTimer = window.setTimeout(() => {
      den.style.clipPath = 'inset(-16px 0 0 0)'
      header?.classList.remove('kadrik-out')
    }, 380) // after the duck-back transition
  }
})

function later(ms: number, fn: () => void) {
  timers.push(window.setTimeout(fn, ms))
}

function clearTimers() {
  timers.forEach(clearTimeout)
  timers = []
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

function button() {
  return document.getElementById('hideout')?.getBoundingClientRect() ?? null
}

function tick(now: number) {
  frame = requestAnimationFrame(tick)
  const dt = Math.min(now - lastTick, 100) / (1000 / 60) // in 60 fps frames, so a 120 Hz screen isn't twice as fast
  lastTick = now
  if (mode.value === 'follow' && !still && !touch && mx >= 0) {
    const cx = x.value + W / 2
    const cy = y.value + H / 2
    const dx = mx - cx
    const dy = my - cy
    const d = Math.hypot(dx, dy)
    moving.value = d > GAP + 4
    if (moving.value) {
      const k = 1 - Math.pow(1 - 0.07, dt) // about 0.3 s of lag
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
    // kept inside the page, or he'd make it scroll sideways
    x.value = Math.min(Math.max(e.pageX - press.ox, 0), document.documentElement.clientWidth - W)
    y.value = Math.max(e.pageY - press.oy, 0)
  }
}

// the header gets thinner once the page scrolls: less room above the button
function onScroll() {
  if (mode.value === 'hide') room.value = button()?.top ?? room.value
}

function onLeave(e: PointerEvent) {
  if (!e.relatedTarget && mode.value === 'follow') mode.value = 'sleep'
}

function down(e: PointerEvent) {
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  lastMove = Date.now()
  // he is held by the antenna; in the den his page position is unknown, so grab him by the top
  press = inDen.value
    ? { px: e.pageX, py: e.pageY, ox: W / 2, oy: 12, dragged: false }
    : { px: e.pageX, py: e.pageY, ox: e.pageX - x.value, oy: e.pageY - y.value, dragged: false }
}

function up() {
  const p = press
  press = null
  if (!p) return
  lastMove = Date.now()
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
    const r = button()
    if (!r) return pet() // no button on this screen width: nowhere to hide
    // drive to the button's centre, then slip under it
    mode.value = 'flee'
    left.value = false
    x.value = r.left + scrollX + r.width / 2 - W / 2
    y.value = r.top + scrollY + r.height / 2 - H / 2
  })
  later(3300, () => {
    const r = button()
    if (r) {
      btn.value = { w: r.width, h: r.height }
      room.value = r.top
    }
    side.value = 'in'
    mode.value = 'hide'
    if (!still) peekLater()
  })
}

function peekLater() {
  // hidden for 3-6 s, then out from a side he didn't use last time for a second, then quickly back in
  later(3000 + Math.random() * 3000, () => {
    if (mode.value !== 'hide') return
    room.value = button()?.top ?? 40
    // a thin, scrolled header has no room above or below the button: only the sides then
    const sides: Side[] = room.value < 30 ? ['right', 'bottom', 'left'] : ['top', 'right', 'bottom', 'left']
    const choice = sides.filter((s) => s !== lastSide)
    if (!cheer.value) side.value = lastSide = choice[Math.floor(Math.random() * choice.length)] ?? 'top'
    later(1000, () => {
      if (mode.value !== 'hide') return
      if (cheer.value) return peekLater()
      side.value = 'in'
      peekLater()
    })
  })
}

// the mouse on "Скачать" while he hides behind it: out from the top, waving and hopping
function onButton(e: Event) {
  if (mode.value !== 'hide') return
  cheer.value = e.type === 'pointerenter'
  room.value = button()?.top ?? 40
  // with a thin header there's no room above, so he hangs out below instead
  side.value = cheer.value ? (room.value >= 60 ? 'top' : 'bottom') : 'in'
}

function pet() {
  clearTimers()
  if (mode.value === 'hide') {
    // comes out from under the button onto the page
    const r = button()
    if (r) {
      x.value = r.left + scrollX + r.width / 2 - W / 2
      y.value = r.bottom + scrollY + 12
    }
  }
  side.value = 'in'
  cheer.value = false
  mode.value = 'pet'
  later(2200, () => (mode.value = 'follow'))
}

onMounted(() => {
  home()
  addEventListener('pointermove', onMove, { passive: true })
  document.documentElement.addEventListener('pointerleave', onLeave)
  addEventListener('scroll', onScroll, { passive: true })
  const hb = document.getElementById('hideout')
  hb?.addEventListener('pointerenter', onButton)
  hb?.addEventListener('pointerleave', onButton)
  frame = requestAnimationFrame(tick)
})

onBeforeUnmount(() => {
  cancelAnimationFrame(frame)
  clearTimers()
  removeEventListener('pointermove', onMove)
  document.documentElement.removeEventListener('pointerleave', onLeave)
  removeEventListener('scroll', onScroll)
  const hb = document.getElementById('hideout')
  hb?.removeEventListener('pointerenter', onButton)
  hb?.removeEventListener('pointerleave', onButton)
})
</script>

<template>
  <Teleport to="#kadrik-den" :disabled="!inDen">
    <div class="kadrik" :class="{ den: inDen, fleeing: mode === 'flee', dragging: mode === 'drag' }" aria-hidden="true"
         :style="style" @pointerdown="down" @pointerup="up" @pointercancel="up">
      <div :style="left ? 'transform: scaleX(-1)' : ''"><div :class="anim" v-html="pose(name)"></div></div>
    </div>
  </Teleport>
</template>
