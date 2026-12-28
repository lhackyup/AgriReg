import { ref } from 'vue'

const themeMode = ref(localStorage.getItem('agrireg_theme') || 'system')

// Apply persisted theme immediately on module load (CSP-safe, no inline script)
if (typeof document !== 'undefined' && (themeMode.value === 'light' || themeMode.value === 'dark')) {
  document.documentElement.dataset.theme = themeMode.value
  const meta = document.querySelector('meta[name="color-scheme"]')
  if (meta) meta.setAttribute('content', themeMode.value)
}

export function useTheme() {
  function setTheme(mode) {
    themeMode.value = mode
    const meta = document.querySelector('meta[name="color-scheme"]')
    if (mode === 'system') {
      localStorage.removeItem('agrireg_theme')
      delete document.documentElement.dataset.theme
      if (meta) meta.setAttribute('content', 'light dark')
    } else {
      localStorage.setItem('agrireg_theme', mode)
      document.documentElement.dataset.theme = mode
      if (meta) meta.setAttribute('content', mode)
    }
  }

  return {
    themeMode,
    setTheme,
  }
}
