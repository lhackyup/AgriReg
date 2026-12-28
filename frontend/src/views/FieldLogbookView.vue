<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Plus, Pencil, Trash2, Camera, Download, FileText, Recycle } from 'lucide-vue-next'

const {
  activeTab,
  agronomicCategories,
  agronomicCategoryFilter,
  agronomicPlotFilter,
  agronomicSearch,
  agronomicSummaryMetrics,
  agronomicYearFilter,
  agronomicYears,
  barcodeMappingForm,
  barcodeMappings,
  computeLogNitrogenKg,
  currentLang,
  currentUser,
  deleteAgronomicLog,
  deleteBarcodeMapping,
  deletePurchase,
  deleteTreatment,
  downloadTreatmentsPDF,
  editAgronomicLog,
  editPurchase,
  editTreatment,
  editingPurchaseId,
  exportAgronomicLogsCSV,
  exportEndDate,
  exportRegister,
  exportStartDate,
  filteredAgronomicLogs,
  filteredPurchases,
  formatTimeStr,
  getAgronomicCategoryInfo,
  getExpirationStatus,
  getRowStyleForPurchase,
  getStatusInlineStyle,
  getTreatmentArea,
  getTreatmentCropSuffix,
  offlineTreatments,
  openAddAgronomicModal,
  operators,
  pesticideSearch,
  pesticideSearchResults,
  pesticides,
  plots,
  purchaseForm,
  purchaseModalError,
  purchaseModalSuccess,
  purchases,
  register,
  registerDisposalForPurchase,
  searchPesticides,
  selectPesticideForMapping,
  showPurchaseModal,
  showRemovedPurchases,
  showTreatmentModal,
  sprayers,
  startBarcodeScanner,
  submitBarcodeMapping,
  t,
  tractors,
  treatments,
  updatePurchaseStatus
} = inject('agrireg')
</script>

