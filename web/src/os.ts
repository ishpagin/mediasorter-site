// The visitor's system from the browser, for picking the right build
export type OS = 'windows' | 'mac' | 'linux'

export type Req = { what: string; min: string; good: string }
export type File = { os: OS; label: string; note: string; sys: string; mem: string; how: string; why: string; help: string; url: string; mb: number; reqs: Req[] }

export function detect(): OS | 'mobile' | null {
  const nav = navigator as Navigator & { userAgentData?: { platform: string } }
  // any of these can be empty (userAgentData.platform is "" under some settings), so look at all of them
  const p = [nav.userAgentData?.platform, navigator.platform, navigator.userAgent].join(' ')
  if (/Android|iPhone|iPad/.test(p) || (/mac/i.test(p) && navigator.maxTouchPoints > 1)) return 'mobile' // an iPad says Mac
  if (/win/i.test(p)) return 'windows'
  if (/mac/i.test(p)) return 'mac'
  if (/linux/i.test(p)) return 'linux'
  return null
}
