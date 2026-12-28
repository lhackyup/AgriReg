import { ref, onMounted, onUnmounted } from 'vue'

export function useMobileDrawer({ isSidebarOpen }) {
  const isMobileViewport = ref(false)
  const drawerRef = ref(null)
  const drawerScrollerRef = ref(null)
  const drawerSheetRef = ref(null)
  const hamburgerBtnRef = ref(null)

  let mql = null
  let touchStartX = 0
  let touchStartY = 0

  function handleKeydown(event) {
    if (event.key === 'Escape' && isMobileViewport.value && isSidebarOpen.value) {
      isSidebarOpen.value = false
      hamburgerBtnRef.value?.focus()
    }
  }

  function handleMediaChange(e) {
    isMobileViewport.value = e.matches
    if (!e.matches) {
      isSidebarOpen.value = false
    }
  }

  function onTouchStart(e) {
    if (!isMobileViewport.value || !isSidebarOpen.value) return
    touchStartX = e.touches[0].clientX
    touchStartY = e.touches[0].clientY
  }

  function onTouchEnd(e) {
    if (!isMobileViewport.value || !isSidebarOpen.value) return
    const dx = e.changedTouches[0].clientX - touchStartX
    const dy = Math.abs(e.changedTouches[0].clientY - touchStartY)
    // Close on horizontal swipe left
    if (dx < -60 && dy < 50) {
      isSidebarOpen.value = false
    }
  }

  function onDrawerBackdropClick(event) {
    const sheet = drawerSheetRef.value
    if (isMobileViewport.value && sheet && !sheet.contains(event.target)) {
      isSidebarOpen.value = false
    }
  }

  onMounted(() => {
    mql = window.matchMedia('(max-width: 768px)')
    isMobileViewport.value = mql.matches
    mql.addEventListener('change', handleMediaChange)
    document.addEventListener('keydown', handleKeydown)

    const sheet = drawerSheetRef.value
    if (sheet) {
      sheet.addEventListener('touchstart', onTouchStart, { passive: true })
      sheet.addEventListener('touchend', onTouchEnd, { passive: true })
    }
  })

  onUnmounted(() => {
    mql?.removeEventListener('change', handleMediaChange)
    document.removeEventListener('keydown', handleKeydown)
    const sheet = drawerSheetRef.value
    if (sheet) {
      sheet.removeEventListener('touchstart', onTouchStart)
      sheet.removeEventListener('touchend', onTouchEnd)
    }
  })

  return {
    isMobileViewport,
    drawerRef,
    drawerScrollerRef,
    drawerSheetRef,
    hamburgerBtnRef,
    onDrawerBackdropClick,
  }
}