<template>
      <div v-if="activeTab === 'treatments'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">{{ t('treatmentLogTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ t('treatmentLogSubtitle') }}</p>
          </div>
          <div class="flex gap-3 flex-wrap relative z-10">
            <Button v-if="currentUser && currentUser.role !== 'read_only'" variant="accent" @click="startBarcodeScanner('treatment')">
              <Camera class="w-4 h-4" />
              <span>{{ t('btnScanBarcode') }}</span>
            </Button>
            <Button v-if="currentUser && currentUser.role !== 'read_only'" variant="outline" @click="showTreatmentModal = true">
              <Plus class="w-4 h-4" />
              <span>{{ t('btnLogTreatment') }}</span>
            </Button>
          </div>
        </div>

        <!-- Offline buffered items list -->
        <div v-if="offlineTreatments.length > 0" style="margin-bottom: 24px;">
          <h3 style="color: var(--warning); margin-bottom: 8px;">{{ t('offlineQueue') }}</h3>
          <div v-for="ot in offlineTreatments" :key="ot.id" class="alert alert-warning" style="margin-bottom: 8px; justify-content: space-between;">
            <div>
              <strong>{{ ot.treatment_date }}</strong> - Plot: {{ plots.find(p => p.id === ot.plot_id)?.name }} - Product Reg Num: {{ ot.registration_number }} - Target: {{ ot.target_pest }}
            </div>
            <Badge variant="warning">{{ t('offlineBuffer') }}</Badge>
          </div>
        </div>

        <!-- Main Register Table -->
        <Card class="p-6">
          <Table v-if="treatments.length > 0">
            <TableHeader>
              <TableRow>
                <TableHead>{{ t('colDate') }}</TableHead>
                <TableHead>{{ t('colTime') }}</TableHead>
                <TableHead>{{ t('colPlot') }}</TableHead>
                <TableHead>{{ t('colArea') }}</TableHead>
                <TableHead>{{ t('colPesticide') }}</TableHead>
                <TableHead>{{ t('colDosage') }}</TableHead>
                <TableHead>{{ t('colTotalQty') }}</TableHead>
                <TableHead>{{ t('colTargetPest') }}</TableHead>
                <TableHead>{{ t('colOperator') }}</TableHead>
                <TableHead>{{ currentLang === 'it' ? 'Macchinari' : 'Equipment' }}</TableHead>
                <TableHead>{{ t('colSafeHarvest') }}</TableHead>
                <TableHead>{{ t('colCompliance') }}</TableHead>
                <TableHead v-if="currentUser && currentUser.role !== 'read_only'">{{ t('colActions') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="t_item in treatments" :key="t_item.id">
                <TableCell><strong>{{ t_item.treatment_date }}</strong></TableCell>
                <TableCell>{{ formatTimeStr(t_item.start_time) }}</TableCell>
                <TableCell>{{ plots.find(p => p.id === t_item.plot_id)?.name }}{{ getTreatmentCropSuffix(t_item) }}</TableCell>
                <TableCell>{{ getTreatmentArea(t_item) }} ha</TableCell>
                <TableCell>
                  {{ pesticides.find(p => p.registration_number === t_item.registration_number)?.commercial_name }} 
                  <small class="block text-muted-foreground">Reg: {{ t_item.registration_number }}</small>
                </TableCell>
                <TableCell>{{ t_item.dosage_per_hectare }} kg-l/ha</TableCell>
                <TableCell>{{ t_item.total_quantity_used }} kg-l</TableCell>
                <TableCell>{{ t_item.target_pest }}</TableCell>
                <TableCell>{{ operators.find(o => o.id === t_item.operator_id)?.name }}</TableCell>
                <TableCell>
                  <div class="text-[11px] leading-tight min-w-[100px]">
                    <div v-if="t_item.sprayer_id">⚙️ {{ sprayers.find(s => s.id === t_item.sprayer_id)?.brand }} {{ sprayers.find(s => s.id === t_item.sprayer_id)?.model }}</div>
                    <div v-if="t_item.tractor_id">🚜 {{ tractors.find(tr => tr.id === t_item.tractor_id)?.brand }} {{ tractors.find(tr => tr.id === t_item.tractor_id)?.model }}</div>
                    <div v-if="!t_item.sprayer_id && !t_item.tractor_id" class="text-muted-foreground italic">--</div>
                  </div>
                </TableCell>
                <TableCell>
                  <Badge variant="success">{{ t_item.safe_harvest_date }}</Badge>
                </TableCell>
                <TableCell>
                  <div class="flex flex-col gap-1">
                    <Badge v-if="t_item.alert_late_recording" variant="warning">{{ t('recordedLate') }}</Badge>
                    <Badge v-else variant="success">{{ t('statusOk') }}</Badge>
                  </div>
                </TableCell>
                <TableCell v-if="currentUser && currentUser.role !== 'read_only'">
                  <div class="flex gap-1.5">
                    <Button variant="outline" size="icon" class="h-8 w-8" @click="editTreatment(t_item)" title="Edit">
                      <Pencil class="w-3.5 h-3.5" />
                    </Button>
                    <Button variant="outline" size="icon" class="h-8 w-8 text-destructive border-red-200 hover:bg-red-50 hover:border-red-300" @click="deleteTreatment(t_item)" title="Delete">
                      <Trash2 class="w-3.5 h-3.5" />
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <p v-else class="text-center py-10 text-muted-foreground">{{ t('noTreatmentsInDb') }}</p>
        </Card>

        <!-- Sezione Esportazione Registro con Filtro Temporale -->
        <Card class="mt-7 p-6">
          <h2 class="text-lg font-bold text-primary-dark mb-2">📊 {{ t('exportSectionTitle') }}</h2>
          <p class="text-muted-foreground text-sm mb-5 leading-relaxed">
            {{ t('exportSectionDesc') }}
          </p>
          
          <div class="flex flex-wrap items-end gap-4 sm:gap-5 bg-[#F6F9F7] p-4 rounded-[10px] border border-border overflow-hidden">
            <div class="w-full sm:flex-1 sm:min-w-[200px] min-w-0">
              <label class="block font-semibold text-[13px] text-primary-dark mb-1.5">
                📅 {{ t('labelStartDate') }}
              </label>
              <Input type="date" v-model="exportStartDate" class="w-full max-w-full min-w-0" />
            </div>
            
            <div class="w-full sm:flex-1 sm:min-w-[200px] min-w-0">
              <label class="block font-semibold text-[13px] text-primary-dark mb-1.5">
                📅 {{ t('labelEndDate') }}
              </label>
              <Input type="date" v-model="exportEndDate" class="w-full max-w-full min-w-0" />
            </div>
            
            <div class="flex flex-wrap gap-3 w-full sm:w-auto sm:ml-auto">
              <Button variant="outline" @click="exportRegister" title="Export filtered register as JSON">
                <Download class="w-4 h-4" />
                <span>{{ t('btnExportJson') }}</span>
              </Button>
              <Button variant="outline" @click="downloadTreatmentsPDF" title="Download filtered register as PDF">
                <FileText class="w-4 h-4" />
                <span>{{ t('btnExportPdf') }}</span>
              </Button>
            </div>
          </div>
        </Card>
      </div>
      <div v-if="activeTab === 'pesticides'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">{{ t('inventoryTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ t('inventorySubtitle') }}</p>
          </div>
          <div class="flex gap-3 flex-wrap">
            <Button v-if="currentUser && currentUser.role !== 'read_only'" variant="accent" @click="startBarcodeScanner('purchase')">
              <Camera class="w-4 h-4" />
              <span>{{ currentLang === 'it' ? 'Registra Acquisto con barcode' : 'Register Purchase with barcode' }}</span>
            </Button>
            <Button v-if="currentUser && currentUser.role !== 'read_only'" variant="outline" @click="editingPurchaseId = ''; showPurchaseModal = true; purchaseModalError = ''; purchaseModalSuccess = ''; purchaseForm = { purchase_date: new Date().toISOString().split('T')[0], registration_number: null, purchased_quantity: 0, invoice_number: '', expiration_date: '' }; pesticideSearch = ''">
              <Plus class="w-4 h-4" />
              <span>{{ t('btnLogPurchase') }}</span>
            </Button>
          </div>
        </div>

        <!-- Sezione Superiore: Gestione Associazioni Barcode (Nascosta per operatori in sola lettura) -->
        <div v-if="currentUser && currentUser.role !== 'read_only'" class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-7">
          <!-- Box Sinistra: Associa Barcode -->
          <Card class="p-6">
            <h2 class="text-lg font-bold text-primary-dark mb-4">{{ t('mapBarcodeManually') }}</h2>
            <form @submit.prevent="submitBarcodeMapping">
              <div class="mb-4">
                <label>{{ t('barcodeLabel') }}</label>
                <div class="flex gap-2 items-center">
                  <Input v-model="barcodeMappingForm.barcode" type="text" placeholder="e.g. 8001234567890" class="flex-1" required />
                  <Button type="button" variant="outline" @click="startBarcodeScanner('mapping')" title="Scan Barcode">
                    📷 {{ currentLang === 'it' ? 'Scansiona' : 'Scan' }}
                  </Button>
                </div>
              </div>
              <div class="mb-4 relative">
                <label>{{ t('searchProductPlaceholder') }}</label>
                <Input v-model="pesticideSearch" @input="searchPesticides(pesticideSearch)" type="text" :placeholder="t('typeBrandPlaceholder')" />
                
                <Card v-if="pesticideSearchResults.length > 0" class="absolute w-full z-10 max-h-[180px] overflow-y-auto p-2 mt-1 shadow-lg">
                  <div v-for="p in pesticideSearchResults" :key="p.registration_number" @click="selectPesticideForMapping(p)" class="p-2 cursor-pointer border-b border-border text-foreground hover:bg-accent rounded-md">
                    <strong>{{ p.commercial_name }}</strong> (Reg: {{ p.registration_number }})
                  </div>
                </Card>
              </div>
              <p v-if="barcodeMappingForm.registration_number" class="text-[13px] text-primary mb-4 font-medium">
                {{ t('selectedLabel') }} Reg. {{ barcodeMappingForm.registration_number }}
              </p>
              <Button type="submit" class="w-full">
                {{ t('btnSaveAssociation') }}
              </Button>
            </form>
          </Card>

          <!-- Box Destra: Elenco Associazioni Esistenti -->
          <Card class="p-6">
            <h2 class="text-lg font-bold text-primary-dark mb-4">{{ currentLang === 'it' ? 'Associazioni Codici a Barre esistenti' : 'Existing Barcode Associations' }}</h2>
            <div class="max-h-[250px] overflow-y-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>EAN-13</TableHead>
                    <TableHead>{{ t('colProduct') }}</TableHead>
                    <TableHead v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="text-center w-[60px]">{{ t('colActions') }}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow v-for="m in barcodeMappings" :key="m.barcode">
                    <TableCell class="font-mono font-semibold">{{ m.barcode }}</TableCell>
                    <TableCell><strong>{{ m.commercial_name }}</strong> <span class="text-muted-foreground text-xs">(Reg. {{ m.registration_number }})</span></TableCell>
                    <TableCell v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="text-center">
                      <Button type="button" variant="ghost" size="sm" @click="deleteBarcodeMapping(m)" class="text-destructive hover:bg-red-50" title="Elimina associazione">🗑️</Button>
                    </TableCell>
                  </TableRow>
                  <TableRow v-if="barcodeMappings.length === 0">
                    <TableCell colspan="3" class="text-center text-muted-foreground italic py-4">
                      {{ currentLang === 'it' ? 'Nessun codice a barre associato' : 'No barcodes mapped yet' }}
                    </TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
          </Card>
        </div>

        <!-- Sezione Scorte in Magazzino e Gestione Stato -->
        <Card class="p-6">
          <div class="flex justify-between items-center mb-4 flex-wrap gap-3">
            <h2 class="text-lg font-bold text-primary-dark m-0">{{ t('recentPurchases') }}</h2>
            <label class="inline-flex items-center gap-2 text-sm font-medium cursor-pointer text-foreground m-0">
              <input type="checkbox" v-model="showRemovedPurchases" class="w-auto m-0 cursor-pointer accent-[#16A34A]" />
              {{ currentLang === 'it' ? 'Mostra anche usciti dal magazzino' : 'Show also discharged products' }}
            </label>
          </div>
          <Table v-if="filteredPurchases.length > 0">
            <TableHeader>
              <TableRow>
                <TableHead>{{ t('colDate') }}</TableHead>
                <TableHead>{{ t('colProduct') }}</TableHead>
                <TableHead>{{ t('colTotalQty') }}</TableHead>
                <TableHead>{{ t('colInvoiceNum') }}</TableHead>
                <TableHead>{{ t('colExpiration') }}</TableHead>
                <TableHead>{{ t('colStatus') }}</TableHead>
                <TableHead v-if="currentUser && currentUser.role !== 'read_only'" class="text-right">{{ t('colActions') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="p in filteredPurchases" :key="p.id" :style="getRowStyleForPurchase(p)">
                <TableCell>{{ p.purchase_date }}</TableCell>
                <TableCell>
                  <strong>{{ pesticides.find(pest => pest.registration_number === p.registration_number)?.commercial_name || 'Pesticide ' + p.registration_number }}</strong>
                  <div class="text-xs text-muted-foreground mt-1">
                    Reg. {{ p.registration_number }} - {{ pesticides.find(pest => pest.registration_number === p.registration_number)?.active_substances }}
                  </div>
                </TableCell>
                <TableCell>{{ p.purchased_quantity }} kg-l</TableCell>
                <TableCell>{{ p.invoice_number || '—' }}</TableCell>
                <TableCell>
                  <Badge v-if="p.status === 'in_stock' && (pesticides.find(pest => pest.registration_number === p.registration_number)?.revocation_date && new Date(pesticides.find(pest => pest.registration_number === p.registration_number).revocation_date) < new Date())" variant="destructive">
                    ⚠️ {{ currentLang === 'it' ? 'REVOCATO' : 'REVOKED' }}
                  </Badge>
                  <span v-else-if="p.expiration_date" class="font-semibold">
                    {{ p.expiration_date }}
                    <span v-if="p.status === 'in_stock' && getExpirationStatus(p.expiration_date) === 'expired'" class="text-destructive text-xs ml-1">⚠️ {{ t('statusExpired') }}</span>
                    <span v-else-if="p.status === 'in_stock' && getExpirationStatus(p.expiration_date) === 'warning'" class="text-amber-600 text-xs ml-1">⚠️ {{ t('statusExpiringSoon') }}</span>
                  </span>
                  <span v-else>-</span>
                </TableCell>
                <TableCell>
                  <select 
                    v-model="p.status" 
                    @change="updatePurchaseStatus(p, p.status)"
                    :disabled="currentUser && currentUser.role === 'read_only'"
                    class="px-3 py-1.5 text-xs rounded-lg font-semibold w-auto m-0 border border-border cursor-pointer"
                    :style="getStatusInlineStyle(p.status)"
                  >
                    <option value="in_stock">🟢 {{ t('statusInStock') }}</option>
                    <option value="removed">⚪ {{ t('statusRemoved') }}</option>
                    <option value="disposed">🔵 {{ t('statusDisposed') }}</option>
                  </select>
                  <div v-if="p.status === 'removed' && p.discharge_date" class="text-xs text-muted-foreground mt-1 font-medium">
                    📅 {{ currentLang === 'it' ? 'Uscito il:' : 'Discharged:' }} {{ p.discharge_date }}
                  </div>
                </TableCell>
                <TableCell v-if="currentUser && currentUser.role !== 'read_only'" class="text-right">
                  <div class="flex gap-1.5 justify-end items-center">
                    <Button v-if="p.status === 'disposed'" variant="ghost" size="icon" class="h-8 w-8 text-[#16A34A]" @click="registerDisposalForPurchase(p)" :title="t('btnDisposeStockTooltip')">
                      <Recycle class="w-4 h-4" />
                    </Button>
                    <Button variant="outline" size="icon" class="h-8 w-8" @click="editPurchase(p)" :title="t('btnEdit')">
                      <Pencil class="w-3.5 h-3.5" />
                    </Button>
                    <Button variant="outline" size="icon" class="h-8 w-8 text-destructive border-red-200 hover:bg-red-50" @click="deletePurchase(p.id)" :title="t('btnDelete')">
                      <Trash2 class="w-3.5 h-3.5" />
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <p v-else class="text-center py-6 text-muted-foreground">
            {{ currentLang === 'it' ? 'Nessun acquisto da visualizzare.' : 'No purchases to display.' }}
          </p>
        </Card>
      </div>
      <div v-if="activeTab === 'agronomic_logs'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">
              📒 {{ currentLang === 'it' ? 'Diario Agronomico' : 'Agronomic Diary' }}
            </h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ currentLang === 'it' ? 'Concimazioni, lavorazioni del terreno, potature, irrigazioni, semine e osservazioni di campo' : 'Fertilization, tillage, pruning, irrigation, sowing and field observations' }}
            </p>
          </div>
          <div style="display: flex; gap: 12px; align-items: center; flex-wrap: wrap;">
            <button v-if="filteredAgronomicLogs.length > 0" @click="exportAgronomicLogsCSV" class="btn-secondary" style="background: rgba(255,255,255,0.14); color: white; border-color: rgba(255,255,255,0.3); margin: 0;">
              📥 {{ currentLang === 'it' ? 'Esporta CSV' : 'Export CSV' }}
            </button>
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="openAddAgronomicModal" class="btn-primary" style="margin: 0;">
              + {{ currentLang === 'it' ? 'Nuova Attività' : 'Log Activity' }}
            </button>
          </div>
        </div>

        <!-- KPI Summary Cards -->
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(170px, 1fr)); gap: 16px; margin-bottom: 24px;">
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Attività' : 'Activities' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: var(--primary-dark); margin-top: 4px;">{{ agronomicSummaryMetrics.count }}</div>
          </div>
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Ore Lavorate' : 'Working Hours' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: var(--primary); margin-top: 4px;">{{ agronomicSummaryMetrics.totalHours }} <span style="font-size: 14px; font-weight: 600;">h</span></div>
          </div>
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Azoto Distribuito' : 'Nitrogen Applied' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: #15803d; margin-top: 4px;">{{ agronomicSummaryMetrics.totalNitrogenKg }} <span style="font-size: 14px; font-weight: 600;">kg N</span></div>
          </div>
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Acqua Irrigazione' : 'Irrigation Water' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: #0369a1; margin-top: 4px;">{{ agronomicSummaryMetrics.totalWaterM3 }} <span style="font-size: 14px; font-weight: 600;">m³</span></div>
          </div>
        </div>

        <!-- Filters -->
        <div class="glass-panel" style="margin-bottom: 24px; padding: 18px;">
          <div style="display: flex; gap: 12px; flex-wrap: wrap; align-items: center;">
            <div style="flex: 2; min-width: 200px; position: relative;">
              <span style="position: absolute; left: 12px; top: 50%; transform: translateY(-50%); color: var(--text-light)">🔍</span>
              <input
                v-model="agronomicSearch"
                type="text"
                :placeholder="currentLang === 'it' ? 'Cerca operazione, concime, appezzamento, note...' : 'Search operation, material, plot, notes...'"
                style="width: 100%; padding: 10px 12px 10px 36px; border: 1px solid var(--border); border-radius: var(--radius-sm); outline: none; font-size: 14px;"
              />
            </div>
            <select v-model="agronomicCategoryFilter" style="flex: 1; min-width: 150px; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
              <option value="all">{{ currentLang === 'it' ? 'Tutte le categorie' : 'All Categories' }}</option>
              <option v-for="cat in agronomicCategories" :key="cat.value" :value="cat.value">{{ cat.icon }} {{ currentLang === 'it' ? cat.it : cat.en }}</option>
            </select>
            <select v-model="agronomicPlotFilter" style="flex: 1; min-width: 150px; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
              <option value="all">{{ currentLang === 'it' ? 'Tutti gli appezzamenti' : 'All Plots' }}</option>
              <option v-for="p in plots" :key="p.id" :value="p.id">{{ p.name }}</option>
            </select>
            <select v-model="agronomicYearFilter" style="flex: 0.8; min-width: 120px; padding: 10px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
              <option value="all">{{ currentLang === 'it' ? 'Tutti gli anni' : 'All Years' }}</option>
              <option v-for="y in agronomicYears" :key="y" :value="y">{{ y }}</option>
            </select>
          </div>
        </div>

        <!-- Agronomic Logs Table -->
        <div class="glass-panel">
          <div tabindex="0" role="region" aria-label="Tabella dati" class="table-responsive">
            <table>
              <thead>
                <tr>
                  <th>{{ currentLang === 'it' ? 'Data' : 'Date' }}</th>
                  <th>{{ currentLang === 'it' ? 'Categoria & Operazione' : 'Category & Operation' }}</th>
                  <th>{{ currentLang === 'it' ? 'Appezzamento' : 'Plot' }}</th>
                  <th>{{ currentLang === 'it' ? 'Dettagli / Quantità' : 'Details / Qty' }}</th>
                  <th>{{ currentLang === 'it' ? 'Mezzo & Ore' : 'Machinery & Hours' }}</th>
                  <th>{{ currentLang === 'it' ? 'Note' : 'Notes' }}</th>
                  <th v-if="currentUser && currentUser.role !== 'read_only'">{{ t('colActions') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="a in filteredAgronomicLogs" :key="a.id">
                  <td style="white-space: nowrap;"><strong>{{ a.log_date }}</strong></td>
                  <td>
                    <span class="badge" style="background: rgba(46, 125, 50, 0.1); color: var(--primary-dark); margin-bottom: 4px; display: inline-block;">
                      {{ getAgronomicCategoryInfo(a.category).icon }} {{ currentLang === 'it' ? getAgronomicCategoryInfo(a.category).it : getAgronomicCategoryInfo(a.category).en }}
                    </span>
                    <div style="font-weight: 600; color: var(--text);">{{ a.operation_name }}</div>
                  </td>
                  <td>
                    <span v-if="a.plot_id">
                      📍 {{ plots.find(p => p.id === a.plot_id)?.name || '' }}
                      <span v-if="plots.find(p => p.id === a.plot_id)?.is_nitrate_vulnerable" class="badge badge-warning" style="margin-left: 4px; font-size: 10px;">ZVN</span>
                    </span>
                    <span v-else style="color: var(--text-light);">—</span>
                  </td>
                  <td>
                    <div v-if="a.product_or_material"><strong>{{ a.product_or_material }}</strong></div>
                    <div v-if="a.quantity">
                      {{ a.quantity }} {{ a.unit }}
                      <span v-if="computeLogNitrogenKg(a) !== null" class="badge badge-success" style="margin-left: 4px;">
                        {{ computeLogNitrogenKg(a).toFixed(1) }} kg N
                      </span>
                    </div>
                    <span v-if="!a.product_or_material && !a.quantity" style="color: var(--text-light);">—</span>
                  </td>
                  <td>
                    <div v-if="a.tractor_id">🚜 {{ (() => { const tr = tractors.find(t => t.id === a.tractor_id); return tr ? tr.brand + ' ' + tr.model : ''; })() }}</div>
                    <div v-if="a.duration_hours" style="font-size: 12px; color: var(--text-light);">⏱️ {{ a.duration_hours }} h</div>
                    <div v-if="a.operator_id" style="font-size: 12px; color: var(--text-light);">👤 {{ operators.find(o => o.id === a.operator_id)?.name || '' }}</div>
                    <span v-if="!a.tractor_id && !a.duration_hours && !a.operator_id" style="color: var(--text-light);">—</span>
                  </td>
                  <td style="max-width: 220px; font-size: 12px; color: var(--text-light);">{{ a.notes || '—' }}</td>
                  <td v-if="currentUser && currentUser.role !== 'read_only'" style="white-space: nowrap;">
                    <button @click="editAgronomicLog(a)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnEdit')">✏️</button>
                    <button @click="deleteAgronomicLog(a.id)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnDelete')">🗑️</button>
                  </td>
                </tr>
                <tr v-if="filteredAgronomicLogs.length === 0">
                  <td :colspan="currentUser && currentUser.role !== 'read_only' ? 7 : 6" style="text-align: center; padding: 30px; color: var(--text-light);">
                    {{ currentLang === 'it' ? 'Nessuna attività registrata nel diario agronomico.' : 'No activities recorded in the agronomic diary.' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
</template>
