import { ref, watch, onMounted, onUnmounted } from 'vue'

export function useMobileDrawer({ isSidebarOpen }) {
  const isMobileViewport = ref(false)
  const drawerRef = ref(null)
  const drawerScrollerRef = ref(null)
  const drawerSheetRef = ref(null)
  const hamburgerBtnRef = ref(null)

  let mql = null
  let observer = null

  function setBackgroundInert(inert) {
    const main = document.querySelector('.main-content')
    const header = document.querySelector('.top-navbar')
    if (main) main.inert = inert
    if (header) header.inert = inert
  }

  async function openDrawer() {
    const drawer = drawerRef.value
    const scroller = drawerScrollerRef.value
    if (!drawer || !scroller || !isMobileViewport.value) return

    if (!drawer.matches(':popover-open')) {
      drawer.showPopover()
    }
    setBackgroundInert(true)
    drawer.setAttribute('aria-modal', 'true')

    if (!CSS.supports('scroll-initial-target', 'nearest')) {
      scroller.scrollTo({ left: scroller.offsetWidth, behavior: 'instant' })
      await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))
    }

    scroller.scrollTo({ left: 0, behavior: 'auto' })
  }

  function closeDrawer() {
    const scroller = drawerScrollerRef.value
    const drawer = drawerRef.value
    if (!scroller || !drawer || !drawer.hasAttribute('aria-modal')) return
    scroller.scrollTo({ left: scroller.offsetWidth, behavior: 'auto' })
  }

  function onDrawerClosed() {
    const drawer = drawerRef.value
    if (!drawer || !drawer.hasAttribute('aria-modal')) return
    if (drawer.matches(':popover-open')) {
      drawer.hidePopover()
    }
    setBackgroundInert(false)
    drawer.removeAttribute('aria-modal')
    if (isSidebarOpen.value) {
      isSidebarOpen.value = false
    }
    hamburgerBtnRef.value?.focus()
  }

  function onDrawerBackdropClick(event) {
    const sheet = drawerSheetRef.value
    if (isMobileViewport.value && sheet && !sheet.contains(event.target)) {
      isSidebarOpen.value = false
    }
  }

  function handleKeydown(event) {
    if (event.key === 'Escape' && isMobileViewport.value && isSidebarOpen.value) {
      isSidebarOpen.value = false
    }
  }

  function handleFallbackScroll() {
    const drawer = drawerRef.value
    const scroller = drawerScrollerRef.value
    const sheet = drawerSheetRef.value
    if (!drawer || !scroller || !sheet || !sheet.offsetWidth) return
    const ratio = Math.max(0, Math.min(1, 1 - scroller.scrollLeft / sheet.offsetWidth))
    drawer.style.setProperty('--drawer-backdrop', String(ratio))
  }

  function handleMediaChange(e) {
    isMobileViewport.value = e.matches
    if (!e.matches) {
      const drawer = drawerRef.value
      if (drawer?.matches(':popover-open')) drawer.hidePopover()
      drawer?.removeAttribute('aria-modal')
      setBackgroundInert(false)
      isSidebarOpen.value = false
    }
  }

  watch(isSidebarOpen, (open) => {
    if (!isMobileViewport.value) return
    if (open) openDrawer()
    else closeDrawer()
  })

  onMounted(() => {
    mql = window.matchMedia('(max-width: 768px)')
    isMobileViewport.value = mql.matches
    mql.addEventListener('change', handleMediaChange)
    document.addEventListener('keydown', handleKeydown)

    const drawer = drawerRef.value
    const scroller = drawerScrollerRef.value
    const sheet = drawerSheetRef.value

    if (drawer && sheet) {
      const visibleThreshold = Math.min(0.05, 1 / Math.max(1, window.innerWidth))
      observer = new IntersectionObserver(
        (entries) => {
          const entry = entries.at(-1)
          if (!entry || !isMobileViewport.value) return
          if (entry.intersectionRatio < visibleThreshold) {
            onDrawerClosed()
          }
        },
        { root: drawer, threshold: [visibleThreshold, 1] }
      )
      observer.observe(sheet)
    }

    if (scroller && !CSS.supports('animation-timeline: scroll()')) {
      scroller.addEventListener('scroll', handleFallbackScroll, { passive: true })
    }
  })

  onUnmounted(() => {
    mql?.removeEventListener('change', handleMediaChange)
    document.removeEventListener('keydown', handleKeydown)
    observer?.disconnect()
    drawerScrollerRef.value?.removeEventListener('scroll', handleFallbackScroll)
    setBackgroundInert(false)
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
