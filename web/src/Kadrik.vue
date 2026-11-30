<script setup lang="ts">
// Кадрик: follows the mouse around the page. A click knocks him over and he runs off to hide behind the
// header's "Скачать". The button's bottom edge is the floor there, nothing of him shows below it; scared, he
// shivers and now and then peeks out from a side for a second. With the mouse on that button he pops out and
// waves. A click there gets him petted.
// He can be dragged around, and he loves it.
import { computed, onBeforeUnmount, onMounted, ref, watch, watchEffect } from 'vue'

const art = import.meta.glob<string>('./kadrik/*.svg', { query: '?raw', import: 'default', eager: true })
const pose = (name: string) => art[`./kadrik/${name}.svg`] ?? ''

type Mode = 'follow' | 'sleep' | 'bonk' | 'fallen' | 'flee' | 'hide' | 'pet' | 'drag' | 'drop'
// in the den: the four peeks, plus stops on the way. duck: lamp down behind the button; under: upside down
// behind it, ready to hang out below; apex: just above the button's bottom edge; out: on the page under it
type Side = 'in' | 'top' | 'right' | 'bottom' | 'left' | 'duck' | 'under' | 'apex' | 'out'
type Clip = 'none' | 'floor' | 'roof'

const W = 84
const H = Math.round((W * 150) / 132) // the pose files are 132 x 150
const GAP = 60 // how close he rolls up to the cursor
const LEAN = 22 // px further out when he peeks
const IDLE = 10_000 // asleep after this long without the mouse moving
const ANTENNA = 10 // px from his top, where he hangs while dragged

// curves from easings.net and Emil Kowalski's set
const OUT = 'cubic-bezier(.23,1,.32,1)'
const BACK = 'cubic-bezier(.34,1.56,.64,1)'
const RISE = 'cubic-bezier(.33,1,.68,1)'
const FALL = 'cubic-bezier(.32,0,.67,0)'
const MOVE = 'cubic-bezier(.65,0,.35,1)'

const still = matchMedia('(prefers-reduced-motion: reduce)').matches
const touch = matchMedia('(hover: none)').matches // no cursor to follow: he stays put and can be tapped or dragged

const mode = ref<Mode>('follow')
const side = ref<Side>('in')
const clip = ref<Clip>('floor')
const ease = ref('none') // the den transition of the current move
const x = ref(0)
const y = ref(0)
const tilt = ref(0) // deg: leans into the motion, swings while held
const pivot = ref(H) // px from his top the tilt turns around: the wheels, or the antenna while held
const trip = ref('') // transition of the drive to the button
const left = ref(false) // facing left while driving left
const near = ref(false) // over a download button: waves
const moving = ref(false)
const btn = ref({ w: 90, h: 38 }) // the hideout button's size, for how far to lean out
const cheer = ref(false) // the mouse is on his button while he hides there
const room = ref(40) // px above the button, the sticky header is thin once scrolled
const body = ref<HTMLElement>()

let mx = -1 // last pointer position in page coords, -1 until the mouse shows up
let my = -1
let vx = 0 // px/s
let vy = 0
let spin = 0 // deg/s of the tilt
let px = 0 // x a frame ago, for the speed while dragged
let lastMove = Date.now()
let lastTick = performance.now()
let lastBonk = 0
let frame = 0
let timers: number[] = []
let steps: number[] = [] // the current den move, dropped by the next one
let jumping = false // diving into the den or climbing out: peeks and cheers wait
let lastSide: Side = 'in'
let ceil = 0 // page y of the header's bottom: he follows under it, off its links and switches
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
  wiggle: mode.value === 'pet',
  bonk: mode.value === 'bonk',
  flop: mode.value === 'fallen',
  rise: mode.value === 'flee',
  hop: mode.value === 'drop',
  breathe: mode.value === 'sleep',
  cheer: cheer.value,
  shiver: mode.value === 'hide' && !cheer.value && side.value === 'in' && !still,
}))

