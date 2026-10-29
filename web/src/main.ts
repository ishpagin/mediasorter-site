// Islands: Go renders the page, these components take over the parts that move. Props come from data-* attributes.
import { createApp, type Component } from 'vue'
import './style.css'
import Download from './Download.vue'
import Table from './Table.vue'
import Platforms from './Platforms.vue'

const islands: Record<string, Component> = { download: Download, table: Table, platforms: Platforms }

for (const el of document.querySelectorAll<HTMLElement>('[data-island]')) {
  const c = islands[el.dataset.island ?? '']
  if (!c) continue
  const props: Record<string, unknown> = {}
  for (const [k, v] of Object.entries(el.dataset)) if (k !== 'island' && v) props[k] = JSON.parse(v)
  createApp(c, props).mount(el)
}
