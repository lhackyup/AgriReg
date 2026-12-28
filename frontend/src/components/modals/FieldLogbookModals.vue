<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'

const {
  activeCropsForSelectedPlot,
  barcodeScannerContext,
  blockNegativeKey,
  calculatedSafeHarvestDate,
  clampTwoDecimals,
  closeBbchDropdown,
  closePesticideDropdown,
  closeTreatmentEppoDropdown,
  closeTreatmentPestDropdown,
  currentLang,
  editingPurchaseId,
  effectiveTreatmentArea,
  eppoSearchResults,
  filteredBbchStages,
  handleBarcodeScannedResult,
  hasNoValidLicensedOperator,
  isDosageManuallyEdited,
  isHobbyist,
  isLocalEppoSearch,
  isLocalPestSearch,
  isLocalPesticideSearch,
  isOperatorLicenseExpired,
  isOperatorPfnpoWarning,
  isPestFavorite,
  isPesticideRevoked,
  isPlotLeaseExpired,
  isPlotLeaseNotStarted,
  isSprayerCalibrationExpired,
  isSprayerCalibrationExpiringSoon,
  isTractorInsuranceExpired,
  isTractorRevisionExpired,
  isTreatmentDateLate,
  onPurchaseStatusChange,
  openBbchDropdown,
  operators,
  pestSearchResults,
  pesticideSearch,
  pesticideSearchResults,
  plots,
  purchaseForm,
  purchaseModalError,
  purchaseModalSuccess,
  recalculateDosageFromTotal,
  resetTreatmentForm,
  scannedBarcode,
  searchEPPOCodes,
  searchPestEPPOCodes,
  searchPesticides,
  searchTreatmentPesticides,
  selectBbchStage,
  selectEPPOCode,
  selectPestEPPOCode,
  selectPesticideForForm,
  selectedEppoCropName,
  selectedOperator,
  selectedPestName,
  selectedPesticide,
  selectedPlot,
  selectedPlotCropId,
  selectedSprayer,
  selectedTractor,
  showBarcodeModal,
  showBbchDropdown,
  showEppoDropdown,
  showPestDropdown,
  showPurchaseModal,
  showSubmitValidationErrors,
  showTreatmentModal,
  showTreatmentPesticideDropdown,
  sprayers,
  submitPurchase,
  submitTreatment,
  t,
  toggleFavoritePest,
  tractors,
  treatmentForm,
  treatmentModalError,
  treatmentValidationErrors,
  triggerGlobalEPPOSearch,
  triggerGlobalPestSearch,
  triggerGlobalPesticideSearch
} = inject('agrireg')
</script>

