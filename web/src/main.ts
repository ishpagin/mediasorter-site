// Islands: Go renders the page, these components take over the parts that move. Props come from data-* attributes.
import { createApp, type Component } from 'vue'
import './style.css'
import Download from './Download.vue'
import Theme from './Theme.vue'
import Kadrik from './Kadrik.vue'
import Platforms from './Platforms.vue'

const islands: Record<string, Component> = { download: Download, platforms: Platforms, theme: Theme, kadrik: Kadrik }

for (const el of document.querySelectorAll<HTMLElement>('[data-island]')) {
  const c = islands[el.dataset.island ?? '']
  if (!c) continue
  const props: Record<string, unknown> = {}
  for (const [k, v] of Object.entries(el.dataset)) if (k !== 'island' && v) props[k] = JSON.parse(v)
  createApp(c, props).mount(el)
}

// the sticky header gets a backdrop once the page is scrolled
const top = document.querySelector('header.top')
const stuck = () => top?.classList.toggle('stuck', scrollY > 8)
addEventListener('scroll', stuck, { passive: true })
stuck()
