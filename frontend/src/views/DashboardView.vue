<script setup>
import { inject } from 'vue'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Plus, AlertTriangle, CheckCircle2, Sprout } from 'lucide-vue-next'

const {
  activeFarm,
  activeTab,
  complianceAlerts,
  currentLang,
  handleResolveAlert,
  isOnline,
  offlineTreatments,
  operators,
  pestDonutSlices,
  pesticides,
  plots,
  productDonutSlices,
  syncOfflineTreatments,
  t,
  totalTreatmentsLastYear,
  treatments
} = inject('agrireg')
</script>

<template>
      <div v-if="activeTab === 'dashboard'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div class="relative z-10">
            <Badge variant="secondary" class="mb-2 uppercase tracking-wider">
              <Sprout class="w-3.5 h-3.5" />
              <span>{{ activeFarm ? `${activeFarm.municipality || ''} (${activeFarm.province || ''})` : t('noFarmSelected') }}</span>
            </Badge>
            <h1>{{ t('dashboardTitle') }}</h1>
            <p>
              {{ t('dashboardSubtitle') }} <strong>{{ activeFarm ? activeFarm.company_name : t('noFarmSelected') }}</strong>
            </p>
          </div>
          <div class="flex gap-2.5 flex-wrap relative z-10">
            <Button variant="accent" @click="activeTab = 'treatments'">
              <Plus class="w-4 h-4" />
              <span>{{ t('tabTreatments') }}</span>
            </Button>
            <Button variant="outline" @click="activeTab = 'masterdata_plots'">
              <span>{{ t('plotsLabel') }}</span>
            </Button>
          </div>
        </div>
        
        <div class="grid-dashboard">
          <Card class="kpi-card hover:shadow-md">
            <div>
              <h3 class="kpi-label">{{ t('totalPlots') }}</h3>
              <p class="kpi-value">{{ plots.length }}</p>
            </div>
            <div class="kpi-icon">
              <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="3 6 9 3 15 6 21 3 21 18 15 21 9 18 3 21"></polygon><line x1="9" y1="3" x2="9" y2="18"></line><line x1="15" y1="6" x2="15" y2="21"></line></svg>
            </div>
          </Card>
          <Card class="kpi-card kpi-mint hover:shadow-md">
            <div>
              <h3 class="kpi-label">{{ t('loggedTreatments') }}</h3>
              <p class="kpi-value">{{ treatments.length }}</p>
            </div>
            <div class="kpi-icon">
              <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect><line x1="16" y1="2" x2="16" y2="6"></line><line x1="8" y1="2" x2="8" y2="6"></line><line x1="3" y1="10" x2="21" y2="10"></line></svg>
            </div>
          </Card>
          <Card class="kpi-card kpi-lime hover:shadow-md">
            <div>
              <h3 class="kpi-label">{{ t('licensedOperators') }}</h3>
              <p class="kpi-value">{{ operators.length }}</p>
            </div>
            <div class="kpi-icon">
              <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
            </div>
          </Card>
        </div>

        <!-- Offline Queue Status -->
        <Card v-if="offlineTreatments.length > 0" class="p-6 mb-8 bg-amber-50 border-amber-300">
          <h3 class="text-amber-700 font-bold mb-2">{{ t('pendingSyncs') }}</h3>
          <p class="mb-3 text-sm">{{ t('pendingSyncsText', { count: offlineTreatments.length }) }}</p>
          <Button variant="accent" @click="syncOfflineTreatments" :disabled="!isOnline">
            {{ isOnline ? t('syncNow') : t('connectToSync') }}
          </Button>
        </Card>

        <!-- Compliance Alerts Calendar Widget -->
        <Card class="mb-8 p-6 border-t-4 border-t-[#16A34A]">
          <h2 class="text-primary-dark mb-2 text-lg font-bold flex items-center gap-2">
            <AlertTriangle class="w-5 h-5 text-[#16A34A]" />
            <span>{{ t('complianceAlertsTitle') }}</span>
            <Badge v-if="complianceAlerts.length > 0" variant="destructive">
              {{ complianceAlerts.length }}
            </Badge>
          </h2>
          <p class="text-muted-foreground mb-5 text-sm">{{ t('complianceAlertsSubtitle') }}</p>

          <div v-if="complianceAlerts.length > 0" class="flex flex-col gap-3 max-h-[350px] overflow-y-auto pr-2">
            <div 
              v-for="alert in complianceAlerts" 
              :key="alert.id"
              :style="{
                borderLeft: alert.severity === 'danger' ? '5px solid #ef5350' : '5px solid #ffb74d',
                backgroundColor: alert.severity === 'danger' ? 'rgba(239, 83, 80, 0.04)' : 'rgba(255, 183, 77, 0.04)'
              }"
              class="px-4 py-3 border border-border rounded-[10px] flex justify-between items-center flex-wrap gap-3 bg-white"
            >
              <div>
                <div class="flex items-center gap-2 flex-wrap mb-1">
                  <Badge :variant="alert.severity === 'danger' ? 'destructive' : 'warning'">
                    {{ alert.severity === 'danger' ? t('alertTypeExpired') : t('alertTypeWarning') }}
                  </Badge>
                  <Badge variant="outline">
                    {{
                      alert.category === 'tractor' ? t('categoryTractor') :
                      alert.category === 'operator' ? t('categoryOperator') :
                      alert.category === 'sprayer' ? t('categorySprayer') : t('categoryStock')
                    }}
                  </Badge>
                  <strong class="text-primary-dark text-sm">{{ alert.itemName }}</strong>
                </div>
                <div class="text-[13px] text-foreground">
                  {{ alert.message }}
                </div>
                <div class="text-[11px] text-muted-foreground mt-0.5">
                  {{ currentLang === 'it' ? 'Scadenza' : 'Expiry' }}: <strong>{{ alert.date }}</strong>
                </div>
              </div>
              <Button 
                variant="ghost"
                size="sm"
                @click="handleResolveAlert(alert)" 
                :class="alert.severity === 'danger' ? 'text-destructive hover:bg-red-50' : 'text-amber-700 hover:bg-amber-50'"
              >
                {{ t('actionResolve') }}
              </Button>
            </div>
          </div>
          
          <div v-else class="flex items-center gap-3 p-4 bg-[#ECFDF5] border border-[#DCFCE7] rounded-[10px]">
            <CheckCircle2 class="w-5 h-5 text-[#16A34A] shrink-0" />
            <span class="text-[#14532D] font-medium text-sm">{{ t('noComplianceAlerts') }}</span>
          </div>
        </Card>

        <!-- Section: Charts (Top Products and Top Pests in the last year) -->
        <div class="grid-equal-2">
          <!-- Card 1: Top Products -->
          <Card class="p-6">
            <h3 style="color: var(--primary-dark); margin-bottom: 24px; font-size: 16px; font-weight: 700; display: flex; align-items: center; gap: 8px;">
              📊 {{ currentLang === 'it' ? 'Fitosanitari più utilizzati' : 'Most Used Pesticides' }}
              <span style="font-size: 12px; color: var(--text-light); font-weight: 500;">({{ currentLang === 'it' ? 'Ultimo anno' : 'Last year' }})</span>
            </h3>
            
            <div v-if="productDonutSlices.length > 0" style="display: flex; align-items: center; justify-content: space-around; flex-wrap: wrap; gap: 20px;">
              <!-- Donut SVG -->
              <div style="position: relative; width: 150px; height: 150px; flex-shrink: 0;">
                <svg viewBox="0 0 100 100" style="transform: rotate(-90deg); width: 100%; height: 100%;">
                  <circle
                    v-for="slice in productDonutSlices"
                    :key="slice.name"
                    cx="50"
                    cy="50"
                    r="30"
                    fill="transparent"
                    :stroke="slice.color"
                    stroke-width="12"
                    :stroke-dasharray="slice.strokeDasharray"
                    :stroke-dashoffset="slice.strokeDashoffset"
                    style="transition: stroke-dashoffset 0.5s ease;"
                  />
                </svg>
                <div style="position: absolute; top: 50%; left: 50%; transform: translate(-50%, -50%); text-align: center; pointer-events: none;">
                  <span style="font-size: 22px; font-weight: 800; color: var(--primary-dark); display: block; line-height: 1;">{{ totalTreatmentsLastYear }}</span>
                  <span style="font-size: 9px; color: var(--text-light); font-weight: 600; text-transform: uppercase; letter-spacing: 0.5px;">{{ currentLang === 'it' ? 'Interventi' : 'Interventions' }}</span>
                </div>
              </div>
              
              <!-- Legend -->
              <div style="flex: 1; min-width: 140px; display: flex; flex-direction: column; gap: 8px;">
                <div v-for="slice in productDonutSlices" :key="slice.name" style="display: flex; align-items: center; font-size: 13px; gap: 8px;">
                  <span :style="{ backgroundColor: slice.color }" style="width: 12px; height: 12px; border-radius: 3px; display: inline-block; flex-shrink: 0;"></span>
                  <div style="text-overflow: ellipsis; overflow: hidden; white-space: nowrap; max-width: 130px; font-weight: 500;" :title="slice.name">
                    {{ slice.name }}
                  </div>
                  <span style="margin-left: auto; font-weight: 700; color: var(--primary-dark); font-size: 12px;">{{ slice.percent }}%</span>
                </div>
              </div>
            </div>
            
            <div v-else style="text-align: center; padding: 40px 20px; color: var(--text-light); font-size: 14px;">
              {{ currentLang === 'it' ? 'Nessun trattamento registrato nell\'ultimo anno.' : 'No treatments registered in the last year.' }}
            </div>
          </Card>
          
          <!-- Card 2: Top Diseases -->
          <Card class="p-6">
            <h3 style="color: var(--primary-dark); margin-bottom: 24px; font-size: 16px; font-weight: 700; display: flex; align-items: center; gap: 8px;">
              📊 {{ currentLang === 'it' ? 'Malattie più combattute' : 'Top Target Pests' }}
              <span style="font-size: 12px; color: var(--text-light); font-weight: 500;">({{ currentLang === 'it' ? 'Ultimo anno' : 'Last year' }})</span>
            </h3>
            
            <div v-if="pestDonutSlices.length > 0" style="display: flex; align-items: center; justify-content: space-around; flex-wrap: wrap; gap: 20px;">
              <!-- Donut SVG -->
              <div style="position: relative; width: 150px; height: 150px; flex-shrink: 0;">
                <svg viewBox="0 0 100 100" style="transform: rotate(-90deg); width: 100%; height: 100%;">
                  <circle
                    v-for="slice in pestDonutSlices"
                    :key="slice.name"
                    cx="50"
                    cy="50"
                    r="30"
                    fill="transparent"
                    :stroke="slice.color"
                    stroke-width="12"
                    :stroke-dasharray="slice.strokeDasharray"
                    :stroke-dashoffset="slice.strokeDashoffset"
                    style="transition: stroke-dashoffset 0.5s ease;"
                  />
                </svg>
                <div style="position: absolute; top: 50%; left: 50%; transform: translate(-50%, -50%); text-align: center; pointer-events: none;">
                  <span style="font-size: 22px; font-weight: 800; color: var(--primary-dark); display: block; line-height: 1;">{{ totalTreatmentsLastYear }}</span>
                  <span style="font-size: 9px; color: var(--text-light); font-weight: 600; text-transform: uppercase; letter-spacing: 0.5px;">{{ currentLang === 'it' ? 'Interventi' : 'Interventions' }}</span>
                </div>
              </div>
              
              <!-- Legend -->
              <div style="flex: 1; min-width: 140px; display: flex; flex-direction: column; gap: 8px;">
                <div v-for="slice in pestDonutSlices" :key="slice.name" style="display: flex; align-items: center; font-size: 13px; gap: 8px;">
                  <span :style="{ backgroundColor: slice.color }" style="width: 12px; height: 12px; border-radius: 3px; display: inline-block; flex-shrink: 0;"></span>
                  <div style="text-overflow: ellipsis; overflow: hidden; white-space: nowrap; max-width: 130px; font-weight: 500;" :title="slice.name">
                    {{ slice.name }}
                  </div>
                  <span style="margin-left: auto; font-weight: 700; color: var(--primary-dark); font-size: 12px;">{{ slice.percent }}%</span>
                </div>
              </div>
            </div>
            
            <div v-else style="text-align: center; padding: 40px 20px; color: var(--text-light); font-size: 14px;">
              {{ currentLang === 'it' ? 'Nessun trattamento registrato nell\'ultimo anno.' : 'No treatments registered in the last year.' }}
            </div>
          </Card>
        </div>

        <!-- Recent Logs -->
        <Card class="p-6">
          <h2 class="text-lg font-bold text-primary-dark mb-4">{{ t('recentActivity') }}</h2>
          <Table v-if="treatments.length > 0">
            <TableHeader>
              <TableRow>
                <TableHead>{{ t('colDate') }}</TableHead>
                <TableHead>{{ t('colPlot') }}</TableHead>
                <TableHead>{{ t('colProduct') }}</TableHead>
                <TableHead>{{ t('colTargetPest') }}</TableHead>
                <TableHead>{{ t('colSafeHarvest') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="t_item in treatments.slice(0, 5)" :key="t_item.id">
                <TableCell>{{ t_item.treatment_date }}</TableCell>
                <TableCell>{{ plots.find(p => p.id === t_item.plot_id)?.name || 'Unknown' }}</TableCell>
                <TableCell>{{ pesticides.find(p => p.registration_number === t_item.registration_number)?.commercial_name || 'Product ' + t_item.registration_number }}</TableCell>
                <TableCell>{{ t_item.target_pest }}</TableCell>
                <TableCell>
                  <Badge variant="success">{{ t_item.safe_harvest_date }}</Badge>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <p v-else class="text-center py-5 text-muted-foreground">{{ t('noTreatmentsYet') }}</p>
        </Card>
      </div>
</template>