<template>
    <Dialog v-model:open="showPurchaseModal">
      <DialogContent class="max-w-[460px]">
        <DialogHeader>
          <DialogTitle>
            {{ editingPurchaseId ? (currentLang === 'it' ? 'Modifica Acquisto' : 'Edit Purchase') : t('modalPurchaseTitle') }}
          </DialogTitle>
        </DialogHeader>
        
        <div v-if="purchaseModalError" class="alert alert-danger animated-fade-in" style="margin-bottom: 16px; padding: 10px 12px; font-size: 13px; border-radius: var(--radius-sm); cursor: pointer;" @click="purchaseModalError = ''">
          <span>⚠️ {{ purchaseModalError }}</span>
        </div>
        <div v-if="purchaseModalSuccess" class="alert alert-success animated-fade-in" style="margin-bottom: 16px; padding: 10px 12px; font-size: 13px; border-radius: var(--radius-sm); cursor: pointer;" @click="purchaseModalSuccess = ''">
          <span>✅ {{ purchaseModalSuccess }}</span>
        </div>

        <form @submit.prevent="submitPurchase">
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldPurchaseDate') }}</label>
            <input v-model="purchaseForm.purchase_date" type="date" required />
          </div>
          
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldPesticideSearch') }}</label>
            <input v-model="pesticideSearch" @input="searchPesticides(pesticideSearch)" type="text" :placeholder="t('fieldBrandPlaceholder')" />
            <div v-if="pesticideSearchResults.length > 0" class="glass-panel" style="position: absolute; width: 85%; z-index: 20; max-height: 150px; overflow-y: auto; padding: 6px; background: white;">
              <div v-for="p in pesticideSearchResults" :key="p.registration_number" @click="purchaseForm.registration_number = p.registration_number; pesticideSearch = p.commercial_name; pesticideSearchResults = []" style="padding: 8px; cursor: pointer; border-bottom: 1px solid var(--border);">
                {{ p.commercial_name }} (Reg. {{ p.registration_number }})
              </div>
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldQtyPurchased') }}</label>
              <input v-model="purchaseForm.purchased_quantity" type="number" step="0.01" required />
            </div>
            <div>
              <label>
                {{ isHobbyist ? (currentLang === 'it' ? 'Numero Fattura / Scontrino (opzionale)' : 'Invoice / Receipt Number (optional)') : t('fieldInvoiceNumber') }}
              </label>
              <input v-model="purchaseForm.invoice_number" type="text" :required="!isHobbyist" />
            </div>
          </div>
          
          <div style="margin-bottom: 20px;">
            <label>{{ t('colExpiration') }} ({{ currentLang === 'it' ? 'Opzionale - default 2 anni' : 'Optional - defaults to 2 years' }})</label>
            <input v-model="purchaseForm.expiration_date" type="date" />
          </div>
          
          <div v-if="editingPurchaseId" style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 20px;">
            <div>
              <label>{{ t('colStatus') }}</label>
              <select v-model="purchaseForm.status" @change="onPurchaseStatusChange" style="cursor: pointer;">
                <option value="in_stock">🟢 {{ t('statusInStock') }}</option>
                <option value="removed">⚪ {{ t('statusRemoved') }}</option>
                <option value="disposed">🔵 {{ t('statusDisposed') }}</option>
              </select>
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Data di Uscita' : 'Discharge Date' }}</label>
              <input 
                v-model="purchaseForm.discharge_date" 
                type="date" 
                :disabled="purchaseForm.status !== 'removed'" 
                :required="purchaseForm.status === 'removed'"
              />
            </div>
          </div>
          
          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <Button type="button" variant="outline" @click="showPurchaseModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSaveStock') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
    <Dialog :open="showTreatmentModal" @update:open="(val) => { showTreatmentModal = val; if (!val) resetTreatmentForm() }">
      <DialogContent class="max-w-[900px] w-[95vw]">
        <DialogHeader>
          <DialogTitle class="text-xl">{{ t('modalTreatmentTitle') }}</DialogTitle>
          <DialogDescription>
            {{ currentLang === 'it' ? 'Compila i dati dell\'intervento fitosanitario con verifica automatica di conformità.' : 'Fill in treatment details with automatic compliance checks.' }}
          </DialogDescription>
        </DialogHeader>
        
        <!-- Live compliance checker panel & Validation errors -->
        <div v-if="treatmentModalError || hasNoValidLicensedOperator || (showSubmitValidationErrors && treatmentValidationErrors.length > 0) || isPesticideRevoked || isOperatorLicenseExpired || isOperatorPfnpoWarning || isSprayerCalibrationExpired || isPlotLeaseExpired || isPlotLeaseNotStarted || isSprayerCalibrationExpiringSoon || isTractorInsuranceExpired || isTractorRevisionExpired || isTreatmentDateLate || (selectedPesticide && !isPesticideRevoked)" class="mb-4 space-y-2">
          <div v-if="hasNoValidLicensedOperator" class="alert alert-danger !mb-0 !py-2.5 text-[13px]">
            ⚠️ <strong>{{ currentLang === 'it' ? 'Nessun operatore abilitato con patentino valido disponibile per la data selezionata. Registra o aggiorna un operatore in Anagrafiche → Operatori prima di salvare.' : 'No active operator with a valid license is available for the selected date. Add or update an operator in Master Data → Operators before saving.' }}</strong>
          </div>
          <div v-if="treatmentModalError" class="alert alert-danger !mb-0 !py-2.5 text-[13px]">
            ⚠️ <strong>{{ treatmentModalError }}</strong>
          </div>

          <div v-if="showSubmitValidationErrors && treatmentValidationErrors.length > 0" class="alert alert-danger !mb-0 !py-2.5 text-[13px]">
            <div>
              <strong>{{ t('validationErrorsTitle') }}</strong>
              <ul class="mt-1 ml-4 list-disc leading-snug">
                <li v-for="err in treatmentValidationErrors" :key="err">{{ err }}</li>
              </ul>
            </div>
          </div>

          <div v-if="isPesticideRevoked" class="alert alert-danger !mb-0 !py-2 text-[13px]">
            {{ t('formAlertRevoked', { date: selectedPesticide.revocation_date }) }}
          </div>
          <div v-if="isOperatorLicenseExpired" class="alert alert-danger !mb-0 !py-2 text-[13px]">
            {{ t('formAlertLicense', { name: selectedOperator.name, date: selectedOperator.license_expiration_date }) }}
          </div>
          <div v-if="isOperatorPfnpoWarning" class="alert alert-warning !mb-0 !py-2 text-[13px]">
            ⚠️ {{ currentLang === 'it'
              ? 'Operatore senza patentino: consentito per legge SOLO con prodotti ad uso non professionale (PFnPE / PFnPO) ai sensi del D.Lgs. 150/2012.'
              : 'Operator without license: permitted ONLY for non-professional (PFnPE / PFnPO) products.' }}
          </div>
          <div v-if="isSprayerCalibrationExpired" class="alert alert-danger !mb-0 !py-2 text-[13px]">
            {{ t('formAlertSprayerCalibration', { date: selectedSprayer.next_calibration_date }) }}
          </div>
          <div v-if="isPlotLeaseExpired" class="alert alert-danger !mb-0 !py-2 text-[13px]">
            ⚠️ {{ currentLang === 'it' ? `Il contratto di affitto/comodato per il terreno ${selectedPlot ? selectedPlot.name : ''} risulta scaduto in data ${selectedPlot ? selectedPlot.contract_end_date : ''}.` : `The lease/loan contract for plot ${selectedPlot ? selectedPlot.name : ''} has expired on ${selectedPlot ? selectedPlot.contract_end_date : ''}.` }}
          </div>
          <div v-if="isPlotLeaseNotStarted" class="alert alert-danger !mb-0 !py-2 text-[13px]">
            ⚠️ {{ currentLang === 'it' ? `Il contratto di affitto/comodato per il terreno ${selectedPlot ? selectedPlot.name : ''} non è ancora attivo (inizia in data ${selectedPlot ? selectedPlot.contract_start_date : ''}).` : `The lease/loan contract for plot ${selectedPlot ? selectedPlot.name : ''} starts on ${selectedPlot ? selectedPlot.contract_start_date : ''} and is not active yet.` }}
          </div>
          <div v-if="isSprayerCalibrationExpiringSoon" class="alert alert-warning !mb-0 !py-2 text-[13px]">
            {{ t('formAlertSprayerCalibrationWarning', { date: selectedSprayer.next_calibration_date }) }}
          </div>
          <div v-if="isTractorInsuranceExpired" class="alert alert-danger !mb-0 !py-2 text-[13px]">
            {{ t('formAlertTractorInsurance', { date: selectedTractor.insurance_expiration_date }) }}
          </div>
          <div v-if="isTractorRevisionExpired" class="alert alert-danger !mb-0 !py-2 text-[13px]">
            {{ t('formAlertTractorRevision', { date: selectedTractor.next_revision_date }) }}
          </div>
          <div v-if="isTreatmentDateLate" class="alert alert-warning !mb-0 !py-2 text-[13px]">
            {{ t('formAlertLate') }}
          </div>
          <div v-if="selectedPesticide && !isPesticideRevoked" class="alert alert-success !mb-0 !py-2 text-[13px]">
            {{ t('formAlertCarenza', { days: selectedPesticide.safety_interval_days, date: calculatedSafeHarvestDate }) }}
          </div>
        </div>

        <form @submit.prevent="submitTreatment" class="space-y-4">
          <!-- Sezione 1: Appezzamento, Data e Operatore -->
          <div class="p-4 rounded-[12px] border border-border bg-[#F6F9F7]/70 space-y-3">
            <div class="text-xs font-bold uppercase tracking-wider text-primary">
              1. {{ currentLang === 'it' ? 'Appezzamento, Data e Operatore' : 'Plot, Date & Operator' }}
            </div>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
              <div>
                <label>{{ t('fieldLandPlot') }}</label>
                <select v-model="treatmentForm.plot_id" required>
                  <option value="" disabled>Select plot...</option>
                  <option v-for="p in plots" :key="p.id" :value="p.id">{{ p.name }} ({{ p.area_hectares }} ha)</option>
                </select>
              </div>
              <div>
                <label>{{ currentLang === 'it' ? 'Coltivazione / Sotto-lotto' : 'Crop / Sub-plot' }} <span class="text-[11px] font-normal text-muted-foreground">({{ currentLang === 'it' ? 'opzionale' : 'optional' }})</span></label>
                <select v-model="selectedPlotCropId" :disabled="!treatmentForm.plot_id">
                  <option value="">{{ treatmentForm.plot_id ? (currentLang === 'it' ? 'Opzionale...' : 'Optional...') : (currentLang === 'it' ? 'Scegli prima il terreno' : 'Choose plot first') }}</option>
                  <option v-for="c in activeCropsForSelectedPlot" :key="c.id" :value="c.id">{{ c.crop_name }} ({{ c.area_hectares }} ha)</option>
                </select>
              </div>
              <div>
                <label>{{ t('fieldOperator') }}</label>
                <select v-model="treatmentForm.operator_id" required>
                  <option value="" disabled>Select operator...</option>
                  <option v-for="o in operators" :key="o.id" :value="o.id">{{ o.name }}</option>
                </select>
              </div>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
              <div>
                <label>{{ t('fieldTreatmentDate') }}</label>
                <input v-model="treatmentForm.treatment_date" type="date" required />
              </div>
              <div>
                <label>{{ t('fieldStartTime') }} <span class="text-[11px] font-normal text-muted-foreground">({{ currentLang === 'it' ? 'opzionale' : 'optional' }})</span></label>
                <input v-model="treatmentForm.start_time" type="time" />
              </div>
              <div class="relative">
                <label>{{ t('fieldBbchStage') }} <span class="text-[11px] font-normal text-muted-foreground">({{ currentLang === 'it' ? 'opzionale' : 'optional' }})</span></label>
                <input
                  v-model="treatmentForm.bbch_stage"
                  @focus="openBbchDropdown"
                  @input="openBbchDropdown"
                  @blur="closeBbchDropdown"
                  type="text"
                  maxlength="10"
                  :placeholder="t('fieldBbchPlaceholder')"
                />
                <div v-if="showBbchDropdown && filteredBbchStages.length > 0" class="absolute left-0 right-0 top-full mt-1 z-30 max-h-[200px] overflow-y-auto rounded-[10px] border border-border bg-white p-1 shadow-lg">
                  <div
                    v-for="st in filteredBbchStages"
                    :key="st.code"
                    @mousedown.prevent="selectBbchStage(st)"
                    class="px-2.5 py-1.5 cursor-pointer border-b border-border last:border-0 hover:bg-[#ECFDF5] rounded-md text-xs text-foreground"
                  >
                    <strong class="text-primary-dark">{{ st.code }}</strong>
                    <span class="text-muted-foreground"> — {{ currentLang === 'it' ? st.it : st.en }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Sezione 2: Prodotto, Dosaggi e Avversità -->
          <div class="p-4 rounded-[12px] border border-border bg-white space-y-3">
            <div class="text-xs font-bold uppercase tracking-wider text-primary">
              2. {{ currentLang === 'it' ? 'Fitofarmaco, Dosaggi e Bersaglio' : 'Product, Dosages & Target' }}
            </div>
            <div class="grid grid-cols-1 md:grid-cols-[2fr_1fr_1fr] gap-3">
              <div class="relative">
                <label>{{ t('fieldPesticideSearch') }}</label>
                <input
                  v-model="pesticideSearch"
                  @input="searchTreatmentPesticides(pesticideSearch)"
                  @focus="searchTreatmentPesticides(pesticideSearch)"
                  @blur="closePesticideDropdown"
                  type="text"
                  :placeholder="currentLang === 'it' ? 'Cerca in magazzino...' : 'Search in stock...'"
                />
                
                <div v-if="showTreatmentPesticideDropdown" class="absolute left-0 right-0 top-full mt-1 z-30 max-h-[200px] overflow-y-auto rounded-[10px] border border-border bg-white p-1.5 shadow-lg">
                  <div
                    v-for="p in pesticideSearchResults"
                    :key="p.registration_number"
                    @mousedown.prevent="selectPesticideForForm(p); showTreatmentPesticideDropdown = false"
                    class="p-2 cursor-pointer border-b border-border last:border-0 hover:bg-[#ECFDF5] rounded-md text-xs"
                  >
                    <div class="flex items-center justify-between gap-2">
                      <div>
                        <strong>{{ p.commercial_name }}</strong> <span class="text-muted-foreground">(Reg. {{ p.registration_number }})</span>
                      </div>
                      <Badge v-if="p.in_stock" variant="success" class="text-[10px] px-1.5 py-0">
                        {{ currentLang === 'it' ? 'In magazzino' : 'In stock' }}
                      </Badge>
                    </div>
                    <div class="text-[11px] text-muted-foreground truncate">{{ p.active_substances }}</div>
                  </div>
                  <div v-if="pesticideSearchResults.length === 0" class="p-2.5 text-center text-xs text-muted-foreground">
                    {{ currentLang === 'it' ? 'Nessun prodotto trovato in magazzino.' : 'No product found in stock.' }}
                  </div>
                  <div
                    v-if="isLocalPesticideSearch && pesticideSearch && pesticideSearch.trim().length >= 2"
                    @mousedown.prevent="triggerGlobalPesticideSearch"
                    class="p-2 cursor-pointer text-xs text-primary font-semibold text-center bg-[#F6F9F7] hover:bg-[#ECFDF5] border-t border-border rounded-b-md"
                  >
                    🔍 {{ currentLang === 'it' ? `Estendi ricerca "${pesticideSearch}" a tutto il catalogo (non revocati)` : `Search "${pesticideSearch}" in full catalog (active only)` }}
                  </div>
                </div>
              </div>
              <div>
                <label>{{ t('fieldTotalQtyUsed') }}</label>
                <div class="relative">
                  <input
                    v-model.number="treatmentForm.total_quantity_used"
                    type="number"
                    min="0.01"
                    step="0.01"
                    class="pr-14"
                    @keydown="blockNegativeKey"
                    @input="isDosageManuallyEdited = false; recalculateDosageFromTotal()"
                    @blur="clampTwoDecimals('total_quantity_used'); if (!isDosageManuallyEdited) recalculateDosageFromTotal()"
                    required
                  />
                  <span class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs font-medium text-muted-foreground">kg-l</span>
                </div>
              </div>
              <div>
                <label>{{ t('fieldDosageHectare') }}</label>
                <div class="relative">
                  <input
                    v-model.number="treatmentForm.dosage_per_hectare"
                    type="number"
                    min="0.01"
                    step="0.01"
                    class="pr-20"
                    @keydown="blockNegativeKey"
                    @input="isDosageManuallyEdited = true"
                    @blur="clampTwoDecimals('dosage_per_hectare')"
                    required
                  />
                  <span class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs font-medium text-muted-foreground">kg-l/ha</span>
                </div>
                <div v-if="effectiveTreatmentArea > 0" class="text-[11px] text-muted-foreground mt-1">
                  📐 {{ currentLang === 'it' ? `Calcolata su ${effectiveTreatmentArea} ha` : `Calculated on ${effectiveTreatmentArea} ha` }}
                </div>
              </div>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
              <div class="relative">
                <label>{{ t('fieldEppoCode') }}</label>
                <input 
                  v-model="treatmentForm.eppo_crop_code" 
                  @input="selectedPlotCropId = ''; searchEPPOCodes(treatmentForm.eppo_crop_code)"
                  @focus="searchEPPOCodes(treatmentForm.eppo_crop_code); showEppoDropdown = true"
                  @blur="closeTreatmentEppoDropdown"
                  type="text" 
                  :placeholder="t('fieldEppoPlaceholder')" 
                  required 
                />
                <div v-if="selectedEppoCropName" class="text-[11px] text-primary-dark mt-1 font-medium">
                  🌱 {{ selectedEppoCropName }}
                </div>
                
                <div v-if="showEppoDropdown" class="absolute left-0 right-0 top-full mt-1 z-30 max-h-[200px] overflow-y-auto rounded-[10px] border border-border bg-white p-1 shadow-lg">
                  <div v-for="item in eppoSearchResults" :key="item.code" @mousedown.prevent="selectEPPOCode(item)" class="px-2.5 py-1.5 cursor-pointer border-b border-border last:border-0 hover:bg-[#ECFDF5] rounded-md text-xs text-foreground">
                    <div class="flex items-center justify-between gap-2">
                      <div>
                        <strong>{{ item.code }}</strong> - <span v-if="item.italian_name || item.english_name">{{ item.italian_name || item.english_name }} </span><span class="italic text-muted-foreground">({{ item.scientific_name }})</span>
                      </div>
                      <Badge v-if="item.in_farm" variant="success" class="text-[10px] px-1.5 py-0 shrink-0">
                        {{ currentLang === 'it' ? 'In azienda' : 'On farm' }}
                      </Badge>
                    </div>
                  </div>
                  <div v-if="eppoSearchResults.length === 0" class="p-2.5 text-center text-xs text-muted-foreground">
                    {{ currentLang === 'it' ? 'Nessuna coltura aziendale trovata.' : 'No farm crop found.' }}
                  </div>
                  <div v-if="isLocalEppoSearch && treatmentForm.eppo_crop_code && treatmentForm.eppo_crop_code.trim().length >= 2" @mousedown.prevent="triggerGlobalEPPOSearch" class="p-2 cursor-pointer text-xs text-primary font-semibold text-center bg-[#F6F9F7] hover:bg-[#ECFDF5] border-t border-border rounded-b-md">
                    🔍 {{ currentLang === 'it' ? `Estendi ricerca "${treatmentForm.eppo_crop_code}" a tutto il catalogo EPPO` : `Search "${treatmentForm.eppo_crop_code}" in global EPPO` }}
                  </div>
                </div>
              </div>
              <div class="relative">
                <label>{{ t('fieldTargetPest') }}</label>
                <input 
                  v-model="treatmentForm.target_pest" 
                  @input="searchPestEPPOCodes(treatmentForm.target_pest)"
                  @focus="searchPestEPPOCodes(treatmentForm.target_pest)"
                  @blur="closeTreatmentPestDropdown"
                  type="text" 
                  :placeholder="t('pestSearchPlaceholder')" 
                  required 
                />
                <div v-if="selectedPestName" class="text-[11px] text-primary-dark mt-1 font-medium">
                  🐛 {{ selectedPestName }}
                </div>
                
                <div v-if="showPestDropdown" class="absolute left-0 right-0 top-full mt-1 z-30 max-h-[210px] overflow-y-auto rounded-[10px] border border-border bg-white p-1 shadow-lg">
                  <div
                    v-for="item in pestSearchResults"
                    :key="(item.code || item.label)"
                    @mousedown.prevent="selectPestEPPOCode(item)"
                    class="flex items-center justify-between gap-2 px-2.5 py-1.5 cursor-pointer border-b border-border last:border-0 hover:bg-[#ECFDF5] rounded-md text-xs text-foreground"
                  >
                    <div class="min-w-0 flex-1">
                      <strong v-if="item.code">{{ item.code }} - </strong>
                      <span>{{ item.label || item.italian_name || item.english_name || item.scientific_name }}</span>
                      <span v-if="item.scientific_name && item.scientific_name !== (item.label || item.italian_name)" class="italic text-muted-foreground"> ({{ item.scientific_name }})</span>
                    </div>
                    <div class="flex items-center gap-1.5 shrink-0">
                      <Badge v-if="item.count > 0" variant="secondary" class="text-[10px] px-1.5 py-0">
                        {{ item.count }}×
                      </Badge>
                      <button
                        type="button"
                        @mousedown.prevent.stop="toggleFavoritePest(item)"
                        class="bg-transparent border-0 cursor-pointer text-sm leading-none p-0.5 hover:scale-110 transition-transform"
                        :title="isPestFavorite(item) ? (currentLang === 'it' ? 'Rimuovi dai preferiti' : 'Remove favorite') : (currentLang === 'it' ? 'Aggiungi ai preferiti' : 'Add favorite')"
                      >
                        {{ isPestFavorite(item) ? '⭐' : '☆' }}
                      </button>
                    </div>
                  </div>
                  <div v-if="pestSearchResults.length === 0" class="p-2.5 text-center text-xs text-muted-foreground">
                    {{ currentLang === 'it' ? 'Nessuna avversità frequente o preferita.' : 'No frequent or favorite pests yet.' }}
                  </div>
                  <div
                    v-if="isLocalPestSearch && treatmentForm.target_pest && treatmentForm.target_pest.trim().length >= 2"
                    @mousedown.prevent="triggerGlobalPestSearch"
                    class="p-2 cursor-pointer text-xs text-primary font-semibold text-center bg-[#F6F9F7] hover:bg-[#ECFDF5] border-t border-border rounded-b-md"
                  >
                    🔍 {{ currentLang === 'it' ? `Estendi ricerca "${treatmentForm.target_pest}" a tutto il catalogo EPPO` : `Search "${treatmentForm.target_pest}" in global EPPO` }}
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Sezione 3: Macchinari, Terzista e Note -->
          <div class="p-4 rounded-[12px] border border-border bg-[#F6F9F7]/70 space-y-3">
            <div class="text-xs font-bold uppercase tracking-wider text-primary">
              3. {{ currentLang === 'it' ? 'Macchinari e Note' : 'Equipment & Notes' }}
            </div>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
              <div>
                <label>{{ t('fieldSprayerEquip') }} <span class="text-[11px] font-normal text-muted-foreground">({{ currentLang === 'it' ? 'opzionale' : 'optional' }})</span></label>
                <select v-model="treatmentForm.sprayer_id">
                  <option value="">{{ t('fieldSprayerNone') }}</option>
                  <option v-for="s in sprayers" :key="s.id" :value="s.id">{{ s.brand }} {{ s.model }}</option>
                </select>
              </div>
              <div>
                <label>{{ t('fieldTractorEquip') }} <span class="text-[11px] font-normal text-muted-foreground">({{ currentLang === 'it' ? 'opzionale' : 'optional' }})</span></label>
                <select v-model="treatmentForm.tractor_id">
                  <option value="">{{ t('fieldTractorNone') }}</option>
                  <option v-for="tr in tractors" :key="tr.id" :value="tr.id">{{ tr.brand }} {{ tr.model }} <span v-if="tr.license_plate">({{ tr.license_plate }})</span></option>
                </select>
              </div>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-3 items-start">
              <div>
                <label class="inline-flex items-center gap-2 cursor-pointer m-0">
                  <input v-model="treatmentForm.is_contractor" type="checkbox" class="w-auto accent-[#16A34A]" />
                  <span>{{ t('fieldIsContractor') }}</span>
                </label>
                <input v-if="treatmentForm.is_contractor" v-model="treatmentForm.contractor_name" type="text" :placeholder="t('fieldContractorPlaceholder')" class="mt-2" required />
              </div>
              <div>
                <label>{{ t('fieldNotes') }} <span class="text-[11px] font-normal text-muted-foreground">({{ currentLang === 'it' ? 'opzionale' : 'optional' }})</span></label>
                <textarea v-model="treatmentForm.notes" rows="2"></textarea>
              </div>
            </div>
          </div>

          <div class="flex justify-end gap-3 pt-1">
            <Button type="button" variant="outline" @click="showTreatmentModal = false; resetTreatmentForm()">{{ t('btnCancel') }}</Button>
            <Button type="submit" variant="accent" :disabled="hasNoValidLicensedOperator || isPesticideRevoked || isOperatorLicenseExpired || isPlotLeaseExpired || isPlotLeaseNotStarted">
              {{ t('btnLogTreatment') }}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
    <Dialog v-model:open="showBarcodeModal">
      <DialogContent class="max-w-[420px] text-center">
        <DialogHeader>
          <DialogTitle>{{ t('modalBarcodeTitle') }}</DialogTitle>
        </DialogHeader>
        
        <div id="reader" style="width: 100%; min-height: 250px; background: #EEE; border-radius: var(--radius-sm); border: 2px dashed var(--border); margin-bottom: 16px;"></div>
        
        <p style="font-size: 14px; color: var(--text-light); margin-bottom: 16px;">
          {{ t('barcodeScannerDesc') }}
        </p>

        <!-- Backup manual code insertion -->
        <div style="margin-top: 16px; border-top: 1px solid var(--border); padding-top: 16px;">
          <label style="text-align: left;">{{ t('barcodeScannerFallback') }}</label>
          <Input v-model="scannedBarcode" type="text" :placeholder="t('barcodeFallbackPlaceholder')" class="mb-3" />
          <Button @click="handleBarcodeScannedResult(scannedBarcode)" class="w-full">
            {{ barcodeScannerContext === 'mapping' ? t('btnCheckBarcode') : (barcodeScannerContext === 'purchase' ? (currentLang === 'it' ? 'Trova Prodotto' : 'Find Product') : (currentLang === 'it' ? 'Registra Trattamento' : 'Log Treatment')) }}
          </Button>
        </div>

        <Button variant="outline" @click="showBarcodeModal = false" class="mt-4 w-full">
          {{ t('btnCloseScanner') }}
        </Button>
      </DialogContent>
    </Dialog>
</template>
