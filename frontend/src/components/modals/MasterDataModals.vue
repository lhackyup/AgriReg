<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'

const {
  activeMapPlot,
  applyDrawnPolygon,
  closeCropEppoDropdown,
  closeDrawModal,
  closeMapModal,
  cropForm,
  currentLang,
  drawingContext,
  editingCropId,
  editingOperatorId,
  editingPlotId,
  editingSprayerId,
  editingTractorId,
  eppoCodeSearchResults,
  getPlotFreeArea,
  isHobbyist,
  isUploadingLicense,
  licenseUploadSuccess,
  onLicenseFileChange,
  openDrawModal,
  operatorForm,
  plotForm,
  searchEppoByCode,
  selectEppoCropFromCodeSearch,
  selectedPlotForCrops,
  showCropModal,
  showDrawModal,
  showMapModal,
  showOperatorModal,
  showPlotModal,
  showSprayerModal,
  showTractorModal,
  sprayerForm,
  submitCrop,
  submitOperator,
  submitPlot,
  submitSprayer,
  submitTractor,
  t,
  tractorForm
} = inject('agrireg')
</script>

<template>
    <Dialog v-model:open="showOperatorModal">
      <DialogContent class="max-w-[560px]">
        <DialogHeader>
          <DialogTitle>{{ editingOperatorId ? t('modalOperatorEditTitle') : t('modalOperatorTitle') }}</DialogTitle>
        </DialogHeader>
        <form @submit.prevent="submitOperator">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldFullName') }} *</label>
              <input v-model="operatorForm.name" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldFiscalCode') }}</label>
              <input v-model="operatorForm.fiscal_code" type="text" maxlength="16" placeholder="MRAKLL80A01F205Z" />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldPhoneNumber') }}</label>
              <input v-model="operatorForm.phone_number" type="text" />
            </div>
            <div>
              <label>{{ t('fieldEmail') }}</label>
              <input v-model="operatorForm.email" type="email" />
            </div>
          </div>

          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldOperatorType') }}</label>
            <select v-model="operatorForm.operator_type" style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: var(--radius-sm); box-sizing: border-box;">
              <option value="titolare">{{ t('typeTitolare') }}</option>
              <option value="dipendente">{{ t('typeDipendente') }}</option>
              <option value="collaboratore">{{ t('typeCollaboratore') }}</option>
              <option value="contoterzista">{{ t('typeContoterzista') }}</option>
            </select>
          </div>

          <div v-if="isHobbyist || operatorForm.no_license_pfnpo" style="margin-bottom: 12px; padding: 10px 12px; border-radius: 8px; background: rgba(245, 158, 11, 0.08); border: 1px solid rgba(245, 158, 11, 0.35);">
            <div style="display: flex; align-items: center; gap: 8px;">
              <input v-model="operatorForm.no_license_pfnpo" type="checkbox" id="noLicensePfnpoCheck" style="width: auto; margin: 0; cursor: pointer;" />
              <label for="noLicensePfnpoCheck" style="margin: 0; cursor: pointer; font-weight: 600; font-size: 13px; color: #92400e;">
                {{ currentLang === 'it' ? 'Senza patentino (solo prodotti uso non professionale PFnPE / PFnPO)' : 'No license (non-professional PFnPE / PFnPO products only)' }}
              </label>
            </div>
            <p style="font-size: 11.5px; color: #92400e; margin: 4px 0 0 24px;">
              {{ currentLang === 'it' ? 'Ai sensi del D.Lgs. 150/2012, i fitofarmaci professionali richiedono sempre il patentino.' : 'Professional plant protection products always require a valid license.' }}
            </p>
          </div>

          <div v-if="!operatorForm.no_license_pfnpo" style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldLicenseNum') }} *</label>
              <input v-model="operatorForm.license_number" type="text" :required="!operatorForm.no_license_pfnpo" />
            </div>
            <div>
              <label>{{ t('fieldLicenseExp') }} *</label>
              <input v-model="operatorForm.license_expiration_date" type="date" :required="!operatorForm.no_license_pfnpo" />
            </div>
          </div>

          <div v-if="!operatorForm.no_license_pfnpo" style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldLicenseIssuance') }}</label>
              <input v-model="operatorForm.license_issuance_date" type="date" />
            </div>
            <div>
              <label>{{ t('fieldLicenseAttachment') }}</label>
              <div style="display: flex; flex-direction: column; gap: 6px;">
                <!-- Current file preview if exists -->
                <div v-if="operatorForm.license_attachment_path" style="display: flex; align-items: center; justify-content: space-between; padding: 6px 10px; background: #f1f5f9; border-radius: 4px; font-size: 12px; border: 1px solid var(--border); box-sizing: border-box; height: 38px;">
                  <span style="overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 150px; color: var(--text-dark); font-weight: 500;">
                    📄 {{ operatorForm.license_attachment_path.split('/').pop() }}
                  </span>
                  <button type="button" @click="operatorForm.license_attachment_path = ''; licenseUploadSuccess = false" style="background: none; border: none; color: #ef4444; cursor: pointer; font-size: 14px; padding: 0 4px;">❌</button>
                </div>
                
                <!-- File Input -->
                <div v-else style="position: relative;">
                  <input type="file" @change="onLicenseFileChange" accept=".pdf,.png,.jpg,.jpeg" style="display: none;" id="licenseFileInput" :disabled="isUploadingLicense" />
                  <label for="licenseFileInput" class="btn-secondary" style="display: flex; align-items: center; justify-content: center; gap: 8px; padding: 8px 12px; border-radius: var(--radius-sm); border: 1px dashed var(--primary); color: var(--primary); background: #f0fdf4; cursor: pointer; font-weight: 600; font-size: 13px; text-align: center; box-sizing: border-box; margin: 0; height: 38px; line-height: 20px;">
                    <span v-if="isUploadingLicense">⏳ {{ currentLang === 'it' ? 'Caricamento...' : 'Uploading...' }}</span>
                    <span v-else>📤 {{ currentLang === 'it' ? 'Carica File' : 'Upload File' }}</span>
                  </label>
                </div>
              </div>
            </div>
          </div>

          <div v-if="!isHobbyist" style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldMedicalExp') }}</label>
              <input v-model="operatorForm.medical_expiration_date" type="date" />
            </div>
            <div>
              <label>{{ t('fieldSafetyCourseExp') }}</label>
              <input v-model="operatorForm.safety_course_expiration_date" type="date" />
            </div>
          </div>

          <div v-if="editingOperatorId" style="margin-bottom: 20px; display: flex; align-items: center; gap: 8px;">
            <input v-model="operatorForm.is_active" type="checkbox" id="isActiveCheck" style="width: auto; margin: 0;" />
            <label for="isActiveCheck" style="margin: 0; cursor: pointer;">{{ t('fieldIsActive') }}</label>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px; margin-top: 20px;">
            <Button type="button" variant="outline" @click="showOperatorModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSave') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
    <Dialog v-model:open="showSprayerModal">
      <DialogContent class="max-w-[480px]">
        <DialogHeader>
          <DialogTitle>{{ editingSprayerId ? t('modalSprayerEditTitle') : t('modalSprayerTitle') }}</DialogTitle>
        </DialogHeader>
        <form @submit.prevent="submitSprayer">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldBrand') }}</label>
              <input v-model="sprayerForm.brand" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldModel') }}</label>
              <input v-model="sprayerForm.model" type="text" required />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldSprayerType') }}</label>
              <select v-model="sprayerForm.sprayer_type" required>
                <option value="" disabled>Select...</option>
                <option value="Atomizzatore">Atomizzatore</option>
                <option value="Barra da diserbo">Barra da diserbo</option>
                <option value="Spalla manuale">Spalla manuale / Zaino</option>
                <option value="Lancia manuale">Lancia manuale</option>
                <option value="Altro">Altro</option>
              </select>
            </div>
            <div>
              <label>{{ t('fieldTankCapacity') }}</label>
              <input v-model="sprayerForm.tank_capacity_liters" type="number" step="0.1" required />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldSerialNumber') }}</label>
              <input v-model="sprayerForm.serial_number" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldCalibrationCertificate') }}</label>
              <input v-model="sprayerForm.calibration_certificate_num" type="text" required />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldLastCalibration') }}</label>
              <input v-model="sprayerForm.last_calibration_date" type="date" required />
            </div>
            <div>
              <label>{{ t('fieldNextCalibration') }}</label>
              <input v-model="sprayerForm.next_calibration_date" type="date" />
            </div>
          </div>

          <div style="margin-bottom: 20px;">
            <label>{{ t('fieldAvgVolume') }}</label>
            <input v-model="sprayerForm.average_water_volume" type="number" step="0.1" required />
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <Button type="button" variant="outline" @click="showSprayerModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSave') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
    <Dialog v-model:open="showTractorModal">
      <DialogContent class="max-w-[560px]">
        <DialogHeader>
          <DialogTitle>{{ editingTractorId ? t('modalTractorEditTitle') : t('modalTractorTitle') }}</DialogTitle>
        </DialogHeader>
        <form @submit.prevent="submitTractor">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldTractorBrand') }}</label>
              <input v-model="tractorForm.brand" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldTractorModel') }}</label>
              <input v-model="tractorForm.model" type="text" required />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldTractorLicensePlate') }}</label>
              <input v-model="tractorForm.license_plate" type="text" />
            </div>
            <div>
              <label>{{ t('fieldTractorSerialNumber') }}</label>
              <input v-model="tractorForm.serial_number" type="text" />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldTractorYear') }}</label>
              <input v-model="tractorForm.year" type="number" />
            </div>
            <div>
              <label>{{ t('fieldTractorPowerHP') }}</label>
              <input v-model="tractorForm.power_hp" type="number" step="0.1" />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldTractorTractionType') }}</label>
              <select v-model="tractorForm.traction_type">
                <option value="4WD">4WD (Doppia Trazione)</option>
                <option value="2WD">2WD (Trazione Semplice)</option>
                <option value="Cingolato">Cingolato</option>
                <option value="Altro">Altro</option>
              </select>
            </div>
            <div>
              <label>{{ t('fieldTractorFuelType') }}</label>
              <select v-model="tractorForm.fuel_type">
                <option value="Gasolio">Gasolio</option>
                <option value="Benzina">Benzina</option>
                <option value="Elettrico">Elettrico</option>
                <option value="Ibrido">Ibrido</option>
              </select>
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldTractorHourlyConsumption') }}</label>
              <input v-model="tractorForm.hourly_consumption" type="number" step="0.01" />
            </div>
            <div>
              <label>{{ t('fieldTractorUmaCode') }}</label>
              <input v-model="tractorForm.uma_code" type="text" />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldTractorWorkingHours') }}</label>
              <input v-model="tractorForm.working_hours" type="number" step="0.1" />
            </div>
            <div>
              <label>{{ t('fieldTractorLastServiceHours') }}</label>
              <input v-model="tractorForm.last_service_hours" type="number" step="0.1" />
            </div>
            <div>
              <label>{{ t('fieldTractorNextServiceHours') }}</label>
              <input v-model="tractorForm.next_service_hours" type="number" step="0.1" />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldTractorInsuranceDate') }}</label>
              <input v-model="tractorForm.insurance_expiration_date" type="date" />
            </div>
            <div>
              <label>{{ t('fieldTractorLastRevisionDate') }}</label>
              <input v-model="tractorForm.last_revision_date" type="date" />
            </div>
            <div>
              <label>{{ t('fieldTractorRevisionDate') }}</label>
              <input v-model="tractorForm.next_revision_date" type="date" />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 20px;">
            <div>
              <label>{{ t('fieldTractorStatus') }}</label>
              <select v-model="tractorForm.status">
                <option value="Attivo">Attivo</option>
                <option value="In Manutenzione">In Manutenzione</option>
                <option value="Fuori Servizio">Fuori Servizio</option>
                <option value="Dismesso">Dismesso</option>
              </select>
            </div>
            <div></div>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <Button type="button" variant="outline" @click="showTractorModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSave') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
    <Dialog v-model:open="showPlotModal">
      <DialogContent class="max-w-[520px]">
        <DialogHeader>
          <DialogTitle>
            {{ editingPlotId ? (currentLang === 'it' ? 'Modifica Lotto di Terreno' : 'Edit Land Plot') : t('modalPlotTitle') }}
          </DialogTitle>
        </DialogHeader>
        <form @submit.prevent="submitPlot">
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldInternalName') }}</label>
            <input v-model="plotForm.name" type="text" :placeholder="t('fieldPlotPlaceholder')" required />
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldGsaaCode') }}</label>
            <input v-model="plotForm.gsaa_code" type="text" :placeholder="t('fieldGsaaPlaceholder')" />
          </div>
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldMunicipality') }}</label>
              <input v-model="plotForm.municipality" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldCadastralSheet') }}</label>
              <input v-model="plotForm.cadastral_sheet" type="text" required />
            </div>
          </div>
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldCadastralParcel') }}</label>
              <input v-model="plotForm.cadastral_parcel" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldAreaHectares') }}</label>
              <input v-model="plotForm.area_hectares" type="number" step="0.0001" required />
            </div>
          </div>
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('labelSoilType') }}</label>
              <select v-model="plotForm.soil_type" style="width: 100%; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: var(--bg-input); color: var(--text-dark);">
                <option value="">-- Select --</option>
                <option value="argilloso">{{ currentLang === 'it' ? 'Argilloso' : 'Clayey' }}</option>
                <option value="sabbioso">{{ currentLang === 'it' ? 'Sabbioso' : 'Sandy' }}</option>
                <option value="limoso">{{ currentLang === 'it' ? 'Limoso' : 'Silty' }}</option>
                <option value="franco">{{ currentLang === 'it' ? 'Franco' : 'Loamy' }}</option>
                <option value="medio_impasto">{{ currentLang === 'it' ? 'Medio Impasto' : 'Medium Texture' }}</option>
              </select>
            </div>
            <div>
              <label>{{ t('labelIrrigationType') }}</label>
              <select v-model="plotForm.irrigation_type" style="width: 100%; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: var(--bg-input); color: var(--text-dark);">
                <option value="">-- Select --</option>
                <option value="goccia">{{ currentLang === 'it' ? 'A goccia' : 'Drip' }}</option>
                <option value="aspersione">{{ currentLang === 'it' ? 'Aspersione' : 'Sprinkler' }}</option>
                <option value="scorrimento">{{ currentLang === 'it' ? 'Scorrimento' : 'Surface / Flood' }}</option>
                <option value="non_irrigato">{{ currentLang === 'it' ? 'Non Irrigato' : 'Rainfed / Unirrigated' }}</option>
              </select>
            </div>
          </div>
          <div style="display: grid; grid-template-columns: 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('labelCultivationRegime') }}</label>
              <select v-model="plotForm.cultivation_regime" style="width: 100%; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: var(--bg-input); color: var(--text-dark);">
                <option value="">-- Select --</option>
                <option value="biologico">{{ currentLang === 'it' ? 'Biologico' : 'Organic' }}</option>
                <option value="lotta_integrata">{{ currentLang === 'it' ? 'Lotta Integrata' : 'Integrated Pest Management' }}</option>
                <option value="convenzionale">{{ currentLang === 'it' ? 'Convenzionale' : 'Conventional' }}</option>
              </select>
            </div>
          </div>
          <div style="margin-bottom: 16px; display: flex; align-items: center; gap: 8px;">
            <input type="checkbox" id="is_nitrate_vulnerable" v-model="plotForm.is_nitrate_vulnerable" style="width: auto; margin: 0; cursor: pointer;" />
            <label for="is_nitrate_vulnerable" style="margin: 0; cursor: pointer; font-weight: 500; display: inline-flex; align-items: center; gap: 6px;">⚠️ {{ t('labelNitrateVulnerable') }}</label>
          </div>

          <!-- Possesso e Contratti (SIAN) -->
          <div style="border-top: 1px solid var(--border); padding-top: 16px; margin-top: 16px; margin-bottom: 16px;">
            <h4 style="margin: 0 0 12px 0; color: var(--primary-dark);">📋 {{ currentLang === 'it' ? 'Titolo di Conduzione (SIAN)' : 'Possession & Lease Details (SIAN)' }}</h4>
            <div style="display: grid; grid-template-columns: 1fr; gap: 12px; margin-bottom: 12px;">
              <div>
                <label>{{ currentLang === 'it' ? 'Titolo di Possesso' : 'Possession Type' }}</label>
                <select v-model="plotForm.possession_type" style="width: 100%; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: var(--bg-input); color: var(--text-dark);">
                  <option value="Proprietà">{{ currentLang === 'it' ? 'Proprietà' : 'Property / Owned' }}</option>
                  <option value="Affitto">{{ currentLang === 'it' ? 'Affitto' : 'Lease / Rented' }}</option>
                  <option value="Comodato">{{ currentLang === 'it' ? 'Comodato' : 'Free Loan / Comodato' }}</option>
                  <option value="Usufrutto">{{ currentLang === 'it' ? 'Usufrutto' : 'Usufruct' }}</option>
                  <option value="Altro">{{ currentLang === 'it' ? 'Altro titolo' : 'Other' }}</option>
                </select>
              </div>
            </div>
            
            <div v-if="plotForm.possession_type === 'Affitto' || plotForm.possession_type === 'Comodato'" style="display: grid; grid-template-columns: 1fr; gap: 12px; margin-bottom: 12px;">
              <div>
                <label>{{ currentLang === 'it' ? 'Estremi Registrazione Contratto' : 'Contract Registration Details' }}</label>
                <input v-model="plotForm.contract_registration_number" type="text" :placeholder="currentLang === 'it' ? 'Es. 12345 Serie 3T del 01/01/2025' : 'e.g. 12345 Series 3T of 01/01/2025'" />
              </div>
            </div>

            <div v-if="plotForm.possession_type === 'Affitto' || plotForm.possession_type === 'Comodato'" style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
              <div>
                <label>{{ currentLang === 'it' ? 'Data Inizio Contratto' : 'Contract Start Date' }}</label>
                <input v-model="plotForm.contract_start_date" type="date" />
              </div>
              <div>
                <label>{{ currentLang === 'it' ? 'Data Fine Contratto' : 'Contract Expiry Date' }}</label>
                <input v-model="plotForm.contract_end_date" type="date" />
              </div>
            </div>
          </div>

          <div style="margin-bottom: 20px;">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 6px;">
              <label style="margin: 0;">{{ t('fieldWktGeom') }}</label>
              <button type="button" @click="openDrawModal('plot')" class="btn btn-secondary" style="padding: 4px 10px; font-size: 11px; font-weight: 600; display: inline-flex; align-items: center; gap: 4px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white; cursor: pointer; color: var(--primary);">
                🗺️ {{ t('btnDrawOnMap') }}
              </button>
            </div>
            <textarea v-model="plotForm.wkt_geom" :placeholder="t('fieldWktPlaceholder')" rows="3"></textarea>
          </div>
          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <Button type="button" variant="outline" @click="showPlotModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSavePlot') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
    <Dialog v-model:open="showCropModal">
      <DialogContent class="max-w-[460px] z-[9999]">
        <DialogHeader>
          <DialogTitle>
            {{ editingCropId ? t('modalCropEditTitle') : t('modalCropTitle') }}
          </DialogTitle>
        </DialogHeader>
        <form @submit.prevent="submitCrop()">
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldCropName') }}</label>
            <input v-model="cropForm.crop_name" type="text" required placeholder="es. Vigna Sangiovese, Pomodori San Marzano..." />
          </div>
          
          <div style="margin-bottom: 12px; position: relative;">
            <label>{{ t('fieldCropEPPO') }} ({{ currentLang === 'it' ? 'Opzionale' : 'Optional' }})</label>
            <input 
              v-model="cropForm.crop_eppo_code" 
              type="text" 
              @input="searchEppoByCode" 
              @focus="searchEppoByCode"
              @blur="closeCropEppoDropdown"
              placeholder="es. LYPES" 
              autocomplete="off" 
            />
            
            <!-- EPPO Code Dropdown Search Results -->
            <div v-if="eppoCodeSearchResults.length > 0" class="glass-panel" style="position: absolute; left: 0; right: 0; top: 100%; z-index: 100; max-height: 200px; overflow-y: auto; background: white; border: 1px solid var(--border); box-shadow: var(--shadow-md); margin-top: 4px; padding: 0;">
              <div v-for="item in eppoCodeSearchResults" :key="item.code" @click="selectEppoCropFromCodeSearch(item)" style="padding: 10px 12px; cursor: pointer; border-bottom: 1px solid var(--border-light); font-size: 13px; transition: background 0.2s; text-align: left;" onmouseover="this.style.backgroundColor='#f1f3f4'" onmouseout="this.style.backgroundColor='transparent'">
                <div style="font-weight: 600; color: var(--primary-dark);">{{ item.code }}</div>
                <div style="font-size: 11px; color: var(--text-light);">
                  {{ item.scientific_name }} {{ item.italian_name ? '(' + item.italian_name + ')' : '' }}
                </div>
              </div>
            </div>
          </div>

          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldCropArea') }}</label>
            <input v-model.number="cropForm.area_hectares" type="number" step="0.0001" required />
            <div style="font-size: 11px; color: var(--text-light); margin-top: 4px;">
              {{ currentLang === 'it' ? 'Superficie massima disponibile' : 'Max available area' }}: 
              <strong>{{ (selectedPlotForCrops ? getPlotFreeArea(selectedPlotForCrops) + (editingCropId ? cropForm.area_hectares : 0) : 0).toFixed(4) }} ha</strong>
            </div>
          </div>

          <div style="margin-bottom: 12px;">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 6px;">
              <label style="margin: 0;">{{ t('fieldWktGeom') }} ({{ currentLang === 'it' ? 'Opzionale' : 'Optional' }})</label>
              <button type="button" @click="openDrawModal('crop', selectedPlotForCrops ? selectedPlotForCrops.wkt_geom : '')" class="btn btn-secondary" style="padding: 4px 10px; font-size: 11px; font-weight: 600; display: inline-flex; align-items: center; gap: 4px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white; cursor: pointer; color: var(--primary);">
                🗺️ {{ t('btnDrawOnMap') }}
              </button>
            </div>
            <textarea v-model="cropForm.wkt_geom" :placeholder="t('fieldWktPlaceholder')" rows="2" style="width: 100%; border: 1px solid var(--border); border-radius: var(--radius-sm); background: var(--bg-input); padding: 8px; font-size: 13px; color: var(--text-dark);"></textarea>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldSowingDate') }}</label>
              <input v-model="cropForm.sowing_date" type="date" />
            </div>
            <div>
              <label>{{ t('fieldHarvestDate') }}</label>
              <input v-model="cropForm.harvest_date" type="date" />
            </div>
          </div>

          <div v-if="editingCropId" style="margin-bottom: 20px;">
            <label>{{ t('fieldCropStatus') }}</label>
            <select v-model="cropForm.status" style="width: 100%; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: var(--bg-input); color: var(--text-dark);">
              <option value="active">{{ t('statusActive') }}</option>
              <option value="harvested">{{ t('statusHarvested') }}</option>
            </select>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px; margin-top: 20px;">
            <Button type="button" variant="outline" @click="showCropModal = false">{{ t('btnCancel') }}</Button>
            <Button type="submit">{{ t('btnSave') }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
    <div v-if="showDrawModal" class="modal-overlay" role="dialog" aria-modal="true" :aria-label="t('modalDrawTitle')" @keydown.esc="closeDrawModal" style="z-index: 10001;">
      <div class="modal-content glass-panel" style="width: 750px; padding: 25px; max-width: 95%;">
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 15px; border-bottom: 1px solid var(--border); padding-bottom: 10px;">
          <h2 style="color: var(--primary-dark); margin: 0;">
            🗺️ {{ t('modalDrawTitle') }}
          </h2>
          <button type="button" @click="closeDrawModal" style="background: none; border: none; cursor: pointer; font-size: 24px; color: var(--text-light); line-height: 1;" title="Chiudi">&times;</button>
        </div>
        
        <p style="font-size: 13px; color: var(--text-light); margin-bottom: 12px; line-height: 1.4;">
          💡 {{ drawingContext === 'crop' ? t('drawCropInstruction') : t('drawInstruction') }}
        </p>

        <!-- Draw Map Container -->
        <div id="leaflet-draw-container" style="height: 450px; width: 100%; border-radius: var(--radius-sm); border: 1px solid var(--border); overflow: hidden; background: #eee;"></div>
        
        <div style="display: flex; justify-content: flex-end; gap: 12px; margin-top: 20px;">
          <button type="button" @click="closeDrawModal" class="btn-secondary">{{ t('btnCancel') }}</button>
          <button type="button" @click="applyDrawnPolygon" class="btn-primary">{{ t('btnApply') }}</button>
        </div>
      </div>
    </div>
    <div v-if="showMapModal" class="modal-overlay" role="dialog" aria-modal="true" :aria-label="activeMapPlot ? activeMapPlot.name : 'Map'" @keydown.esc="closeMapModal" style="z-index: 10000;">
      <div class="modal-content glass-panel" style="width: 700px; padding: 25px; max-width: 95%;">
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 15px; border-bottom: 1px solid var(--border); padding-bottom: 10px;">
          <h2 style="color: var(--primary-dark); margin: 0;">
            🗺️ {{ activeMapPlot ? activeMapPlot.name : '' }} - {{ currentLang === 'it' ? 'Mappa Confini' : 'Plot Boundaries Map' }}
          </h2>
          <button @click="closeMapModal" style="background: none; border: none; cursor: pointer; font-size: 24px; color: var(--text-light); line-height: 1;" title="Chiudi">&times;</button>
        </div>
        
        <!-- Map Container -->
        <div id="leaflet-map-container" style="height: 450px; width: 100%; border-radius: var(--radius-sm); border: 1px solid var(--border); overflow: hidden; background: #eee;"></div>
        
        <div style="display: flex; justify-content: space-between; align-items: center; margin-top: 15px; font-size: 13px; color: var(--text-light);">
          <span>
            📍 {{ currentLang === 'it' ? 'Visualizzazione confini calcolati su poligono WKT' : 'Plot boundaries rendered from WKT polygon' }}
          </span>
          <button @click="closeMapModal" class="btn-secondary" style="padding: 6px 16px;">
            {{ currentLang === 'it' ? 'Chiudi Mappa' : 'Close Map' }}
          </button>
        </div>
      </div>
    </div>
</template>
