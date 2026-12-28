import { ref, computed } from 'vue'

export function useMcpAndUsers({
  API_URL,
  currentLang,
  selectedFarmId,
  apiError,
  apiSuccess,
  farms,
  token,
  currentUser,
}) {
  const showUserModal = ref(false)
  // --- MCP TOKENS ---
  const mcpTokens = ref([])
  const newlyCreatedMcpToken = ref('')
  const mcpTokenForm = ref({
    name: '',
    farm_id: '',
    scope: 'read_write',
    expires_days: 90
  })

  const mcpEndpointUrl = computed(() => {
    return `${window.location.origin}/mcp`
  })


  // Email Verification Settings State
  const emailSettings = ref({
    enabled: false,
    smtp_host: '',
    smtp_port: 587,
    smtp_user: '',
    smtp_password: '',
    smtp_from: '',
    smtp_security: 'tls',
    app_url_base: window.location.origin
  })
  const emailSettingsSuccess = ref('')
  const emailSettingsError = ref('')
  const savingEmailSettings = ref(false)
  const authSuccess = ref('')

  // User Management State
  const users = ref([])
  const userForm = ref({
    id: '',
    email: '',
    phone_number: '',
    password: '',
    role: 'operator',
    is_approved: true,
    farm_ids: []
  })


  // User management helpers
  async function fetchUsers() {
    try {
      const res = await fetch(`${API_URL}/users`)
      if (res.ok) {
        users.value = await res.json()
      }
    } catch (err) {
      console.error('Failed to fetch users:', err)
    }
  }

  async function fetchEmailSettings() {
    try {
      const res = await fetch(`${API_URL}/admin/email-settings`)
      if (res.ok) {
        const data = await res.json()
        emailSettings.value = {
          enabled: data.enabled || false,
          smtp_host: data.smtp_host || '',
          smtp_port: data.smtp_port || 587,
          smtp_user: data.smtp_user || '',
          smtp_password: data.smtp_password || '',
          smtp_from: data.smtp_from || '',
          smtp_security: data.smtp_security || 'tls',
          app_url_base: data.app_url_base || window.location.origin
        }
      }
    } catch (err) {
      console.error('Failed to fetch email settings:', err)
    }
  }

  async function saveEmailSettings() {
    savingEmailSettings.value = true
    emailSettingsSuccess.value = ''
    emailSettingsError.value = ''
    try {
      const res = await fetch(`${API_URL}/admin/email-settings`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token.value}`
        },
        body: JSON.stringify(emailSettings.value)
      })
      if (res.ok) {
        emailSettingsSuccess.value = currentLang.value === 'it'
          ? 'Configurazione salvata e test di connessione SMTP superato con successo!'
          : 'Configuration saved and SMTP connection test passed successfully!'
      } else {
        const data = await res.json()
        emailSettingsError.value = data.error || 'Failed to save settings'
      }
    } catch (err) {
      emailSettingsError.value = currentLang.value === 'it'
        ? 'Errore di connessione al server.'
        : 'Connection error to the server.'
    } finally {
      savingEmailSettings.value = false
    }
  }

  async function deleteUser(user) {
    if (currentUser.value && user.id === currentUser.value.id) {
      alert(currentLang.value === 'it' ? 'Non puoi cancellare il tuo stesso account!' : 'You cannot delete your own account!')
      return
    }

    const confirmMsg = currentLang.value === 'it' 
      ? `Sei sicuro di voler eliminare definitivamente l'utente ${user.email}?` 
      : `Are you sure you want to permanently delete user ${user.email}?`
      
    if (!confirm(confirmMsg)) {
      return
    }

    try {
      const res = await fetch(`${API_URL}/users/${user.id}`, {
        method: 'DELETE'
      })
      if (res.ok) {
        await fetchUsers()
        alert(currentLang.value === 'it' ? 'Utente eliminato con successo!' : 'User deleted successfully!')
      } else {
        const errData = await res.json()
        apiError.value = errData.error || 'Failed to delete user'
      }
    } catch (err) {
      apiError.value = err.message
    }
  }

  async function saveUser() {
    if (!userForm.value.email || !userForm.value.phone_number || !userForm.value.role) {
      apiError.value = t('errFillMandatory')
      return
    }
    
    const isEditing = !!userForm.value.id
    if (!isEditing && !userForm.value.password) {
      apiError.value = t('errFillMandatory')
      return
    }

    try {
      const payload = {
        id: userForm.value.id,
        email: userForm.value.email,
        phone_number: userForm.value.phone_number,
        role: userForm.value.role,
        is_approved: userForm.value.is_approved,
        farm_ids: userForm.value.farm_ids
      }
      if (userForm.value.password) {
        payload.password = userForm.value.password
      }

      const res = await fetch(`${API_URL}/users`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(payload)
      })
      
      if (res.ok) {
        showUserModal.value = false
        await fetchUsers()
        alert(t('successUserSaved'))
      } else {
        const errData = await res.json()
        apiError.value = errData.error || 'Failed to save user'
      }
    } catch (err) {
      console.error('Save user error:', err)
      apiError.value = 'Failed to connect to server'
    }
  }

  async function removeUserFromFarm(user, farmId) {
    const farm = farms.value.find(f => f.id === farmId)
    const farmName = farm ? farm.company_name : farmId
    const confirmMsg = currentLang.value === 'it' 
      ? `Dissociare l'utente ${user.email} dall'azienda ${farmName}?`
      : `Dissociate user ${user.email} from farm ${farmName}?`
    if (!confirm(confirmMsg)) {
      return
    }
    
    try {
      const res = await fetch(`${API_URL}/users/${user.id}/farms/${farmId}`, {
        method: 'DELETE'
      })
      if (res.ok) {
        await fetchUsers()
        alert(t('successUserRemoved'))
      } else {
        const errData = await res.json()
        apiError.value = errData.error || 'Failed to remove association'
      }
    } catch (err) {
      console.error('Dissociate user error:', err)
      apiError.value = 'Failed to connect to server'
    }
  }

  function openAddUserModal() {
    userForm.value = {
      id: '',
      email: '',
      phone_number: '',
      password: '',
      role: 'operator',
      is_approved: true,
      farm_ids: []
    }
    apiError.value = ''
    showUserModal.value = true
  }

  function editUser(user) {
    userForm.value = {
      id: user.id,
      email: user.email,
      phone_number: user.phone_number,
      password: '',
      role: user.role,
      is_approved: user.is_approved !== undefined ? user.is_approved : true,
      farm_ids: user.farm_ids ? [...user.farm_ids] : []
    }
    apiError.value = ''
    showUserModal.value = true
  }


  async function fetchMcpTokens() {
    try {
      const res = await fetch(`${API_URL}/mcp-tokens`)
      if (res.ok) {
        mcpTokens.value = (await res.json()) || []
      }
    } catch (err) {
      console.error('Failed to fetch MCP tokens:', err)
    }
  }

  async function createMcpToken() {
    try {
      newlyCreatedMcpToken.value = ''
      const res = await fetch(`${API_URL}/mcp-tokens`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(mcpTokenForm.value)
      })
      if (res.ok) {
        const created = await res.json()
        newlyCreatedMcpToken.value = created.raw_token || ''
        mcpTokenForm.value.name = ''
        await fetchMcpTokens()
      } else {
        const errData = await res.json().catch(() => ({}))
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  async function revokeMcpToken(id) {
    if (!confirm(currentLang.value === 'it' ? 'Sei sicuro di voler revocare questo token MCP?' : 'Are you sure you want to revoke this MCP token?')) return
    try {
      const res = await fetch(`${API_URL}/mcp-tokens?id=${id}`, { method: 'DELETE' })
      if (res.ok) {
        await fetchMcpTokens()
      } else {
        const errData = await res.json().catch(() => ({}))
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  async function copyMcpText(text) {
    try {
      await navigator.clipboard.writeText(text)
      alert(currentLang.value === 'it' ? 'Copiato negli appunti!' : 'Copied to clipboard!')
    } catch {
      alert(text)
    }
  }

  return {
    authSuccess,
    mcpTokens,
    newlyCreatedMcpToken,
    mcpTokenForm,
    mcpEndpointUrl,
    emailSettings,
    savingEmailSettings,
    emailSettingsSuccess,
    emailSettingsError,
    users,
    showUserModal,
    userForm,
    fetchUsers,
    fetchEmailSettings,
    saveEmailSettings,
    deleteUser,
    saveUser,
    removeUserFromFarm,
    openAddUserModal,
    editUser,
    fetchMcpTokens,
    createMcpToken,
    revokeMcpToken,
    copyMcpText,
  }
}
