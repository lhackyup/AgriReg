/**
 * Lazy-loaded PDF export helpers (code-splits jsPDF and jspdf-autotable).
 */

async function loadPdfLibs() {
  const [{ jsPDF }, { default: autoTable }] = await Promise.all([
    import('jspdf'),
    import('jspdf-autotable'),
  ])
  return { jsPDF, autoTable }
}

export async function generateSianPDF({ farm, plots, tractors, lang }) {
  const { jsPDF, autoTable } = await loadPdfLibs()
  const doc = new jsPDF({ orientation: 'portrait', unit: 'mm', format: 'a4' })

  const primaryColor = [46, 125, 50]
  const textColor = [51, 51, 51]

  doc.setFillColor(...primaryColor)
  doc.rect(15, 12, 180, 10, 'F')

  doc.setFont('helvetica', 'bold')
  doc.setFontSize(13)
  doc.setTextColor(255, 255, 255)
  doc.text(
    lang === 'it'
      ? 'FASCICOLO AZIENDALE - REPORT DI ALLINEAMENTO INTERNO'
      : 'FARM FILE - INTERNAL SYNC REPORT',
    20,
    19
  )

  doc.setFontSize(10)
  doc.setTextColor(...textColor)

  doc.setFont('helvetica', 'bold')
  doc.text(lang === 'it' ? 'DATI AZIENDALI:' : 'FARM DETAILS:', 15, 30)
  doc.setFont('helvetica', 'normal')
  doc.text(`${farm.company_name}`, 15, 35)
  doc.text(
    `${lang === 'it' ? 'Rappresentante Legale' : 'Legal Representative'}: ${farm.legal_representative || '-'}`,
    15,
    40
  )
  doc.text(`${farm.address || ''}`, 15, 45)

  doc.setFont('helvetica', 'bold')
  doc.text(lang === 'it' ? 'IDENTIFICATIVI SIAN:' : 'SIAN IDENTIFIERS:', 110, 30)
  doc.setFont('helvetica', 'normal')
  doc.text(`P.IVA: ${farm.vat_number || '-'}`, 110, 35)
  doc.text(`C.F. / CUAA: ${farm.tax_code || '-'}`, 110, 40)
  doc.text(`IBAN PAC: ${farm.pac_iban || '-'}`, 110, 45)

  doc.setDrawColor(200, 200, 200)
  doc.line(15, 50, 195, 50)

  doc.setFont('helvetica', 'bold')
  doc.setFontSize(11)
  doc.setTextColor(...primaryColor)
  doc.text(
    lang === 'it'
      ? '1. Terreni e Titoli di Conduzione catastali'
      : '1. Land Plots and Cadastral Lease Details',
    15,
    56
  )

  const plotColumns =
    lang === 'it'
      ? [
          { header: 'Foglio', dataKey: 'sheet' },
          { header: 'Particella', dataKey: 'parcel' },
          { header: 'Comune', dataKey: 'municipality' },
          { header: 'Superficie', dataKey: 'area' },
          { header: 'Possesso', dataKey: 'possession' },
          { header: 'Estremi Contratto / Scadenze', dataKey: 'contract' },
        ]
      : [
          { header: 'Sheet', dataKey: 'sheet' },
          { header: 'Parcel', dataKey: 'parcel' },
          { header: 'Municipality', dataKey: 'municipality' },
          { header: 'Area', dataKey: 'area' },
          { header: 'Possession', dataKey: 'possession' },
          { header: 'Lease Contract Details / Expiry', dataKey: 'contract' },
        ]

  const plotRows = plots.map((p) => {
    let contractDetails = '-'
    if (p.possession_type !== 'Proprietà') {
      const start = p.contract_start_date || '?'
      const end = p.contract_end_date || '?'
      contractDetails = `${p.contract_registration_number || 'N/A'}\n(Val: ${start} / ${end})`
    }
    return {
      sheet: p.cadastral_sheet,
      parcel: p.cadastral_parcel,
      municipality: p.municipality,
      area: `${p.area_hectares.toFixed(4)} ha`,
      possession: p.possession_type || 'Proprietà',
      contract: contractDetails,
    }
  })

  autoTable(doc, {
    startY: 59,
    columns: plotColumns,
    body: plotRows,
    theme: 'striped',
    headStyles: { fillColor: primaryColor, textColor: [255, 255, 255], fontStyle: 'bold', fontSize: 9 },
    bodyStyles: { fontSize: 8, textColor: textColor },
    margin: { left: 15, right: 15 },
  })

  const finalY = doc.lastAutoTable.finalY + 10

  doc.setFont('helvetica', 'bold')
  doc.setFontSize(11)
  doc.setTextColor(...primaryColor)
  doc.text(
    lang === 'it' ? '2. Parco Macchine Agricole (UMA)' : '2. Agricultural Machinery & Tractors (UMA)',
    15,
    finalY
  )

  const tractorColumns =
    lang === 'it'
      ? [
          { header: 'Marca', dataKey: 'brand' },
          { header: 'Modello', dataKey: 'model' },
          { header: 'Targa UMA', dataKey: 'plate' },
          { header: 'Telaio / Matricola', dataKey: 'serial' },
          { header: 'Stato', dataKey: 'status' },
        ]
      : [
          { header: 'Brand', dataKey: 'brand' },
          { header: 'Model', dataKey: 'model' },
          { header: 'UMA Plate', dataKey: 'plate' },
          { header: 'Serial Number / Chassis', dataKey: 'serial' },
          { header: 'Status', dataKey: 'status' },
        ]

  const tractorRows = tractors.map((t) => ({
    brand: t.brand,
    model: t.model,
    plate: t.license_plate || '-',
    serial: t.serial_number || '-',
    status: t.status || 'Attivo',
  }))

  autoTable(doc, {
    startY: finalY + 3,
    columns: tractorColumns,
    body: tractorRows,
    theme: 'striped',
    headStyles: { fillColor: primaryColor, textColor: [255, 255, 255], fontStyle: 'bold', fontSize: 9 },
    bodyStyles: { fontSize: 8, textColor: textColor },
    margin: { left: 15, right: 15 },
  })

  const finalPageY = doc.lastAutoTable.finalY + 12
  doc.setFont('helvetica', 'italic')
  doc.setFontSize(8)
  doc.setTextColor(120, 120, 120)
  doc.text(
    lang === 'it'
      ? `Report autogenerato da AgriReg in data ${new Date().toLocaleString()}. Questo documento ha scopi puramente informativi ed interni.`
      : `Report autogenerated by AgriReg on ${new Date().toLocaleString()}. This document is for informational and internal use only.`,
    15,
    finalPageY
  )

  const fileDate = new Date().toISOString().split('T')[0].replace(/-/g, '')
  doc.save(`AgriReg_Fascicolo_${farm.tax_code || 'export'}_${fileDate}.pdf`)
}

