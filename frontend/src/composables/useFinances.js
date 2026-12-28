import { ref, computed } from 'vue'

export function useFinances({
  API_URL,
  currentLang,
  selectedFarmId,
  isHobbyist,
  plots,
  machineryMaintenance,
  harvests,
  getMaintenanceAssetName,
  toKgEquivalent,
  apiError,
  apiSuccess,
}) {
  // --- SIMPLIFIED FARM FINANCES ---
  const farmTransactions = ref([])
  const financeSearch = ref('')
  const financeYearFilter = ref('all')
  const financeTypeFilter = ref('all') // all, income, expense
  const financeCategoryFilter = ref('all')
  const showTransactionModal = ref(false)
  const editingTransactionId = ref('')
  const transactionForm = ref({
    transaction_date: '',
    transaction_type: 'expense',
    category: 'pesticides_fertilizers',
    description: '',
    amount_eur: null,
    plot_id: '',
    crop_name: '',
    counterparty: '',
    notes: ''
  })

  const incomeCategories = [
    { value: 'direct_sale', icon: '🛒', it: 'Vendita Diretta', en: 'Direct Sale' },
    { value: 'delivery_cooperative', icon: '🚚', it: 'Conferimento / Ingrosso', en: 'Cooperative / Wholesale' },
    { value: 'pac_subsidies', icon: '🏛️', it: 'Contributi / PAC', en: 'Subsidies / PAC', proOnly: true },
    { value: 'self_consumption', icon: '🏡', it: 'Valore Autoconsumo', en: 'Self-Consumption Value' },
    { value: 'other', icon: '💰', it: 'Altre Entrate', en: 'Other Income' }
  ]

  const expenseCategories = [
    { value: 'pesticides_fertilizers', icon: '🧪', it: 'Fitofarmaci & Concimi', en: 'Pesticides & Fertilizers' },
    { value: 'fuel', icon: '⛽', it: 'Gasolio & Carburanti', en: 'Fuel' },
    { value: 'maintenance', icon: '🔧', it: 'Manutenzione Mezzi', en: 'Machinery Maintenance' },
    { value: 'transformation', icon: '🏭', it: 'Frantoio / Cantina / Trasformazione', en: 'Mill / Winery / Processing' },
    { value: 'contractor_labor', icon: '👷', it: 'Contoterzista / Manodopera', en: 'Contractor / Labor' },
    { value: 'seeds_plants', icon: '🌱', it: 'Semi & Piantine', en: 'Seeds & Plants' },
    { value: 'water_energy', icon: '💧', it: 'Acqua & Energia', en: 'Water & Energy' },
    { value: 'insurance_taxes', icon: '🛡️', it: 'Assicurazioni & Tasse', en: 'Insurance & Taxes' },
    { value: 'other', icon: '📦', it: 'Altre Spese', en: 'Other Expenses' }
  ]

  const availableModalFinanceCategories = computed(() => {
    const list = transactionForm.value.transaction_type === 'income' ? incomeCategories : expenseCategories
    return list.filter(c => !(isHobbyist.value && c.proOnly))
  })

  function getFinanceCategoryInfo(type, cat) {
    const list = type === 'income' ? incomeCategories : expenseCategories
    return list.find(c => c.value === cat) || { value: cat, icon: '💶', it: cat, en: cat }
  }

  const combinedFinancialEntries = computed(() => {
    const manual = farmTransactions.value.map(t => ({ ...t, isAutoMaintenance: false }))
    const maint = machineryMaintenance.value
      .filter(m => m.cost_eur && Number(m.cost_eur) > 0)
      .map(m => ({
        id: `maint-${m.id}`,
        rawMaintId: m.id,
        farm_id: m.farm_id,
        plot_id: '',
        transaction_date: m.maintenance_date,
        transaction_type: 'expense',
        category: 'maintenance',
        description: `${getMaintenanceAssetName(m)} — ${m.description}`,
        amount_eur: Number(m.cost_eur),
        crop_name: '',
        counterparty: m.provider || '',
        notes: m.notes || '',
        isAutoMaintenance: true
      }))
    return [...manual, ...maint].sort((a, b) => (b.transaction_date || '').localeCompare(a.transaction_date || ''))
  })

  const financeYears = computed(() => {
    const years = new Set()
    for (const e of combinedFinancialEntries.value) {
      if (e.transaction_date && e.transaction_date.length >= 4) years.add(e.transaction_date.slice(0, 4))
    }
    return Array.from(years).sort((a, b) => b.localeCompare(a))
  })

  const filteredFinancialEntries = computed(() => {
    const q = financeSearch.value.trim().toLowerCase()
    return combinedFinancialEntries.value.filter(e => {
      if (financeYearFilter.value !== 'all' && !(e.transaction_date || '').startsWith(financeYearFilter.value)) return false
      if (financeTypeFilter.value !== 'all' && e.transaction_type !== financeTypeFilter.value) return false
      if (financeCategoryFilter.value !== 'all' && e.category !== financeCategoryFilter.value) return false
      if (!q) return true
      const plotName = (plots.value.find(p => p.id === e.plot_id)?.name || '').toLowerCase()
      return (
        (e.description || '').toLowerCase().includes(q) ||
        (e.counterparty || '').toLowerCase().includes(q) ||
        (e.crop_name || '').toLowerCase().includes(q) ||
        plotName.includes(q)
      )
    })
  })

  const financeSummaryMetrics = computed(() => {
    let totalIncome = 0
    let totalExpense = 0
    for (const e of filteredFinancialEntries.value) {
      if (e.transaction_type === 'income') totalIncome += Number(e.amount_eur || 0)
      else totalExpense += Number(e.amount_eur || 0)
    }
    const netMargin = totalIncome - totalExpense

    // Compute unit cost against harvests (matching year filter if set)
    let totalHarvestTransKg = 0
    let totalHarvestRawKg = 0
    for (const h of harvests.value) {
      if (financeYearFilter.value !== 'all' && !(h.harvest_date || '').startsWith(financeYearFilter.value)) continue
      const tKg = toKgEquivalent(h.transformed_quantity, h.transformed_unit || 'kg')
      if (tKg) totalHarvestTransKg += tKg
      const rKg = toKgEquivalent(h.raw_quantity, h.raw_unit || 'kg')
      if (rKg) totalHarvestRawKg += rKg
    }
    let unitCostLabel = null
    if (totalExpense > 0 && totalHarvestTransKg > 0) {
      unitCostLabel = `€ ${(totalExpense / totalHarvestTransKg).toFixed(2)} / kg-lt trasf.`
    } else if (totalExpense > 0 && totalHarvestRawKg > 0) {
      unitCostLabel = `€ ${(totalExpense / totalHarvestRawKg).toFixed(2)} / kg grezzo`
    }

    return {
      totalIncome: totalIncome.toFixed(2),
      totalExpense: totalExpense.toFixed(2),
      netMargin: netMargin.toFixed(2),
      netMarginPositive: netMargin >= 0,
      unitCostLabel
    }
  })

  const financeExpenseBreakdown = computed(() => {
    const map = new Map()
    let total = 0
    for (const e of filteredFinancialEntries.value) {
      if (e.transaction_type !== 'expense') continue
      const amt = Number(e.amount_eur || 0)
      total += amt
      map.set(e.category, (map.get(e.category) || 0) + amt)
    }
    return Array.from(map.entries())
      .map(([cat, amount]) => ({
        category: cat,
        info: getFinanceCategoryInfo('expense', cat),
        amount: amount.toFixed(2),
        pct: total > 0 ? Math.round((amount / total) * 100) : 0
      }))
      .sort((a, b) => Number(b.amount) - Number(a.amount))
  })

  const financeYearlyComparison = computed(() => {
    const map = new Map()
    for (const e of combinedFinancialEntries.value) {
      const y = (e.transaction_date || '').slice(0, 4) || '—'
      if (!map.has(y)) map.set(y, { year: y, income: 0, expense: 0 })
      const g = map.get(y)
      if (e.transaction_type === 'income') g.income += Number(e.amount_eur || 0)
      else g.expense += Number(e.amount_eur || 0)
    }
    return Array.from(map.values())
      .map(g => ({ ...g, margin: g.income - g.expense }))
      .sort((a, b) => b.year.localeCompare(a.year))
  })

  function openAddTransactionModal(defaultType = 'expense') {
    editingTransactionId.value = ''
    transactionForm.value = {
      transaction_date: new Date().toISOString().slice(0, 10),
      transaction_type: defaultType,
      category: defaultType === 'income' ? 'direct_sale' : 'pesticides_fertilizers',
      description: '',
      amount_eur: null,
      plot_id: '',
      crop_name: '',
      counterparty: '',
      notes: ''
    }
    showTransactionModal.value = true
  }

  function onTransactionTypeChange() {
    transactionForm.value.category = transactionForm.value.transaction_type === 'income' ? 'direct_sale' : 'pesticides_fertilizers'
  }

  function editTransaction(t) {
    editingTransactionId.value = t.id
    transactionForm.value = {
      transaction_date: t.transaction_date,
      transaction_type: t.transaction_type,
      category: t.category,
      description: t.description || '',
      amount_eur: t.amount_eur,
      plot_id: t.plot_id || '',
      crop_name: t.crop_name || '',
      counterparty: t.counterparty || '',
      notes: t.notes || ''
    }
    showTransactionModal.value = true
  }

  async function submitTransaction() {
    try {
      const data = {
        ...transactionForm.value,
        farm_id: selectedFarmId.value,
        amount_eur: Number(transactionForm.value.amount_eur || 0)
      }
      let res
      if (editingTransactionId.value) {
        data.id = editingTransactionId.value
        res = await fetch(`${API_URL}/transactions`, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
      } else {
        res = await fetch(`${API_URL}/transactions`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
      }
      if (res.ok) {
        showTransactionModal.value = false
        editingTransactionId.value = ''
        await fetchData()
      } else {
        const errData = await res.json()
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  async function deleteTransaction(id) {
    if (!confirm(currentLang.value === 'it' ? 'Sei sicuro di voler eliminare questo movimento?' : 'Are you sure you want to delete this transaction?')) return
    try {
      const res = await fetch(`${API_URL}/transactions?id=${id}&farm_id=${selectedFarmId.value}`, {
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

  function exportTransactionsCSV() {
    const headers = ['Data', 'Tipo', 'Categoria', 'Descrizione', 'Importo EUR', 'Appezzamento', 'Coltura', 'Fornitore/Cliente', 'Origine', 'Note']
    const rows = filteredFinancialEntries.value.map(e => {
      const plotName = plots.value.find(p => p.id === e.plot_id)?.name || ''
      return [
        e.transaction_date,
        e.transaction_type === 'income' ? 'Entrata' : 'Uscita',
        getFinanceCategoryInfo(e.transaction_type, e.category).it,
        e.description,
        Number(e.amount_eur).toFixed(2),
        plotName,
        e.crop_name || '',
        e.counterparty || '',
        e.isAutoMaintenance ? 'Manutenzione Mezzi' : 'Manuale',
        (e.notes || '').replace(/\r?\n/g, ' ')
      ].map(val => `"${String(val).replace(/"/g, '""')}"`).join(',')
    })
    const csvContent = [headers.join(','), ...rows].join('\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `bilancio_${new Date().toISOString().slice(0, 10)}.csv`
    link.click()
    URL.revokeObjectURL(url)
  }

  return {
    farmTransactions,
    financeTypeFilter,
    financeCategoryFilter,
    financeSearch,
    financeYearFilter,
    showTransactionModal,
    editingTransactionId,
    transactionForm,
    incomeCategories,
    expenseCategories,
    availableModalFinanceCategories,
    getFinanceCategoryInfo,
    combinedFinancialEntries,
    financeYears,
    filteredFinancialEntries,
    financeSummaryMetrics,
    financeExpenseBreakdown,
    financeYearlyComparison,
    openAddTransactionModal,
    onTransactionTypeChange,
    editTransaction,
    submitTransaction,
    deleteTransaction,
    exportTransactionsCSV,
  }
}
