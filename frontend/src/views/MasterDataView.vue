<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Plus, Pencil, Trash2, Search, Sprout, MapPin } from 'lucide-vue-next'

const {
  activePlotDetail,
  activeTab,
  availableHazards,
  catalogHazardFilter,
  catalogSearch,
  catalogSortField,
  catalogSortOrder,
  catalogStatusFilter,
  currentLang,
  currentUser,
  deleteCatalogPesticide,
  deleteCrop,
  deleteEppoCode,
  deleteMaintenance,
  deleteOperator,
  deletePlot,
  deleteSprayer,
  deleteTractor,
  downloadLicense,
  editCrop,
  editMaintenance,
  editOperator,
  editPlot,
  editSprayer,
  editTractor,
  exportMaintenanceCSV,
  filteredMaintenance,
  filteredOperators,
  filteredPlots,
  filteredTractors,
  formatEppoType,
  getCardStyleForSprayer,
  getCardStyleForTractor,
  getGoogleMapsLinkForWKT,
  getMaintenanceAssetName,
  getMaintenanceTypeInfo,
  getPlotCrops,
  getPlotFreeArea,
  getPossessionLabel,
  getSprayerCalibrationStatus,
  getTractorStatus,
  isHobbyist,
  limitedCatalog,
  maintenanceAssetFilter,
  maintenanceSearch,
  maintenanceSummaryMetrics,
  maintenanceTypeFilter,
  maintenanceTypes,
  masterdataEppoResults,
  masterdataEppoSearch,
  masterdataEppoType,
  openAddCropModal,
  openAddMaintenanceModal,
  openAddOperatorModal,
  openAddPlotModal,
  openAddSprayerModal,
  openAddTractorModal,
  operatorSearch,
  operators,
  pesticides,
  plotSearch,
  plots,
  selectedPlotId,
  sprayers,
  t,
  toggleCatalogSort,
  totalPesticidesCount,
  tractorSearch,
  tractors,
  viewPlotMap
} = inject('agrireg')
</script>

