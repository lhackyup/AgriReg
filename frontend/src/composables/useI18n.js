import { ref } from 'vue'
import { translations } from '@/i18n/translations'

function detectLanguage() {
  const saved = localStorage.getItem('agrireg_lang')
  if (saved) return saved
  const browserLang = navigator.language || navigator.userLanguage || ''
  return browserLang.toLowerCase().startsWith('en') ? 'en' : 'it'
}

const currentLang = ref(detectLanguage())

export function useI18n() {
  function t(key, params = {}) {
    let text = translations[currentLang.value]?.[key] || key
    for (const [k, v] of Object.entries(params)) {
      text = text.replace(`{${k}}`, v)
    }
    return text
  }

  function changeLanguage(lang) {
    currentLang.value = lang
    localStorage.setItem('agrireg_lang', lang)
  }

  return {
    currentLang,
    t,
    changeLanguage,
  }
}
