import { getSettings, updateSettings } from '../api/client'

type ThemePref = 'dark' | 'light' | 'system'

let preference = $state<ThemePref>('dark')
let current = $state<'dark' | 'light'>('dark')
let loaded = $state(false)
let mediaQuery: MediaQueryList | null = null

function applyTheme() {
  const isDark = current === 'dark'
  document.documentElement.classList.toggle('dark', isDark)
}

function computeCurrent(pref: ThemePref) {
  if (pref === 'dark') return 'dark'
  if (pref === 'light') return 'light'
  return mediaQuery?.matches ? 'dark' : 'light'
}

function onSystemChange(e: MediaQueryListEvent) {
  if (preference === 'system') {
    current = e.matches ? 'dark' : 'light'
    applyTheme()
  }
}

async function init() {
  try {
    const s = await getSettings()
    if (s.theme === 'light' || s.theme === 'dark' || s.theme === 'system') {
      preference = s.theme
    }
  } catch {}
  mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
  mediaQuery.addEventListener('change', onSystemChange)
  current = computeCurrent(preference)
  applyTheme()
  loaded = true
}

init()

export const themeState = {
  get preference() { return preference },
  get current() { return current },
  get loaded() { return loaded },

  setPreference(pref: ThemePref) {
    preference = pref
    current = computeCurrent(pref)
    applyTheme()
    updateSettings({ theme: pref }).catch(() => {})
  },
}
