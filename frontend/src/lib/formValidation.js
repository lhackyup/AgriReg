/**
 * Synchronizes programmatic ARIA validation state (aria-invalid, aria-describedby,
 * and polite live-region announcements) with CSS :user-invalid after user interaction.
 */
export function initAccessibleValidation() {
  if (typeof document === 'undefined') return

  const supportsUserInvalid = typeof CSS !== 'undefined' && CSS.supports?.('selector(:user-invalid)')

  const announcer = document.createElement('div')
  announcer.setAttribute('aria-live', 'polite')
  announcer.classList.add('visually-hidden')
  document.body.append(announcer)

  let announceTimer
  let announcedField
  const flagged = new WeakSet()
  const announced = new WeakSet()

  const linkError = (el, shown) => {
    const errorId = el.dataset?.error
    if (!errorId) return
    const ids = (el.getAttribute('aria-describedby') || '')
      .split(/\s+/)
      .filter((id) => id && id !== errorId)
    if (shown) ids.push(errorId)
    if (ids.length) el.setAttribute('aria-describedby', ids.join(' '))
    else el.removeAttribute('aria-describedby')
  }

  const spokenText = (node) => {
    const copy = node.cloneNode(true)
    copy.querySelectorAll('[aria-hidden="true"]').forEach((n) => n.remove())
    copy
      .querySelectorAll('[role="img"][aria-label]')
      .forEach((n) => n.replaceWith(`${n.getAttribute('aria-label')}: `))
    return copy.textContent.replace(/\s+/g, ' ').trim()
  }

  const announceError = (el) => {
    const errorId = el.dataset?.error
    if (!errorId) return
    const error = document.getElementById(errorId)
    if (!error) return
    const label = el.labels?.[0] ? `${spokenText(el.labels[0])}: ` : ''
    clearTimeout(announceTimer)
    announcer.textContent = ''
    announcedField = el
    announceTimer = setTimeout(() => {
      announcer.textContent = label + spokenText(error)
    }, 500)
  }

  const syncAria = (el, announce = false) => {
    if (!el || !el.matches?.('input, select, textarea')) return
    if (el.disabled || el.type === 'hidden') return

    const invalid = supportsUserInvalid
      ? el.matches(':user-invalid')
      : el.classList.contains('user-invalid-fallback')

    if (invalid) {
      if (announce && !announced.has(el)) {
        announceError(el)
        announced.add(el)
      }
      el.setAttribute('aria-invalid', 'true')
      linkError(el, true)
      flagged.add(el)
    } else if (flagged.has(el) || el.getAttribute('aria-invalid') !== 'true') {
      el.setAttribute('aria-invalid', 'false')
      linkError(el, false)
      flagged.delete(el)
      announced.delete(el)
      if (announcedField === el) {
        clearTimeout(announceTimer)
        announcer.textContent = ''
      }
    }
  }

  // Initialize existing fields and dynamically mounted Vue dialog/tab fields
  document.querySelectorAll('input, select, textarea').forEach((el) => syncAria(el))

  const observer = new MutationObserver((mutations) => {
    for (const m of mutations) {
      for (const node of m.addedNodes) {
        if (node.nodeType !== 1) continue
        if (node.matches?.('input, select, textarea')) syncAria(node)
        node.querySelectorAll?.('input, select, textarea').forEach((el) => syncAria(el))
      }
    }
  })
  observer.observe(document.body, { childList: true, subtree: true })

  document.addEventListener('blur', (e) => syncAria(e.target, true), true)
  document.addEventListener('input', (e) => {
    if (e.target?.hasAttribute?.('aria-invalid')) syncAria(e.target)
  })
  document.addEventListener('change', (e) => syncAria(e.target, true), true)
  document.addEventListener(
    'invalid',
    (e) => {
      if (e.target?.matches?.('input, select, textarea')) {
        if (!supportsUserInvalid) e.target.classList.add('user-invalid-fallback')
        announced.add(e.target)
        syncAria(e.target)
      }
    },
    true
  )
  document.addEventListener(
    'reset',
    (e) => {
      const form = e.target
      setTimeout(() => {
        if (!form?.elements) return
        ;[...form.elements].forEach((el) => {
          el.classList?.remove('user-invalid-fallback')
          syncAria(el)
        })
      })
    },
    true
  )
}
