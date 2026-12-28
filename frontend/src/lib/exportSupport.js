import { ref } from 'vue'
import { toast } from 'vue-sonner'

export const showExportSupportModal = ref(false)
export const exportSupportMessage = ref('')

const BUY_ME_A_COFFEE_URL = 'https://buymeacoffee.com/lhackyup'

export function notifyExportSuccess(message, lang = 'it') {
  const alreadyShown = typeof sessionStorage !== 'undefined' && sessionStorage.getItem('agrireg_export_support_shown')

  if (!alreadyShown) {
    if (typeof sessionStorage !== 'undefined') {
      sessionStorage.setItem('agrireg_export_support_shown', '1')
    }
    exportSupportMessage.value = message
    showExportSupportModal.value = true
    return
  }

  toast.success(message, {
    duration: Infinity,
    action: {
      label: lang === 'it' ? '☕ Offrimi un caffè' : '☕ Buy me a coffee',
      onClick: () => window.open(BUY_ME_A_COFFEE_URL, '_blank', 'noopener,noreferrer'),
    },
  })
}
