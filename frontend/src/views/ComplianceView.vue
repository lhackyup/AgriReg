<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Plus, Pencil, Trash2 } from 'lucide-vue-next'

const {
  activeTab,
  addWasteDisposal,
  agronomicYears,
  computeLogNitrogenKg,
  confirmSianSync,
  currentLang,
  currentUser,
  deleteWasteDisposal,
  downloadSianOriginalPDF,
  editWasteDisposal,
  emptyPesticides,
  exportSianCSV,
  exportSianGSAA,
  exportSianPDF,
  exportZvnFertilizationsCSV,
  farms,
  filteredWasteDisposals,
  handleSianFileUpload,
  openAddFertilizationModal,
  pesticides,
  plots,
  register,
  registerDisposalForPurchase,
  selectedFarmId,
  showEmptyDisposalDropdown,
  sianHistory,
  sianIsUploading,
  sianPreviewData,
  sianSelectedPlots,
  sianSelectedTractors,
  sianUploadError,
  t,
  tractors,
  wasteDisposalSearch,
  zvnFertilizationsList,
  zvnOnlyFilter,
  zvnPlotBalances,
  zvnSummaryMetrics,
  zvnYearFilter
} = inject('agrireg')
</script>

<template>
      <div v-if="activeTab === 'waste_disposals'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">🗑️ {{ currentLang === 'it' ? 'Registro Rifiuti Speciali (FIR)' : 'Special Waste Register (FIR)' }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Registro degli smaltimenti e formulari FIR obbligatori per legge' : 'Official register of waste disposals and FIR forms' }}</p>
          </div>
          <div style="display: flex; gap: 12px; align-items: center; position: relative;">
            <!-- Dropdown per smaltimento vuoti magazzino -->
            <div v-if="emptyPesticides.length > 0" style="position: relative;">
              <button 
                @click="showEmptyDisposalDropdown = !showEmptyDisposalDropdown" 
                class="btn-accent" 
                style="display: inline-flex; align-items: center; gap: 8px; padding: 10px 16px; font-size: 14px; margin: 0;"
              >
                ♻️ {{ t('btnDisposeStock') }} ({{ emptyPesticides.length }})
              </button>
              <div 
                v-if="showEmptyDisposalDropdown" 
                class="glass-panel" 
                style="position: absolute; right: 0; top: 100%; z-index: 100; min-width: 280px; background: white; padding: 8px; margin-top: 4px; box-shadow: var(--shadow-md); border-radius: var(--radius-sm);"
              >
                <div 
                  v-for="p in emptyPesticides" 
                  :key="p.id" 
                  @click="registerDisposalForPurchase(p); showEmptyDisposalDropdown = false" 
                  style="padding: 10px; cursor: pointer; border-bottom: 1px solid var(--border); color: var(--text); font-size: 13px; text-align: left; transition: background 0.2s; border-radius: var(--radius-sm);"
                  onmouseover="this.style.background='var(--primary-light)'"
                  onmouseout="this.style.background='none'"
                >
                  <strong>{{ pesticides.find(pest => pest.registration_number === p.registration_number)?.commercial_name || 'Pesticide ' + p.registration_number }}</strong>
                  <div style="font-size: 11px; color: var(--text-light); margin-top: 2px;">
                    Reg. {{ p.registration_number }} - {{ p.purchase_date }}
                  </div>
                </div>
              </div>
            </div>
            <Button v-if="currentUser && currentUser.role !== 'read_only'" variant="outline" @click="addWasteDisposal">
              <Plus class="w-4 h-4" />
              <span>{{ currentLang === 'it' ? 'Registra Smaltimento' : 'Log Waste Disposal' }}</span>
            </Button>
          </div>
        </div>

        <!-- Search Bar -->
        <Card class="mb-6 p-5">
          <div class="flex gap-4 flex-wrap items-center">
            <div class="flex-1 min-w-[250px] relative">
              <span class="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground">🔍</span>
              <Input 
                v-model="wasteDisposalSearch" 
                type="text" 
                :placeholder="currentLang === 'it' ? 'Cerca per codice CER, descrizione, FIR...' : 'Search by EWC code, description, FIR...'" 
                class="pl-9"
              />
            </div>
          </div>
        </Card>

        <!-- Waste Disposals List -->
        <Card class="p-6">
          <Table v-if="filteredWasteDisposals.length > 0">
            <TableHeader>
              <TableRow>
                <TableHead>📅 {{ currentLang === 'it' ? 'Data Smaltimento' : 'Disposal Date' }}</TableHead>
                <TableHead>🏷️ {{ currentLang === 'it' ? 'Codice CER' : 'EWC Code' }}</TableHead>
                <TableHead>📝 {{ currentLang === 'it' ? 'Descrizione Rifiuto' : 'Waste Description' }}</TableHead>
                <TableHead>⚖️ {{ currentLang === 'it' ? 'Quantità' : 'Quantity' }}</TableHead>
                <TableHead>📄 {{ currentLang === 'it' ? 'Numero FIR' : 'FIR Number' }}</TableHead>
                <TableHead>🚚 {{ currentLang === 'it' ? 'Trasportatore' : 'Carrier' }}</TableHead>
                <TableHead>🏢 {{ currentLang === 'it' ? 'Destinatario' : 'Disposal Site' }}</TableHead>
                <TableHead>Notes</TableHead>
                <TableHead v-if="currentUser && currentUser.role !== 'read_only'" class="text-right">{{ t('colActions') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="wd in filteredWasteDisposals" :key="wd.id">
                <TableCell class="font-semibold">{{ wd.disposal_date }}</TableCell>
                <TableCell>
                  <Badge variant="secondary">{{ wd.cer_code }}</Badge>
                </TableCell>
                <TableCell>{{ wd.waste_description }}</TableCell>
                <TableCell>{{ wd.quantity }} {{ wd.unit_of_measure }}</TableCell>
                <TableCell class="font-mono font-bold">{{ wd.fir_number }}</TableCell>
                <TableCell>{{ wd.carrier_name }}</TableCell>
                <TableCell>{{ wd.disposal_site }}</TableCell>
                <TableCell class="text-xs max-w-[150px] truncate" :title="wd.notes">
                  {{ wd.notes || '-' }}
                </TableCell>
                <TableCell v-if="currentUser && currentUser.role !== 'read_only'" class="text-right">
                  <div class="flex gap-1.5 justify-end">
                    <Button variant="outline" size="icon" class="h-8 w-8" @click="editWasteDisposal(wd)" :title="t('btnEdit')">
                      <Pencil class="w-3.5 h-3.5" />
                    </Button>
                    <Button variant="outline" size="icon" class="h-8 w-8 text-destructive border-red-200 hover:bg-red-50" @click="deleteWasteDisposal(wd.id)" :title="t('btnDelete')">
                      <Trash2 class="w-3.5 h-3.5" />
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <p v-else class="text-center py-10 text-muted-foreground">
            {{ currentLang === 'it' ? 'Nessuno smaltimento registrato.' : 'No waste disposals recorded yet.' }}
          </p>
        </Card>
      </div>
      <div v-if="activeTab === 'compliance_fertilizations'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">
              🌱 {{ currentLang === 'it' ? 'Registro Concimazioni & Bilancio Azoto (ZVN)' : 'Fertilization Register & Nitrogen Balance' }}
            </h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ currentLang === 'it' ? 'Monitoraggio apporti azotati per appezzamento rispetto al limite Direttiva Nitrati (170 kg N/ha/anno da effluenti/organico in ZVN)' : 'Track nitrogen inputs per plot against the 170 kg N/ha/year organic limit in Nitrate Vulnerable Zones' }}
            </p>
          </div>
          <div style="display: flex; gap: 10px; align-items: center; flex-wrap: wrap;">
            <button v-if="zvnFertilizationsList.length > 0" @click="exportZvnFertilizationsCSV" class="btn-secondary" style="background: rgba(255,255,255,0.14); color: white; border-color: rgba(255,255,255,0.3); margin: 0;">
              📥 {{ currentLang === 'it' ? 'Esporta CSV' : 'Export CSV' }}
            </button>
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="openAddFertilizationModal" class="btn-primary" style="margin: 0;">
              + {{ currentLang === 'it' ? 'Registra Concimazione' : 'Log Fertilization' }}
            </button>
          </div>
        </div>

        <!-- KPI Cards -->
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 16px; margin-bottom: 24px;">
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Appezzamenti ZVN' : 'ZVN Plots' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: var(--primary-dark); margin-top: 4px;">{{ zvnSummaryMetrics.zvnPlotsCount }}</div>
          </div>
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Media Org. in ZVN' : 'Avg Org. in ZVN' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: #15803d; margin-top: 4px;">{{ zvnSummaryMetrics.avgZvnOrgPerHa }} <span style="font-size: 13px; font-weight: 600;">kg N/ha</span></div>
          </div>
          <div class="glass-panel" style="padding: 16px;">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'Azoto Totale' : 'Total Nitrogen' }}</div>
            <div style="font-size: 26px; font-weight: 800; color: var(--primary); margin-top: 4px;">{{ zvnSummaryMetrics.totalNitrogenKg }} <span style="font-size: 13px; font-weight: 600;">kg N</span></div>
          </div>
          <div class="glass-panel" style="padding: 16px;" :style="{ borderLeft: zvnSummaryMetrics.exceededCount > 0 ? '4px solid #DC2626' : '4px solid #16A34A' }">
            <div style="font-size: 12px; font-weight: 600; color: var(--text-light); text-transform: uppercase;">{{ currentLang === 'it' ? 'ZVN Oltre 170 kg/ha' : 'ZVN Over Limit' }}</div>
            <div style="font-size: 26px; font-weight: 800; margin-top: 4px;" :style="{ color: zvnSummaryMetrics.exceededCount > 0 ? '#DC2626' : '#16A34A' }">{{ zvnSummaryMetrics.exceededCount }}</div>
          </div>
        </div>

        <!-- Filters -->
        <div class="glass-panel" style="margin-bottom: 24px; padding: 16px; display: flex; gap: 16px; flex-wrap: wrap; align-items: center;">
          <select v-model="zvnYearFilter" style="padding: 8px 12px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; font-size: 14px;">
            <option value="all">{{ currentLang === 'it' ? 'Tutti gli anni' : 'All Years' }}</option>
            <option v-for="y in agronomicYears" :key="y" :value="y">{{ y }}</option>
          </select>
          <div style="display: flex; align-items: center; gap: 8px;">
            <input type="checkbox" id="zvnOnlyCb" v-model="zvnOnlyFilter" style="width: auto; margin: 0; cursor: pointer;" />
            <label for="zvnOnlyCb" style="margin: 0; cursor: pointer; font-weight: 600; font-size: 14px;">
              {{ currentLang === 'it' ? 'Mostra solo appezzamenti in Zona Vulnerabile ai Nitrati (ZVN)' : 'Show only Nitrate Vulnerable Zones (ZVN)' }}
            </label>
          </div>
        </div>

        <!-- Bilancio Azoto per Appezzamento -->
        <div class="glass-panel" style="margin-bottom: 24px;">
          <h3 style="margin: 0 0 14px 0; color: var(--primary-dark); font-size: 16px;">📊 {{ currentLang === 'it' ? 'Bilancio Azoto per Appezzamento' : 'Nitrogen Balance by Plot' }}</h3>
          <div tabindex="0" role="region" aria-label="Tabella dati" class="table-responsive">
            <table>
              <thead>
                <tr>
                  <th>{{ currentLang === 'it' ? 'Appezzamento' : 'Plot' }}</th>
                  <th>{{ currentLang === 'it' ? 'Superficie' : 'Area' }}</th>
                  <th>{{ currentLang === 'it' ? 'Azoto Organico' : 'Organic N' }}</th>
                  <th>{{ currentLang === 'it' ? 'Azoto Minerale' : 'Mineral N' }}</th>
                  <th>{{ currentLang === 'it' ? 'Totale Azoto' : 'Total N' }}</th>
                  <th>{{ currentLang === 'it' ? 'Stato ZVN (170 kg/ha)' : 'ZVN Status' }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="b in zvnPlotBalances" :key="b.plot_id">
                  <td>
                    <strong>{{ b.name }}</strong>
                    <span v-if="b.is_nitrate_vulnerable" class="badge badge-warning" style="margin-left: 6px; font-size: 10px;">ZVN</span>
                  </td>
                  <td>{{ b.area_hectares }} ha</td>
                  <td>
                    <strong>{{ b.orgKg.toFixed(1) }} kg</strong>
                    <div style="font-size: 12px; color: var(--text-light);">{{ b.orgPerHa.toFixed(1) }} kg/ha</div>
                  </td>
                  <td>
                    <strong>{{ b.minKg.toFixed(1) }} kg</strong>
                    <div style="font-size: 12px; color: var(--text-light);">{{ b.minPerHa.toFixed(1) }} kg/ha</div>
                  </td>
                  <td>
                    <strong>{{ b.totKg.toFixed(1) }} kg</strong>
                    <div style="font-size: 12px; color: var(--text-light);">{{ b.totPerHa.toFixed(1) }} kg/ha</div>
                  </td>
                  <td>
                    <template v-if="b.is_nitrate_vulnerable">
                      <span v-if="b.zvnStatus === 'danger'" class="badge badge-danger">🔴 {{ currentLang === 'it' ? 'Superato (>170)' : 'Over Limit' }}</span>
                      <span v-else-if="b.zvnStatus === 'warning'" class="badge badge-warning">🟡 {{ currentLang === 'it' ? 'Vicino al limite' : 'Near Limit' }}</span>
                      <span v-else class="badge badge-success">🟢 {{ currentLang === 'it' ? 'Conforme' : 'Compliant' }}</span>
                    </template>
                    <span v-else style="color: var(--text-light); font-size: 12px;">{{ currentLang === 'it' ? 'Non ZVN' : 'Non-ZVN' }}</span>
                  </td>
                </tr>
                <tr v-if="zvnPlotBalances.length === 0">
                  <td colspan="6" style="text-align: center; padding: 24px; color: var(--text-light);">
                    {{ currentLang === 'it' ? 'Nessun appezzamento ZVN o concimazione registrata.' : 'No ZVN plots or fertilizations recorded.' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Registro Cronologico Concimazioni -->
        <div class="glass-panel">
          <h3 style="margin: 0 0 14px 0; color: var(--primary-dark); font-size: 16px;">📋 {{ currentLang === 'it' ? 'Registro Cronologico Concimazioni' : 'Chronological Fertilization Log' }}</h3>
          <div tabindex="0" role="region" aria-label="Tabella dati" class="table-responsive">
            <table>
              <thead>
                <tr>
                  <th>{{ currentLang === 'it' ? 'Data' : 'Date' }}</th>
                  <th>{{ currentLang === 'it' ? 'Appezzamento' : 'Plot' }}</th>
                  <th>{{ currentLang === 'it' ? 'Tipo' : 'Type' }}</th>
                  <th>{{ currentLang === 'it' ? 'Concime / Operazione' : 'Product / Operation' }}</th>
                  <th>{{ currentLang === 'it' ? 'Quantità & % N' : 'Qty & % N' }}</th>
                  <th>{{ currentLang === 'it' ? 'Azoto Apportato' : 'Nitrogen Applied' }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="a in zvnFertilizationsList" :key="a.id">
                  <td style="white-space: nowrap;"><strong>{{ a.log_date }}</strong></td>
                  <td>
                    <span v-if="a.plot_id">
                      {{ plots.find(p => p.id === a.plot_id)?.name || '' }}
                      <span v-if="plots.find(p => p.id === a.plot_id)?.is_nitrate_vulnerable" class="badge badge-warning" style="margin-left: 4px; font-size: 10px;">ZVN</span>
                    </span>
                    <span v-else style="color: var(--text-light);">—</span>
                  </td>
                  <td>
                    <span class="badge" :class="a.fertilizer_type === 'mineral' ? 'badge-warning' : 'badge-success'">
                      {{ a.fertilizer_type === 'mineral' ? (currentLang === 'it' ? 'Minerale' : 'Mineral') : (currentLang === 'it' ? 'Organico' : 'Organic') }}
                    </span>
                  </td>
                  <td>
                    <strong>{{ a.product_or_material || a.operation_name }}</strong>
                    <div v-if="a.product_or_material" style="font-size: 12px; color: var(--text-light);">{{ a.operation_name }}</div>
                  </td>
                  <td>{{ a.quantity || 0 }} {{ a.unit || 'kg' }} <span v-if="a.nitrogen_pct">({{ a.nitrogen_pct }}% N)</span></td>
                  <td>
                    <strong v-if="computeLogNitrogenKg(a) !== null" style="color: #15803d;">{{ computeLogNitrogenKg(a).toFixed(1) }} kg N</strong>
                    <span v-else style="color: var(--text-light);">—</span>
                  </td>
                </tr>
                <tr v-if="zvnFertilizationsList.length === 0">
                  <td colspan="6" style="text-align: center; padding: 24px; color: var(--text-light);">
                    {{ currentLang === 'it' ? 'Nessuna concimazione registrata nel Diario Agronomico.' : 'No fertilizations recorded yet.' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
      <div v-if="activeTab === 'masterdata_sian'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">🏛️ {{ t('tabSian') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Importazione Fascicolo Aziendale PDF ed esportazione tracciati GSAA' : 'Import Farm Dossier PDF and export GSAA files' }}</p>
          </div>
        </div>

        <!-- Schermata di Preview dell'importazione se sianPreviewData è valorizzato -->
        <div v-if="sianPreviewData" class="glass-panel" style="margin-bottom: 30px; border-left: 5px solid var(--primary); padding: 24px;">
          <h2 style="color: var(--primary-dark); margin-bottom: 12px;">🔍 {{ currentLang === 'it' ? 'Anteprima Sincronizzazione SIAN' : 'SIAN Sync Preview' }}</h2>
          <p style="color: var(--text-light); font-size: 14px; margin-bottom: 20px;">
            {{ currentLang === 'it' ? 'Di seguito sono riportati i dati estratti dal documento. Verifica le informazioni e seleziona quali elementi importare o aggiornare.' : 'Verify the extracted data below and select the elements you want to import or update.' }}
          </p>

          <!-- Dati Anagrafici Rilevati -->
          <div style="background: rgba(46,125,50,0.05); padding: 16px; border-radius: var(--radius-sm); border: 1px solid rgba(46,125,50,0.15); margin-bottom: 24px; display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 16px;">
            <div>
              <span style="font-size: 12px; color: var(--text-light); font-weight: 600; text-transform: uppercase;">{{ currentLang === 'it' ? 'Ragione Sociale' : 'Company Name' }}</span>
              <div style="font-weight: 700; color: var(--primary-dark); margin-top: 4px;">{{ sianPreviewData.company_name || '-' }}</div>
            </div>
            <div>
              <span style="font-size: 12px; color: var(--text-light); font-weight: 600; text-transform: uppercase;">{{ currentLang === 'it' ? 'Codice Fiscale / CUAA' : 'Tax Code / CUAA' }}</span>
              <div style="font-weight: 700; color: var(--primary-dark); margin-top: 4px;">{{ sianPreviewData.tax_code || '-' }}</div>
            </div>
            <div>
              <span style="font-size: 12px; color: var(--text-light); font-weight: 600; text-transform: uppercase;">{{ currentLang === 'it' ? 'Rappresentante Legale' : 'Legal Representative' }}</span>
              <div style="font-weight: 700; color: var(--primary-dark); margin-top: 4px;">{{ sianPreviewData.legal_representative || '-' }}</div>
            </div>
            <div>
              <span style="font-size: 12px; color: var(--text-light); font-weight: 600; text-transform: uppercase;">{{ currentLang === 'it' ? 'IBAN Accredito PAC' : 'PAC IBAN' }}</span>
              <div style="font-weight: 700; color: var(--primary-dark); margin-top: 4px; font-family: monospace;">{{ sianPreviewData.pac_iban || '-' }}</div>
            </div>
          </div>

          <!-- Terreni / Particelle Rilevate -->
          <div style="margin-bottom: 24px;">
            <h3 style="color: var(--primary-dark); margin-bottom: 12px; display: flex; align-items: center; justify-content: space-between;">
              <span>🗺️ {{ currentLang === 'it' ? 'Terreni Catastali Rilevati' : 'Extracted Land Plots' }} ({{ sianPreviewData.plots.length }})</span>
              <button type="button" @click="sianSelectedPlots = sianSelectedPlots.length === sianPreviewData.plots.length ? [] : sianPreviewData.plots.map((_, i) => i)" class="btn btn-secondary" style="padding: 4px 8px; font-size: 11px; cursor: pointer;">
                {{ sianSelectedPlots.length === sianPreviewData.plots.length ? (currentLang === 'it' ? 'Deseleziona tutti' : 'Deselect all') : (currentLang === 'it' ? 'Seleziona tutti' : 'Select all') }}
              </button>
            </h3>
            
            <div v-if="sianPreviewData.plots.length > 0" class="table-container" style="max-height: 300px; overflow-y: auto; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white;">
              <table style="width: 100%; border-collapse: collapse;">
                <thead>
                  <tr style="background-color: var(--bg-light); border-bottom: 1px solid var(--border);">
                    <th style="width: 40px; text-align: center; padding: 12px;">Sel</th>
                    <th style="padding: 12px; text-align: left;">{{ currentLang === 'it' ? 'Identificativo / Mappa' : 'Plot / Map' }}</th>
                    <th style="padding: 12px; text-align: center;">Foglio</th>
                    <th style="padding: 12px; text-align: center;">Particella</th>
                    <th style="padding: 12px; text-align: right;">Superficie (ha)</th>
                    <th style="padding: 12px; text-align: left;">{{ currentLang === 'it' ? 'Titolo Conduzione' : 'Possession Type' }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(p, idx) in sianPreviewData.plots" :key="idx" style="border-bottom: 1px solid var(--border);">
                    <td style="text-align: center; padding: 12px;">
                      <input type="checkbox" :value="idx" v-model="sianSelectedPlots" style="width: auto; cursor: pointer;" />
                    </td>
                    <td style="padding: 12px; font-weight: 600;">{{ p.name }}</td>
                    <td style="padding: 12px; text-align: center; font-family: monospace;">{{ p.cadastral_sheet }}</td>
                    <td style="padding: 12px; text-align: center; font-family: monospace;">{{ p.cadastral_parcel }}</td>
                    <td style="padding: 12px; text-align: right; font-family: monospace; font-weight: 600;">{{ p.area_hectares.toFixed(4) }} ha</td>
                    <td style="padding: 12px;">
                      <select v-model="p.possession_type" style="padding: 4px 8px; font-size: 13px; border-radius: 4px; border: 1px solid var(--border); background: white;">
                        <option value="Proprietà">{{ currentLang === 'it' ? 'Proprietà' : 'Property / Owned' }}</option>
                        <option value="Affitto">{{ currentLang === 'it' ? 'Affitto' : 'Lease / Rented' }}</option>
                        <option value="Comodato">{{ currentLang === 'it' ? 'Comodato' : 'Free Loan' }}</option>
                        <option value="Usufrutto">{{ currentLang === 'it' ? 'Usufrutto' : 'Usufruct' }}</option>
                      </select>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p v-else style="text-align: center; padding: 20px; color: var(--text-light); background: #fafafa; border-radius: 4px; border: 1px dashed var(--border);">
              {{ currentLang === 'it' ? 'Nessun terreno rilevato nel PDF.' : 'No land plots detected in the PDF.' }}
            </p>
          </div>

          <!-- Macchinari UMA Rilevati -->
          <div style="margin-bottom: 30px;">
            <h3 style="color: var(--primary-dark); margin-bottom: 12px; display: flex; align-items: center; justify-content: space-between;">
              <span>🚜 {{ currentLang === 'it' ? 'Macchinari UMA Rilevati' : 'Extracted UMA Tractors' }} ({{ sianPreviewData.tractors.length }})</span>
              <button type="button" @click="sianSelectedTractors = sianSelectedTractors.length === sianPreviewData.tractors.length ? [] : sianPreviewData.tractors.map((_, i) => i)" class="btn btn-secondary" style="padding: 4px 8px; font-size: 11px; cursor: pointer;">
                {{ sianSelectedTractors.length === sianPreviewData.tractors.length ? (currentLang === 'it' ? 'Deseleziona tutti' : 'Deselect all') : (currentLang === 'it' ? 'Seleziona tutti' : 'Select all') }}
              </button>
            </h3>
            
            <div v-if="sianPreviewData.tractors.length > 0" class="table-container" style="max-height: 200px; overflow-y: auto; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white;">
              <table style="width: 100%; border-collapse: collapse;">
                <thead>
                  <tr style="background-color: var(--bg-light); border-bottom: 1px solid var(--border);">
                    <th style="width: 40px; text-align: center; padding: 12px;">Sel</th>
                    <th style="padding: 12px; text-align: left;">Marca</th>
                    <th style="padding: 12px; text-align: left;">Modello</th>
                    <th style="padding: 12px; text-align: center;">Targa</th>
                    <th style="padding: 12px; text-align: left;">Telaio / Matricola</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(t, idx) in sianPreviewData.tractors" :key="idx" style="border-bottom: 1px solid var(--border);">
                    <td style="text-align: center; padding: 12px;">
                      <input type="checkbox" :value="idx" v-model="sianSelectedTractors" style="width: auto; cursor: pointer;" />
                    </td>
                    <td style="padding: 12px; font-weight: 600;">{{ t.brand }}</td>
                    <td style="padding: 12px;">{{ t.model }}</td>
                    <td style="padding: 12px; text-align: center; font-family: monospace; font-weight: bold;">{{ t.license_plate || '-' }}</td>
                    <td style="padding: 12px; font-family: monospace;">{{ t.serial_number || '-' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p v-else style="text-align: center; padding: 20px; color: var(--text-light); background: #fafafa; border-radius: 4px; border: 1px dashed var(--border);">
              {{ currentLang === 'it' ? 'Nessun macchinario UMA rilevato nel PDF.' : 'No UMA tractors detected in the PDF.' }}
            </p>
          </div>

          <!-- Pulsanti Sincronizzazione -->
          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <button type="button" @click="sianPreviewData = null" class="btn btn-secondary" style="padding: 10px 20px; cursor: pointer;">
              {{ currentLang === 'it' ? 'Annulla' : 'Cancel' }}
            </button>
            <button type="button" @click="confirmSianSync" class="btn btn-primary" style="padding: 10px 20px; background: var(--primary); color: white; border: none; border-radius: var(--radius-sm); font-weight: bold; cursor: pointer;">
              🔄 {{ currentLang === 'it' ? 'Conferma e Sincronizza' : 'Confirm & Sync Data' }}
            </button>
          </div>
        </div>

        <!-- Stato Corrente e Caricamento File se non in Preview mode -->
        <div v-else style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 30px; margin-bottom: 30px;">
          
          <!-- Area di Caricamento PDF e Stato del Fascicolo (Sinistra) -->
          <div style="display: flex; flex-direction: column; gap: 30px;">
            
            <!-- Stato del Fascicolo Aziendale -->
            <div class="glass-panel" style="display: flex; flex-direction: column; gap: 20px; padding: 24px;">
              <h2 style="color: var(--primary-dark); margin: 0; display: flex; align-items: center; gap: 8px;">
                🏛️ {{ currentLang === 'it' ? 'Profilo Fascicolo SIAN' : 'SIAN File Profile' }}
              </h2>

              <div v-if="farms.find(f => f.id === selectedFarmId)" style="display: flex; flex-direction: column; gap: 14px;">
                <!-- Stato Sincronizzazione -->
                <div style="display: flex; align-items: center; gap: 10px;">
                  <span style="font-size: 14px; font-weight: 600; color: var(--text-light);">{{ currentLang === 'it' ? 'Stato Allineamento:' : 'Sync Status:' }}</span>
                  <span class="badge" :style="{
                    fontSize: '12px',
                    fontWeight: 'bold',
                    padding: '4px 10px',
                    borderRadius: '12px',
                    backgroundColor: farms.find(f => f.id === selectedFarmId).sian_status === 'validato' ? 'rgba(46,125,50,0.1)' : 'rgba(211,47,47,0.1)',
                    color: farms.find(f => f.id === selectedFarmId).sian_status === 'validato' ? 'var(--primary-dark)' : '#c5221f'
                  }">
                    {{ farms.find(f => f.id === selectedFarmId).sian_status === 'validato' ? (currentLang === 'it' ? 'Allineato SIAN' : 'Synced with SIAN') : (currentLang === 'it' ? 'Non Allineato' : 'Not Synced') }}
                  </span>
                </div>

                <div v-if="farms.find(f => f.id === selectedFarmId).sian_last_sync" style="font-size: 13px; color: var(--text-light);">
                  📅 {{ currentLang === 'it' ? 'Ultimo aggiornamento:' : 'Last sync date:' }} <strong>{{ farms.find(f => f.id === selectedFarmId).sian_last_sync }}</strong>
                </div>

                <!-- Dati Anagrafici Correnti della Farm -->
                <div style="border-top: 1px solid var(--border); padding-top: 14px; display: flex; flex-direction: column; gap: 10px; font-size: 14px;">
                  <div style="display: flex; justify-content: space-between;">
                    <span style="color: var(--text-light);">{{ currentLang === 'it' ? 'CUAA / CF Azienda:' : 'CUAA / Tax Code:' }}</span>
                    <strong style="color: var(--primary-dark); font-family: monospace;">{{ farms.find(f => f.id === selectedFarmId).tax_code || '-' }}</strong>
                  </div>
                  <div style="display: flex; justify-content: space-between;">
                    <span style="color: var(--text-light);">{{ currentLang === 'it' ? 'Partita IVA:' : 'VAT Number:' }}</span>
                    <strong style="color: var(--primary-dark); font-family: monospace;">{{ farms.find(f => f.id === selectedFarmId).vat_number || '-' }}</strong>
                  </div>
                  <div style="display: flex; justify-content: space-between;">
                    <span style="color: var(--text-light);">{{ currentLang === 'it' ? 'Rappresentante Legale:' : 'Legal Rep:' }}</span>
                    <strong style="color: var(--primary-dark);">{{ farms.find(f => f.id === selectedFarmId).legal_representative || '-' }}</strong>
                  </div>
                  <div style="display: flex; justify-content: space-between;">
                    <span style="color: var(--text-light);">{{ currentLang === 'it' ? 'IBAN PAC:' : 'PAC IBAN:' }}</span>
                    <strong style="color: var(--primary-dark); font-family: monospace; font-size: 13px;">{{ farms.find(f => f.id === selectedFarmId).pac_iban || '-' }}</strong>
                  </div>
                </div>

                <!-- Pulsanti Esportazione Fascicolo -->
                <div style="display: flex; flex-wrap: wrap; gap: 8px; margin-top: 14px; border-top: 1px solid var(--border); padding-top: 14px;">
                  <button type="button" @click="exportSianPDF" class="btn-secondary" style="flex: 1 1 130px; display: inline-flex; align-items: center; justify-content: center; gap: 6px; padding: 10px; font-size: 12px; font-weight: 600; cursor: pointer; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white; color: var(--primary);" :title="currentLang === 'it' ? 'Esporta Report PDF' : 'Export PDF Report'">
                    📄 PDF
                  </button>
                  <button type="button" @click="exportSianCSV" class="btn-secondary" style="flex: 1 1 130px; display: inline-flex; align-items: center; justify-content: center; gap: 6px; padding: 10px; font-size: 12px; font-weight: 600; cursor: pointer; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white; color: var(--primary);" :title="currentLang === 'it' ? 'Esporta Excel (CSV)' : 'Export Excel (CSV)'">
                    📥 Excel (CSV)
                  </button>
                  <button type="button" @click="exportSianGSAA" class="btn-secondary" style="flex: 1 1 130px; display: inline-flex; align-items: center; justify-content: center; gap: 6px; padding: 10px; font-size: 12px; font-weight: 600; cursor: pointer; border-radius: var(--radius-sm); border: 1px solid var(--border); background: white; color: var(--primary);" :title="currentLang === 'it' ? 'Esporta XML Standard GSAA per SIAN' : 'Export GSAA XML for SIAN'">
                    🏛️ GSAA XML
                  </button>
                </div>
              </div>
            </div>

            <!-- Upload Visura Fascicolo PDF -->
            <div class="glass-panel" style="display: flex; flex-direction: column; gap: 20px; padding: 24px;">
              <h2 style="color: var(--primary-dark); margin: 0;">📤 {{ currentLang === 'it' ? 'Carica Visura Fascicolo (PDF)' : 'Upload SIAN PDF' }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin: 0;">
                {{ currentLang === 'it' ? 'Seleziona o trascina il PDF della Visura del Fascicolo Aziendale o del Piano Colturale AGEA/SIAN per allineare automaticamente terreni catastali, superfici e macchinari.' : 'Upload the official AGEA/SIAN PDF file to automatically extract and synchronize land plots, surface metrics and registered tractors.' }}
              </p>

              <!-- Drag & Drop Area or Read-Only Notice -->
              <div v-if="currentUser && currentUser.role === 'read_only'" style="padding: 20px; border-radius: var(--radius-sm); background: rgba(33, 150, 243, 0.08); border: 1px solid rgba(33, 150, 243, 0.25); color: #1565c0; font-size: 13px; line-height: 1.6; text-align: center;">
                🔒 {{ t('sianReadOnlyNotice') }}
              </div>
              <div 
                v-else
                style="border: 2px dashed var(--primary); border-radius: var(--radius-sm); padding: 30px; text-align: center; background: rgba(46,125,50,0.02); cursor: pointer; position: relative; transition: all 0.3s;"
                onmouseover="this.style.background='rgba(46,125,50,0.06)'"
                onmouseout="this.style.background='rgba(46,125,50,0.02)'"
              >
                <input 
                  type="file" 
                  accept=".pdf" 
                  @change="handleSianFileUpload" 
                  style="position: absolute; top: 0; left: 0; width: 100%; height: 100%; opacity: 0; cursor: pointer;"
                  :disabled="sianIsUploading"
                />
                <div v-if="sianIsUploading">
                  <div style="font-size: 32px; animation: spin 1s linear infinite; margin-bottom: 12px; display: inline-block;">⏳</div>
                  <div style="font-weight: bold; color: var(--primary);">{{ currentLang === 'it' ? 'Elaborazione del PDF in corso...' : 'Parsing PDF text...' }}</div>
                </div>
                <div v-else>
                  <div style="font-size: 32px; margin-bottom: 12px;">📄</div>
                  <div style="font-weight: 600; color: var(--primary-dark);">{{ currentLang === 'it' ? 'Trascina qui il file PDF o fai clic per sfogliare' : 'Drag & drop PDF here or click to browse' }}</div>
                  <div style="font-size: 12px; color: var(--text-light); margin-top: 6px;">Supportati PDF nativi scaricati dal portale SIAN/AGEA</div>
                </div>
              </div>

              <div v-if="sianUploadError" style="background: #fce8e6; border: 1px solid #fad2cf; color: #c5221f; padding: 12px; border-radius: 4px; font-size: 13px;">
                ⚠️ <strong>Errore di caricamento:</strong> {{ sianUploadError }}
              </div>
            </div>

          </div>

          <!-- Storico Importazioni (Destra) -->
          <div class="glass-panel" style="display: flex; flex-direction: column; gap: 20px; padding: 24px;">
            <h2 style="color: var(--primary-dark); margin: 0; display: flex; align-items: center; gap: 8px;">
              📜 {{ currentLang === 'it' ? 'Cronologia Importazioni SIAN' : 'SIAN Import History' }}
            </h2>
            <p style="color: var(--text-light); font-size: 14px; margin: 0;">
              {{ currentLang === 'it' ? 'Storico delle visure del fascicolo aziendale caricate e allineate nel database.' : 'History of loaded SIAN files aligned with this farm database.' }}
            </p>

            <div v-if="sianHistory.length > 0" class="table-container" style="border: 1px solid var(--border); border-radius: var(--radius-sm); background: white;">
              <table style="width: 100%; border-collapse: collapse;">
                <thead>
                  <tr style="background-color: var(--bg-light); border-bottom: 1px solid var(--border);">
                    <th style="padding: 12px; text-align: left;">{{ currentLang === 'it' ? 'Data e Ora' : 'Date & Time' }}</th>
                    <th style="padding: 12px; text-align: left;">Nome File</th>
                    <th style="padding: 12px; text-align: center;">Terreni</th>
                    <th style="padding: 12px; text-align: center;">Macchine</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="imp in sianHistory" :key="imp.id" style="border-bottom: 1px solid var(--border);">
                    <td style="padding: 12px; font-size: 13px; font-weight: 600;">
                      {{ new Date(imp.created_at).toLocaleString() }}
                    </td>
                    <td style="padding: 12px; font-size: 13px; font-family: monospace; max-width: 160px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;" :title="imp.filename">
                      <span v-if="imp.pdf_file_path" @click="downloadSianOriginalPDF(imp)" style="color: var(--primary); cursor: pointer; text-decoration: underline; font-weight: 600;">
                        {{ imp.filename }}
                      </span>
                      <span v-else>
                        {{ imp.filename }}
                      </span>
                    </td>
                    <td style="padding: 12px; text-align: center; font-weight: 700; color: var(--primary-dark);">
                      +{{ imp.parsed_plots_count }}
                    </td>
                    <td style="padding: 12px; text-align: center; font-weight: 700; color: var(--primary);">
                      +{{ imp.parsed_tractors_count }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p v-else style="text-align: center; padding: 30px; color: var(--text-light); border: 1px dashed var(--border); border-radius: var(--radius-sm); background: #fafafa;">
              {{ currentLang === 'it' ? 'Nessun caricamento effettuato per questa azienda.' : 'No SIAN import history recorded for this farm.' }}
            </p>
          </div>

        </div>
      </div>
</template>