<template>
      <div v-if="activeTab === 'masterdata_plots'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1>{{ t('plotsLabel') }}</h1>
            <p>{{ currentLang === 'it' ? 'Gestione terreni, particelle catastali, colture e mappe' : 'Manage plots, cadastral parcels, crops and maps' }} ({{ plots.length }})</p>
          </div>
          <Button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" variant="accent" @click="openAddPlotModal">
            <Plus class="w-4 h-4" />
            <span>{{ t('btnAdd') }}</span>
          </Button>
        </div>

        <div v-if="plots.length > 0" class="grid grid-cols-1 lg:grid-cols-[340px_1fr] gap-5 items-start">
          <!-- Left Pane: Searchable Plot List -->
          <Card class="p-4">
            <div class="relative mb-3">
              <Search class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2" />
              <Input
                v-model="plotSearch"
                type="text"
                :placeholder="t('searchPlotPlaceholder')"
                class="pl-9 pr-8"
              />
              <button
                v-if="plotSearch"
                type="button"
                @click="plotSearch = ''"
                class="absolute right-2.5 top-1/2 -translate-y-1/2 bg-transparent border-0 cursor-pointer text-muted-foreground text-xs p-1"
              >
                ✕
              </button>
            </div>

            <div v-if="filteredPlots.length > 0" class="flex flex-col gap-1.5 max-h-[620px] overflow-y-auto pr-1">
              <div
                v-for="p in filteredPlots"
                :key="p.id"
                @click="selectedPlotId = p.id"
                :class="(activePlotDetail && activePlotDetail.id === p.id) ? 'bg-[#ECFDF5] border-[#16A34A] ring-1 ring-[#16A34A]/20' : 'bg-white border-border hover:bg-[#F6F9F7]'"
                class="p-3 rounded-[10px] border cursor-pointer transition-all"
              >
                <div class="flex items-center justify-between gap-2">
                  <strong class="text-sm text-primary-dark truncate">{{ p.name }}</strong>
                  <Badge variant="secondary" class="shrink-0 tabular-nums">{{ p.area_hectares }} ha</Badge>
                </div>
                <div class="flex items-center justify-between gap-2 mt-1 text-xs text-muted-foreground">
                  <span>{{ t('sheetLabel') }} {{ p.cadastral_sheet }} · {{ t('parcelLabel') }} {{ p.cadastral_parcel }}</span>
                  <span v-if="getPlotCrops(p.id).length > 0" class="text-[#16A34A] font-semibold">
                    {{ getPlotCrops(p.id).length }} {{ currentLang === 'it' ? 'colt.' : 'crops' }}
                  </span>
                </div>
              </div>
            </div>
            <p v-else class="text-center py-6 text-sm text-muted-foreground">
              {{ currentLang === 'it' ? 'Nessun lotto corrisponde alla ricerca.' : 'No land plots match your search.' }}
            </p>
          </Card>

          <!-- Right Pane: Selected Plot Detail -->
          <Card v-if="activePlotDetail" class="p-6">
            <div class="flex items-start justify-between gap-4 pb-4 border-b border-border">
              <div>
                <div class="flex items-center gap-2.5 flex-wrap">
                  <h2 class="text-xl font-bold text-primary-dark m-0">{{ activePlotDetail.name }}</h2>
                  <Badge variant="success" class="tabular-nums">{{ activePlotDetail.area_hectares }} ha</Badge>
                </div>
                <div class="text-sm text-muted-foreground mt-1">
                  {{ t('cadastreLabel') }} {{ t('sheetLabel') }} {{ activePlotDetail.cadastral_sheet }}, {{ t('parcelLabel') }} {{ activePlotDetail.cadastral_parcel }}
                  <span v-if="activePlotDetail.gsaa_code" class="ml-3 text-primary font-medium">· {{ t('gsaaLabel') }} {{ activePlotDetail.gsaa_code }}</span>
                </div>
              </div>
              <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="flex gap-1.5 shrink-0">
                <Button variant="outline" size="icon" class="h-8 w-8" @click="editPlot(activePlotDetail)" :title="currentLang === 'it' ? 'Modifica' : 'Edit'">
                  <Pencil class="w-3.5 h-3.5" />
                </Button>
                <Button variant="outline" size="icon" class="h-8 w-8 text-destructive border-red-200 hover:bg-red-50" @click="deletePlot(activePlotDetail.id)" :title="currentLang === 'it' ? 'Elimina' : 'Delete'">
                  <Trash2 class="w-3.5 h-3.5" />
                </Button>
              </div>
            </div>

            <!-- Badges agronomici -->
            <div class="flex flex-wrap gap-2 mt-4">
              <Badge v-if="activePlotDetail.soil_type" variant="outline">{{ activePlotDetail.soil_type }}</Badge>
              <Badge v-if="activePlotDetail.irrigation_type" variant="secondary">💧 {{ activePlotDetail.irrigation_type }}</Badge>
              <Badge v-if="activePlotDetail.cultivation_regime" variant="success">🌱 {{ activePlotDetail.cultivation_regime }}</Badge>
              <Badge v-if="activePlotDetail.is_nitrate_vulnerable" variant="destructive">⚠️ ZVN</Badge>
              <Badge v-if="activePlotDetail.possession_type" variant="outline">{{ getPossessionLabel(activePlotDetail) }}</Badge>
            </div>

            <div v-if="activePlotDetail.wkt_geom" class="mt-4 flex items-center gap-3 flex-wrap">
              <Button variant="outline" size="sm" @click="viewPlotMap(activePlotDetail)">
                <MapPin class="w-3.5 h-3.5" />
                <span>{{ currentLang === 'it' ? 'Mostra Confini Mappa' : 'Show Map Boundaries' }}</span>
              </Button>
              <a :href="getGoogleMapsLinkForWKT(activePlotDetail.wkt_geom)" target="_blank" class="text-xs text-muted-foreground hover:text-primary no-underline font-medium">
                ↗️ Google Maps
              </a>
            </div>

            <!-- Sezione Coltivazioni / Sotto-lotti -->
            <div class="mt-6 pt-5 border-t border-border">
              <div class="flex justify-between items-center mb-3">
                <span class="text-sm font-bold text-primary-dark flex items-center gap-1.5">
                  <Sprout class="w-4 h-4 text-[#16A34A]" />
                  <span>{{ t('tabCrops') }}</span>
                </span>
                <Button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" variant="outline" size="sm" @click="openAddCropModal(activePlotDetail)">
                  <Plus class="w-3.5 h-3.5" />
                  <span>{{ t('btnAdd') }}</span>
                </Button>
              </div>

              <!-- Free Area Bar -->
              <div class="mb-4 p-3 rounded-[10px] bg-[#F6F9F7] border border-border">
                <div class="flex justify-between items-center text-xs text-muted-foreground mb-1.5">
                  <span>{{ t('plotsFreeArea') }}</span>
                  <strong class="text-primary-dark tabular-nums">{{ getPlotFreeArea(activePlotDetail).toFixed(4) }} / {{ activePlotDetail.area_hectares.toFixed(4) }} ha</strong>
                </div>
                <div class="w-full h-2 rounded-full bg-[#D8E4DC] overflow-hidden">
                  <div
                    class="h-full bg-[#16A34A] transition-all"
                    :style="{ width: Math.min(100, Math.max(0, ((activePlotDetail.area_hectares - getPlotFreeArea(activePlotDetail)) / (activePlotDetail.area_hectares || 1)) * 100)) + '%' }"
                  ></div>
                </div>
              </div>

              <Table v-if="getPlotCrops(activePlotDetail.id).length > 0">
                <TableHeader>
                  <TableRow>
                    <TableHead>{{ t('fieldCropName') }}</TableHead>
                    <TableHead>{{ t('colArea') }}</TableHead>
                    <TableHead>{{ currentLang === 'it' ? 'Periodo' : 'Period' }}</TableHead>
                    <TableHead>{{ t('colStatus') }}</TableHead>
                    <TableHead v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="text-right">{{ t('colActions') }}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow v-for="c in getPlotCrops(activePlotDetail.id)" :key="c.id">
                    <TableCell><strong>{{ c.crop_name }}</strong></TableCell>
                    <TableCell class="tabular-nums">{{ c.area_hectares.toFixed(4) }} ha</TableCell>
                    <TableCell class="text-xs text-muted-foreground">{{ c.sowing_date }}<span v-if="c.harvest_date"> → {{ c.harvest_date }}</span></TableCell>
                    <TableCell>
                      <Badge :variant="c.status === 'active' ? 'success' : 'outline'">
                        {{ c.status === 'active' ? t('statusActive') : t('statusHarvested') }}
                      </Badge>
                    </TableCell>
                    <TableCell v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="text-right">
                      <div class="flex gap-1 justify-end">
                        <Button variant="outline" size="icon" class="h-7 w-7" @click="editCrop(c, activePlotDetail)" title="Edit">
                          <Pencil class="w-3 h-3" />
                        </Button>
                        <Button variant="outline" size="icon" class="h-7 w-7 text-destructive border-red-200 hover:bg-red-50" @click="deleteCrop(c.id)" title="Delete">
                          <Trash2 class="w-3 h-3" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                </TableBody>
              </Table>
              <p v-else class="text-sm text-muted-foreground text-center py-6">
                {{ currentLang === 'it' ? 'Nessuna coltura registrata.' : 'No crops recorded.' }}
              </p>
            </div>
          </Card>
        </div>

        <Card v-else class="p-8 text-center text-muted-foreground">
          {{ currentLang === 'it' ? 'Nessun lotto di terreno registrato.' : 'No land plots recorded.' }}
        </Card>
      </div>
      <div v-if="activeTab === 'masterdata_operators'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">👥 {{ t('operatorsLabel') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Operatori abilitati, patentini fitosanitari e scadenze' : 'Licensed operators, certificates and expiration dates' }} ({{ operators.length }})</p>
          </div>
          <Button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" variant="accent" @click="openAddOperatorModal">+ {{ t('btnAdd') }}</Button>
        </div>

        <!-- Search Bar -->
        <div class="mb-5 flex items-center gap-2">
          <div class="relative flex-1 max-w-[400px]">
            <span class="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground text-sm">🔍</span>
            <Input 
              v-model="operatorSearch" 
              type="text" 
              :placeholder="t('searchOperatorPlaceholder')" 
              class="pl-9 pr-9"
            />
            <button 
              v-if="operatorSearch" 
              type="button" 
              @click="operatorSearch = ''" 
              style="position: absolute; right: 10px; top: 50%; transform: translateY(-50%); background: none; border: none; cursor: pointer; color: var(--text-light); font-size: 12px; padding: 4px;"
            >
              ❌
            </button>
          </div>
        </div>

        <div class="glass-panel">
          <div v-if="filteredOperators.length > 0" style="display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr)); gap: 20px;">
            <div v-for="o in filteredOperators" :key="o.id" style="padding: 20px; border: 1px solid var(--border); border-radius: var(--radius-md); background: white; display: flex; flex-direction: column; justify-content: space-between; box-shadow: var(--shadow-sm); transition: var(--transition); position: relative;">
              
              <!-- Card Header -->
              <div style="display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 12px;">
                <div>
                  <h3 style="margin: 0; font-size: 18px; color: var(--primary-dark); font-weight: 700; display: flex; align-items: center; flex-wrap: wrap; gap: 6px;">
                    {{ o.name }}
                  </h3>
                  <div style="display: flex; gap: 6px; margin-top: 6px; flex-wrap: wrap;">
                    <span :class="o.is_active ? 'badge-success' : 'badge-danger'" style="font-size: 10px; padding: 2px 6px; border-radius: 4px; font-weight: bold; text-transform: uppercase;">
                      {{ o.is_active ? t('statusActive') : t('statusInactive') }}
                    </span>
                    <span style="font-size: 10px; padding: 2px 6px; border-radius: 4px; font-weight: bold; text-transform: uppercase; background: #e2e8f0; color: #4a5568;">
                      {{ t('type' + (o.operator_type ? o.operator_type.charAt(0).toUpperCase() + o.operator_type.slice(1) : 'Dipendente')) }}
                    </span>
                  </div>
                </div>
                
                <!-- Actions buttons -->
                <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" style="display: flex; gap: 8px;">
                  <button @click="editOperator(o)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="currentLang === 'it' ? 'Modifica' : 'Edit'">✏️</button>
                  <button @click="deleteOperator(o.id)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="currentLang === 'it' ? 'Elimina' : 'Delete'">🗑️</button>
                </div>
              </div>

              <!-- Card Body / Details -->
              <div style="flex: 1; font-size: 13px; color: var(--text-dark); display: flex; flex-direction: column; gap: 8px; border-top: 1px solid var(--border); padding-top: 12px; margin-bottom: 12px;">
                <!-- Codice Fiscale -->
                <div v-if="o.fiscal_code" style="display: flex; justify-content: space-between;">
                  <span style="color: var(--text-light); font-weight: 500;">{{ t('fieldFiscalCode') }}:</span>
                  <code style="font-weight: 600; color: var(--primary-dark);">{{ o.fiscal_code }}</code>
                </div>

                <!-- Contact details -->
                <div v-if="o.phone_number || o.email" style="display: flex; flex-direction: column; gap: 4px; padding: 6px; background: #f8fafc; border-radius: 6px; margin: 4px 0;">
                  <div v-if="o.phone_number" style="display: flex; align-items: center; gap: 6px; color: #475569;">
                    <span>📞</span> <span>{{ o.phone_number }}</span>
                  </div>
                  <div v-if="o.email" style="display: flex; align-items: center; gap: 6px; color: #475569; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
                    <span>✉️</span> <a :href="'mailto:' + o.email" style="color: var(--primary); text-decoration: none;">{{ o.email }}</a>
                  </div>
                </div>

                <!-- License/Patentino -->
                <div style="display: flex; justify-content: space-between; align-items: center; margin-top: 4px;">
                  <span style="color: var(--text-light);">{{ t('licenseLabel') }}</span>
                  <code style="font-weight: bold;">{{ o.license_number }}</code>
                </div>
                
                <div style="display: flex; justify-content: space-between; align-items: center;">
                  <span style="color: var(--text-light);">{{ t('expiresLabel') }}</span>
                  <span style="font-weight: 600; padding: 2px 6px; border-radius: 4px;" :class="new Date(o.license_expiration_date) < new Date() ? 'badge-danger' : 'badge-success'">
                    {{ o.license_expiration_date }}
                  </span>
                </div>

                <div v-if="o.license_issuance_date" style="display: flex; justify-content: space-between;">
                  <span style="color: var(--text-light);">{{ t('fieldLicenseIssuance') }}:</span>
                  <span>{{ o.license_issuance_date }}</span>
                </div>

                <!-- Compliance / Training Dates -->
                <div style="border-top: 1px dashed var(--border); padding-top: 8px; margin-top: 4px; display: flex; flex-direction: column; gap: 6px;">
                  <!-- Medical Exam -->
                  <div style="display: flex; justify-content: space-between; align-items: center;">
                    <span style="font-size: 12px; color: var(--text-light);">🩺 {{ t('fieldMedicalExp') }}:</span>
                    <span v-if="o.medical_expiration_date" style="font-size: 12px; font-weight: 600; padding: 1px 4px; border-radius: 3px;" :class="new Date(o.medical_expiration_date) < new Date() ? 'badge-danger' : 'badge-success'">
                      {{ o.medical_expiration_date }}
                    </span>
                    <span v-else style="font-size: 12px; color: #94a3b8; font-style: italic;">--</span>
                  </div>

                  <!-- Safety Course -->
                  <div style="display: flex; justify-content: space-between; align-items: center;">
                    <span style="font-size: 12px; color: var(--text-light);">🛡️ {{ t('fieldSafetyCourseExp') }}:</span>
                    <span v-if="o.safety_course_expiration_date" style="font-size: 12px; font-weight: 600; padding: 1px 4px; border-radius: 3px;" :class="new Date(o.safety_course_expiration_date) < new Date() ? 'badge-danger' : 'badge-success'">
                      {{ o.safety_course_expiration_date }}
                    </span>
                    <span v-else style="font-size: 12px; color: #94a3b8; font-style: italic;">--</span>
                  </div>
                </div>
              </div>

              <!-- Card Footer (Attachments / Downloads) -->
              <div v-if="o.license_attachment_path" style="border-top: 1px solid var(--border); padding-top: 10px; display: flex; align-items: center; justify-content: flex-start;">
                <button type="button" @click="downloadLicense(o.license_attachment_path)" class="btn-secondary" style="font-size: 12px; padding: 6px 12px; display: inline-flex; align-items: center; gap: 6px; text-decoration: none; width: 100%; justify-content: center; box-sizing: border-box; border-radius: var(--radius-sm); border: 1px solid var(--border); cursor: pointer; background: white;">
                  📄 {{ currentLang === 'it' ? 'Visualizza Patentino' : 'View License Copy' }}
                </button>
              </div>

            </div>
          </div>
          <p v-else style="text-align: center; padding: 30px; color: var(--text-light); font-size: 15px;">
            {{ operators.length > 0 ? (currentLang === 'it' ? 'Nessun operatore corrisponde alla ricerca.' : 'No operators match your search.') : (currentLang === 'it' ? 'Nessun operatore abilitato registrato.' : 'No licensed operators recorded.') }}
          </p>
        </div>
      </div>
      <div v-if="activeTab === 'masterdata_sprayers'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">⚙️ {{ t('sprayersLabel') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Atomizzatori, barre irroratrici e tarature periodiche' : 'Sprayers, boom equipment and calibration certificates' }} ({{ sprayers.length }})</p>
          </div>
          <Button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" variant="accent" @click="openAddSprayerModal">+ {{ t('btnAdd') }}</Button>
        </div>

        <div class="glass-panel">
          <div v-if="sprayers.length > 0" style="display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr)); gap: 20px;">
            <div v-for="s in sprayers" :key="s.id" :style="getCardStyleForSprayer(s)" style="padding: 16px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; display: flex; justify-content: space-between; align-items: flex-start; box-shadow: var(--shadow-sm); transition: var(--transition);">
              <div style="flex: 1;">
                <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap;">
                  <strong style="font-size: 16px; color: var(--primary-dark);">{{ s.brand }} {{ s.model }}</strong>
                  <span class="badge" style="background: var(--bg-light); border: 1px solid var(--border); padding: 2px 6px; border-radius: 4px; font-size: 11px; font-weight: bold;">
                    {{ s.sprayer_type || 'N/D' }}
                  </span>
                </div>
                
                <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin-top: 10px; font-size: 13px;">
                  <div>
                    <span style="color: var(--text-light);">{{ t('colSerialNumber') }}:</span> <strong style="color: var(--text);">{{ s.serial_number || 'N/D' }}</strong>
                  </div>
                  <div>
                    <span style="color: var(--text-light);">{{ t('colTankCapacity') }}:</span> <strong style="color: var(--text);">{{ s.tank_capacity_liters ? s.tank_capacity_liters + ' L' : 'N/D' }}</strong>
                  </div>
                  <div>
                    <span style="color: var(--text-light);">{{ t('colCalibrationCertificate') }}:</span> <strong style="color: var(--text);">{{ s.calibration_certificate_num || 'N/D' }}</strong>
                  </div>
                  <div>
                    <span style="color: var(--text-light);">{{ t('avgVolumeLabel') }}</span> <strong style="color: var(--primary);">{{ s.average_water_volume }} l/ha</strong>
                  </div>
                </div>

                <hr style="border: 0; border-top: 1px solid var(--border); margin: 10px 0;" />

                <div style="font-size: 13px; display: flex; flex-direction: column; gap: 4px;">
                  <div>
                    <span style="color: var(--text-light);">{{ t('fieldLastCalibration') }}:</span> <span style="font-weight: 500;">{{ s.last_calibration_date }}</span>
                  </div>
                  <div style="display: flex; align-items: center; gap: 6px;">
                    <span style="color: var(--text-light);">{{ t('colNextCalibration') }}:</span>
                    <span style="font-weight: bold;" :style="{ color: getSprayerCalibrationStatus(s.next_calibration_date) === 'expired' ? '#c5221f' : (getSprayerCalibrationStatus(s.next_calibration_date) === 'warning' ? '#f29900' : 'inherit') }">
                      {{ s.next_calibration_date || 'N/D' }}
                    </span>
                    <span v-if="getSprayerCalibrationStatus(s.next_calibration_date) === 'expired'" style="color: #c5221f; font-size: 11px; font-weight: bold; background-color: #fce8e6; border: 1px solid #fad2cf; padding: 2px 6px; border-radius: 4px; white-space: nowrap;">
                      ⚠️ {{ currentLang === 'it' ? 'SCADUTA' : 'EXPIRED' }}
                    </span>
                    <span v-else-if="getSprayerCalibrationStatus(s.next_calibration_date) === 'warning'" style="color: #f29900; font-size: 11px; font-weight: bold; background-color: #fef7e0; border: 1px solid #fad2cf; padding: 2px 6px; border-radius: 4px; white-space: nowrap;">
                      ⚠️ {{ currentLang === 'it' ? 'IN SCADENZA' : 'DUE SOON' }}
                    </span>
                  </div>
                </div>
              </div>
              <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" style="display: flex; gap: 10px; margin-left: 12px;">
                <button @click="editSprayer(s)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="currentLang === 'it' ? 'Modifica' : 'Edit'">✏️</button>
                <button @click="deleteSprayer(s.id)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="currentLang === 'it' ? 'Elimina' : 'Delete'">🗑️</button>
              </div>
            </div>
          </div>
          <p v-else style="text-align: center; padding: 30px; color: var(--text-light); font-size: 15px;">{{ currentLang === 'it' ? 'Nessuna irroratrice registrata.' : 'No sprayers recorded.' }}</p>
        </div>
      </div>
      <div v-if="activeTab === 'masterdata_maintenance'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">
              🔧 {{ currentLang === 'it' ? 'Registro Manutenzioni Mezzi' : 'Machinery Maintenance Log' }}
            </h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ currentLang === 'it' ? 'Storico tagliandi, riparazioni, ricambi, revisioni, assicurazioni e costi per trattori e atomizzatori' : 'History of services, repairs, parts, inspections and costs' }}
            </p>
          </div>
          <div style="display: flex; gap: 12px; align-items: center; flex-wrap: wrap;">
            <button v-if="filteredMaintenance.length > 0" @click="exportMaintenanceCSV" class="btn-secondary" style="background: rgba(255,255,255,0.14); color: white; border-color: rgba(255,255,255,0.3); margin: 0;">
              📥 {{ currentLang === 'it' ? 'Esporta CSV' : 'Export CSV' }}
            </button>
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="openAddMaintenanceModal" class="btn-primary" style="margin: 0;">
              + {{ currentLang === 'it' ? 'Registra Intervento' : 'Log Maintenance' }}
            </button>
          </div>
        </div>

        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(170px, 1fr)); gap: 16px; margin-bottom: 24px;">
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Interventi' : 'Records' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: var(--primary-dark); margin-top: 4px;">{{ maintenanceSummaryMetrics.count }}</div>
          </div>
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Tagliandi' : 'Services' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: var(--primary); margin-top: 4px;">{{ maintenanceSummaryMetrics.serviceCount }}</div>
          </div>
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Spesa Totale' : 'Total Cost' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: #b45309; margin-top: 4px;">€ {{ maintenanceSummaryMetrics.totalCost }}</div>
          </div>
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Tagliandi Vicini' : 'Services Due Soon' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: #DC2626; margin-top: 4px;">{{ maintenanceSummaryMetrics.nearServiceTractors }}</div>
          </div>
        </div>

        <div class="glass-panel" style="margin-bottom: 24px; padding: 18px;">
          <div style="display: flex; gap: 12px; flex-wrap: wrap; align-items: center;">
            <div style="flex: 2; min-width: 200px; position: relative;">
              <span style="position: absolute; left: 12px; top: 50%; transform: translateY(-50%); color: var(--text-light)">🔍</span>
              <input v-model="maintenanceSearch" type="text" :placeholder="currentLang === 'it' ? 'Cerca descrizione, officina, mezzo...' : 'Search description, provider, machinery...'" style="width: 100%; padding: 10px 12px 10px 36px; border: 1px solid var(--border); border-radius: var(--radius-sm); outline: none; font-size: 14px;" />
            </div>
            <select v-model="maintenanceTypeFilter" style="flex: 1; min-width: 150px; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
              <option value="all">{{ currentLang === 'it' ? 'Tutti i tipi' : 'All Types' }}</option>
              <option v-for="mt in maintenanceTypes" :key="mt.value" :value="mt.value">{{ mt.icon }} {{ currentLang === 'it' ? mt.it : mt.en }}</option>
            </select>
            <select v-model="maintenanceAssetFilter" style="flex: 1; min-width: 160px; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
              <option value="all">{{ currentLang === 'it' ? 'Tutti i mezzi' : 'All Machinery' }}</option>
              <option v-for="tr in tractors" :key="'tr-' + tr.id" :value="'tractor:' + tr.id">🚜 {{ tr.brand }} {{ tr.model }}</option>
              <option v-if="!isHobbyist" v-for="sp in sprayers" :key="'sp-' + sp.id" :value="'sprayer:' + sp.id">💨 {{ sp.brand }} {{ sp.model }}</option>
            </select>
          </div>
        </div>

        <div class="glass-panel">
          <div tabindex="0" role="region" aria-label="Tabella dati" class="table-responsive">
            <table>
              <thead>
                <tr>
                  <th>{{ currentLang === 'it' ? 'Data' : 'Date' }}</th>
                  <th>{{ currentLang === 'it' ? 'Mezzo' : 'Machinery' }}</th>
                  <th>{{ currentLang === 'it' ? 'Tipo & Descrizione' : 'Type & Description' }}</th>
                  <th>{{ currentLang === 'it' ? 'Ore / Prossima Scad.' : 'Hours / Next Due' }}</th>
                  <th>{{ currentLang === 'it' ? 'Costo' : 'Cost' }}</th>
                  <th>{{ currentLang === 'it' ? 'Officina / Note' : 'Provider / Notes' }}</th>
                  <th v-if="currentUser && currentUser.role !== 'read_only'">{{ t('colActions') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="m in filteredMaintenance" :key="m.id">
                  <td style="white-space: nowrap;"><strong>{{ m.maintenance_date }}</strong></td>
                  <td><strong>{{ getMaintenanceAssetName(m) }}</strong></td>
                  <td>
                    <span class="badge" style="background: rgba(46,125,50,0.1); color: var(--primary-dark); margin-bottom: 4px; display: inline-block;">
                      {{ getMaintenanceTypeInfo(m.maintenance_type).icon }} {{ currentLang === 'it' ? getMaintenanceTypeInfo(m.maintenance_type).it : getMaintenanceTypeInfo(m.maintenance_type).en }}
                    </span>
                    <div style="font-weight: 600;">{{ m.description }}</div>
                  </td>
                  <td>
                    <div v-if="m.hours_at_maintenance">⏱️ {{ m.hours_at_maintenance }} h</div>
                    <div v-if="m.next_service_hours" style="font-size: 12px; color: var(--primary);">🎯 {{ currentLang === 'it' ? 'Prossimo:' : 'Next:' }} {{ m.next_service_hours }} h</div>
                    <div v-if="m.next_due_date" style="font-size: 12px; color: var(--primary);">📅 {{ m.next_due_date }}</div>
                    <span v-if="!m.hours_at_maintenance && !m.next_service_hours && !m.next_due_date" style="color: var(--text-light);">—</span>
                  </td>
                  <td>
                    <strong v-if="m.cost_eur">€ {{ Number(m.cost_eur).toFixed(2) }}</strong>
                    <span v-else style="color: var(--text-light);">—</span>
                  </td>
                  <td style="max-width: 220px;">
                    <div v-if="m.provider" style="font-size: 12px; font-weight: 600;">{{ m.provider }}</div>
                    <div v-if="m.notes" style="font-size: 12px; color: var(--text-light);">{{ m.notes }}</div>
                    <span v-if="!m.provider && !m.notes" style="color: var(--text-light);">—</span>
                  </td>
                  <td v-if="currentUser && currentUser.role !== 'read_only'" style="white-space: nowrap;">
                    <button @click="editMaintenance(m)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnEdit')">✏️</button>
                    <button @click="deleteMaintenance(m.id)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnDelete')">🗑️</button>
                  </td>
                </tr>
                <tr v-if="filteredMaintenance.length === 0">
                  <td :colspan="currentUser && currentUser.role !== 'read_only' ? 7 : 6" style="text-align: center; padding: 30px; color: var(--text-light);">
                    {{ currentLang === 'it' ? 'Nessun intervento di manutenzione registrato.' : 'No maintenance records yet.' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
      <div v-if="activeTab === 'masterdata_tractors'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">🚜 {{ t('tractorsLabel') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Parco macchine agricole, revisioni, assicurazioni e ore lavoro' : 'Farm fleet, inspections, insurance and working hours' }} ({{ tractors.length }})</p>
          </div>
          <div class="flex gap-3 items-center flex-wrap">
            <Input v-model="tractorSearch" type="text" :placeholder="currentLang === 'it' ? 'Cerca trattore...' : 'Search tractor...'" class="w-[220px] bg-white text-foreground" />
            <Button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" variant="accent" @click="openAddTractorModal">+ {{ t('btnAdd') }}</Button>
          </div>
        </div>

        <div class="glass-panel">
          <div v-if="filteredTractors.length > 0" style="display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr)); gap: 20px;">
            <div v-for="tr in filteredTractors" :key="tr.id" :style="getCardStyleForTractor(tr)" style="padding: 16px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; display: flex; justify-content: space-between; align-items: flex-start; box-shadow: var(--shadow-sm); transition: var(--transition);">
              <div style="flex: 1;">
                <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap;">
                  <strong style="font-size: 16px; color: var(--primary-dark);">{{ tr.brand }} {{ tr.model }}</strong>
                  <span class="badge" :style="{
                    backgroundColor: tr.status === 'Attivo' ? 'rgba(76, 175, 80, 0.1)' : (tr.status === 'In Manutenzione' ? 'rgba(255, 183, 77, 0.1)' : 'rgba(239, 83, 80, 0.1)'),
                    color: tr.status === 'Attivo' ? '#2e7d32' : (tr.status === 'In Manutenzione' ? '#f57c00' : '#c62828'),
                    border: '1px solid currentColor',
                    padding: '2px 6px',
                    borderRadius: '4px',
                    fontSize: '11px',
                    fontWeight: 'bold'
                  }">
                    {{ tr.status }}
                  </span>
                </div>
                
                <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin-top: 10px; font-size: 13px;">
                  <div>
                    <span style="color: var(--text-light);">{{ t('fieldTractorLicensePlate') }}:</span> <strong style="color: var(--text);">{{ tr.license_plate || '-' }}</strong>
                  </div>
                  <div>
                    <span style="color: var(--text-light);">{{ t('fieldTractorSerialNumber') }}:</span> <strong style="color: var(--text);">{{ tr.serial_number || '-' }}</strong>
                  </div>
                  <div>
                    <span style="color: var(--text-light);">{{ t('fieldTractorPowerHP') }}:</span> <strong style="color: var(--text);">{{ tr.power_hp ? tr.power_hp + ' CV' : '-' }}</strong>
                  </div>
                  <div>
                    <span style="color: var(--text-light);">{{ t('fieldTractorTractionType') }}:</span> <strong style="color: var(--text);">{{ tr.traction_type || '-' }}</strong>
                  </div>
                  <div>
                    <span style="color: var(--text-light);">{{ t('fieldTractorFuelType') }}:</span> <strong style="color: var(--text);">{{ tr.fuel_type || '-' }}</strong>
                  </div>
                  <div>
                    <span style="color: var(--text-light);">{{ t('fieldTractorUmaCode') }}:</span> <strong style="color: var(--text);">{{ tr.uma_code || '-' }}</strong>
                  </div>
                </div>

                <hr style="border: 0; border-top: 1px solid var(--border); margin: 10px 0;" />

                <div style="font-size: 13px; display: grid; grid-template-columns: 1fr; gap: 4px;">
                  <div style="display: flex; justify-content: space-between;">
                    <span style="color: var(--text-light);">{{ t('fieldTractorWorkingHours') }}:</span> <strong>{{ tr.working_hours }} ore</strong>
                  </div>
                  <div v-if="tr.last_service_hours || tr.next_service_hours" style="display: flex; justify-content: space-between; font-size: 12px; opacity: 0.85;">
                    <span style="color: var(--text-light);">Tagliando (Ultimo / Prossimo):</span> 
                    <strong>{{ tr.last_service_hours || '-' }} / {{ tr.next_service_hours || '-' }} ore</strong>
                  </div>
                  <div style="display: flex; justify-content: space-between; align-items: center; margin-top: 4px;">
                    <span style="color: var(--text-light);">{{ t('fieldTractorInsuranceDate') }}:</span>
                    <span style="font-weight: bold;" :style="{ color: getTractorStatus(tr) === 'expired_insurance' ? '#c5221f' : (getTractorStatus(tr) === 'warning_insurance' ? '#f29900' : 'inherit') }">
                      {{ tr.insurance_expiration_date || '-' }}
                    </span>
                  </div>
                  <div style="display: flex; justify-content: space-between; align-items: center;">
                    <span style="color: var(--text-light);">{{ t('fieldTractorRevisionDate') }}:</span>
                    <span style="font-weight: bold;" :style="{ color: getTractorStatus(tr) === 'expired_revision' ? '#c5221f' : (getTractorStatus(tr) === 'warning_revision' ? '#f29900' : 'inherit') }">
                      {{ tr.next_revision_date || '-' }}
                    </span>
                  </div>
                </div>
                
                <div v-if="getTractorStatus(tr).startsWith('expired_') || getTractorStatus(tr).startsWith('warning_')" style="margin-top: 10px; display: flex; flex-direction: column; gap: 4px;">
                  <span v-if="getTractorStatus(tr) === 'expired_insurance'" style="color: #c5221f; font-size: 11px; font-weight: bold; background-color: #fce8e6; border: 1px solid #fad2cf; padding: 4px; border-radius: 4px; text-align: center;">
                    ⚠️ ASSICURAZIONE SCADUTA
                  </span>
                  <span v-else-if="getTractorStatus(tr) === 'warning_insurance'" style="color: #f29900; font-size: 11px; font-weight: bold; background-color: #fef7e0; border: 1px solid #fad2cf; padding: 4px; border-radius: 4px; text-align: center;">
                    ⚠️ ASSICURAZIONE IN SCADENZA (&lt;30 gg)
                  </span>
                  <span v-if="getTractorStatus(tr) === 'expired_revision'" style="color: #c5221f; font-size: 11px; font-weight: bold; background-color: #fce8e6; border: 1px solid #fad2cf; padding: 4px; border-radius: 4px; text-align: center;">
                    ⚠️ REVISIONE SCADUTA
                  </span>
                  <span v-else-if="getTractorStatus(tr) === 'warning_revision'" style="color: #f29900; font-size: 11px; font-weight: bold; background-color: #fef7e0; border: 1px solid #fad2cf; padding: 4px; border-radius: 4px; text-align: center;">
                    ⚠️ REVISIONE IN SCADENZA (&lt;60 gg)
                  </span>
                </div>
              </div>
              <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" style="display: flex; gap: 10px; margin-left: 12px;">
                <button @click="editTractor(tr)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="currentLang === 'it' ? 'Modifica' : 'Edit'">✏️</button>
                <button @click="deleteTractor(tr.id)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="currentLang === 'it' ? 'Elimina' : 'Delete'">🗑️</button>
              </div>
            </div>
          </div>
          <p v-else style="text-align: center; padding: 30px; color: var(--text-light); font-size: 15px;">{{ currentLang === 'it' ? 'Nessun trattore registrato.' : 'No tractors recorded.' }}</p>
        </div>
      </div>
      <div v-if="activeTab === 'masterdata_catalog'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">🧪 {{ t('catalogTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ t('catalogTotal', { total: totalPesticidesCount }) }} - {{ t('catalogShowing', { count: limitedCatalog.length }) }}
            </p>
          </div>
        </div>
        <Card class="p-6">
          <div class="flex flex-wrap gap-3 mb-5">
            <Input v-model="catalogSearch" type="text" :placeholder="t('catalogSearchPlaceholder')" class="flex-2 min-w-[200px]" />
            
            <!-- Filtro Stato -->
            <select v-model="catalogStatusFilter" class="flex-1 min-w-[130px] h-10 px-3.5 border border-border rounded-[10px] bg-white text-sm font-medium">
              <option value="all">🟢 {{ currentLang === 'it' ? 'Tutti gli stati' : 'All statuses' }}</option>
              <option value="active">🟢 {{ currentLang === 'it' ? 'Attivi' : 'Active' }}</option>
              <option value="revoked">🔴 {{ currentLang === 'it' ? 'Revocati' : 'Revoked' }}</option>
            </select>
            
            <!-- Filtro Pericolo -->
            <select v-model="catalogHazardFilter" class="flex-1 min-w-[160px] h-10 px-3.5 border border-border rounded-[10px] bg-white text-sm font-medium">
              <option value="all">⚠️ {{ currentLang === 'it' ? 'Tutti i pericoli' : 'All hazards' }}</option>
              <option v-for="h in availableHazards" :key="h" :value="h">⚠️ {{ h }}</option>
            </select>
          </div>
  
          <div class="max-h-[500px] overflow-y-auto">
            <Table v-if="limitedCatalog.length > 0">
              <TableHeader>
                <TableRow>
                  <TableHead @click="toggleCatalogSort('reg_num')" class="cursor-pointer select-none">
                    {{ t('colRegNum') }}
                    <span v-if="catalogSortField === 'reg_num'" class="ml-1">{{ catalogSortOrder === 'asc' ? '▲' : '▼' }}</span>
                  </TableHead>
                  <TableHead @click="toggleCatalogSort('name')" class="cursor-pointer select-none">
                    {{ t('colProduct') }}
                    <span v-if="catalogSortField === 'name'" class="ml-1">{{ catalogSortOrder === 'asc' ? '▲' : '▼' }}</span>
                  </TableHead>
                  <TableHead>{{ t('colActiveSubstances') }}</TableHead>
                  <TableHead>{{ t('colSafetyInterval') }}</TableHead>
                  <TableHead>{{ t('colHazard') }}</TableHead>
                  <TableHead v-if="currentUser && currentUser.role === 'admin'">{{ t('colActions') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="p in limitedCatalog" :key="p.registration_number" :style="{ opacity: p.revocation_date ? 0.65 : 1 }">
                  <TableCell><strong>{{ p.registration_number }}</strong></TableCell>
                  <TableCell>
                    <strong>{{ p.commercial_name }}</strong>
                    <Badge v-if="p.revocation_date" variant="destructive" class="ml-2">
                      REVOKED ({{ p.revocation_date }})
                    </Badge>
                  </TableCell>
                  <TableCell>{{ p.active_substances }}</TableCell>
                  <TableCell>{{ p.safety_interval_days }} {{ currentLang === 'it' ? 'giorni' : 'days' }}</TableCell>
                  <TableCell>
                    <Badge v-if="p.hazard_classification" :variant="p.hazard_classification.toLowerCase().includes('danger') ? 'destructive' : 'warning'">
                      {{ p.hazard_classification }}
                    </Badge>
                    <span v-else>-</span>
                  </TableCell>
                  <TableCell v-if="currentUser && currentUser.role === 'admin'">
                    <button @click="deleteCatalogPesticide(p.registration_number)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnDelete')">🗑️</button>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
            <p v-else class="text-center py-6 text-muted-foreground">{{ currentLang === 'it' ? 'Nessun fitofarmaco corrispondente' : 'No matching pesticides found' }}</p>
          </div>
        </Card>
      </div>
      <div v-if="activeTab === 'masterdata_eppo'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">🌱 {{ t('eppoCatalogTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ t('catalogTotal', { total: masterdataEppoResults.length }) }} {{ currentLang === 'it' ? 'codici EPPO trovati' : 'EPPO codes found' }}
            </p>
          </div>
        </div>
        <Card class="p-6">
          <div class="flex flex-wrap gap-3 mb-5">
            <select v-model="masterdataEppoType" class="flex-1 min-w-[160px] h-10 px-3.5 border border-border rounded-[10px] bg-white text-sm">
              <option value="">{{ currentLang === 'it' ? 'Tutte le tipologie' : 'All types' }}</option>
              <option value="crop">{{ currentLang === 'it' ? 'Colture (🌱)' : 'Crops (🌱)' }}</option>
              <option value="pest">{{ currentLang === 'it' ? 'Avversità (🦠/🐛/🍄)' : 'Pests (🦠/🐛/🍄)' }}</option>
            </select>
            <Input v-model="masterdataEppoSearch" type="text" :placeholder="t('eppoSearchPlaceholder')" class="flex-2 min-w-[200px]" />
          </div>
  
          <div class="max-h-[450px] overflow-y-auto">
            <Table v-if="masterdataEppoResults.length > 0">
              <TableHeader>
                <TableRow>
                  <TableHead>{{ t('colEppoCode') }}</TableHead>
                  <TableHead>{{ t('colScientificName') }}</TableHead>
                  <TableHead>{{ t('colItalianName') }}</TableHead>
                  <TableHead>{{ t('colEnglishName') }}</TableHead>
                  <TableHead>{{ t('colEppoType') }}</TableHead>
                  <TableHead v-if="currentUser && currentUser.role === 'admin'">{{ t('colActions') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="ec in masterdataEppoResults" :key="ec.code">
                  <TableCell><strong class="font-mono">{{ ec.code }}</strong></TableCell>
                  <TableCell><em>{{ ec.scientific_name }}</em></TableCell>
                  <TableCell>{{ ec.italian_name || '-' }}</TableCell>
                  <TableCell>{{ ec.english_name || '-' }}</TableCell>
                  <TableCell>{{ formatEppoType(ec.eppo_type) }}</TableCell>
                  <TableCell v-if="currentUser && currentUser.role === 'admin'">
                    <button @click="deleteEppoCode(ec.code)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnDelete')">🗑️</button>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
            <p v-else class="text-center py-6 text-muted-foreground">{{ currentLang === 'it' ? 'Nessun codice EPPO corrispondente' : 'No matching EPPO codes found' }}</p>
          </div>
        </Card>
      </div>
</template>