const style = computed(() => {
  if (inDen.value) {
    // where his wheels go, from the button's centre, and how he is turned around them. Sitting in, only the lamp
    // shows above the button; peeking he leans out past one side, sideways, or upside down from below
    const { w, h } = btn.value
    const lean = cheer.value ? LEAN * 1.6 : LEAN
    const sunk = H - h / 2 - 26 // the lamp's top 8px over the button
    const reach = H - w / 2 - 28 - lean // wheels behind the button, head out past its edge
    const [bx, by, r] = {
      in: [0, sunk, 0],
      duck: [0, sunk + 12, 0],
      top: [0, sunk - Math.min(lean + 8, room.value + 8), 0],
      left: [reach, 4 - h / 2, -90],
      right: [-reach, 4 - h / 2, 90],
      under: [0, h / 2 - H, 180],
      bottom: [0, h / 2 - H + 40 + lean, 180],
      apex: [0, h / 2 - 2, 0],
      out: [0, h / 2 + 12 + H, 0],
    }[side.value]
    return { transform: `translate(-50%, -100%) translate(${bx}px, ${by}px) rotate(${r}deg)`, transition: ease.value }
  }
  return {
    transform: `translate(${x.value.toFixed(1)}px, ${y.value.toFixed(1)}px) rotate(${tilt.value.toFixed(2)}deg)`,
    transformOrigin: `50% ${pivot.value}px`,
    transition: trip.value,
  }
})

// in the den nothing may show below the button, that's the header's floor. Hanging out below (roof: cut above
// the button instead) and stepping out onto the page (none) change that, but only at moments when both clips
// hide the same, so nothing pops
watchEffect(() => {
  const den = document.getElementById('kadrik-den')
  if (den) den.style.clipPath = !inDen.value || clip.value === 'none' ? 'none'
    : clip.value === 'floor' ? 'inset(-300px -300px 0 -300px)' : 'inset(0 -300px -300px -300px)'
  document.querySelector('header.top')?.classList.toggle('kadrik-out', inDen.value)
})

// a pose swap lands with a little squash, so it reads as him moving and not as a cut
watch(name, () => squash())

function squash(k = 1) {
  if (still) return
  body.value?.animate([
    { transform: `scale(${1 + 0.09 * k}, ${1 - 0.09 * k})` },
    { transform: `scale(${1 - 0.03 * k}, ${1 + 0.03 * k})` },
    { transform: 'none' },
  ], { duration: 280, easing: OUT })
}

function later(ms: number, fn: () => void) {
  timers.push(window.setTimeout(fn, ms))
}

function step(ms: number, fn: () => void) {
  steps.push(window.setTimeout(fn, ms))
}

function clearSteps() {
  steps.forEach(clearTimeout)
  steps = []
}

function clearTimers() {
  timers.forEach(clearTimeout)
  timers = []
  clearSteps()
  jumping = false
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
  const r = document.getElementById('hideout')?.getBoundingClientRect()
  return r?.width ? r : null // hidden on phones: no den there
}

function ceiling() {
  const h = document.querySelector('header.top')?.getBoundingClientRect()
  ceil = h ? h.bottom + scrollY + 8 : 0 // 8px spare: leaning, his corners rise a bit
}

// the switches sit just left of the button: no room to lean out that side without covering them
function cramped() {
  const r = button()
  const n = document.querySelector('.hideout')?.previousElementSibling?.getBoundingClientRect()
  return !!r && !!n && r.left - n.right < 28 + LEAN
}

