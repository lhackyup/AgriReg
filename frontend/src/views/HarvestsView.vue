<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Plus, Pencil, Trash2, Download } from 'lucide-vue-next'

const {
  activeTab,
  computeHarvestYield,
  currentLang,
  currentUser,
  deleteHarvest,
  editHarvest,
  exportHarvestsCSV,
  filteredHarvests,
  getHarvestSafetyWarning,
  harvestCropFilter,
  harvestCrops,
  harvestSearch,
  harvestSummaryMetrics,
  harvestYearFilter,
  harvestYearlySummary,
  harvestYears,
  harvests,
  openAddHarvestModal,
  plots,
  showHarvestYearlySummary,
  t
} = inject('agrireg')
</script>

<template>
      <div v-if="activeTab === 'harvests'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">
              🧺 {{ currentLang === 'it' ? 'Registro Raccolte e Trasformazioni' : 'Harvest & Transformation Log' }}
            </h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ currentLang === 'it' ? 'Traccia le raccolte anno su anno, i prodotti trasformati (olio, vino, miele) e calcola le rese' : 'Track yearly harvests, transformed products (oil, wine, honey) and calculate yields' }}
            </p>
          </div>
          <div style="display: flex; gap: 12px; align-items: center; flex-wrap: wrap;">
            <Button v-if="filteredHarvests.length > 0" variant="outline" @click="exportHarvestsCSV">
              <Download class="w-4 h-4" />
              <span>{{ currentLang === 'it' ? 'Esporta CSV' : 'Export CSV' }}</span>
            </Button>
            <Button v-if="currentUser && currentUser.role !== 'read_only'" variant="accent" @click="openAddHarvestModal">
              <Plus class="w-4 h-4" />
              <span>{{ currentLang === 'it' ? 'Registra Raccolta' : 'Log Harvest' }}</span>
            </Button>
          </div>
        </div>

        <!-- KPI Summary Cards -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
          <Card class="p-4">
            <div class="text-xs font-semibold text-muted-foreground uppercase">{{ currentLang === 'it' ? 'Raccolte' : 'Harvests' }}</div>
            <div class="text-[26px] font-extrabold text-primary-dark mt-1">{{ harvestSummaryMetrics.count }}</div>
          </Card>
          <Card class="p-4">
            <div class="text-xs font-semibold text-muted-foreground uppercase">{{ currentLang === 'it' ? 'Totale Raccolto (kg eq.)' : 'Total Raw (kg eq.)' }}</div>
            <div class="text-[26px] font-extrabold text-primary mt-1">{{ harvestSummaryMetrics.totalRawKg }} <span class="text-sm font-semibold">kg</span></div>
          </Card>
          <Card class="p-4">
            <div class="text-xs font-semibold text-muted-foreground uppercase">{{ currentLang === 'it' ? 'Totale Trasformato (kg/lt)' : 'Total Transformed' }}</div>
            <div class="text-[26px] font-extrabold text-amber-700 mt-1">{{ harvestSummaryMetrics.totalTransKg }} <span class="text-sm font-semibold">kg/lt</span></div>
          </Card>
          <Card class="p-4">
            <div class="text-xs font-semibold text-muted-foreground uppercase">{{ currentLang === 'it' ? 'Resa Media' : 'Avg Yield' }}</div>
            <div class="text-[26px] font-extrabold text-primary-dark mt-1">{{ harvestSummaryMetrics.avgYield !== null ? harvestSummaryMetrics.avgYield + '%' : '—' }}</div>
          </Card>
        </div>

        <!-- Filters -->
        <Card class="mb-6 p-4">
          <div class="flex gap-3.5 flex-wrap items-center">
            <div class="flex-2 min-w-[220px] relative">
              <span class="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground">🔍</span>
              <Input
                v-model="harvestSearch"
                type="text"
                :placeholder="currentLang === 'it' ? 'Cerca per coltura, prodotto, frantoio/cantina, lotto...' : 'Search crop, product, location, lot...'"
                class="pl-9"
              />
            </div>
            <select v-model="harvestYearFilter" class="flex-1 min-w-[140px] h-10 px-3 border border-border rounded-[10px] bg-white text-sm">
              <option value="all">{{ currentLang === 'it' ? 'Tutte le annate' : 'All Years' }}</option>
              <option v-for="y in harvestYears" :key="y" :value="y">{{ y }}</option>
            </select>
            <select v-model="harvestCropFilter" class="flex-1 min-w-[160px] h-10 px-3 border border-border rounded-[10px] bg-white text-sm">
              <option value="all">{{ currentLang === 'it' ? 'Tutte le colture' : 'All Crops' }}</option>
              <option v-for="c in harvestCrops" :key="c" :value="c">{{ c }}</option>
            </select>
          </div>
        </Card>

        <!-- Confronto Anno su Anno -->
        <Card v-if="harvestYearlySummary.length > 0" class="mb-6 p-5">
          <div class="flex justify-between items-center cursor-pointer" @click="showHarvestYearlySummary = !showHarvestYearlySummary">
            <h3 class="m-0 text-primary-dark text-base font-bold">📊 {{ currentLang === 'it' ? 'Confronto Storico Anno su Anno' : 'Year-over-Year Comparison' }}</h3>
            <span class="text-[13px] text-primary font-semibold">{{ showHarvestYearlySummary ? (currentLang === 'it' ? 'Nascondi ▲' : 'Hide ▲') : (currentLang === 'it' ? 'Mostra ▼' : 'Show ▼') }}</span>
          </div>
          <div v-if="showHarvestYearlySummary" class="mt-3.5">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{{ currentLang === 'it' ? 'Anno' : 'Year' }}</TableHead>
                  <TableHead>{{ currentLang === 'it' ? 'Coltura' : 'Crop' }}</TableHead>
                  <TableHead>{{ currentLang === 'it' ? 'Raccolte' : 'Count' }}</TableHead>
                  <TableHead>{{ currentLang === 'it' ? 'Totale Grezzo' : 'Total Raw' }}</TableHead>
                  <TableHead>{{ currentLang === 'it' ? 'Prodotto Trasformato' : 'Transformed' }}</TableHead>
                  <TableHead>{{ currentLang === 'it' ? 'Resa Media' : 'Avg Yield' }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="g in harvestYearlySummary" :key="g.key">
                  <TableCell><strong>{{ g.year }}</strong></TableCell>
                  <TableCell>{{ g.crop_name }}</TableCell>
                  <TableCell>{{ g.count }}</TableCell>
                  <TableCell>
                    <span v-if="!g.rawMixed">{{ g.rawKgTotal.toFixed(1) }} kg ({{ (g.rawKgTotal / 100).toFixed(2) }} q.li)</span>
                    <span v-else>{{ g.rawFallbackQty.toFixed(1) }} {{ g.rawFallbackUnit }}</span>
                  </TableCell>
                  <TableCell>
                    <span v-if="g.transformed_product">
                      <strong>{{ g.transformed_product }}</strong>:
                      <span v-if="!g.transMixed && g.transKgTotal > 0">{{ g.transKgTotal.toFixed(1) }} kg/lt</span>
                      <span v-else-if="g.transFallbackQty > 0">{{ g.transFallbackQty.toFixed(1) }} {{ g.transFallbackUnit }}</span>
                    </span>
                    <span v-else class="text-muted-foreground">—</span>
                  </TableCell>
                  <TableCell>
                    <Badge v-if="!g.rawMixed && !g.transMixed && g.rawKgTotal > 0 && g.transKgTotal > 0" variant="success">
                      {{ ((g.transKgTotal / g.rawKgTotal) * 100).toFixed(1) }}%
                    </Badge>
                    <span v-else class="text-muted-foreground">—</span>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </Card>

        <!-- Harvests Table -->
        <Card class="p-6">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>{{ currentLang === 'it' ? 'Data' : 'Date' }}</TableHead>
                <TableHead>{{ currentLang === 'it' ? 'Appezzamento / Coltura' : 'Plot / Crop' }}</TableHead>
                <TableHead>{{ currentLang === 'it' ? 'Raccolto Grezzo' : 'Raw Harvest' }}</TableHead>
                <TableHead>{{ currentLang === 'it' ? 'Trasformazione' : 'Transformation' }}</TableHead>
                <TableHead>{{ currentLang === 'it' ? 'Resa' : 'Yield' }}</TableHead>
                <TableHead>{{ currentLang === 'it' ? 'Lotto & Note' : 'Lot & Notes' }}</TableHead>
                <TableHead v-if="currentUser && currentUser.role !== 'read_only'">{{ t('colActions') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="h in filteredHarvests" :key="h.id">
                <TableCell class="whitespace-nowrap">
                  <strong>{{ h.harvest_date }}</strong>
                  <div v-if="getHarvestSafetyWarning(h.plot_id, h.harvest_date)" class="mt-1">
                    <Badge variant="destructive" :title="(currentLang === 'it' ? 'Tempo di carenza fino al ' : 'Safety interval until ') + getHarvestSafetyWarning(h.plot_id, h.harvest_date)">
                      ⚠️ {{ currentLang === 'it' ? 'Carenza' : 'PHI' }}: {{ getHarvestSafetyWarning(h.plot_id, h.harvest_date) }}
                    </Badge>
                  </div>
                </TableCell>
                <TableCell>
                  <strong class="text-primary-dark">{{ h.crop_name }}</strong>
                  <div v-if="h.plot_id" class="text-xs text-muted-foreground mt-0.5">
                    📍 {{ plots.find(p => p.id === h.plot_id)?.name || '' }}
                  </div>
                </TableCell>
                <TableCell>
                  <strong>{{ h.raw_quantity }} {{ h.raw_unit }}</strong>
                </TableCell>
                <TableCell>
                  <div v-if="h.transformed_product || h.transformed_quantity">
                    <strong>{{ h.transformed_product || (currentLang === 'it' ? 'Trasformato' : 'Transformed') }}</strong>
                    <span v-if="h.transformed_quantity"> — {{ h.transformed_quantity }} {{ h.transformed_unit }}</span>
                    <div v-if="h.transformation_location" class="text-xs text-muted-foreground mt-0.5">
                      🏭 {{ h.transformation_location }}
                    </div>
                  </div>
                  <span v-else class="text-muted-foreground">—</span>
                </TableCell>
                <TableCell>
                  <Badge v-if="computeHarvestYield(h) !== null" variant="success">{{ computeHarvestYield(h) }}%</Badge>
                  <span v-else class="text-muted-foreground">—</span>
                </TableCell>
                <TableCell class="max-w-[240px]">
                  <div v-if="h.lot_number" class="text-xs font-semibold text-primary">#{{ h.lot_number }}</div>
                  <div v-if="h.notes" class="text-xs text-muted-foreground">{{ h.notes }}</div>
                  <span v-if="!h.lot_number && !h.notes" class="text-muted-foreground">—</span>
                </TableCell>
                <TableCell v-if="currentUser && currentUser.role !== 'read_only'" class="whitespace-nowrap">
                  <div class="flex gap-1.5">
                    <Button variant="outline" size="icon" class="h-8 w-8" @click="editHarvest(h)" :title="t('btnEdit')">
                      <Pencil class="w-3.5 h-3.5" />
                    </Button>
                    <Button variant="outline" size="icon" class="h-8 w-8 text-destructive border-red-200 hover:bg-red-50" @click="deleteHarvest(h.id)" :title="t('btnDelete')">
                      <Trash2 class="w-3.5 h-3.5" />
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
              <TableRow v-if="filteredHarvests.length === 0">
                <TableCell :colspan="currentUser && currentUser.role !== 'read_only' ? 7 : 6" class="text-center py-8 text-muted-foreground">
                  {{ currentLang === 'it' ? 'Nessuna raccolta registrata. Clicca "+ Registra Raccolta" per iniziare.' : 'No harvests recorded yet.' }}
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </Card>
      </div>
</template>
