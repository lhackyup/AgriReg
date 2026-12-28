import { ref, computed } from 'vue'

export function useWasteDisposals({
  API_URL,
  selectedFarmId,
  purchases,
  apiError,
  apiSuccess,
  fetchData,
  currentLang,
  pesticides,
  associatedPurchaseId,
  isHobbyist,
}) {
  const wasteDisposals = ref([])
  const wasteDisposalSearch = ref('')
  const filteredWasteDisposals = computed(() => {
    const query = wasteDisposalSearch.value.trim().toLowerCase()
    if (!query) return wasteDisposals.value
    return wasteDisposals.value.filter(wd => {
      return (
        (wd.cer_code && wd.cer_code.toLowerCase().includes(query)) ||
        (wd.waste_description && wd.waste_description.toLowerCase().includes(query)) ||
        (wd.fir_number && wd.fir_number.toLowerCase().includes(query)) ||
        (wd.carrier_name && wd.carrier_name.toLowerCase().includes(query)) ||
        (wd.disposal_site && wd.disposal_site.toLowerCase().includes(query))
      )
    })
  })

  const showWasteDisposalModal = ref(false)
  const editingWasteDisposalId = ref('')
  const wasteDisposalForm = ref({
    disposal_date: '',
    cer_code: '',
    waste_description: '',
    quantity: null,
    unit_of_measure: 'kg',
    fir_number: '',
    carrier_name: '',
    disposal_site: '',
    notes: ''
  })


  function addWasteDisposal() {
    associatedPurchaseId.value = null
    editingWasteDisposalId.value = ''
    const hobby = Boolean(isHobbyist && isHobbyist.value)
    wasteDisposalForm.value = {
      disposal_date: new Date().toISOString().split('T')[0],
      cer_code: hobby ? '15 01 10*' : '',
      waste_description: hobby ? (currentLang.value === 'it' ? 'Confezioni vuote fitofarmaci' : 'Empty pesticide containers') : '',
      quantity: hobby ? 1 : null,
      unit_of_measure: hobby ? 'pezzi' : 'kg',
      fir_number: '',
      carrier_name: '',
      disposal_site: hobby ? (currentLang.value === 'it' ? 'Isola Ecologica Comunale' : 'Local Recycling Center') : '',
      notes: ''
    }
    showWasteDisposalModal.value = true
  }

  function registerDisposalForPurchase(p) {
    associatedPurchaseId.value = p.id
    const pestName = pesticides.value.find(pest => pest.registration_number === p.registration_number)?.commercial_name || `Pesticide ${p.registration_number}`
    const hobby = Boolean(isHobbyist && isHobbyist.value)

    wasteDisposalForm.value = {
      disposal_date: new Date().toISOString().split('T')[0],
      cer_code: '15 01 10*',
      waste_description: pestName,
      quantity: hobby ? 1 : null,
      unit_of_measure: hobby ? 'pezzi' : 'kg',
      fir_number: '',
      carrier_name: '',
      disposal_site: hobby ? (currentLang.value === 'it' ? 'Isola Ecologica Comunale' : 'Local Recycling Center') : '',
      notes: ''
    }
    editingWasteDisposalId.value = ''
    showWasteDisposalModal.value = true
  }

  function editWasteDisposal(wd) {
    associatedPurchaseId.value = null
    editingWasteDisposalId.value = wd.id
    wasteDisposalForm.value = {
      disposal_date: wd.disposal_date,
      cer_code: wd.cer_code,
      waste_description: wd.waste_description,
      quantity: wd.quantity,
      unit_of_measure: wd.unit_of_measure || 'kg',
      fir_number: wd.fir_number,
      carrier_name: wd.carrier_name,
      disposal_site: wd.disposal_site,
      notes: wd.notes || ''
    }
    showWasteDisposalModal.value = true
  }

  async function deleteWasteDisposal(id) {
    if (!confirm(currentLang.value === 'it' ? 'Sei sicuro di voler eliminare questo smaltimento?' : 'Are you sure you want to delete this waste disposal?')) return
    try {
      const res = await fetch(`${API_URL}/waste-disposals?id=${id}&farm_id=${selectedFarmId.value}`, {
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

  async function submitWasteDisposal() {
    try {
      const data = { ...wasteDisposalForm.value, farm_id: selectedFarmId.value }
      let res
      if (editingWasteDisposalId.value) {
        data.id = editingWasteDisposalId.value
        res = await fetch(`${API_URL}/waste-disposals`, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
      } else {
        res = await fetch(`${API_URL}/waste-disposals`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        })
      }
      if (res.ok) {
        showWasteDisposalModal.value = false
        editingWasteDisposalId.value = ''
        
        if (associatedPurchaseId.value) {
          const purchase = purchases.value.find(pr => pr.id === associatedPurchaseId.value)
          if (purchase) {
            await updatePurchaseStatus(purchase, 'removed', wasteDisposalForm.value.disposal_date)
          }
          associatedPurchaseId.value = null
        }
        
        wasteDisposalForm.value = { disposal_date: '', cer_code: '', waste_description: '', quantity: 0.0, unit_of_measure: 'kg', fir_number: '', carrier_name: '', disposal_site: '', notes: '' }
        await fetchData()
      } else {
        const errData = await res.json()
        alert(errData.error || t('errGenericApi'))
      }
    } catch (err) {
      alert(err.message)
    }
  }

  return {
    wasteDisposals,
    wasteDisposalSearch,
    filteredWasteDisposals,
    showWasteDisposalModal,
    editingWasteDisposalId,
    wasteDisposalForm,
    addWasteDisposal,
    registerDisposalForPurchase,
    editWasteDisposal,
    deleteWasteDisposal,
    submitWasteDisposal,
  }
}
