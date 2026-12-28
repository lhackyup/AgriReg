import { ref, computed } from 'vue'

export function useAgronomic({
  API_URL,
  currentLang,
  selectedFarmId,
  plots,
  tractors,
  operators,
  fetchData,
  apiError,
  apiSuccess,
  onAgronomicLogCreated,
}) {
  // --- AGRONOMIC DIARY ---
  const agronomicLogs = ref([])
  const agronomicSearch = ref('')
  const agronomicYearFilter = ref('all')
  const agronomicCategoryFilter = ref('all')
  const agronomicPlotFilter = ref('all')
  const showAgronomicModal = ref(false)
  const editingAgronomicId = ref('')
  const agronomicForm = ref({
    log_date: '',
    category: 'fertilization',
    operation_name: '',
    plot_id: '',
    operator_id: '',
    tractor_id: '',
    product_or_material: '',
    quantity: null,
    unit: 'kg',
    nitrogen_pct: null,
    fertilizer_type: 'organic',
    duration_hours: null,
    update_tractor_hours: true,
    notes: ''
  })

  const agronomicCategories = [
    { value: 'fertilization', icon: '🌱', it: 'Concimazione', en: 'Fertilization', presets: ['Concimazione organica', 'Concimazione minerale NPK', 'Concimazione fogliare', 'Ammendamento'] },
    { value: 'tillage', icon: '🚜', it: 'Lavorazione Terreno', en: 'Tillage', presets: ['Trinciatura', 'Fresatura', 'Aratura', 'Erpicatura', 'Sarchiatura'] },
    { value: 'pruning', icon: '✂️', it: 'Potatura & Verde', en: 'Pruning & Canopy', presets: ['Potatura invernale', 'Potatura verde', 'Sfalcio erba', 'Spollonatura'] },
    { value: 'irrigation', icon: '💧', it: 'Irrigazione', en: 'Irrigation', presets: ['Irrigazione a goccia', 'Irrigazione a pioggia', 'Irrigazione di soccorso'] },
    { value: 'sowing', icon: '🌿', it: 'Semina & Impianto', en: 'Sowing & Planting', presets: ['Semina', 'Trapianto', 'Sovescio', 'Inerbimento'] },
    { value: 'observation', icon: '👁️', it: 'Osservazione Campo', en: 'Field Observation', presets: ['Monitoraggio parassiti', 'Fioritura', 'Allegagione', 'Danno meteo'] }
  ]

  function getAgronomicCategoryInfo(cat) {
    return agronomicCategories.find(c => c.value === cat) || { value: cat, icon: '📝', it: cat, en: cat, presets: [] }
  }

  const agronomicCategoryPresets = computed(() => {
    return getAgronomicCategoryInfo(agronomicForm.value.category).presets || []
  })

  const agronomicYears = computed(() => {
    const years = new Set()
    for (const a of agronomicLogs.value) {
      if (a.log_date && a.log_date.length >= 4) years.add(a.log_date.slice(0, 4))
    }
    return Array.from(years).sort((a, b) => b.localeCompare(a))
  })

  const filteredAgronomicLogs = computed(() => {
    const q = agronomicSearch.value.trim().toLowerCase()
    return agronomicLogs.value.filter(a => {
      if (agronomicYearFilter.value !== 'all' && !(a.log_date || '').startsWith(agronomicYearFilter.value)) return false
      if (agronomicCategoryFilter.value !== 'all' && a.category !== agronomicCategoryFilter.value) return false
      if (agronomicPlotFilter.value !== 'all' && a.plot_id !== agronomicPlotFilter.value) return false
      if (!q) return true
      const plotName = (plots.value.find(p => p.id === a.plot_id)?.name || '').toLowerCase()
      return (
        (a.operation_name || '').toLowerCase().includes(q) ||
        (a.product_or_material || '').toLowerCase().includes(q) ||
        (a.notes || '').toLowerCase().includes(q) ||
        plotName.includes(q)
      )
    })
  })

  function computeLogNitrogenKg(a) {
    if (!a || !a.quantity || !a.nitrogen_pct) return null
    const qty = Number(a.quantity)
    const pct = Number(a.nitrogen_pct)
    if (qty <= 0 || pct <= 0) return null
    const kgMat = a.unit === 'quintali' ? qty * 100 : (a.unit === 'tonnellate' ? qty * 1000 : qty)
    return (kgMat * pct) / 100
  }

  const agronomicSummaryMetrics = computed(() => {
    let totalHours = 0
    let totalNitrogenKg = 0
    let totalWaterM3 = 0
    for (const a of filteredAgronomicLogs.value) {
      if (a.duration_hours) totalHours += Number(a.duration_hours)
      const nKg = computeLogNitrogenKg(a)
      if (nKg) totalNitrogenKg += nKg
      if (a.category === 'irrigation' && a.quantity) {
        if (a.unit === 'm3') totalWaterM3 += Number(a.quantity)
        else if (a.unit === 'lt') totalWaterM3 += Number(a.quantity) / 1000
      }
    }
    return {
      count: filteredAgronomicLogs.value.length,
      totalHours: totalHours.toFixed(1),
      totalNitrogenKg: totalNitrogenKg.toFixed(1),
      totalWaterM3: totalWaterM3.toFixed(1)
    }
  })

  const agronomicModalNitrogenPreview = computed(() => {
    const nKg = computeLogNitrogenKg(agronomicForm.value)
    if (!nKg) return null
    const p = plots.value.find(pl => pl.id === agronomicForm.value.plot_id)
    const perHa = p && p.area_hectares > 0 ? (nKg / p.area_hectares).toFixed(1) : null
    return { totalKg: nKg.toFixed(1), perHa, isZvn: p?.is_nitrate_vulnerable }
  })

  // --- ZVN FERTILIZATION REGISTER ---
  const zvnYearFilter = ref('all')
  const zvnOnlyFilter = ref(false)

  const zvnFertilizationsList = computed(() => {
    return agronomicLogs.value.filter(a => {
      if (a.category !== 'fertilization') return false
      if (zvnYearFilter.value !== 'all' && !(a.log_date || '').startsWith(zvnYearFilter.value)) return false
      if (zvnOnlyFilter.value) {
        const p = plots.value.find(pl => pl.id === a.plot_id)
        if (!p || !p.is_nitrate_vulnerable) return false
      }
      return true
    })
  })

  const zvnPlotBalances = computed(() => {
    return plots.value
      .filter(p => !zvnOnlyFilter.value || p.is_nitrate_vulnerable)
      .map(p => {
        let orgKg = 0
        let minKg = 0
        let count = 0
        for (const a of agronomicLogs.value) {
          if (a.category !== 'fertilization' || a.plot_id !== p.id) continue
          if (zvnYearFilter.value !== 'all' && !(a.log_date || '').startsWith(zvnYearFilter.value)) continue
          count++
          const nKg = computeLogNitrogenKg(a) || 0
          if (a.fertilizer_type === 'mineral') minKg += nKg
          else orgKg += nKg
        }
        const area = Number(p.area_hectares || 0)
        const orgPerHa = area > 0 ? orgKg / area : 0
        const minPerHa = area > 0 ? minKg / area : 0
        const totPerHa = area > 0 ? (orgKg + minKg) / area : 0
        let zvnStatus = 'ok'
        if (p.is_nitrate_vulnerable) {
          if (orgPerHa > 170) zvnStatus = 'danger'
          else if (orgPerHa >= 140) zvnStatus = 'warning'
        }
        return {
          plot_id: p.id,
          name: p.name,
          area_hectares: area,
          is_nitrate_vulnerable: Boolean(p.is_nitrate_vulnerable),
          count,
          orgKg,
          minKg,
          totKg: orgKg + minKg,
          orgPerHa,
          minPerHa,
          totPerHa,
          zvnStatus
        }
      })
      .filter(b => b.is_nitrate_vulnerable || b.count > 0)
      .sort((a, b) => Number(b.is_nitrate_vulnerable) - Number(a.is_nitrate_vulnerable) || b.orgPerHa - a.orgPerHa)
  })

  const zvnSummaryMetrics = computed(() => {
    const zvnPlots = zvnPlotBalances.value.filter(b => b.is_nitrate_vulnerable)
    const exceeded = zvnPlots.filter(b => b.zvnStatus === 'danger').length
    let totOrg = 0
    let totAll = 0
    let totZvnArea = 0
    for (const b of zvnPlotBalances.value) {
      totAll += b.totKg
      if (b.is_nitrate_vulnerable) {
        totOrg += b.orgKg
        totZvnArea += b.area_hectares
      }
    }
    return {
      zvnPlotsCount: zvnPlots.length,
      exceededCount: exceeded,
      avgZvnOrgPerHa: totZvnArea > 0 ? (totOrg / totZvnArea).toFixed(1) : '0.0',
      totalNitrogenKg: totAll.toFixed(1)
    }
  })


  function openAddAgronomicModal() {
    editingAgronomicId.value = ''
    agronomicForm.value = {
      log_date: new Date().toISOString().slice(0, 10),
      category: 'fertilization',
      operation_name: '',
      plot_id: '',
      operator_id: '',
      tractor_id: '',
      product_or_material: '',
      quantity: null,
      unit: 'kg',
      nitrogen_pct: null,
      fertilizer_type: 'organic',
      duration_hours: null,
      update_tractor_hours: true,
      notes: ''
    }
    showAgronomicModal.value = true
  }

  function editAgronomicLog(a) {
    editingAgronomicId.value = a.id
    agronomicForm.value = {
      log_date: a.log_date,
      category: a.category || 'fertilization',
      operation_name: a.operation_name || '',
      plot_id: a.plot_id || '',
      operator_id: a.operator_id || '',
      tractor_id: a.tractor_id || '',
      product_or_material: a.product_or_material || '',
      quantity: a.quantity || null,
      unit: a.unit || 'kg',
      nitrogen_pct: a.nitrogen_pct || null,
      fertilizer_type: a.fertilizer_type || 'organic',
      duration_hours: a.duration_hours || null,
      update_tractor_hours: false,
      notes: a.notes || ''
    }
    showAgronomicModal.value = true
  }

  function onAgronomicCategoryChange() {
    if (agronomicForm.value.category === 'irrigation') {
      agronomicForm.value.unit = 'm3'
    } else if (agronomicForm.value.unit === 'm3') {
      agronomicForm.value.unit = 'kg'
    }
  }

  async function submitAgronomicLog() {
    try {
      const data = {
        ...agronomicForm.value,
        farm_id: selectedFarmId.value,
        quantity: agronomicForm.value.quantity ? Number(agronomicForm.value.quantity) : 0,
        nitrogen_pct: agronomicForm.value.nitrogen_pct ? Number(agronomicForm.value.nitrogen_pct) : 0,
        duration_hours: agronomicForm.value.duration_hours ? Number(agronomicForm.value.duration_hours) : 0
      }
      let res
      if (editingAgronomicId.value) {
        data.id = editingAgronomicId.value
        res = await fetch(`${API_URL}/agronomic-logs`, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
      } else {
        res = await fetch(`${API_URL}/agronomic-logs`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
      }
      if (res.ok) {
        const isNew = !editingAgronomicId.value
        let createdLog = null
        if (isNew) {
          try {
            createdLog = await res.json()
          } catch (_) {
            createdLog = null
          }
        }
        showAgronomicModal.value = false
        editingAgronomicId.value = ''
        if (isNew && onAgronomicLogCreated && createdLog) {
          await onAgronomicLogCreated(createdLog)
        }
        await fetchData()
      } else {
        const errData = await res.json()
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  async function deleteAgronomicLog(id) {
    if (!confirm(currentLang.value === 'it' ? 'Sei sicuro di voler eliminare questa operazione?' : 'Are you sure you want to delete this entry?')) return
    try {
      const res = await fetch(`${API_URL}/agronomic-logs?id=${id}&farm_id=${selectedFarmId.value}`, {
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

  function exportAgronomicLogsCSV() {
    const headers = ['Data', 'Categoria', 'Operazione', 'Appezzamento', 'Operatore', 'Trattore', 'Prodotto/Materiale', 'Quantita', 'Unita', 'Azoto %', 'Ore Lavoro', 'Note']
    const rows = filteredAgronomicLogs.value.map(a => {
      const catLabel = getAgronomicCategoryInfo(a.category).it
      const plotName = plots.value.find(p => p.id === a.plot_id)?.name || ''
      const opName = operators.value.find(o => o.id === a.operator_id)?.name || ''
      const tr = tractors.value.find(t => t.id === a.tractor_id)
      const trName = tr ? `${tr.brand} ${tr.model}` : ''
      return [
        a.log_date, catLabel, a.operation_name, plotName, opName, trName,
        a.product_or_material || '', a.quantity || '', a.unit || '', a.nitrogen_pct || '', a.duration_hours || '',
        (a.notes || '').replace(/\r?\n/g, ' ')
      ].map(val => `"${String(val).replace(/"/g, '""')}"`).join(',')
    })
    const csvContent = [headers.join(','), ...rows].join('\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `diario_agronomico_${new Date().toISOString().slice(0, 10)}.csv`
    link.click()
    URL.revokeObjectURL(url)
  }

  function openAddFertilizationModal() {
    openAddAgronomicModal()
    agronomicForm.value.category = 'fertilization'
    agronomicForm.value.fertilizer_type = 'organic'
  }

  function exportZvnFertilizationsCSV() {
    const headers = ['Data', 'Appezzamento', 'ZVN', 'Superficie (ha)', 'Tipo Concime', 'Prodotto', 'Quantita', 'Unita', 'Titolo % N', 'Azoto Totale (kg N)', 'Note']
    const rows = zvnFertilizationsList.value.map(a => {
      const p = plots.value.find(pl => pl.id === a.plot_id)
      const nKg = computeLogNitrogenKg(a)
      return [
        a.log_date,
        p ? p.name : '',
        p && p.is_nitrate_vulnerable ? 'SI' : 'NO',
        p ? p.area_hectares : '',
        a.fertilizer_type === 'mineral' ? 'Minerale' : 'Organico',
        a.product_or_material || a.operation_name,
        a.quantity || '',
        a.unit || '',
        a.nitrogen_pct || '',
        nKg !== null ? nKg.toFixed(2) : '',
        (a.notes || '').replace(/\r?\n/g, ' ')
      ].map(val => `"${String(val).replace(/"/g, '""')}"`).join(',')
    })
    const csvContent = [headers.join(','), ...rows].join('\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `registro_concimazioni_zvn_${new Date().toISOString().slice(0, 10)}.csv`
    link.click()
    URL.revokeObjectURL(url)
  }

  return {
    agronomicSummaryMetrics,
    zvnFertilizationsList,
    zvnOnlyFilter,
    zvnPlotBalances,
    zvnSummaryMetrics,
    zvnYearFilter,
    agronomicLogs,
    agronomicCategoryFilter,
    agronomicPlotFilter,
    agronomicYearFilter,
    agronomicSearch,
    showAgronomicModal,
    editingAgronomicId,
    agronomicForm,
    agronomicCategories,
    agronomicCategoryPresets,
    getAgronomicCategoryInfo,
    agronomicYears,
    filteredAgronomicLogs,
    computeLogNitrogenKg,
    agronomicModalNitrogenPreview,
    openAddAgronomicModal,
    editAgronomicLog,
    onAgronomicCategoryChange,
    submitAgronomicLog,
    deleteAgronomicLog,
    exportAgronomicLogsCSV,
    openAddFertilizationModal,
    exportZvnFertilizationsCSV,
  }
}