export async function generateTreatmentRegisterPDF({ payload, lang }) {
  const { jsPDF, autoTable } = await loadPdfLibs()
  const farm = payload.farm_details
  const treatmentsLog = payload.treatments_log || []

  const doc = new jsPDF({ orientation: 'landscape', unit: 'mm', format: 'a4' })

  const primaryColor = [46, 125, 50]
  const textColor = [51, 51, 51]
  const lightTextColor = [102, 102, 102]

  doc.setFillColor(...primaryColor)
  doc.rect(15, 12, 267, 10, 'F')

  doc.setFont('helvetica', 'bold')
  doc.setFontSize(14)
  doc.setTextColor(255, 255, 255)
  doc.text(
    lang === 'it'
      ? 'REGISTRO DEI TRATTAMENTI (CAMPANIA JOURNAL)'
      : 'TREATMENT REGISTER (CAMPANIA JOURNAL)',
    20,
    19
  )

  doc.setFontSize(10)
  doc.setTextColor(...textColor)

  doc.setFont('helvetica', 'bold')
  doc.text(lang === 'it' ? 'AZIENDA AGRICOLA:' : 'FARM DETAILS:', 15, 30)
  doc.setFont('helvetica', 'normal')
  doc.text(`${farm.company_name}`, 15, 35)
  doc.text(`${lang === 'it' ? 'Titolare' : 'Owner'}: ${farm.owner_name}`, 15, 40)
  doc.text(`${farm.address || ''}`, 15, 45)
  doc.text(`${farm.postal_code} - ${farm.municipality} (${farm.province})`, 15, 50)

  doc.setFont('helvetica', 'bold')
  doc.text(lang === 'it' ? 'IDENTIFICATIVI:' : 'IDENTIFIERS:', 160, 30)
  doc.setFont('helvetica', 'normal')
  doc.text(`P.IVA: ${farm.vat_number}`, 160, 35)
  doc.text(`C.F.: ${farm.tax_code || '-'}`, 160, 40)
  doc.text(`${lang === 'it' ? 'Regolamento' : 'Regulation'}: EU 2023/564 & D.Lgs. 150/2012`, 160, 45)
  doc.text(
    `${lang === 'it' ? 'Data Esportazione' : 'Export Date'}: ${new Date(payload.export_date).toLocaleString()}`,
    160,
    50
  )

  doc.setDrawColor(200, 200, 200)
  doc.line(15, 55, 282, 55)

  const columns =
    lang === 'it'
      ? [
          { header: 'Data', dataKey: 'date' },
          { header: 'Appezzamento', dataKey: 'plot' },
          { header: 'Operatore', dataKey: 'operator' },
          { header: 'Macchinari', dataKey: 'machinery' },
          { header: 'Prodotto Fitosanitario', dataKey: 'pesticide' },
          { header: 'Reg. N.', dataKey: 'regNum' },
          { header: 'Q.tà Usata', dataKey: 'qty' },
          { header: 'Dose/ha', dataKey: 'dosage' },
          { header: 'Avversità Bersaglio', dataKey: 'pest' },
          { header: 'Carenza Sicura', dataKey: 'safeHarvest' },
        ]
      : [
          { header: 'Date', dataKey: 'date' },
          { header: 'Plot', dataKey: 'plot' },
          { header: 'Operator', dataKey: 'operator' },
          { header: 'Equipment', dataKey: 'machinery' },
          { header: 'Pesticide Product', dataKey: 'pesticide' },
          { header: 'Reg. No.', dataKey: 'regNum' },
          { header: 'Qty Used', dataKey: 'qty' },
          { header: 'Dosage/ha', dataKey: 'dosage' },
          { header: 'Target Pest', dataKey: 'pest' },
          { header: 'Safe Harvest', dataKey: 'safeHarvest' },
        ]

  const rows = treatmentsLog.map((t) => ({
    date: t.treatment_date,
    plot: `${t.plot_name} (${t.plot_area_hectares} ha)`,
    operator: t.operator_name,
    machinery:
      `${t.sprayer_brand_model ? 'Irr: ' + t.sprayer_brand_model : ''}${t.tractor_brand_model ? '\nTrat: ' + t.tractor_brand_model : ''}` ||
      '-',
    pesticide: `${t.pesticide_name}\n(${t.active_substances})`,
    regNum: t.pesticide_registration_number,
    qty: `${t.total_quantity_used}`,
    dosage: `${t.dosage_per_hectare}`,
    pest: t.target_pest,
    safeHarvest: t.safe_harvest_date,
  }))

  autoTable(doc, {
    startY: 58,
    columns: columns,
    body: rows,
    theme: 'striped',
    headStyles: {
      fillColor: primaryColor,
      textColor: [255, 255, 255],
      fontStyle: 'bold',
      fontSize: 9,
    },
    bodyStyles: {
      fontSize: 8,
      textColor: textColor,
    },
    columnStyles: {
      pesticide: { cellWidth: 42 },
      plot: { cellWidth: 26 },
      operator: { cellWidth: 24 },
      machinery: { cellWidth: 28 },
    },
    margin: { left: 15, right: 15 },
    didDrawPage: function () {
      const pageCount = doc.internal.getNumberOfPages()
      doc.setFont('helvetica', 'italic')
      doc.setFontSize(8)
      doc.setTextColor(...lightTextColor)

      const str =
        (lang === 'it' ? 'Pagina ' : 'Page ') +
        doc.internal.getCurrentPageInfo().pageNumber +
        ' / ' +
        pageCount
      doc.text(str, doc.internal.pageSize.width - 30, doc.internal.pageSize.height - 10)
      doc.text('AgriReg (Advanced Farm Compliance Platform)', 15, doc.internal.pageSize.height - 10)
    },
  })

  const filename = `AgriReg_RegistroTrattamenti_${farm.vat_number}_${new Date().toISOString().split('T')[0]}.pdf`
  doc.save(filename)
}