function tick(now: number) {
  frame = requestAnimationFrame(tick)
  const dt = Math.min(now - lastTick, 50) / 1000
  lastTick = now
  if (!dt || inDen.value) return
  let lean = 0
  if (mode.value === 'follow' && !still && !touch && mx >= 0) {
    const cx = x.value + W / 2
    const cy = y.value + H / 2
    const dx = mx - cx
    const dy = my - cy
    const d = Math.hypot(dx, dy)
    // a spring to the spot GAP short of the cursor: he speeds up, slows down and settles about 0.3 s behind
    const tx = d > GAP ? dx - (dx / d) * GAP : 0
    const ty = Math.max(d > GAP ? dy - (dy / d) * GAP : 0, ceil - y.value)
    vx += (130 * tx - 19 * vx) * dt
    vy += (130 * ty - 19 * vy) * dt
    // at rest: stop writing, or Vue re-renders him every frame for nothing
    if (Math.abs(tx) + Math.abs(ty) < 1 && Math.abs(vx) + Math.abs(vy) < 2) vx = vy = 0
    if (vx || vy) {
      const was = y.value
      x.value += vx * dt
      y.value += vy * dt
      // the spring overshoots: driving up he stops dead at the header. Left above it (dropped there, or the
      // header grew) the spring above takes him down instead of a jump
      if (was >= ceil && y.value < ceil) {
        y.value = ceil
        vy = 0
      }
    }
    moving.value = Math.hypot(vx, vy) > 40
    if (moving.value && Math.abs(dx) > 8) left.value = dx < 0
    lean = Math.max(-10, Math.min(10, vx / 70))
    if (Date.now() - lastMove > IDLE) mode.value = 'sleep'
  } else {
    vx = vy = 0
    moving.value = false
    // held by the antenna he swings behind the motion, like a pendulum
    if (mode.value === 'drag') lean = Math.max(-28, Math.min(28, (x.value - px) / dt / 40))
  }
  px = x.value
  if (mode.value === 'flee') return
  const held = mode.value === 'drag' || mode.value === 'drop'
  if (Math.abs(spin) > 0.1 || Math.abs(lean - tilt.value) > 0.05) {
    spin += ((held ? 90 : 160) * (lean - tilt.value) - (held ? 6 : 14) * spin) * dt
    tilt.value += spin * dt
  } else spin = 0
  // the turning point moved: shift him so the swing carries on from where he is
  const p = held ? ANTENNA : H
  if (p !== pivot.value) {
    const a = (tilt.value * Math.PI) / 180
    const k = pivot.value - p
    x.value += k * Math.sin(a)
    y.value += k * (1 - Math.cos(a))
    pivot.value = p
  }
}

