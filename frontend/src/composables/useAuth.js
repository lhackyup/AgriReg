import { ref } from 'vue'

export const API_URL = import.meta.env.DEV ? 'http://localhost:8080/api/v1' : '/api/v1'

const token = ref(localStorage.getItem('token') || '')
const currentUser = ref(null)
if (localStorage.getItem('user')) {
  try {
    currentUser.value = JSON.parse(localStorage.getItem('user'))
  } catch (e) {
    currentUser.value = null
  }
}

const showLandingPage = ref(true)
const licenseValid = ref(true)

let interceptorInstalled = false

export function installFetchInterceptor() {
  if (interceptorInstalled || typeof window === 'undefined') return
  interceptorInstalled = true

  const originalFetch = window.fetch
  window.fetch = async function (url, options = {}) {
    const urlStr = typeof url === 'string' ? url : url && url.url ? url.url : ''
    if (urlStr.includes('/api/v1') && !urlStr.includes('/auth/login') && !urlStr.includes('/auth/register')) {
      if (!options.headers) {
        options.headers = {}
      }
      const savedToken = localStorage.getItem('token')
      if (savedToken) {
        if (options.headers instanceof Headers) {
          options.headers.set('Authorization', `Bearer ${savedToken}`)
        } else if (Array.isArray(options.headers)) {
          options.headers.push(['Authorization', `Bearer ${savedToken}`])
        } else {
          options.headers['Authorization'] = `Bearer ${savedToken}`
        }
      }
    }

    const response = await originalFetch(url, options)

    if (response.status === 401 && urlStr.includes('/api/v1') && !urlStr.includes('/auth/login')) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      token.value = ''
      currentUser.value = null
    }

    if (
      response.status === 402 &&
      urlStr.includes('/api/v1') &&
      !urlStr.includes('/license/status') &&
      !urlStr.includes('/license/activate')
    ) {
      licenseValid.value = false
    }

    return response
  }
}

export function useAuth() {
  return {
    API_URL,
    token,
    currentUser,
    showLandingPage,
    licenseValid,
    installFetchInterceptor,
  }
}
