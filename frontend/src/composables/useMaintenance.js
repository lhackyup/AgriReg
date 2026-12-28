import { ref, computed } from 'vue'

export function useMaintenance({
  API_URL,
  currentLang,
  selectedFarmId,
  isHobbyist,
  tractors,
  sprayers,
  operators,
  purchases,
  activeTab,
  fetchData,
  apiError,
  apiSuccess,
  plots,
  fieldTasks,
}) {
  // --- MACHINERY MAINTENANCE & UNIFIED DEADLINES ---
  const machineryMaintenance = ref([])
  const maintenanceSearch = ref('')
  const maintenanceTypeFilter = ref('all')
  const maintenanceAssetFilter = ref('all')
  const showMaintenanceModal = ref(false)
  const editingMaintenanceId = ref('')
  const maintenanceAssetChoice = ref('') // 'tractor:<id>' or 'sprayer:<id>'
  const maintenanceForm = ref({
    tractor_id: '',
    sprayer_id: '',
    maintenance_date: '',
    maintenance_type: 'service',
    description: '',
    hours_at_maintenance: null,
    next_service_hours: null,
    next_due_date: '',
    cost_eur: null,
    provider: '',
    notes: '',
    update_machinery: true
  })

  const maintenanceTypes = [
    { value: 'service', icon: '🔧', it: 'Tagliando Ordinario', en: 'Routine Service' },
    { value: 'repair', icon: '🛠️', it: 'Riparazione / Ricambi', en: 'Repair / Parts' },
    { value: 'inspection', icon: '📋', it: 'Revisione Periodica', en: 'Periodic Inspection' },
    { value: 'insurance', icon: '🛡️', it: 'Assicurazione', en: 'Insurance' },
    { value: 'calibration', icon: '🎯', it: 'Taratura Atomizzatore', en: 'Sprayer Calibration' }
  ]

  function getMaintenanceTypeInfo(type) {
    return maintenanceTypes.find(t => t.value === type) || { value: type, icon: '🔧', it: type, en: type }
  }

  function getMaintenanceAssetName(m) {
    if (m.tractor_id) {
      const tr = tractors.value.find(t => t.id === m.tractor_id)
      return tr ? `🚜 ${tr.brand} ${tr.model}` : '🚜 Trattore'
    }
    if (m.sprayer_id) {
      const sp = sprayers.value.find(s => s.id === m.sprayer_id)
      return sp ? `💨 ${sp.brand} ${sp.model}` : '💨 Atomizzatore'
    }
    return '—'
  }

  const filteredMaintenance = computed(() => {
    const q = maintenanceSearch.value.trim().toLowerCase()
    return machineryMaintenance.value.filter(m => {
      if (maintenanceTypeFilter.value !== 'all' && m.maintenance_type !== maintenanceTypeFilter.value) return false
      if (maintenanceAssetFilter.value !== 'all') {
        const [kind, id] = maintenanceAssetFilter.value.split(':')
        if (kind === 'tractor' && m.tractor_id !== id) return false
        if (kind === 'sprayer' && m.sprayer_id !== id) return false
      }
      if (!q) return true
      const assetName = getMaintenanceAssetName(m).toLowerCase()
      return (
        (m.description || '').toLowerCase().includes(q) ||
        (m.provider || '').toLowerCase().includes(q) ||
        (m.notes || '').toLowerCase().includes(q) ||
        assetName.includes(q)
      )
    })
  })

  const maintenanceSummaryMetrics = computed(() => {
    let totalCost = 0
    let serviceCount = 0
    for (const m of filteredMaintenance.value) {
      if (m.cost_eur) totalCost += Number(m.cost_eur)
      if (m.maintenance_type === 'service') serviceCount++
    }
    const nearServiceTractors = tractors.value.filter(t => t.next_service_hours > 0 && (Number(t.next_service_hours) - Number(t.working_hours || 0)) <= 25).length
    return {
      count: filteredMaintenance.value.length,
      totalCost: totalCost.toFixed(2),
      serviceCount,
      nearServiceTractors
    }
  })

  // Unified Deadlines
  const deadlineCategoryFilter = ref('all') // all, machinery, operator, plot
  const deadlineStatusFilter = ref('all')   // all, expired, soon, ok

  const unifiedDeadlines = computed(() => {
    const items = []
    const today = new Date()
    today.setHours(0, 0, 0, 0)

    const addDateDeadline = (id, category, itemName, label, dateStr, actionFn) => {
      if (!dateStr) return
      const d = new Date(dateStr)
      if (isNaN(d.getTime())) return
      d.setHours(0, 0, 0, 0)
      const diffDays = Math.ceil((d - today) / (1000 * 60 * 60 * 24))
      let status = 'ok'
      if (diffDays <= 0) status = 'expired'
      else if (diffDays <= 60) status = 'soon'
      items.push({ id, category, itemName, label, dueLabel: dateStr, diffDays, sortKey: diffDays, status, actionFn })
    }

    for (const t of tractors.value) {
      const name = `🚜 ${t.brand} ${t.model}`
      addDateDeadline(`tr-ins-${t.id}`, 'machinery', name, currentLang.value === 'it' ? 'Assicurazione' : 'Insurance', t.insurance_expiration_date, () => openQuickMaintenanceForDeadline('tractor', t.id, 'insurance'))
      addDateDeadline(`tr-rev-${t.id}`, 'machinery', name, currentLang.value === 'it' ? 'Revisione Periodica' : 'Inspection', t.next_revision_date, () => openQuickMaintenanceForDeadline('tractor', t.id, 'inspection'))
      if (t.next_service_hours && Number(t.next_service_hours) > 0) {
        const rem = Number(t.next_service_hours) - Number(t.working_hours || 0)
        let status = 'ok'
        if (rem <= 0) status = 'expired'
        else if (rem <= 25) status = 'soon'
        items.push({
          id: `tr-srv-${t.id}`,
          category: 'machinery',
          itemName: name,
          label: currentLang.value === 'it' ? 'Tagliando a Ore' : 'Service Hours',
          dueLabel: `${t.working_hours || 0} / ${t.next_service_hours} h`,
          diffDays: Math.round(rem),
          isHours: true,
          sortKey: rem <= 0 ? -1 : (rem <= 25 ? rem : 120 + rem),
          status,
          actionFn: () => openQuickMaintenanceForDeadline('tractor', t.id, 'service')
        })
      }
    }

    if (!isHobbyist.value) {
      for (const s of sprayers.value) {
        const name = `💨 ${s.brand} ${s.model}`
        addDateDeadline(`sp-cal-${s.id}`, 'machinery', name, currentLang.value === 'it' ? 'Taratura Atomizzatore' : 'Calibration', s.next_calibration_date, () => openQuickMaintenanceForDeadline('sprayer', s.id, 'calibration'))
      }
    }

    for (const o of operators.value) {
      const name = `👤 ${o.name}`
      if (!o.no_license_pfnpo) {
        addDateDeadline(`op-lic-${o.id}`, 'operator', name, currentLang.value === 'it' ? 'Patentino Fitosanitario' : 'Pesticide License', o.license_expiration_date, () => editOperator(o))
      }
      if (!isHobbyist.value) {
        addDateDeadline(`op-med-${o.id}`, 'operator', name, currentLang.value === 'it' ? 'Visita Medica' : 'Medical Check', o.medical_expiration_date, () => editOperator(o))
        addDateDeadline(`op-saf-${o.id}`, 'operator', name, currentLang.value === 'it' ? 'Corso Sicurezza' : 'Safety Course', o.safety_course_expiration_date, () => editOperator(o))
      }
    }

    if (!isHobbyist.value) {
      for (const p of plots.value) {
        if (p.contract_end_date) {
          addDateDeadline(`pl-ctr-${p.id}`, 'plot', `📍 ${p.name}`, currentLang.value === 'it' ? 'Scadenza Contratto Affitto' : 'Lease End Date', p.contract_end_date, () => editPlot(p))
        }
      }
    }

    if (fieldTasks && fieldTasks.value) {
      for (const ft of fieldTasks.value) {
        if (ft.due_date && ft.status !== 'completed') {
          addDateDeadline(`ft-due-${ft.id}`, 'field_task', `📋 ${ft.title}`, ft.due_label || (currentLang.value === 'it' ? 'Lavoro nel campo' : 'Field Task'), ft.due_date, () => {
            if (activeTab) activeTab.value = 'field_tasks'
          })
        }
      }
    }

    return items.sort((a, b) => a.sortKey - b.sortKey)
  })

  const filteredUnifiedDeadlines = computed(() => {
    return unifiedDeadlines.value.filter(d => {
      if (deadlineCategoryFilter.value !== 'all' && d.category !== deadlineCategoryFilter.value) return false
      if (deadlineStatusFilter.value !== 'all' && d.status !== deadlineStatusFilter.value) return false
      return true
    })
  })

  const urgentDeadlinesCount = computed(() => {
    return unifiedDeadlines.value.filter(d => d.status === 'expired' || d.status === 'soon').length
  })


  function onMaintenanceAssetChange() {
    const val = maintenanceAssetChoice.value || ''
    if (val.startsWith('tractor:')) {
      const id = val.slice(8)
      maintenanceForm.value.tractor_id = id
      maintenanceForm.value.sprayer_id = ''
      const tr = tractors.value.find(t => t.id === id)
      if (tr) {
        maintenanceForm.value.hours_at_maintenance = tr.working_hours || 0
        if (maintenanceForm.value.maintenance_type === 'service' && !maintenanceForm.value.next_service_hours) {
          maintenanceForm.value.next_service_hours = Number(tr.working_hours || 0) + 250
        }
      }
    } else if (val.startsWith('sprayer:')) {
      maintenanceForm.value.sprayer_id = val.slice(8)
      maintenanceForm.value.tractor_id = ''
      maintenanceForm.value.hours_at_maintenance = null
    } else {
      maintenanceForm.value.tractor_id = ''
      maintenanceForm.value.sprayer_id = ''
    }
  }

  function openAddMaintenanceModal() {
    editingMaintenanceId.value = ''
    maintenanceAssetChoice.value = tractors.value.length > 0 ? `tractor:${tractors.value[0].id}` : (sprayers.value.length > 0 ? `sprayer:${sprayers.value[0].id}` : '')
    maintenanceForm.value = {
      tractor_id: '',
      sprayer_id: '',
      maintenance_date: new Date().toISOString().slice(0, 10),
      maintenance_type: 'service',
      description: '',
      hours_at_maintenance: null,
      next_service_hours: null,
      next_due_date: '',
      cost_eur: null,
      provider: '',
      notes: '',
      update_machinery: true
    }
    onMaintenanceAssetChange()
    showMaintenanceModal.value = true
  }

  function openQuickMaintenanceForDeadline(kind, id, type) {
    openAddMaintenanceModal()
    maintenanceAssetChoice.value = `${kind}:${id}`
    maintenanceForm.value.maintenance_type = type
    if (type === 'service') maintenanceForm.value.description = currentLang.value === 'it' ? 'Tagliando periodico (olio e filtri)' : 'Routine service'
    else if (type === 'inspection') maintenanceForm.value.description = currentLang.value === 'it' ? 'Rinnovo revisione periodica' : 'Periodic inspection renewal'
    else if (type === 'insurance') maintenanceForm.value.description = currentLang.value === 'it' ? 'Rinnovo polizza assicurativa' : 'Insurance renewal'
    else if (type === 'calibration') maintenanceForm.value.description = currentLang.value === 'it' ? 'Taratura funzionale atomizzatore' : 'Sprayer calibration'
    onMaintenanceAssetChange()
  }

  function editMaintenance(m) {
    editingMaintenanceId.value = m.id
    maintenanceAssetChoice.value = m.tractor_id ? `tractor:${m.tractor_id}` : (m.sprayer_id ? `sprayer:${m.sprayer_id}` : '')
    maintenanceForm.value = {
      tractor_id: m.tractor_id || '',
      sprayer_id: m.sprayer_id || '',
      maintenance_date: m.maintenance_date,
      maintenance_type: m.maintenance_type || 'service',
      description: m.description || '',
      hours_at_maintenance: m.hours_at_maintenance || null,
      next_service_hours: m.next_service_hours || null,
      next_due_date: m.next_due_date || '',
      cost_eur: m.cost_eur || null,
      provider: m.provider || '',
      notes: m.notes || '',
      update_machinery: false
    }
    showMaintenanceModal.value = true
  }

  async function submitMaintenance() {
    try {
      const data = {
        ...maintenanceForm.value,
        farm_id: selectedFarmId.value,
        hours_at_maintenance: maintenanceForm.value.hours_at_maintenance ? Number(maintenanceForm.value.hours_at_maintenance) : 0,
        next_service_hours: maintenanceForm.value.next_service_hours ? Number(maintenanceForm.value.next_service_hours) : 0,
        cost_eur: maintenanceForm.value.cost_eur ? Number(maintenanceForm.value.cost_eur) : 0
      }
      let res
      if (editingMaintenanceId.value) {
        data.id = editingMaintenanceId.value
        res = await fetch(`${API_URL}/machinery-maintenance`, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
      } else {
        res = await fetch(`${API_URL}/machinery-maintenance`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
      }
      if (res.ok) {
        showMaintenanceModal.value = false
        editingMaintenanceId.value = ''
        await fetchData()
      } else {
        const errData = await res.json()
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  async function deleteMaintenance(id) {
    if (!confirm(currentLang.value === 'it' ? 'Sei sicuro di voler eliminare questo intervento?' : 'Are you sure you want to delete this maintenance record?')) return
    try {
      const res = await fetch(`${API_URL}/machinery-maintenance?id=${id}&farm_id=${selectedFarmId.value}`, {
        method: 'DELETE'
      })
      if (res.ok) {
        await fetchData()
      } else {
        const errData = await res.json()
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  function exportMaintenanceCSV() {
    const headers = ['Data', 'Mezzo', 'Tipo', 'Descrizione', 'Ore Mezzo', 'Prossimo Tagliando (h)', 'Prossima Scadenza', 'Costo EUR', 'Officina/Fornitore', 'Note']
    const rows = filteredMaintenance.value.map(m => [
      m.maintenance_date,
      getMaintenanceAssetName(m),
      getMaintenanceTypeInfo(m.maintenance_type).it,
      m.description,
      m.hours_at_maintenance || '',
      m.next_service_hours || '',
      m.next_due_date || '',
      m.cost_eur || '',
      m.provider || '',
      (m.notes || '').replace(/\r?\n/g, ' ')
    ].map(val => `"${String(val).replace(/"/g, '""')}"`).join(','))
    const csvContent = [headers.join(','), ...rows].join('\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `manutenzioni_${new Date().toISOString().slice(0, 10)}.csv`
    link.click()
    URL.revokeObjectURL(url)
  }

  return {
    deadlineCategoryFilter,
    deadlineStatusFilter,
    filteredUnifiedDeadlines,
    machineryMaintenance,
    maintenanceAssetFilter,
    maintenanceTypeFilter,
    maintenanceSearch,
    showMaintenanceModal,
    editingMaintenanceId,
    maintenanceAssetChoice,
    maintenanceForm,
    maintenanceTypes,
    getMaintenanceTypeInfo,
    getMaintenanceAssetName,
    filteredMaintenance,
    maintenanceSummaryMetrics,
    unifiedDeadlines,
    urgentDeadlinesCount,
    onMaintenanceAssetChange,
    openAddMaintenanceModal,
    openQuickMaintenanceForDeadline,
    editMaintenance,
    submitMaintenance,
    deleteMaintenance,
    exportMaintenanceCSV,
  }
}
