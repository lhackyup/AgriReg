import { ref, computed } from 'vue'

export function useHarvests({
  API_URL,
  currentLang,
  selectedFarmId,
  plots,
  treatments,
  getPlotCrops,
  apiError,
  apiSuccess,
  pesticides,
  plotCrops,
}) {
  // --- HARVESTS & TRANSFORMATIONS ---
  const harvests = ref([])
  const harvestSearch = ref('')
  const harvestYearFilter = ref('all')
  const harvestCropFilter = ref('all')
  const showHarvestYearlySummary = ref(true)
  const showHarvestModal = ref(false)
  const editingHarvestId = ref('')
  const harvestForm = ref({
    harvest_date: '',
    plot_id: '',
    plot_crop_id: '',
    crop_name: '',
    raw_quantity: null,
    raw_unit: 'kg',
    transformed_product: '',
    transformed_quantity: null,
    transformed_unit: 'kg',
    transformation_location: '',
    lot_number: '',
    notes: ''
  })

  function toKgEquivalent(qty, unit) {
    const n = Number(qty)
    if (!n || n <= 0) return null
    switch (unit) {
      case 'kg':
      case 'lt':
        return n
      case 'quintali':
        return n * 100
      case 'tonnellate':
        return n * 1000
      default:
        return null
    }
  }

  function computeHarvestYield(h) {
    if (!h || !h.transformed_quantity || Number(h.transformed_quantity) <= 0) return null
    const rawKg = toKgEquivalent(h.raw_quantity, h.raw_unit || 'kg')
    const transKg = toKgEquivalent(h.transformed_quantity, h.transformed_unit || 'kg')
    if (!rawKg || !transKg) return null
    return ((transKg / rawKg) * 100).toFixed(1)
  }

  const harvestYears = computed(() => {
    const years = new Set()
    for (const h of harvests.value) {
      if (h.harvest_date && h.harvest_date.length >= 4) {
        years.add(h.harvest_date.slice(0, 4))
      }
    }
    return Array.from(years).sort((a, b) => b.localeCompare(a))
  })

  const harvestCrops = computed(() => {
    const crops = new Set()
    for (const h of harvests.value) {
      if (h.crop_name) crops.add(h.crop_name)
    }
    return Array.from(crops).sort((a, b) => a.localeCompare(b))
  })

  const filteredHarvests = computed(() => {
    const query = harvestSearch.value.trim().toLowerCase()
    return harvests.value.filter(h => {
      if (harvestYearFilter.value !== 'all' && !(h.harvest_date || '').startsWith(harvestYearFilter.value)) {
        return false
      }
      if (harvestCropFilter.value !== 'all' && h.crop_name !== harvestCropFilter.value) {
        return false
      }
      if (!query) return true
      const plotName = (plots.value.find(p => p.id === h.plot_id)?.name || '').toLowerCase()
      return (
        (h.crop_name || '').toLowerCase().includes(query) ||
        (h.transformed_product || '').toLowerCase().includes(query) ||
        (h.transformation_location || '').toLowerCase().includes(query) ||
        (h.lot_number || '').toLowerCase().includes(query) ||
        (h.notes || '').toLowerCase().includes(query) ||
        plotName.includes(query)
      )
    })
  })

  const harvestSummaryMetrics = computed(() => {
    const list = filteredHarvests.value
    let totalRawKg = 0
    let totalTransKg = 0
    let yieldSum = 0
    let yieldCount = 0
    for (const h of list) {
      const rKg = toKgEquivalent(h.raw_quantity, h.raw_unit || 'kg')
      if (rKg) totalRawKg += rKg
      const tKg = toKgEquivalent(h.transformed_quantity, h.transformed_unit || 'kg')
      if (tKg) totalTransKg += tKg
      const y = computeHarvestYield(h)
      if (y !== null) {
        yieldSum += Number(y)
        yieldCount++
      }
    }
    return {
      count: list.length,
      totalRawKg: totalRawKg.toFixed(1),
      totalTransKg: totalTransKg.toFixed(1),
      avgYield: yieldCount > 0 ? (yieldSum / yieldCount).toFixed(1) : null
    }
  })

  const harvestYearlySummary = computed(() => {
    const groups = new Map()
    for (const h of harvests.value) {
      if (harvestCropFilter.value !== 'all' && h.crop_name !== harvestCropFilter.value) continue
      const year = (h.harvest_date || '').slice(0, 4) || '—'
      const crop = h.crop_name || '—'
      const transProd = h.transformed_product || ''
      const key = `${year}__${crop}__${transProd}`
      if (!groups.has(key)) {
        groups.set(key, {
          key,
          year,
          crop_name: crop,
          transformed_product: transProd,
          count: 0,
          rawKgTotal: 0,
          rawMixed: false,
          rawFallbackQty: 0,
          rawFallbackUnit: h.raw_unit || 'kg',
          transKgTotal: 0,
          transMixed: false,
          transFallbackQty: 0,
          transFallbackUnit: h.transformed_unit || 'kg'
        })
      }
      const g = groups.get(key)
      g.count++
      const rKg = toKgEquivalent(h.raw_quantity, h.raw_unit || 'kg')
      if (rKg !== null) {
        g.rawKgTotal += rKg
      } else {
        g.rawMixed = true
        g.rawFallbackQty += Number(h.raw_quantity || 0)
      }
      if (h.transformed_quantity && Number(h.transformed_quantity) > 0) {
        const tKg = toKgEquivalent(h.transformed_quantity, h.transformed_unit || 'kg')
        if (tKg !== null) {
          g.transKgTotal += tKg
        } else {
          g.transMixed = true
          g.transFallbackQty += Number(h.transformed_quantity || 0)
        }
      }
    }
    return Array.from(groups.values()).sort((a, b) => b.year.localeCompare(a.year) || a.crop_name.localeCompare(b.crop_name))
  })

  function getHarvestSafetyWarning(plotId, harvestDate) {
    if (!plotId || !harvestDate) return null
    let latestSafe = null
    for (const t of treatments.value) {
      if (t.plot_id !== plotId) continue
      let safeDate = t.safe_harvest_date
      if (!safeDate && t.treatment_date) {
        const pest = pesticides.value.find(p => p.registration_number === t.registration_number)
        const phi = pest ? Number(pest.safety_interval_days || 0) : 0
        if (phi > 0) {
          const d = new Date(t.treatment_date + 'T00:00:00')
          d.setDate(d.getDate() + phi)
          safeDate = d.toISOString().slice(0, 10)
        }
      }
      if (safeDate && safeDate > harvestDate) {
        if (!latestSafe || safeDate > latestSafe) {
          latestSafe = safeDate
        }
      }
    }
    return latestSafe
  }

  const harvestModalSafetyWarning = computed(() => {
    return getHarvestSafetyWarning(harvestForm.value.plot_id, harvestForm.value.harvest_date)
  })

  const harvestModalYieldPreview = computed(() => {
    return computeHarvestYield(harvestForm.value)
  })

  const harvestPlotCropsOptions = computed(() => {
    if (!harvestForm.value.plot_id) return []
    return plotCrops.value.filter(c => c.plot_id === harvestForm.value.plot_id)
  })


  function openAddHarvestModal() {
    editingHarvestId.value = ''
    harvestForm.value = {
      harvest_date: new Date().toISOString().slice(0, 10),
      plot_id: '',
      plot_crop_id: '',
      crop_name: '',
      raw_quantity: null,
      raw_unit: 'kg',
      transformed_product: '',
      transformed_quantity: null,
      transformed_unit: 'kg',
      transformation_location: '',
      lot_number: '',
      notes: ''
    }
    showHarvestModal.value = true
  }

  function editHarvest(h) {
    editingHarvestId.value = h.id
    harvestForm.value = {
      harvest_date: h.harvest_date,
      plot_id: h.plot_id || '',
      plot_crop_id: h.plot_crop_id || '',
      crop_name: h.crop_name || '',
      raw_quantity: h.raw_quantity,
      raw_unit: h.raw_unit || 'kg',
      transformed_product: h.transformed_product || '',
      transformed_quantity: h.transformed_quantity || null,
      transformed_unit: h.transformed_unit || 'kg',
      transformation_location: h.transformation_location || '',
      lot_number: h.lot_number || '',
      notes: h.notes || ''
    }
    showHarvestModal.value = true
  }

  function onHarvestPlotCropChange() {
    const c = plotCrops.value.find(pc => pc.id === harvestForm.value.plot_crop_id)
    if (c && (!harvestForm.value.crop_name || harvestForm.value.crop_name.trim() === '')) {
      harvestForm.value.crop_name = c.crop_name.split(' (')[0]
    }
  }

  async function submitHarvest() {
    try {
      const data = {
        ...harvestForm.value,
        farm_id: selectedFarmId.value,
        raw_quantity: Number(harvestForm.value.raw_quantity || 0),
        transformed_quantity: harvestForm.value.transformed_quantity ? Number(harvestForm.value.transformed_quantity) : 0
      }
      let res
      if (editingHarvestId.value) {
        data.id = editingHarvestId.value
        res = await fetch(`${API_URL}/harvests`, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
      } else {
        res = await fetch(`${API_URL}/harvests`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
      }
      if (res.ok) {
        showHarvestModal.value = false
        editingHarvestId.value = ''
        await fetchData()
      } else {
        const errData = await res.json()
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  async function deleteHarvest(id) {
    if (!confirm(currentLang.value === 'it' ? 'Sei sicuro di voler eliminare questa raccolta?' : 'Are you sure you want to delete this harvest?')) return
    try {
      const res = await fetch(`${API_URL}/harvests?id=${id}&farm_id=${selectedFarmId.value}`, {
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

  function exportHarvestsCSV() {
    const headers = ['Data', 'Appezzamento', 'Coltura', 'Quantita Grezza', 'Unita Grezza', 'Prodotto Trasformato', 'Quantita Trasformata', 'Unita Trasformata', 'Resa %', 'Luogo Trasformazione', 'Lotto', 'Note']
    const rows = filteredHarvests.value.map(h => {
      const plotName = plots.value.find(p => p.id === h.plot_id)?.name || ''
      const y = computeHarvestYield(h)
      return [
        h.harvest_date,
        plotName,
        h.crop_name,
        h.raw_quantity,
        h.raw_unit,
        h.transformed_product || '',
        h.transformed_quantity || '',
        h.transformed_unit || '',
        y !== null ? `${y}%` : '',
        h.transformation_location || '',
        h.lot_number || '',
        (h.notes || '').replace(/\r?\n/g, ' ')
      ].map(val => `"${String(val).replace(/"/g, '""')}"`).join(',')
    })
    const csvContent = [headers.join(','), ...rows].join('\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `raccolte_${new Date().toISOString().slice(0, 10)}.csv`
    link.click()
    URL.revokeObjectURL(url)
  }

  return {
    harvestCropFilter,
    harvestCrops,
    harvestModalSafetyWarning,
    harvestModalYieldPreview,
    harvestPlotCropsOptions,
    harvestYearlySummary,
    showHarvestYearlySummary,
    harvests,
    harvestYearFilter,
    harvestSearch,
    showHarvestModal,
    editingHarvestId,
    harvestForm,
    toKgEquivalent,
    computeHarvestYield,
    harvestYears,
    filteredHarvests,
    harvestSummaryMetrics,
    getHarvestSafetyWarning,
    openAddHarvestModal,
    editHarvest,
    onHarvestPlotCropChange,
    submitHarvest,
    deleteHarvest,
    exportHarvestsCSV,
  }
}