function onMove(e: PointerEvent) {
  mx = e.pageX
  my = e.pageY
  lastMove = Date.now()
  ceiling()
  near.value = !!(e.target as Element | null)?.closest?.('.btn.primary')
  if (mode.value === 'sleep') mode.value = 'follow'
  if (press && mode.value !== 'drag' && Math.hypot(e.pageX - press.px, e.pageY - press.py) > 4) {
    press.dragged = true
    clearTimers()
    cheer.value = false
    if (inDen.value) {
      // in the den his page position is unknown: he comes out held by the antenna
      press.ox = W / 2
      press.oy = ANTENNA
      side.value = 'in'
    }
    tilt.value = spin = 0
    pivot.value = ANTENNA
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
  ceiling()
  if (mode.value === 'hide') room.value = button()?.top ?? room.value
}

function onLeave(e: PointerEvent) {
  if (!e.relatedTarget && mode.value === 'follow') mode.value = 'sleep'
}

function down(e: PointerEvent) {
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  lastMove = Date.now()
  press = { px: e.pageX, py: e.pageY, ox: e.pageX - x.value, oy: e.pageY - y.value, dragged: false }
}

function up() {
  const p = press
  press = null
  if (!p) return
  lastMove = Date.now()
  if (p.dragged) {
    mode.value = 'drop'
    later(900, () => (mode.value = 'follow'))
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
  tilt.value = spin = 0
  mode.value = 'bonk'
  later(420, () => (mode.value = 'fallen'))
  later(2000, () => {
    const r = button()
    if (!r) return pet() // no button on this screen width: nowhere to hide
    // gets up, then drives to just under the button: the spot the den picks him up from
    const tx = r.left + scrollX + r.width / 2 - W / 2
    const ty = r.bottom + scrollY + 12
    const ms = Math.round(Math.min(1000, Math.max(500, 300 + Math.hypot(tx - x.value, ty - y.value) * 0.5)))
    left.value = tx < x.value
    trip.value = `transform ${ms}ms ${MOVE} 240ms`
    mode.value = 'flee'
    x.value = tx
    y.value = ty
    later(ms + 260, dive)
  })
}

function dive() {
  // swapped into the den at the same spot, then up behind the button and down into it
  const r = button()
  if (r) {
    btn.value = { w: r.width, h: r.height }
    room.value = r.top
  }
  trip.value = ''
  left.value = false
  jumping = true
  ease.value = 'none'
  clip.value = 'none'
  side.value = 'out'
  mode.value = 'hide'
  step(34, () => {
    go('apex', `transform .28s ${RISE}`)
    step(290, () => {
      clip.value = 'floor'
      go('in', `transform .24s ${FALL}`)
      step(250, () => {
        squash(1.4)
        jumping = false
        if (!still) peekLater()
      })
    })
  })
}

function go(s: Side, t: string) {
  ease.value = still ? 'none' : t
  side.value = s
}

// a peek, or ducking back in. Upright and upside down swap behind the button, where both are out of sight
function slide(to: Side) {
  clearSteps()
  const under = side.value === 'bottom' || side.value === 'under'
  if (under !== (to === 'bottom')) {
    go(under ? 'under' : 'duck', `transform .2s ${OUT}`)
    step(210, () => {
      ease.value = 'none'
      side.value = under ? 'duck' : 'under'
      clip.value = under ? 'floor' : 'roof'
      step(34, () => slide(to))
    })
    return
  }
  go(to, to === 'in' || to === 'under' ? `transform .22s ${OUT}` : `transform .42s ${BACK}`)
}

function peekLater() {
  // hidden for 3-6 s, then out from a side he didn't use last time for a second, then quickly back in
  later(3000 + Math.random() * 3000, () => {
    if (mode.value !== 'hide') return
    if (jumping) return peekLater()
    room.value = button()?.top ?? 40
    // a thin, scrolled header has no room above the button: only the sides and below then
    const sides: Side[] = room.value < 30 ? ['right', 'bottom', 'left'] : ['top', 'right', 'bottom', 'left']
    const choice = sides.filter((s) => s !== lastSide && !(s === 'left' && cramped()))
    const s = choice[Math.floor(Math.random() * choice.length)] ?? 'top'
    if (!cheer.value) slide((lastSide = s))
    // the way out below is longer, he still gets about a second out
    later(s === 'bottom' ? 1250 : 1000, () => {
      if (mode.value !== 'hide') return
      if (!cheer.value && !jumping) slide('in')
      peekLater()
    })
  })
}

// the mouse on "Скачать" while he hides behind it: out from the top, waving and hopping
function onButton(e: Event) {
  if (mode.value !== 'hide' || jumping) return
  cheer.value = e.type === 'pointerenter'
  room.value = button()?.top ?? 40
  // with a thin header there's no room above, so he hangs out below instead
  slide(cheer.value ? (room.value >= 36 ? 'top' : 'bottom') : 'in')
}

function pet() {
  clearTimers()
  cheer.value = false
  if (mode.value !== 'hide' || still) return petted()
  // climbs out over the button's bottom edge and drops onto the page under it
  jumping = true
  const exit = () => {
    go('apex', `transform .28s ${RISE}`)
    step(290, () => {
      clip.value = 'none'
      go('out', `transform .26s ${FALL}`)
      step(270, petted)
    })
  }
  if (side.value === 'bottom' || side.value === 'under') {
    slide('in')
    step(480, exit)
  } else exit()
}

function petted() {
  if (mode.value === 'hide') {
    // the den's 'out' spot, in page coords
    const r = button()
    if (r) {
      x.value = r.left + scrollX + r.width / 2 - W / 2
      y.value = r.bottom + scrollY + 12
    }
  }
  jumping = false
  side.value = 'in'
  tilt.value = spin = 0
  pivot.value = H
  mode.value = 'pet'
  later(2200, () => (mode.value = 'follow'))
}

// a narrowed window would leave him off screen until he moves
function onResize() {
  ceiling()
  x.value = Math.max(0, Math.min(x.value, innerWidth - W - 8))
}

onMounted(() => {
  home()
  ceiling()
  px = x.value
  addEventListener('pointermove', onMove, { passive: true })
  document.documentElement.addEventListener('pointerleave', onLeave)
  addEventListener('scroll', onScroll, { passive: true })
  addEventListener('resize', onResize, { passive: true })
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
  removeEventListener('resize', onResize)
  const hb = document.getElementById('hideout')
  hb?.removeEventListener('pointerenter', onButton)
  hb?.removeEventListener('pointerleave', onButton)
})
</script>

<template>
  <Teleport to="#kadrik-den" :disabled="!inDen">
    <div class="kadrik" :class="{ den: inDen, dragging: mode === 'drag' }" aria-hidden="true"
         :style="style" @pointerdown="down" @pointerup="up" @pointercancel="up">
      <div class="turn" :style="left ? 'transform: scaleX(-1)' : ''">
        <div ref="body" class="body"><div :class="anim" v-html="pose(name)"></div></div>
      </div>
    </div>
  </Teleport>
</template>
