import { ref } from 'vue'
import { generateSianPDF } from '@/lib/pdfExport'
import { notifyExportSuccess } from '@/lib/exportSupport'

export function useSian({
  API_URL,
  currentLang,
  selectedFarmId,
  farms,
  plots,
  tractors,
  activeTab,
  fetchData,
}) {
  // --- STATI E METODI FASCICOLO SIAN ---
  const sianPreviewData = ref(null)
  const sianIsUploading = ref(false)
  const sianUploadError = ref('')
  const sianHistory = ref([])
  const sianSelectedPlots = ref([])
  const sianSelectedTractors = ref([])
  const sianSelectedFile = ref(null)

  function getPossessionLabel(p) {
    if (!p.possession_type) return currentLang.value === 'it' ? 'Proprietà' : 'Property / Owned'
    if (p.possession_type === 'Proprietà') {
      return currentLang.value === 'it' ? 'Proprietà' : 'Property / Owned'
    }
    
    let label = p.possession_type === 'Affitto' 
      ? (currentLang.value === 'it' ? 'Affitto' : 'Lease') 
      : (p.possession_type === 'Comodato' ? (currentLang.value === 'it' ? 'Comodato' : 'Free Loan') : p.possession_type)
    if (p.contract_end_date) {
      label += ` (Scad. ${p.contract_end_date})`
    }
    return label
  }

  function getPossessionBadgeStyle(p) {
    const base = {
      fontSize: '11px',
      padding: '2px 6px',
      borderRadius: '4px',
      border: '1px solid #dadce0'
    }
    
    if (!p.possession_type || p.possession_type === 'Proprietà' || p.possession_type === 'Usufrutto') {
      return {
        ...base,
        backgroundColor: '#f1f3f4',
        color: '#5f6368'
      }
    }
    
    if (!p.contract_end_date) {
      return {
        ...base,
        backgroundColor: '#e8f0fe',
        color: '#1a73e8',
        borderColor: '#d2e3fc'
      }
    }
    
    const today = new Date()
    today.setHours(0,0,0,0)
    const expiry = new Date(p.contract_end_date)
    expiry.setHours(0,0,0,0)
    
    const diffDays = Math.ceil((expiry - today) / (1000 * 60 * 60 * 24))
    
    if (diffDays < 0) {
      return {
        ...base,
        backgroundColor: '#fce8e6',
        color: '#c5221f',
        borderColor: '#fad2cf',
        fontWeight: 'bold'
      }
    } else if (diffDays <= 30) {
      return {
        ...base,
        backgroundColor: '#fef7e0',
        color: '#b06000',
        borderColor: '#fbe4a0',
        fontWeight: 'bold'
      }
    } else {
      return {
        ...base,
        backgroundColor: '#e6f4ea',
        color: '#137333',
        borderColor: '#ceead6'
      }
    }
  }

  async function fetchSianHistory() {
    if (!selectedFarmId.value) return
    try {
      const res = await fetch(`${API_URL}/sian/imports?farm_id=${selectedFarmId.value}`)
      if (res.ok) {
        sianHistory.value = (await res.json()) || []
      }
    } catch (err) {
      console.error("Failed to fetch SIAN history:", err)
    }
  }

  async function handleSianFileUpload(event) {
    const file = event.target.files[0]
    if (!file) return
    sianSelectedFile.value = file
    sianIsUploading.value = true
    sianUploadError.value = ''
    sianPreviewData.value = null
    
    const formData = new FormData()
    formData.append('file', file)
    
    try {
      const token = localStorage.getItem('token')
      const headers = {}
      if (token) {
        headers['Authorization'] = `Bearer ${token}`
      }
      
      const res = await fetch(`${API_URL}/sian/import-pdf`, {
        method: 'POST',
        headers: headers,
        body: formData
      })
      
      if (!res.ok) {
        const errData = await res.ok ? {} : await res.json()
        throw new Error(errData.error || 'Errore nel parsing del PDF. Verifica che sia una Visura del Fascicolo Aziendale valida.')
      }
      
      const data = await res.json()
      sianPreviewData.value = data
      
      // Seleziona tutti di default
      sianSelectedPlots.value = data.plots.map((_, idx) => idx)
      sianSelectedTractors.value = data.tractors.map((_, idx) => idx)
    } catch (err) {
      sianUploadError.value = err.message
    } finally {
      sianIsUploading.value = false
    }
  }

  async function confirmSianSync() {
    if (!sianPreviewData.value) return
    sianIsUploading.value = true
    sianUploadError.value = ''
    
    // Filtra terreni e trattori selezionati
    const plotsToSync = sianPreviewData.value.plots.filter((_, idx) => sianSelectedPlots.value.includes(idx))
    const tractorsToSync = sianPreviewData.value.tractors.filter((_, idx) => sianSelectedTractors.value.includes(idx))
    
    try {
      let pdfFilePath = ''
      if (sianSelectedFile.value) {
        const storageForm = new FormData()
        storageForm.append('file', sianSelectedFile.value)
        
        const tokenVal = localStorage.getItem('token')
        const storageHeaders = {}
        if (tokenVal) {
          storageHeaders['Authorization'] = `Bearer ${tokenVal}`
        }
        
        const uploadRes = await fetch(`${API_URL}/storage/upload?farm_id=${selectedFarmId.value}&category=sian`, {
          method: 'POST',
          headers: storageHeaders,
          body: storageForm
        })
        if (uploadRes.ok) {
          const uploadData = await uploadRes.json()
          pdfFilePath = uploadData.file_path
        } else {
          console.warn("Storage upload failed, proceeding without PDF file storage")
        }
      }

      const payload = {
        farm_id: selectedFarmId.value,
        company_name: sianPreviewData.value.company_name,
        vat_number: sianPreviewData.value.vat_number,
        tax_code: sianPreviewData.value.tax_code,
        legal_representative: sianPreviewData.value.legal_representative,
        pac_iban: sianPreviewData.value.pac_iban,
        plots: plotsToSync,
        tractors: tractorsToSync,
        filename: sianPreviewData.value.filename,
        file_size: sianPreviewData.value.file_size,
        pdf_file_path: pdfFilePath
      }
      
      const token = localStorage.getItem('token')
      const headers = { 'Content-Type': 'application/json' }
      if (token) {
        headers['Authorization'] = `Bearer ${token}`
      }

      const res = await fetch(`${API_URL}/sian/confirm-sync`, {
        method: 'POST',
        headers: headers,
        body: JSON.stringify(payload)
      })
      
      if (!res.ok) {
        const errData = await res.json()
        throw new Error(errData.error || 'Sincronizzazione fallita')
      }
      
      const result = await res.json()
      
      // Reset dello stato
      sianPreviewData.value = null
      sianSelectedPlots.value = []
      sianSelectedTractors.value = []
      sianSelectedFile.value = null
      
      // Notifica
      alert(currentLang.value === 'it' 
        ? `Sincronizzazione completata! Terreni allineati: ${result.plots_synced}, Macchinari allineati: ${result.tractors_synced}.`
        : `Sync complete! Plots synced: ${result.plots_synced}, Tractors synced: ${result.tractors_synced}.`
      )
      
      // Ricarica dati
      await fetchSianHistory()
      await fetchData()
      
      // Ritorna a plots
      activeTab.value = 'masterdata_plots'
    } catch (err) {
      sianUploadError.value = err.message
      alert(err.message)
    } finally {
      sianIsUploading.value = false
    }
  }

  async function exportSianPDF() {
    if (!selectedFarmId.value) return
    const farm = farms.value.find(f => f.id === selectedFarmId.value)
    if (!farm) return

    try {
      await generateSianPDF({
        farm,
        plots: plots.value,
        tractors: tractors.value,
        lang: currentLang.value
      })
      notifyExportSuccess(currentLang.value === 'it' ? 'Fascicolo SIAN PDF esportato!' : 'SIAN PDF exported!', currentLang.value)
    } catch (err) {
      console.error("PDF generation failed:", err)
      alert(currentLang.value === 'it' ? "Generazione PDF fallita: " + err.message : "PDF Generation failed: " + err.message)
    }
  }

  function exportSianCSV() {
    if (!selectedFarmId.value) return
    const farm = farms.value.find(f => f.id === selectedFarmId.value)
    if (!farm) return

    try {
      let csv = ""
      
      // Intestazione Azienda
      csv += `FASCICOLO AZIENDALE (AgriReg Report);;;\n`
      csv += `Ragione Sociale;${farm.company_name || '-'};;\n`
      csv += `Codice Fiscale / CUAA;${farm.tax_code || '-'};;\n`
      csv += `Partita IVA;${farm.vat_number || '-'};;\n`
      csv += `Rappresentante Legale;${farm.legal_representative || '-'};;\n`
      csv += `IBAN PAC;${farm.pac_iban || '-'};;\n`
      csv += `Data Esportazione;${new Date().toLocaleString()};;\n\n`

      // Tabella Terreni
      csv += `1. TERRENI CATASTALI;;;;\n`
      csv += `Comune;Foglio;Particella;Superficie (ha);Titolo Conduzione;Estremi Contratto;Data Inizio;Data Fine\n`
      plots.value.forEach(p => {
        csv += `"${p.municipality || ''}";"${p.cadastral_sheet || ''}";"${p.cadastral_parcel || ''}";${p.area_hectares.toFixed(4)};"${p.possession_type || 'Proprietà'}";"${p.contract_registration_number || ''}";"${p.contract_start_date || ''}";"${p.contract_end_date || ''}"\n`
      })
      csv += `\n\n`

      // Tabella Macchinari UMA
      csv += `2. PARCO MACCHINE (UMA);;;;\n`
      csv += `Marca;Modello;Targa;Telaio / Matricola;Stato\n`
      tractors.value.forEach(t => {
        csv += `"${t.brand || ''}";"${t.model || ''}";"${t.license_plate || ''}";"${t.serial_number || ''}";"${t.status || 'Attivo'}"\n`
      })

      const blob = new Blob([new Uint8Array([0xEF, 0xBB, 0xBF]), csv], { type: 'text/csv;charset=utf-8;' })
      const link = document.createElement("a")
      const url = URL.createObjectURL(blob)
      link.setAttribute("href", url)
      
      const fileDate = new Date().toISOString().split('T')[0].replace(/-/g, '')
      link.setAttribute("download", `AgriReg_Fascicolo_${farm.tax_code || 'export'}_${fileDate}.csv`)
      link.style.visibility = 'hidden'
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      notifyExportSuccess(currentLang.value === 'it' ? 'File XML GSAA esportato!' : 'GSAA XML exported!', currentLang.value)
    } catch (err) {
      console.error("CSV generation failed:", err)
      alert("Errore esportazione CSV: " + err.message)
    }
  }

  async function exportSianGSAA() {
    if (!selectedFarmId.value) return
    const farm = farms.value.find(f => f.id === selectedFarmId.value)
    if (!farm) return

    try {
      const tokenVal = localStorage.getItem('token')
      const headers = {}
      if (tokenVal) {
        headers['Authorization'] = `Bearer ${tokenVal}`
      }

      const res = await fetch(`${API_URL}/sian/export/gsaa?farm_id=${selectedFarmId.value}`, {
        headers: headers
      })

      if (!res.ok) {
        throw new Error(currentLang.value === 'it' ? 'Generazione XML GSAA fallita' : 'GSAA XML Generation failed')
      }

      const blob = await res.blob()
      const link = document.createElement("a")
      const url = URL.createObjectURL(blob)
      link.setAttribute("href", url)
      
      const fileDate = new Date().toISOString().split('T')[0].replace(/-/g, '')
      link.setAttribute("download", `GSAA_Export_${farm.tax_code || 'export'}_${fileDate}.xml`)
      link.style.visibility = 'hidden'
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      notifyExportSuccess(currentLang.value === 'it' ? 'File XML GSAA esportato!' : 'GSAA XML exported!', currentLang.value)
    } catch (err) {
      console.error("GSAA XML export failed:", err)
      alert(currentLang.value === 'it' ? "Errore esportazione XML GSAA: " + err.message : "GSAA XML Export failed: " + err.message)
    }
  }

  async function downloadSianOriginalPDF(imp) {
    if (!imp.pdf_file_path) return
    
    try {
      const token = localStorage.getItem('token')
      const headers = {}
      if (token) {
        headers['Authorization'] = `Bearer ${token}`
      }
      
      const res = await fetch(`${API_URL}/storage/url?path=${encodeURIComponent(imp.pdf_file_path)}`, {
        headers: headers
      })
      
      if (!res.ok) {
        throw new Error(currentLang.value === 'it' ? 'Impossibile ottenere l\'URL del file' : 'Failed to retrieve file URL')
      }
      
      const data = await res.json()
      if (data.url) {
        window.open(data.url, '_blank')
      }
    } catch (err) {
      console.error("Failed to download SIAN original PDF:", err)
      alert(err.message)
    }
  }

  return {
    sianSelectedPlots,
    sianSelectedTractors,
    sianSelectedFile,
    sianPreviewData,
    sianIsUploading,
    sianUploadError,
    sianHistory,
    getPossessionLabel,
    getPossessionBadgeStyle,
    fetchSianHistory,
    handleSianFileUpload,
    confirmSianSync,
    exportSianPDF,
    exportSianCSV,
    exportSianGSAA,
    downloadSianOriginalPDF,
  }
}
