<script setup>
import { ref, onMounted, computed, watch, nextTick, provide, defineAsyncComponent } from 'vue'

const LandingAuthView = defineAsyncComponent(() => import('@/views/LandingAuthView.vue'))
const DashboardView = defineAsyncComponent(() => import('@/views/DashboardView.vue'))
const FieldLogbookView = defineAsyncComponent(() => import('@/views/FieldLogbookView.vue'))
const FieldTasksView = defineAsyncComponent(() => import('@/views/FieldTasksView.vue'))
const HarvestsView = defineAsyncComponent(() => import('@/views/HarvestsView.vue'))
const DeadlinesView = defineAsyncComponent(() => import('@/views/DeadlinesView.vue'))
const FinancesView = defineAsyncComponent(() => import('@/views/FinancesView.vue'))
const ComplianceView = defineAsyncComponent(() => import('@/views/ComplianceView.vue'))
const MasterDataView = defineAsyncComponent(() => import('@/views/MasterDataView.vue'))
const SettingsView = defineAsyncComponent(() => import('@/views/SettingsView.vue'))
const OnboardingView = defineAsyncComponent(() => import('@/views/OnboardingView.vue'))
const AdminGlobalModals = defineAsyncComponent(() => import('@/components/modals/AdminGlobalModals.vue'))
const MasterDataModals = defineAsyncComponent(() => import('@/components/modals/MasterDataModals.vue'))
const FieldLogbookModals = defineAsyncComponent(() => import('@/components/modals/FieldLogbookModals.vue'))
const AgronomicModal = defineAsyncComponent(() => import('@/components/modals/AgronomicModal.vue'))
const FieldTaskModal = defineAsyncComponent(() => import('@/components/modals/FieldTaskModal.vue'))
const HarvestModal = defineAsyncComponent(() => import('@/components/modals/HarvestModal.vue'))
const WasteModal = defineAsyncComponent(() => import('@/components/modals/WasteModal.vue'))
const TransactionModal = defineAsyncComponent(() => import('@/components/modals/TransactionModal.vue'))
const MaintenanceModal = defineAsyncComponent(() => import('@/components/modals/MaintenanceModal.vue'))
const SearchPaletteModal = defineAsyncComponent(() => import('@/components/modals/SearchPaletteModal.vue'))
import { useI18n } from '@/composables/useI18n'
import { useTheme } from '@/composables/useTheme'
import { useAuth } from '@/composables/useAuth'
import { useLeafletMap } from '@/composables/useLeafletMap'
import { useSian } from '@/composables/useSian'
import { useFinances } from '@/composables/useFinances'
import { useHarvests } from '@/composables/useHarvests'
import { useAgronomic } from '@/composables/useAgronomic'
import { useFieldTasks } from '@/composables/useFieldTasks'
import { useMaintenance } from '@/composables/useMaintenance'
import { useWasteDisposals } from '@/composables/useWasteDisposals'
import { useMcpAndUsers } from '@/composables/useMcpAndUsers'
import { useMobileDrawer } from '@/composables/useMobileDrawer'
import { generateTreatmentRegisterPDF } from '@/lib/pdfExport'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import {
  Plus, Pencil, Trash2, Camera, Search, LogOut, User, AlertTriangle,
  CheckCircle2, Download, FileText, Wifi, WifiOff, ArrowRight, Sprout, Recycle, MapPin, ChevronDown,
  Building2, ChevronsUpDown, Check, Bell
} from 'lucide-vue-next'
import {
  DropdownMenuRoot, DropdownMenuTrigger, DropdownMenuPortal,
  DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator
} from 'reka-ui'
import { Toaster } from 'vue-sonner'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'
import { showExportSupportModal, exportSupportMessage, notifyExportSuccess } from '@/lib/exportSupport'

// Import html5-qrcode scanner (safely imported on mount for PWA compatibility)
let Html5QrcodeScanner = null

const { currentLang, t, changeLanguage } = useI18n()
const { themeMode, setTheme } = useTheme()
const { API_URL, token, currentUser, showLandingPage, licenseValid, installFetchInterceptor } = useAuth()
installFetchInterceptor()

const isSidebarOpen = ref(false)
const {
  isMobileViewport,
  drawerRef,
  drawerScrollerRef,
  drawerSheetRef,
  hamburgerBtnRef,
  onDrawerBackdropClick,
} = useMobileDrawer({ isSidebarOpen })
const selectedPlotId = ref('')
const globalSearch = ref('')
const globalSearchInput = ref(null)
const showGlobalSearchResults = ref(false)
const isGlobalSearchFocused = ref(false)

// Active navigation tab
const activeTab = ref('dashboard')

// License & Landing Page State
const licenseKeyInput = ref('')
const licenseStatus = ref('inactive')
const licenseLastChecked = ref('')
const licenseChecking = ref(false)
const licenseError = ref('')

const loginEmail = ref('')
const loginPassword = ref('')
const registerEmail = ref('')
const registerPhone = ref('')
const registerPassword = ref('')
const registerRole = ref('owner')
const showRegisterForm = ref(false)
const authError = ref('')

// Registration & Password Change Obligations
const selfRegistrationEnabled = ref(false)
const savingSelfRegistration = ref(false)
const selfRegSuccess = ref('')
const selfRegError = ref('')

const showMustChangePasswordModal = ref(false)
const isInitialLoading = ref(true)
const mcpNewPassword = ref('')
const mcpConfirmPassword = ref('')
const mcpError = ref('')
const mcpSubmitting = ref(false)

// Master data states
const farms = ref([])
const selectedFarmId = ref('')
const operators = ref([])
const operatorSearch = ref('')
const filteredOperators = computed(() => {
  const query = operatorSearch.value.trim().toLowerCase()
  if (!query) return operators.value
  return operators.value.filter(o => {
    return (
      (o.name && o.name.toLowerCase().includes(query)) ||
      (o.license_number && o.license_number.toLowerCase().includes(query)) ||
      (o.fiscal_code && o.fiscal_code.toLowerCase().includes(query)) ||
      (o.phone_number && o.phone_number.toLowerCase().includes(query)) ||
      (o.email && o.email.toLowerCase().includes(query)) ||
      (o.operator_type && o.operator_type.toLowerCase().includes(query))
    )
  })
})
const sprayers = ref([])
const tractors = ref([])

const tractorSearch = ref('')
const filteredTractors = computed(() => {
  const query = tractorSearch.value.trim().toLowerCase()
  if (!query) return tractors.value
  return tractors.value.filter(t => {
    return (
      (t.brand && t.brand.toLowerCase().includes(query)) ||
      (t.model && t.model.toLowerCase().includes(query)) ||
      (t.license_plate && t.license_plate.toLowerCase().includes(query)) ||
      (t.serial_number && t.serial_number.toLowerCase().includes(query)) ||
      (t.uma_code && t.uma_code.toLowerCase().includes(query))
    )
  })
})
const plots = ref([])
const plotSearch = ref('')
const filteredPlots = computed(() => {
  const query = plotSearch.value.trim().toLowerCase()
  if (!query) return plots.value
  return plots.value.filter(p => {
    return (
      (p.name && p.name.toLowerCase().includes(query)) ||
      (p.gsaa_code && p.gsaa_code.toLowerCase().includes(query)) ||
      (p.municipality && p.municipality.toLowerCase().includes(query)) ||
      (p.cadastral_sheet && p.cadastral_sheet.toLowerCase().includes(query)) ||
      (p.cadastral_parcel && p.cadastral_parcel.toLowerCase().includes(query)) ||
      (p.soil_type && p.soil_type.toLowerCase().includes(query)) ||
      (p.irrigation_type && p.irrigation_type.toLowerCase().includes(query)) ||
      (p.cultivation_regime && p.cultivation_regime.toLowerCase().includes(query))
    )
  })
})
const activePlotDetail = computed(() => {
  return filteredPlots.value.find(p => p.id === selectedPlotId.value) || filteredPlots.value[0] || null
})
const pesticides = ref([])
const purchases = ref([])
const showRemovedPurchases = ref(false)
const associatedPurchaseId = ref(null)
const showEmptyDisposalDropdown = ref(false)

const emptyPesticides = computed(() => {
  return purchases.value.filter(p => p.status === 'disposed')
})
const filteredPurchases = computed(() => {
  return purchases.value.filter(p => {
    if (showRemovedPurchases.value) {
      return true
    }
    return p.status !== 'removed'
  })
})
const treatments = ref([])

const complianceAlerts = computed(() => {
  const list = [];
  const today = new Date();
  today.setHours(0,0,0,0);

  // 1. Tractors
  const trList = tractors.value || [];
  trList.forEach(t => {
    // Insurance
    if (t.insurance_expiration_date) {
      const exp = new Date(t.insurance_expiration_date);
      exp.setHours(0,0,0,0);
      const diffTime = exp - today;
      const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
      if (diffDays <= 0) {
        list.push({
          id: `tractor-ins-${t.id}`,
          severity: 'danger',
          category: 'tractor',
          itemName: `${t.brand} ${t.model}`,
          message: currentLang.value === 'it' ? 'Assicurazione scaduta' : 'Insurance expired',
          date: t.insurance_expiration_date,
          action: () => editTractor(t)
        });
      } else if (diffDays <= 30) {
        list.push({
          id: `tractor-ins-${t.id}`,
          severity: 'warning',
          category: 'tractor',
          itemName: `${t.brand} ${t.model}`,
          message: currentLang.value === 'it' ? `Assicurazione in scadenza (${diffDays} gg)` : `Insurance expiring soon (${diffDays} days)`,
          date: t.insurance_expiration_date,
          action: () => editTractor(t)
        });
      }
    }

    // Revision
    if (t.next_revision_date) {
      const exp = new Date(t.next_revision_date);
      exp.setHours(0,0,0,0);
      const diffTime = exp - today;
      const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
      if (diffDays <= 0) {
        list.push({
          id: `tractor-rev-${t.id}`,
          severity: 'danger',
          category: 'tractor',
          itemName: `${t.brand} ${t.model}`,
          message: currentLang.value === 'it' ? 'Revisione scaduta' : 'Revision expired',
          date: t.next_revision_date,
          action: () => editTractor(t)
        });
      } else if (diffDays <= 60) {
        list.push({
          id: `tractor-rev-${t.id}`,
          severity: 'warning',
          category: 'tractor',
          itemName: `${t.brand} ${t.model}`,
          message: currentLang.value === 'it' ? `Revisione in scadenza (${diffDays} gg)` : `Revision expiring soon (${diffDays} days)`,
          date: t.next_revision_date,
          action: () => editTractor(t)
        });
      }
    }

    // Service Hours
    if (t.next_service_hours && Number(t.next_service_hours) > 0) {
      const remHours = Number(t.next_service_hours) - Number(t.working_hours || 0);
      if (remHours <= 0) {
        list.push({
          id: `tractor-srv-${t.id}`,
          severity: 'danger',
          category: 'tractor',
          itemName: `${t.brand} ${t.model}`,
          message: currentLang.value === 'it' ? `Tagliando ore superato (${t.working_hours || 0}/${t.next_service_hours} h)` : `Service hours exceeded (${t.working_hours || 0}/${t.next_service_hours} h)`,
          date: `${t.working_hours || 0} h`,
          action: () => openQuickMaintenanceForDeadline('tractor', t.id, 'service')
        });
      } else if (remHours <= 25) {
        list.push({
          id: `tractor-srv-${t.id}`,
          severity: 'warning',
          category: 'tractor',
          itemName: `${t.brand} ${t.model}`,
          message: currentLang.value === 'it' ? `Tagliando tra ${remHours.toFixed(1)} ore` : `Service due in ${remHours.toFixed(1)} h`,
          date: `${t.next_service_hours} h`,
          action: () => openQuickMaintenanceForDeadline('tractor', t.id, 'service')
        });
      }
    }
  });

  // 2. Operators
  const opList = operators.value || [];
  opList.forEach(o => {
    // License
    if (o.license_expiration_date) {
      const exp = new Date(o.license_expiration_date);
      exp.setHours(0,0,0,0);
      const diffTime = exp - today;
      const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
      if (diffDays <= 0) {
        list.push({
          id: `operator-lic-${o.id}`,
          severity: 'danger',
          category: 'operator',
          itemName: o.name,
          message: currentLang.value === 'it' ? 'Patentino scaduto' : 'License expired',
          date: o.license_expiration_date,
          action: () => editOperator(o)
        });
      } else if (diffDays <= 60) {
        list.push({
          id: `operator-lic-${o.id}`,
          severity: 'warning',
          category: 'operator',
          itemName: o.name,
          message: currentLang.value === 'it' ? `Patentino in scadenza (${diffDays} gg)` : `License expiring soon (${diffDays} days)`,
          date: o.license_expiration_date,
          action: () => editOperator(o)
        });
      }
    }

    // Medical Check (only for professional farms)
    if (!isHobbyist.value && o.medical_expiration_date) {
      const exp = new Date(o.medical_expiration_date);
      exp.setHours(0,0,0,0);
      const diffTime = exp - today;
      const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
      if (diffDays <= 0) {
        list.push({
          id: `operator-med-${o.id}`,
          severity: 'danger',
          category: 'operator',
          itemName: o.name,
          message: currentLang.value === 'it' ? 'Visita medica scaduta' : 'Medical exam expired',
          date: o.medical_expiration_date,
          action: () => editOperator(o)
        });
      } else if (diffDays <= 60) {
        list.push({
          id: `operator-med-${o.id}`,
          severity: 'warning',
          category: 'operator',
          itemName: o.name,
          message: currentLang.value === 'it' ? `Visita medica in scadenza (${diffDays} gg)` : `Medical exam expiring soon (${diffDays} days)`,
          date: o.medical_expiration_date,
          action: () => editOperator(o)
        });
      }
    }

    // Safety Course (only for professional farms)
    if (!isHobbyist.value && o.safety_course_expiration_date) {
      const exp = new Date(o.safety_course_expiration_date);
      exp.setHours(0,0,0,0);
      const diffTime = exp - today;
      const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
      if (diffDays <= 0) {
        list.push({
          id: `operator-saf-${o.id}`,
          severity: 'danger',
          category: 'operator',
          itemName: o.name,
          message: currentLang.value === 'it' ? 'Corso sicurezza scaduto' : 'Safety course expired',
          date: o.safety_course_expiration_date,
          action: () => editOperator(o)
        });
      } else if (diffDays <= 60) {
        list.push({
          id: `operator-saf-${o.id}`,
          severity: 'warning',
          category: 'operator',
          itemName: o.name,
          message: currentLang.value === 'it' ? `Corso sicurezza in scadenza (${diffDays} gg)` : `Safety course expiring soon (${diffDays} days)`,
          date: o.safety_course_expiration_date,
          action: () => editOperator(o)
        });
      }
    }
  });

  // 3. Sprayers (only for professional farms)
  const spList = isHobbyist.value ? [] : (sprayers.value || []);
  spList.forEach(s => {
    if (s.next_calibration_date) {
      const exp = new Date(s.next_calibration_date);
      exp.setHours(0,0,0,0);
      const diffTime = exp - today;
      const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
      if (diffDays <= 0) {
        list.push({
          id: `sprayer-cal-${s.id}`,
          severity: 'danger',
          category: 'sprayer',
          itemName: `${s.brand} ${s.model}`,
          message: currentLang.value === 'it' ? 'Taratura scaduta' : 'Calibration expired',
          date: s.next_calibration_date,
          action: () => editSprayer(s)
        });
      } else if (diffDays <= 90) {
        list.push({
          id: `sprayer-cal-${s.id}`,
          severity: 'warning',
          category: 'sprayer',
          itemName: `${s.brand} ${s.model}`,
          message: currentLang.value === 'it' ? `Taratura in scadenza (${diffDays} gg)` : `Calibration expiring soon (${diffDays} days)`,
          date: s.next_calibration_date,
          action: () => editSprayer(s)
        });
      }
    }
  });

  // 4. Pesticide Stock (Purchases)
  const purList = purchases.value || [];
  purList.forEach(p => {
    if (p.status === 'in_stock' && p.expiration_date) {
      const exp = new Date(p.expiration_date);
      exp.setHours(0,0,0,0);
      const diffTime = exp - today;
      const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
      const pProd = pesticides.value.find(pest => pest.registration_number === p.registration_number);
      const prodName = pProd ? pProd.commercial_name : `Prod. ${p.registration_number}`;
      
      if (diffDays <= 0) {
        list.push({
          id: `purchase-exp-${p.id}`,
          severity: 'danger',
          category: 'stock',
          itemName: prodName,
          message: currentLang.value === 'it' ? `Scorte scadute (Lotto/Fattura: ${p.invoice_number})` : `Stock expired (Lot/Inv: ${p.invoice_number})`,
          date: p.expiration_date,
          action: () => {
            activeTab.value = 'pesticides';
          }
        });
      } else if (diffDays <= 60) {
        list.push({
          id: `purchase-exp-${p.id}`,
          severity: 'warning',
          category: 'stock',
          itemName: prodName,
          message: currentLang.value === 'it' ? `Scorte in scadenza (${diffDays} gg) (Lotto/Fattura: ${p.invoice_number})` : `Stock expiring soon (${diffDays} days) (Lot/Inv: ${p.invoice_number})`,
          date: p.expiration_date,
          action: () => {
            activeTab.value = 'pesticides';
          }
        });
      }
    }

    if (p.status === 'in_stock') {
      const pProd = pesticides.value.find(pest => pest.registration_number === p.registration_number);
      if (pProd && pProd.revocation_date) {
        const rev = new Date(pProd.revocation_date);
        rev.setHours(0,0,0,0);
        const diffTime = rev - today;
        const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
        if (diffDays <= 0) {
          list.push({
            id: `purchase-rev-${p.id}`,
            severity: 'danger',
            category: 'stock',
            itemName: pProd.commercial_name,
            message: currentLang.value === 'it' ? 'Autorizzazione ministeriale revocata' : 'Ministerial authorization revoked',
            date: pProd.revocation_date,
            action: () => {
              activeTab.value = 'pesticides';
            }
          });
        } else if (diffDays <= 180) {
          list.push({
            id: `purchase-rev-${p.id}`,
            severity: 'warning',
            category: 'stock',
            itemName: pProd.commercial_name,
            message: currentLang.value === 'it' ? `Revoca ministeriale programmata (${diffDays} gg)` : `Ministerial revocation scheduled (${diffDays} days)`,
            date: pProd.revocation_date,
            action: () => {
              activeTab.value = 'pesticides';
            }
          });
        }
      }
    }
  });

  // 5. Waste Disposal compliance check
  if (isHobbyist.value) {
    const emptyList = emptyPesticides.value || [];
    if (emptyList.length > 0) {
      list.push({
        id: 'waste-disposal-hobbyist-empty',
        severity: 'warning',
        category: 'waste',
        itemName: currentLang.value === 'it' ? 'Confezioni Vuote' : 'Empty Containers',
        message: currentLang.value === 'it'
          ? `${emptyList.length} confezioni finite da conferire all'isola ecologica`
          : `${emptyList.length} empty containers to drop off at recycling center`,
        date: today.toISOString().split('T')[0],
        action: () => registerDisposalForPurchase(emptyList[0])
      });
    }
  } else {
    const wdList = wasteDisposals.value || [];
    if (wdList.length === 0) {
      list.push({
        id: 'waste-disposal-none',
        severity: 'warning',
        category: 'waste',
        itemName: currentLang.value === 'it' ? 'Smaltimento Rifiuti' : 'Waste Disposal',
        message: currentLang.value === 'it' ? 'Nessuno smaltimento rifiuti registrato' : 'No waste disposal recorded',
        date: today.toISOString().split('T')[0],
        action: () => { activeTab.value = 'waste_disposals'; }
      });
    } else {
      let latestDate = null;
      wdList.forEach(wd => {
        if (wd.disposal_date) {
          const d = new Date(wd.disposal_date);
          if (!latestDate || d > latestDate) {
            latestDate = d;
          }
        }
      });
      if (latestDate) {
        latestDate.setHours(0,0,0,0);
        const diffTime = today - latestDate;
        const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
        if (diffDays > 365) {
          list.push({
            id: 'waste-disposal-overdue',
            severity: 'danger',
            category: 'waste',
            itemName: currentLang.value === 'it' ? 'Smaltimento Rifiuti' : 'Waste Disposal',
            message: currentLang.value === 'it' ? `Ultimo smaltimento effettuato da oltre un anno (${diffDays} gg fa)` : `Last disposal over a year ago (${diffDays} days ago)`,
            date: latestDate.toISOString().split('T')[0],
            action: () => { activeTab.value = 'waste_disposals'; }
          });
        } else if (diffDays > 300) {
          list.push({
            id: 'waste-disposal-warning',
            severity: 'warning',
            category: 'waste',
            itemName: currentLang.value === 'it' ? 'Smaltimento Rifiuti' : 'Waste Disposal',
            message: currentLang.value === 'it' ? `Scadenza smaltimento annuale vicina (${365 - diffDays} gg rimanenti)` : `Annual disposal due soon (${365 - diffDays} days remaining)`,
            date: latestDate.toISOString().split('T')[0],
            action: () => { activeTab.value = 'waste_disposals'; }
          });
        }
      }
    }
  }

  return list.sort((a, b) => {
    const da = new Date(a.date);
    const db = new Date(b.date);
    if (isNaN(da)) return 1;
    if (isNaN(db)) return -1;
    return da - db;
  });
})

const handleResolveAlert = (alert) => {
  if (alert.category === 'operator') {
    activeTab.value = 'masterdata_operators'
    alert.action()
  } else if (alert.category === 'tractor') {
    activeTab.value = 'masterdata_tractors'
    alert.action()
  } else if (alert.category === 'sprayer') {
    activeTab.value = 'masterdata_sprayers'
    alert.action()
  } else if (alert.category === 'stock') {
    activeTab.value = 'pesticides'
  } else if (alert.category === 'waste') {
    activeTab.value = 'waste_disposals'
  }
}

const totalPesticidesCount = ref(0)
const lastImportFilename = ref('')
const lastImportDate = ref('')
const lastEppoImportFilename = ref('')
const lastEppoImportDate = ref('')

// Search & Catalog state
const pesticideSearch = ref('')
const pesticideSearchResults = ref([])
const catalogSearch = ref('')
const catalogSortField = ref('name') // 'name' or 'reg_num'
const catalogSortOrder = ref('asc') // 'asc' or 'desc'
const catalogStatusFilter = ref('all')
const catalogHazardFilter = ref('all')

const availableHazards = computed(() => {
  const set = new Set()
  const list = pesticides.value || []
  list.forEach(p => {
    if (p.hazard_classification) {
      set.add(p.hazard_classification.trim())
    }
  })
  return Array.from(set).sort()
})

const filteredCatalog = computed(() => {
  let list = pesticides.value || []
  
  if (catalogStatusFilter.value === 'active') {
    list = list.filter(p => !p.revocation_date)
  } else if (catalogStatusFilter.value === 'revoked') {
    list = list.filter(p => p.revocation_date)
  }
  
  if (catalogHazardFilter.value !== 'all') {
    list = list.filter(p => p.hazard_classification && p.hazard_classification.trim() === catalogHazardFilter.value)
  }
  
  return list
})

const limitedCatalog = computed(() => {
  return filteredCatalog.value.slice(0, 1000)
})

// Local storage buffer for offline fallback
const offlineTreatments = ref(JSON.parse(localStorage.getItem('offline_treatments') || '[]'))
const isOnline = ref(navigator.onLine)

// Forms visibility
const showFarmModal = ref(false)
const showEditFarmModal = ref(false)
const showOperatorModal = ref(false)
const showSprayerModal = ref(false)
const showTractorModal = ref(false)
const showPlotModal = ref(false)
const showPurchaseModal = ref(false)
const purchaseModalError = ref('')
const purchaseModalSuccess = ref('')
const showTreatmentModal = ref(false)
const showBarcodeModal = ref(false)
const barcodeScannerContext = ref('treatment') // 'treatment' or 'mapping'
const editingTreatmentId = ref('')
const editingPlotId = ref('')
const editingOperatorId = ref('')
const editingSprayerId = ref('')
const editingTractorId = ref('')
const editingPurchaseId = ref('')
const isMasterDataMenuOpen = ref(false)
const showMapModal = ref(false)
const activeMapPlot = ref(null)

const plotCrops = ref([])
const showCropModal = ref(false)
const editingCropId = ref('')
const showDrawModal = ref(false)
const drawingContext = ref('plot') // 'plot' or 'crop'
const parentPlotGeometry = ref('')
const eppoCodeSearchResults = ref([])
const selectedPlotCropId = ref('')
const activeCropsForSelectedPlot = computed(() => {
  if (!treatmentForm.value.plot_id) return []
  return plotCrops.value.filter(c => c.plot_id === treatmentForm.value.plot_id && c.status === 'active')
})
const selectedPlotForCrops = ref(null)
const cropForm = ref({
  plot_id: '',
  crop_name: '',
  crop_eppo_code: '',
  area_hectares: 0,
  sowing_date: '',
  harvest_date: '',
  status: 'active'
})
const cropSearchQuery = ref('')
const cropSearchResults = ref([])

// Forms data models
const farmForm = ref({ company_name: '', vat_number: '', tax_code: '', owner_name: '', address: '', municipality: '', postal_code: '', province: '', farm_type: 'professional' })
const editFarmForm = ref({ id: '', company_name: '', vat_number: '', tax_code: '', owner_name: '', address: '', municipality: '', postal_code: '', province: '', farm_type: 'professional' })
const operatorForm = ref({
  name: '',
  license_number: '',
  license_expiration_date: '',
  fiscal_code: '',
  phone_number: '',
  email: '',
  operator_type: 'dipendente',
  license_issuance_date: '',
  license_attachment_path: '',
  medical_expiration_date: '',
  safety_course_expiration_date: '',
  no_license_pfnpo: false,
  is_active: true
})
const sprayerForm = ref({ brand: '', model: '', last_calibration_date: '', average_water_volume: 300, sprayer_type: '', tank_capacity_liters: null, serial_number: '', calibration_certificate_num: '', next_calibration_date: '' })
const tractorForm = ref({ brand: '', model: '', license_plate: '', serial_number: '', year: null, power_hp: null, traction_type: '4WD', fuel_type: 'Gasolio', hourly_consumption: null, insurance_expiration_date: '', last_revision_date: '', next_revision_date: '', uma_code: '', working_hours: 0, last_service_hours: null, next_service_hours: null, status: 'Attivo' })
const plotForm = ref({ name: '', gsaa_code: '', municipality: '', cadastral_sheet: '', cadastral_parcel: '', area_hectares: 0, soil_type: '', irrigation_type: '', cultivation_regime: '', is_nitrate_vulnerable: false, wkt_geom: '' })
const purchaseForm = ref({ purchase_date: new Date().toISOString().split('T')[0], registration_number: null, purchased_quantity: 0, invoice_number: '', expiration_date: '', status: 'in_stock', discharge_date: '' })
const treatmentForm = ref({ plot_id: '', operator_id: '', sprayer_id: '', tractor_id: '', treatment_date: new Date().toISOString().split('T')[0], start_time: '', registration_number: null, total_quantity_used: 0, dosage_per_hectare: 0, target_pest: '', eppo_crop_code: '', bbch_stage: '', is_contractor: false, contractor_name: '', notes: '' })

// EPPO search state
const eppoSearchQuery = ref('')
const eppoSearchResults = ref([])
const showEppoDropdown = ref(false)
const selectedEppoCropName = ref('')
const masterdataEppoSearch = ref('')
const masterdataEppoResults = ref([])
const masterdataEppoType = ref('')
const totalEPPOCount = ref(0)
const eppoImporting = ref(false)

// EPPO Pest (target pest) search state
const pestSearchQuery = ref('')
const pestSearchResults = ref([])
const showPestDropdown = ref(false)
const selectedPestName = ref('')
const exportStartDate = ref('')
const exportEndDate = ref('')


// Barcode mapping state
const barcodeMappingForm = ref({ barcode: '', registration_number: null })
const scannedBarcode = ref('')
const selectedPesticideForBarcode = ref(null)
const barcodeMappings = ref([])

// Error / Alert feedback state (auto-dispatched as floating Sonner toasts)
const apiError = ref('')
const apiSuccess = ref('')

const globalSearchResults = computed(() => {
  const q = globalSearch.value.trim().toLowerCase()
  if (q.length < 2) return []
  const results = []
  for (const p of (plots.value || [])) {
    if ((p.name && p.name.toLowerCase().includes(q)) || (p.cadastral_parcel && p.cadastral_parcel.toLowerCase().includes(q))) {
      results.push({ type: 'plot', id: p.id, title: p.name, subtitle: `${p.area_hectares} ha · Foglio ${p.cadastral_sheet}/${p.cadastral_parcel}`, item: p })
      if (results.length >= 8) return results
    }
  }
  for (const o of (operators.value || [])) {
    if (o.name && o.name.toLowerCase().includes(q)) {
      results.push({ type: 'operator', id: o.id, title: o.name, subtitle: o.license_number || '', item: o })
      if (results.length >= 8) return results
    }
  }
  for (const p of (pesticides.value || [])) {
    if ((p.commercial_name && p.commercial_name.toLowerCase().includes(q)) || String(p.registration_number).includes(q)) {
      results.push({ type: 'pesticide', id: p.registration_number, title: p.commercial_name, subtitle: `Reg. ${p.registration_number}`, item: p })
      if (results.length >= 8) return results
    }
  }
  return results
})

function openGlobalSearch() {
  showGlobalSearchResults.value = true
  nextTick(() => globalSearchInput.value?.focus())
}

function selectGlobalSearchResult(res) {
  if (res.type === 'plot') {
    activeTab.value = 'masterdata_plots'
    selectedPlotId.value = res.id
  } else if (res.type === 'operator') {
    activeTab.value = 'masterdata_operators'
    operatorSearch.value = res.title
  } else if (res.type === 'pesticide') {
    activeTab.value = 'masterdata_catalog'
    catalogSearch.value = res.title
  }
  globalSearch.value = ''
  showGlobalSearchResults.value = false
}

watch(apiError, (val) => {
  if (val) {
    toast.error(val)
    apiError.value = ''
  }
})

watch(apiSuccess, (val) => {
  if (val) {
    toast.success(val)
    apiSuccess.value = ''
  }
})

// Chart computed properties (Last Year usage stats)
const treatmentsLastYear = computed(() => {
  const cutoff = new Date()
  cutoff.setFullYear(cutoff.getFullYear() - 1)
  const cutoffStr = cutoff.toISOString().split('T')[0]
  return (treatments.value || []).filter(t => t.treatment_date >= cutoffStr)
})

const totalTreatmentsLastYear = computed(() => {
  return treatmentsLastYear.value.length
})

const topProductsLastYear = computed(() => {
  const list = treatmentsLastYear.value
  const groups = {}
  list.forEach(t => {
    const regNum = t.registration_number
    if (!groups[regNum]) {
      const pest = pesticides.value.find(p => p.registration_number === regNum)
      const name = pest ? pest.commercial_name : `Product ${regNum}`
      groups[regNum] = { name, count: 0 }
    }
    groups[regNum].count++
  })
  
  const sorted = Object.values(groups).sort((a, b) => b.count - a.count)
  if (sorted.length <= 5) return sorted
  
  const top5 = sorted.slice(0, 5)
  const otherCount = sorted.slice(5).reduce((sum, item) => sum + item.count, 0)
  top5.push({
    name: currentLang.value === 'it' ? 'Altro' : 'Other',
    count: otherCount
  })
  return top5
})

const topPestsLastYear = computed(() => {
  const list = treatmentsLastYear.value
  const groups = {}
  list.forEach(t => {
    let pest = t.target_pest ? t.target_pest.trim() : ''
    if (!pest) {
      pest = currentLang.value === 'it' ? 'Non specificato' : 'Unspecified'
    }
    if (!groups[pest]) {
      groups[pest] = { name: pest, count: 0 }
    }
    groups[pest].count++
  })
  
  const sorted = Object.values(groups).sort((a, b) => b.count - a.count)
  if (sorted.length <= 5) return sorted
  
  const top5 = sorted.slice(0, 5)
  const otherCount = sorted.slice(5).reduce((sum, item) => sum + item.count, 0)
  top5.push({
    name: currentLang.value === 'it' ? 'Altro' : 'Other',
    count: otherCount
  })
  return top5
})

const productDonutSlices = computed(() => {
  const data = topProductsLastYear.value
  const total = data.reduce((sum, item) => sum + item.count, 0)
  if (total === 0) return []
  
  let cumulativePercent = 0
  const colors = ['#2E7D32', '#FFB300', '#FF7043', '#26A69A', '#42A5F5', '#78909C']
  return data.map((item, index) => {
    const percent = item.count / total
    const strokeDasharray = `${(percent * 188.5).toFixed(2)} 188.5`
    const strokeDashoffset = (-cumulativePercent * 188.5).toFixed(2)
    cumulativePercent += percent
    return {
      name: item.name,
      count: item.count,
      percent: (percent * 100).toFixed(1),
      color: colors[index % colors.length],
      strokeDasharray,
      strokeDashoffset
    }
  })
})

const pestDonutSlices = computed(() => {
  const data = topPestsLastYear.value
  const total = data.reduce((sum, item) => sum + item.count, 0)
  if (total === 0) return []
  
  let cumulativePercent = 0
  const colors = ['#E53935', '#FFB300', '#8E24AA', '#3949AB', '#00ACC1', '#78909C']
  return data.map((item, index) => {
    const percent = item.count / total
    const strokeDasharray = `${(percent * 188.5).toFixed(2)} 188.5`
    const strokeDashoffset = (-cumulativePercent * 188.5).toFixed(2)
    cumulativePercent += percent
    return {
      name: item.name,
      count: item.count,
      percent: (percent * 100).toFixed(1),
      color: colors[index % colors.length],
      strokeDasharray,
      strokeDashoffset
    }
  })
})

// Compute selected farm details
const activeFarm = computed(() => {
  return farms.value.find(f => f.id === selectedFarmId.value) || null
})

const isHobbyist = computed(() => {
  return activeFarm.value?.farm_type === 'hobbyist'
})

const activeInventory = computed(() => {
  const activeMap = {}
  purchases.value.forEach(p => {
    if (p.status === 'in_stock') {
      const reg = p.registration_number
      const pData = pesticides.value.find(pest => pest.registration_number === reg)
      const name = pData ? pData.commercial_name : `Prodotto Reg. ${reg}`
      const substance = pData ? pData.active_substances : ''
      
      const isRevoked = pData && pData.revocation_date && new Date(pData.revocation_date) < new Date()
      const revocationDate = pData ? pData.revocation_date : null

      if (!activeMap[reg]) {
        activeMap[reg] = {
          registration_number: reg,
          commercial_name: name,
          active_substances: substance,
          batches_count: 0,
          total_quantity: 0,
          earliest_expiration: null,
          is_revoked: isRevoked,
          revocation_date: revocationDate
        }
      }
      activeMap[reg].batches_count += 1
      activeMap[reg].total_quantity += p.purchased_quantity
      
      if (p.expiration_date) {
        if (!activeMap[reg].earliest_expiration || p.expiration_date < activeMap[reg].earliest_expiration) {
          activeMap[reg].earliest_expiration = p.expiration_date
        }
      }
    }
  })
  return Object.values(activeMap)
})

function getExpirationStatus(dateStr) {
  if (!dateStr) return 'normal'
  const expDate = new Date(dateStr)
  const today = new Date()
  
  expDate.setHours(0,0,0,0)
  today.setHours(0,0,0,0)
  
  if (expDate < today) {
    return 'expired'
  }
  
  const oneYearFromNow = new Date()
  oneYearFromNow.setFullYear(today.getFullYear() + 1)
  oneYearFromNow.setHours(0,0,0,0)
  if (expDate <= oneYearFromNow) {
    return 'warning'
  }
  
  return 'normal'
}

function getRowStyleForPurchase(p) {
  if (p.status !== 'in_stock') return {}
  
  // Check if pesticide is revoked
  const pest = pesticides.value.find(pest => pest.registration_number === p.registration_number)
  const isRevoked = pest && pest.revocation_date && new Date(pest.revocation_date) < new Date()
  if (isRevoked) {
    return { backgroundColor: '#fce8e6', borderLeft: '4px solid #c5221f' }
  }
  
  const status = getExpirationStatus(p.expiration_date)
  if (status === 'expired') {
    return { backgroundColor: '#fce8e6', borderLeft: '4px solid #c5221f' }
  } else if (status === 'warning') {
    return { backgroundColor: '#fef7e0', borderLeft: '4px solid #f29900' }
  }
  return {}
}

function getRowStyleForActiveStock(item) {
  if (item.is_revoked) {
    return { backgroundColor: '#fce8e6', borderLeft: '4px solid #c5221f' }
  }
  const status = getExpirationStatus(item.earliest_expiration)
  if (status === 'expired') {
    return { backgroundColor: '#fce8e6', borderLeft: '4px solid #c5221f' }
  } else if (status === 'warning') {
    return { backgroundColor: '#fef7e0', borderLeft: '4px solid #f29900' }
  }
  return {}
}

function getSprayerCalibrationStatus(dateStr) {
  if (!dateStr) return 'normal'
  const expDate = new Date(dateStr)
  const today = new Date()
  
  expDate.setHours(0,0,0,0)
  today.setHours(0,0,0,0)
  
  if (expDate < today) {
    return 'expired'
  }
  
  const sixMonthsFromNow = new Date()
  sixMonthsFromNow.setMonth(today.getMonth() + 6)
  sixMonthsFromNow.setHours(0,0,0,0)
  if (expDate <= sixMonthsFromNow) {
    return 'warning'
  }
  
  return 'normal'
}

function getCardStyleForSprayer(s) {
  const status = getSprayerCalibrationStatus(s.next_calibration_date)
  if (status === 'expired') {
    return { backgroundColor: '#fce8e6', borderLeft: '4px solid #c5221f' }
  } else if (status === 'warning') {
    return { backgroundColor: '#fef7e0', borderLeft: '4px solid #f29900' }
  }
  return {}
}

function getStatusInlineStyle(status) {
  switch (status) {
    case 'in_stock':
      return { color: '#137333', backgroundColor: '#e6f4ea', borderColor: '#ceead6' }
    case 'removed':
      return { color: '#5f6368', backgroundColor: '#f1f3f4', borderColor: '#dadce0' }
    case 'disposed':
      return { color: '#1a73e8', backgroundColor: '#e8f0fe', borderColor: '#d2e3fc' }
    default:
      return {}
  }
}

async function updatePurchaseStatus(purchase, newStatus, customDischargeDate = null) {
  try {
    const updated = { ...purchase, status: newStatus }
    if (newStatus === 'removed') {
      updated.discharge_date = customDischargeDate || new Date().toISOString().split('T')[0]
    } else {
      updated.discharge_date = ''
    }
    const res = await fetch(`${API_URL}/purchases`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(updated)
    })
    if (res.ok) {
      purchase.status = newStatus
      purchase.discharge_date = updated.discharge_date
      apiSuccess.value = currentLang.value === 'it' 
        ? 'Stato inventario aggiornato con successo!' 
        : 'Inventory status updated successfully!'
      setTimeout(() => apiSuccess.value = '', 3000)
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
}

// Compliance checks on current treatment form
const selectedPesticide = computed(() => {
  if (!treatmentForm.value.registration_number) return null
  return pesticides.value.find(p => p.registration_number === treatmentForm.value.registration_number)
})

const selectedOperator = computed(() => {
  if (!treatmentForm.value.operator_id) return null
  return operators.value.find(o => o.id === treatmentForm.value.operator_id)
})

const isPesticideRevoked = computed(() => {
  if (!selectedPesticide.value || !selectedPesticide.value.revocation_date || !treatmentForm.value.treatment_date) return false
  const revDate = new Date(selectedPesticide.value.revocation_date)
  const treatDate = new Date(treatmentForm.value.treatment_date)
  return treatDate > revDate
})

const isOperatorLicenseExpired = computed(() => {
  if (!selectedOperator.value || !treatmentForm.value.treatment_date) return false
  if (selectedOperator.value.no_license_pfnpo) return false
  if (!selectedOperator.value.license_expiration_date) return false
  const expDate = new Date(selectedOperator.value.license_expiration_date)
  const treatDate = new Date(treatmentForm.value.treatment_date)
  return treatDate > expDate
})

const isOperatorPfnpoWarning = computed(() => {
  return Boolean(selectedOperator.value && selectedOperator.value.no_license_pfnpo)
})

const hasNoValidLicensedOperator = computed(() => {
  if (!operators.value || operators.value.length === 0) return true
  const refDateStr = treatmentForm.value.treatment_date || new Date().toISOString().split('T')[0]
  const refDate = new Date(refDateStr)
  return !operators.value.some(o => {
    if (o.is_active === false) return false
    if (isHobbyist.value && o.no_license_pfnpo) return true
    if (!o.license_number || !o.license_expiration_date) return false
    return new Date(o.license_expiration_date) >= refDate
  })
})

function blockNegativeKey(e) {
  if (e.key === '-' || e.key === 'e' || e.key === 'E' || e.key === '+') {
    e.preventDefault()
  }
}

function clampTwoDecimals(field) {
  const val = Number(treatmentForm.value[field])
  if (Number.isNaN(val) || val < 0) {
    treatmentForm.value[field] = 0
    return
  }
  treatmentForm.value[field] = Math.round(val * 100) / 100
}

const isDosageManuallyEdited = ref(false)

const selectedPlot = computed(() => {
  if (!treatmentForm.value.plot_id) return null
  return plots.value.find(p => p.id === treatmentForm.value.plot_id)
})

const effectiveTreatmentArea = computed(() => {
  if (selectedPlotCropId.value) {
    const crop = plotCrops.value.find(c => c.id === selectedPlotCropId.value)
    if (crop && Number(crop.area_hectares) > 0) return Number(crop.area_hectares)
  }
  if (selectedPlot.value && Number(selectedPlot.value.area_hectares) > 0) {
    return Number(selectedPlot.value.area_hectares)
  }
  return 0
})

function recalculateDosageFromTotal() {
  const qty = Number(treatmentForm.value.total_quantity_used)
  const area = effectiveTreatmentArea.value
  if (area > 0 && !Number.isNaN(qty) && qty > 0) {
    treatmentForm.value.dosage_per_hectare = Math.round((qty / area) * 100) / 100
  }
}

const isPlotLeaseExpired = computed(() => {
  if (!selectedPlot.value || !treatmentForm.value.treatment_date) return false
  const p = selectedPlot.value
  if (!p.possession_type || p.possession_type === 'Proprietà' || p.possession_type === 'Usufrutto') return false
  if (!p.contract_end_date) return false
  
  const expDate = new Date(p.contract_end_date)
  const treatDate = new Date(treatmentForm.value.treatment_date)
  expDate.setHours(0,0,0,0)
  treatDate.setHours(0,0,0,0)
  
  return treatDate > expDate
})

const isPlotLeaseNotStarted = computed(() => {
  if (!selectedPlot.value || !treatmentForm.value.treatment_date) return false
  const p = selectedPlot.value
  if (!p.possession_type || p.possession_type === 'Proprietà' || p.possession_type === 'Usufrutto') return false
  if (!p.contract_start_date) return false
  
  const startDate = new Date(p.contract_start_date)
  const treatDate = new Date(treatmentForm.value.treatment_date)
  startDate.setHours(0,0,0,0)
  treatDate.setHours(0,0,0,0)
  
  return treatDate < startDate
})

const selectedSprayer = computed(() => {
  if (!treatmentForm.value.sprayer_id) return null
  return sprayers.value.find(s => s.id === treatmentForm.value.sprayer_id)
})

const isSprayerCalibrationExpired = computed(() => {
  if (!selectedSprayer.value || !selectedSprayer.value.next_calibration_date || !treatmentForm.value.treatment_date) return false
  const expDate = new Date(selectedSprayer.value.next_calibration_date)
  const treatDate = new Date(treatmentForm.value.treatment_date)
  
  expDate.setHours(0,0,0,0)
  treatDate.setHours(0,0,0,0)
  
  return treatDate > expDate
})

const isSprayerCalibrationExpiringSoon = computed(() => {
  if (!selectedSprayer.value || !selectedSprayer.value.next_calibration_date || !treatmentForm.value.treatment_date) return false
  const expDate = new Date(selectedSprayer.value.next_calibration_date)
  const treatDate = new Date(treatmentForm.value.treatment_date)
  
  expDate.setHours(0,0,0,0)
  treatDate.setHours(0,0,0,0)
  
  if (treatDate > expDate) return false
  
  const sixMonthsFromDate = new Date(treatDate)
  sixMonthsFromDate.setMonth(treatDate.getMonth() + 6)
  sixMonthsFromDate.setHours(0,0,0,0)
  
  return expDate <= sixMonthsFromDate
})

const selectedTractor = computed(() => {
  if (!treatmentForm.value.tractor_id) return null
  return tractors.value.find(t => t.id === treatmentForm.value.tractor_id)
})

const isTractorInsuranceExpired = computed(() => {
  if (!selectedTractor.value || !selectedTractor.value.insurance_expiration_date || !treatmentForm.value.treatment_date) return false
  const expDate = new Date(selectedTractor.value.insurance_expiration_date)
  const treatDate = new Date(treatmentForm.value.treatment_date)
  expDate.setHours(0,0,0,0)
  treatDate.setHours(0,0,0,0)
  return treatDate > expDate
})

const isTractorRevisionExpired = computed(() => {
  if (!selectedTractor.value || !selectedTractor.value.next_revision_date || !treatmentForm.value.treatment_date) return false
  const expDate = new Date(selectedTractor.value.next_revision_date)
  const treatDate = new Date(treatmentForm.value.treatment_date)
  expDate.setHours(0,0,0,0)
  treatDate.setHours(0,0,0,0)
  return treatDate > expDate
})

const isTreatmentDateLate = computed(() => {
  if (!treatmentForm.value.treatment_date) return false
  const treatDate = new Date(treatmentForm.value.treatment_date)
  const today = new Date()
  const diffTime = Math.abs(today - treatDate)
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
  return diffDays > 30
})

const calculatedSafeHarvestDate = computed(() => {
  if (!selectedPesticide.value || !treatmentForm.value.treatment_date) return ''
  const treatDate = new Date(treatmentForm.value.treatment_date)
  const safetyDays = selectedPesticide.value.safety_interval_days || 0
  const harvestDate = new Date(treatDate)
  harvestDate.setDate(treatDate.getDate() + safetyDays)
  return harvestDate.toISOString().split('T')[0]
})

const treatmentModalError = ref('')
const showSubmitValidationErrors = ref(false)

const treatmentValidationErrors = computed(() => {
  const errors = []
  const f = treatmentForm.value
  
  if (!f.plot_id) errors.push(t('errMissingPlot'))
  if (!f.operator_id) errors.push(t('errMissingOperator'))
  if (!f.treatment_date) errors.push(t('errMissingDate'))
  if (!f.registration_number) errors.push(t('errMissingPesticide'))
  if (f.total_quantity_used === null || f.total_quantity_used === undefined || f.total_quantity_used <= 0) errors.push(t('errMissingQty'))
  if (f.dosage_per_hectare === null || f.dosage_per_hectare === undefined || f.dosage_per_hectare <= 0) errors.push(t('errMissingDosage'))
  if (!f.target_pest || !f.target_pest.trim()) errors.push(t('errMissingTargetPest'))
  if (!f.eppo_crop_code || !f.eppo_crop_code.trim()) errors.push(t('errMissingEppo'))
  
  return errors
})

watch(() => treatmentForm.value.eppo_crop_code, (newVal) => {
  if (!newVal) {
    selectedEppoCropName.value = ''
  }
})

watch(() => treatmentForm.value.plot_id, (newVal) => {
  selectedPlotCropId.value = ''
  if (newVal && !isDosageManuallyEdited.value && Number(treatmentForm.value.total_quantity_used) > 0) {
    recalculateDosageFromTotal()
  }
})

watch(selectedPlotCropId, (newVal) => {
  if (newVal) {
    const crop = plotCrops.value.find(c => c.id === newVal)
    if (crop) {
      if (crop.crop_eppo_code) {
        treatmentForm.value.eppo_crop_code = crop.crop_eppo_code
        selectedEppoCropName.value = `${crop.crop_name} (${crop.crop_eppo_code})`
      } else {
        treatmentForm.value.eppo_crop_code = ''
        selectedEppoCropName.value = ''
      }
    }
  }
  if (!isDosageManuallyEdited.value && Number(treatmentForm.value.total_quantity_used) > 0) {
    recalculateDosageFromTotal()
  }
})

watch(() => treatmentForm.value.target_pest, (newVal) => {
  if (!newVal) {
    selectedPestName.value = ''
  }
})

// Monitor online status
window.addEventListener('online', () => {
  isOnline.value = true
  syncOfflineTreatments()
})
window.addEventListener('offline', () => {
  isOnline.value = false
})

// Auth Actions
async function login() {
  authError.value = ''
  authSuccess.value = ''
  if (!loginEmail.value || !loginPassword.value) {
    authError.value = 'Email and password are required'
    return
  }
  try {
    const res = await fetch(`${API_URL}/auth/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email: loginEmail.value, password: loginPassword.value })
    })
    if (res.ok) {
      const data = await res.json()
      isInitialLoading.value = true
      token.value = data.token
      currentUser.value = data.user
      localStorage.setItem('token', data.token)
      localStorage.setItem('user', JSON.stringify(data.user))
      
      // Reset forms
      loginEmail.value = ''
      loginPassword.value = ''
      
      if (data.user.must_change_password) {
        showMustChangePasswordModal.value = true
        isInitialLoading.value = false
        return
      }
      
      // Check license status before loading data
      await checkLicenseStatus()
      if (licenseValid.value) {
        await fetchData()
      } else {
        isInitialLoading.value = false
      }
    } else {
      const err = await res.json()
      let msg = err.error || 'Login failed'
      if (currentLang.value === 'it') {
        if (msg.includes('verify your email') || msg.includes('verification required') || msg.includes('verification')) {
          msg = 'Per favore, verifica il tuo indirizzo email prima di accedere.'
        } else if (msg.includes('pending administrator approval') || msg.includes('approval')) {
          msg = 'Il tuo account è in attesa di approvazione da parte di un amministratore.'
        } else if (msg.includes('Invalid email or password')) {
          msg = 'Email o password non valide.'
        }
      }
      authError.value = msg
    }
  } catch (err) {
    authError.value = currentLang.value === 'it' 
      ? 'Connessione al server di autenticazione fallita.'
      : 'Failed to connect to authentication server'
  }
}

async function loginAsDemo() {
  loginEmail.value = 'demo'
  loginPassword.value = 'demo'
  await login()
}

async function register() {
  authError.value = ''
  if (!registerEmail.value || !registerPhone.value || !registerPassword.value || !registerRole.value) {
    authError.value = 'Email, Phone Number, Password, and Role are mandatory'
    return
  }
  if (registerPassword.value.length < 10) {
    authError.value = 'Password must be at least 10 characters long'
    return
  }
  try {
    const res = await fetch(`${API_URL}/auth/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        email: registerEmail.value,
        phone_number: registerPhone.value,
        password: registerPassword.value,
        role: registerRole.value
      })
    })
    if (res.ok) {
      const data = await res.json()
      
      // Reset forms
      registerEmail.value = ''
      registerPhone.value = ''
      registerPassword.value = ''
      showRegisterForm.value = false

      if (data.verification_required) {
        authSuccess.value = currentLang.value === 'it'
          ? `Registrazione avvenuta con successo! Abbiamo inviato un'email a ${data.email} con un link per attivare il tuo account. Controlla la tua casella di posta prima di effettuare l'accesso.`
          : `Registration successful! We sent an email to ${data.email} with a link to activate your account. Please check your inbox before logging in.`
        authError.value = ''
      } else if (data.pending_approval) {
        authSuccess.value = currentLang.value === 'it'
          ? 'Registrazione completata! Il tuo account è in attesa di approvazione da parte di un amministratore.'
          : 'Registration successful! Your account is pending administrator approval.'
        authError.value = ''
      } else {
        isInitialLoading.value = true
        token.value = data.token
        currentUser.value = data.user
        localStorage.setItem('token', data.token)
        localStorage.setItem('user', JSON.stringify(data.user))
        authSuccess.value = ''
        
        // Check license status before loading data
        await checkLicenseStatus()
        if (licenseValid.value) {
          await fetchData()
        } else {
          isInitialLoading.value = false
        }
      }
    } else {
      const err = await res.json()
      authError.value = err.error || 'Registration failed'
    }
  } catch (err) {
    authError.value = 'Failed to connect to authentication server'
  }
}

function logout() {
  localStorage.removeItem('token')
  localStorage.removeItem('user')
  token.value = ''
  currentUser.value = null
  
  // Clear other state
  farms.value = []
  selectedFarmId.value = ''
  operators.value = []
  sprayers.value = []
  plots.value = []
  purchases.value = []
  treatments.value = []
}

async function checkSelfRegistrationStatus() {
  try {
    const res = await fetch(`${API_URL}/auth/registration-status`)
    if (res.ok) {
      const data = await res.json()
      selfRegistrationEnabled.value = data.enabled
    }
  } catch (err) {
    console.error('Failed to check self-registration status:', err)
  }
}

async function saveSelfRegistration() {
  savingSelfRegistration.value = true
  selfRegSuccess.value = ''
  selfRegError.value = ''
  try {
    const res = await fetch(`${API_URL}/admin/self-registration`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token.value}`
      },
      body: JSON.stringify({ enabled: selfRegistrationEnabled.value })
    })
    if (res.ok) {
      selfRegSuccess.value = currentLang.value === 'it'
        ? 'Configurazione autoregistrazione salvata con successo!'
        : 'Self-registration configuration saved successfully!'
    } else {
      const data = await res.json()
      selfRegError.value = data.error || 'Failed to save self-registration'
    }
  } catch (err) {
    selfRegError.value = currentLang.value === 'it'
      ? 'Errore di connessione al server.'
      : 'Connection error to the server.'
  } finally {
    savingSelfRegistration.value = false
  }
}

function mcpAbort() {
  logout()
  showMustChangePasswordModal.value = false
  mcpNewPassword.value = ''
  mcpConfirmPassword.value = ''
  mcpError.value = ''
}

async function submitPasswordChange() {
  mcpError.value = ''
  if (!mcpNewPassword.value) {
    mcpError.value = currentLang.value === 'it' ? 'La nuova password è obbligatoria' : 'New password is required'
    return
  }
  if (mcpNewPassword.value.length < 10) {
    mcpError.value = currentLang.value === 'it' ? 'La password deve contenere almeno 10 caratteri' : 'Password must be at least 10 characters'
    return
  }
  if (mcpNewPassword.value !== mcpConfirmPassword.value) {
    mcpError.value = currentLang.value === 'it' ? 'Le password non coincidono' : 'Passwords do not match'
    return
  }

  mcpSubmitting.value = true
  try {
    const res = await fetch(`${API_URL}/auth/change-password`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token.value}`
      },
      body: JSON.stringify({ password: mcpNewPassword.value })
    })

    if (res.ok) {
      const data = await res.json()
      isInitialLoading.value = true
      token.value = data.token
      currentUser.value = data.user
      localStorage.setItem('token', data.token)
      localStorage.setItem('user', JSON.stringify(data.user))
      
      showMustChangePasswordModal.value = false
      mcpNewPassword.value = ''
      mcpConfirmPassword.value = ''
      
      alert(currentLang.value === 'it' ? 'Password aggiornata con successo!' : 'Password updated successfully!')
      
      await checkLicenseStatus()
      if (licenseValid.value) {
        await fetchData()
      } else {
        isInitialLoading.value = false
      }
    } else {
      const err = await res.json()
      mcpError.value = err.error || 'Failed to update password'
    }
  } catch (err) {
    mcpError.value = currentLang.value === 'it' ? 'Connessione al server fallita.' : 'Failed to connect to server'
  } finally {
    mcpSubmitting.value = false
  }
}

async function checkLicenseStatus() {
  if (!token.value) return
  licenseChecking.value = true
  try {
    const res = await fetch(`${API_URL}/license/status`)
    if (res.ok) {
      const data = await res.json()
      licenseValid.value = data.valid
      licenseKeyInput.value = data.license_key || ''
      licenseStatus.value = data.status || 'inactive'
      licenseLastChecked.value = data.last_checked || ''
    } else if (res.status === 402) {
      licenseValid.value = false
    }
  } catch (err) {
    console.error('Failed to check license status:', err)
  } finally {
    licenseChecking.value = false
  }
}

async function activateLicense() {
  if (!token.value || !licenseKeyInput.value) return
  licenseChecking.value = true
  licenseError.value = ''
  try {
    const res = await fetch(`${API_URL}/license/activate`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({ license_key: licenseKeyInput.value })
    })
    const data = await res.json()
    if (res.ok) {
      licenseValid.value = data.valid
      licenseStatus.value = data.status
      licenseLastChecked.value = data.last_checked
      // Trigger data fetch since now licensed!
      await fetchData()
      await fetchMasterdataEPPOCodes()
    } else {
      licenseError.value = data.error || 'Errore di validazione licenza'
      licenseValid.value = false
    }
  } catch (err) {
    licenseError.value = 'Impossibile connettersi al server per la convalida: ' + err.message
  } finally {
    licenseChecking.value = false
  }
}

// Fetch all data helper
async function fetchData() {
  apiError.value = ''
  try {
    const resFarms = await fetch(`${API_URL}/farms`)
    if (resFarms.ok) {
      farms.value = await resFarms.json()
      if (farms.value.length > 0 && !selectedFarmId.value) {
        selectedFarmId.value = farms.value[0].id
      }
    }

    // Always fetch total pesticides count
    try {
      const resCount = await fetch(`${API_URL}/pesticides/count`)
      if (resCount.ok) {
        const countData = await resCount.json()
        totalPesticidesCount.value = countData.count
      }
    } catch (countErr) {
      console.warn('Failed to fetch total pesticides count:', countErr)
    }

    // Always fetch total EPPO codes count
    await fetchEPPOCount()
    await fetchEPPOMetadata()

    // Fetch catalog list paginated & sorted
    await fetchCatalog()
    await fetchMetadata()
    await fetchMasterdataEPPOCodes()

    if (selectedFarmId.value) {
      const farmParam = `?farm_id=${selectedFarmId.value}`
      const [resOps, resSprayers, resTractors, resPlots, resPurchases, resTreatments, resWastes, resHarvests, resAgronomic, resMaint, resTx, resFieldTasks] = await Promise.all([
        fetch(`${API_URL}/operators${farmParam}`),
        fetch(`${API_URL}/sprayers${farmParam}`),
        fetch(`${API_URL}/tractors${farmParam}`),
        fetch(`${API_URL}/plots${farmParam}`),
        fetch(`${API_URL}/purchases${farmParam}`),
        fetch(`${API_URL}/treatments${farmParam}`),
        fetch(`${API_URL}/waste-disposals${farmParam}`),
        fetch(`${API_URL}/harvests${farmParam}`),
        fetch(`${API_URL}/agronomic-logs${farmParam}`),
        fetch(`${API_URL}/machinery-maintenance${farmParam}`),
        fetch(`${API_URL}/transactions${farmParam}`),
        fetch(`${API_URL}/field-tasks${farmParam}`)
      ])

      if (resOps.ok) operators.value = (await resOps.json()) || []
      if (resSprayers.ok) sprayers.value = (await resSprayers.json()) || []
      if (resTractors.ok) tractors.value = (await resTractors.json()) || []
      if (resPlots.ok) plots.value = (await resPlots.json()) || []
      await fetchPlotCrops()
      if (resPurchases.ok) purchases.value = (await resPurchases.json()) || []
      if (resTreatments.ok) treatments.value = (await resTreatments.json()) || []
      if (resWastes.ok) wasteDisposals.value = (await resWastes.json()) || []
      if (resHarvests.ok) harvests.value = (await resHarvests.json()) || []
      if (resAgronomic.ok) agronomicLogs.value = (await resAgronomic.json()) || []
      if (resMaint.ok) machineryMaintenance.value = (await resMaint.json()) || []
      if (resTx.ok) farmTransactions.value = (await resTx.json()) || []
      if (resFieldTasks.ok) fieldTasks.value = (await resFieldTasks.json()) || []
      await fetchSianHistory()
    }

    if (currentUser.value && (currentUser.value.role === 'admin' || currentUser.value.role === 'owner')) {
      await fetchUsers()
      await fetchBarcodeMappings()
      if (currentUser.value.role !== 'admin') {
        await fetchMcpTokens()
      }
      if (currentUser.value.role === 'admin') {
        await fetchEmailSettings()
      }
    }
  } catch (err) {
    console.error('Fetch error:', err)
    apiError.value = 'Failed to sync with Go backend. Operating in local/offline mode.'
  } finally {
    isInitialLoading.value = false
  }
}

// Fetch pesticides from server with sorting and search
async function fetchCatalog() {
  try {
    const sort = catalogSortField.value === 'name' ? 'name' : 'reg_num'
    const order = catalogSortOrder.value
    const search = encodeURIComponent(catalogSearch.value)
    const res = await fetch(`${API_URL}/pesticides?search=${search}&sort=${sort}&order=${order}&limit=100000`)
    if (res.ok) {
      pesticides.value = (await res.json()) || []
    }
  } catch (err) {
    console.error('Failed to fetch catalog:', err)
  }
}

// Fetch CSV import metadata
async function fetchMetadata() {
  try {
    const res = await fetch(`${API_URL}/pesticides/metadata`)
    if (res.ok) {
      const data = await res.json()
      lastImportFilename.value = data.filename
      lastImportDate.value = data.updated_at
    }
  } catch (err) {
    console.error('Failed to fetch import metadata:', err)
  }
}

// Format raw time string to HH:MM format
function formatTimeStr(timeStr) {
  if (!timeStr) return '-'
  if (timeStr.includes('T')) {
    const parts = timeStr.split('T')
    if (parts.length > 1) {
      return parts[1].substring(0, 5)
    }
  }
  if (timeStr.includes(':')) {
    const parts = timeStr.split(':')
    if (parts.length >= 2) {
      return `${parts[0].padStart(2, '0')}:${parts[1].padStart(2, '0')}`
    }
  }
  return timeStr
}

// Fetch EPPO XML import metadata
async function fetchEPPOMetadata() {
  try {
    const res = await fetch(`${API_URL}/eppo/metadata`, {
      headers: { 'Authorization': `Bearer ${token.value}` }
    })
    if (res.ok) {
      const data = await res.json()
      lastEppoImportFilename.value = data.filename
      lastEppoImportDate.value = data.updated_at
    }
  } catch (err) {
    console.error('Failed to fetch EPPO metadata:', err)
  }
}

const {
  mcpTokens,
  newlyCreatedMcpToken,
  mcpTokenForm,
  mcpEndpointUrl,
  emailSettings,
  savingEmailSettings,
  emailSettingsSuccess,
  emailSettingsError,
  users,
  showUserModal,
  userForm,
  fetchUsers,
  fetchEmailSettings,
  saveEmailSettings,
  deleteUser,
  saveUser,
  removeUserFromFarm,
  openAddUserModal,
  editUser,
  fetchMcpTokens,
  createMcpToken,
  revokeMcpToken,
  copyMcpText,
  authSuccess,
} = useMcpAndUsers({
  API_URL,
  currentLang,
  selectedFarmId,
  apiError,
  apiSuccess,
  farms,
  token,
  currentUser,
})
// Debounced watch for dynamic catalog updates
let searchTimeout = null
watch([catalogSearch, catalogSortField, catalogSortOrder], () => {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    fetchCatalog()
  }, 300)
})

async function fetchMasterdataEPPOCodes() {
  try {
    const q = masterdataEppoSearch.value.trim()
    const type = masterdataEppoType.value
    const res = await fetch(`${API_URL}/eppo?q=${encodeURIComponent(q)}&type=${type}`)
    if (res.ok) {
      masterdataEppoResults.value = await res.json()
    }
  } catch (err) {
    console.error('Failed to fetch masterdata EPPO codes:', err)
  }
}

let eppoTimeout = null
watch(masterdataEppoSearch, () => {
  if (eppoTimeout) clearTimeout(eppoTimeout)
  eppoTimeout = setTimeout(() => {
    fetchMasterdataEPPOCodes()
  }, 300)
})

watch(masterdataEppoType, () => {
  fetchMasterdataEPPOCodes()
})

watch(activeTab, (newTab) => {
  if (newTab === 'masterdata_eppo' && masterdataEppoResults.value.length === 0) {
    fetchMasterdataEPPOCodes()
  }
  if (newTab.startsWith('masterdata_') && newTab !== 'masterdata_sian') {
    isMasterDataMenuOpen.value = true
  }
}, { immediate: true })

async function fetchEPPOCount() {
  try {
    const res = await fetch(`${API_URL}/eppo/count`, {
      headers: { 'Authorization': `Bearer ${token.value}` }
    })
    if (res.ok) {
      const data = await res.json()
      totalEPPOCount.value = data.count
    }
  } catch (err) {
    console.error('Failed to fetch EPPO count:', err)
  }
}


async function handleEppoXmlUpload(event) {
  const file = event.target.files[0]
  if (!file) return

  eppoImporting.value = true
  apiError.value = ''
  apiSuccess.value = ''

  const formData = new FormData()
  formData.append('file', file)

  try {
    const res = await fetch(`${API_URL}/eppo/import`, {
      method: 'POST',
      headers: { 'Authorization': `Bearer ${token.value}` },
      body: formData
    })
    const data = await res.json()
    if (res.ok && data.success) {
      apiSuccess.value = t('successEppoImport', { count: data.count })
      await fetchEPPOCount()
      await fetchEPPOMetadata()
      await fetchMasterdataEPPOCodes()
    } else {
      apiError.value = data.error || 'Failed to import uploaded EPPO XML'
    }
  } catch (err) {
    apiError.value = 'Failed to upload and import EPPO XML: ' + err.message
  } finally {
    eppoImporting.value = false
    event.target.value = ''
  }
}

// On mount

onMounted(async () => {
  window.addEventListener('keydown', (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
      e.preventDefault()
      openGlobalSearch()
    }
  })

  // Check URL params for email verification feedback
  const urlParams = new URLSearchParams(window.location.search)
  if (urlParams.has('email_verified')) {
    const verified = urlParams.get('email_verified')
    if (verified === 'true') {
      authSuccess.value = currentLang.value === 'it'
        ? 'Email verificata con successo! Ora puoi accedere.'
        : 'Email verified successfully! You can now log in.'
      authError.value = ''
    } else {
      authError.value = currentLang.value === 'it'
        ? 'Link di attivazione non valido o scaduto.'
        : 'Activation link is invalid or expired.'
      authSuccess.value = ''
    }
    // Clean URL parameters
    const cleanUrl = window.location.protocol + "//" + window.location.host + window.location.pathname
    window.history.replaceState({ path: cleanUrl }, '', cleanUrl)
  }

  // Load self-registration configuration status
  await checkSelfRegistrationStatus()

  if (token.value) {
    if (currentUser.value && currentUser.value.must_change_password) {
      showMustChangePasswordModal.value = true
      isInitialLoading.value = false
    } else {
      await checkLicenseStatus()
      if (licenseValid.value) {
        await fetchData()
        await fetchMasterdataEPPOCodes()
      } else {
        isInitialLoading.value = false
      }
    }
  } else {
    isInitialLoading.value = false
  }
  
  // Try importing html5-qrcode dynamically
  try {
    const module = await import('html5-qrcode')
    Html5QrcodeScanner = module.Html5QrcodeScanner
  } catch (e) {
    console.warn('html5-qrcode not available, using barcode fallback')
  }
})

// Search Pesticides
async function searchPesticides(query) {
  if (query.length < 2) {
    pesticideSearchResults.value = []
    return
  }
  try {
    const res = await fetch(`${API_URL}/pesticides?search=${encodeURIComponent(query)}`)
    if (res.ok) {
      let results = await res.json()
      const inventoryRegNums = new Set(activeInventory.value.map(item => item.registration_number))
      results.sort((a, b) => {
        const aInInventory = inventoryRegNums.has(a.registration_number) ? 1 : 0
        const bInInventory = inventoryRegNums.has(b.registration_number) ? 1 : 0
        return bInInventory - aInInventory
      })
      pesticideSearchResults.value = results
    }
  } catch (err) {
    console.error(err)
  }
}

function showInventoryPesticidesOnFocus() {
  if (!pesticideSearch.value || pesticideSearch.value.trim() === '') {
    pesticideSearchResults.value = activeInventory.value.map(item => {
      const p = pesticides.value.find(pest => pest.registration_number === item.registration_number)
      return p || {
        registration_number: item.registration_number,
        commercial_name: item.commercial_name,
        active_substances: item.active_substances
      }
    })
  }
}

const isLocalPesticideSearch = ref(true)
const showTreatmentPesticideDropdown = ref(false)
let pesticideBlurTimer = null

function searchTreatmentPesticides(query) {
  if (pesticideBlurTimer) {
    clearTimeout(pesticideBlurTimer)
    pesticideBlurTimer = null
  }
  isLocalPesticideSearch.value = true
  showTreatmentPesticideDropdown.value = true
  const q = (query || '').trim().toLowerCase()
  const invItems = activeInventory.value.map(item => {
    const p = pesticides.value.find(pest => pest.registration_number === item.registration_number)
    return {
      ...(p || {}),
      registration_number: item.registration_number,
      commercial_name: p ? p.commercial_name : item.commercial_name,
      active_substances: p ? p.active_substances : item.active_substances,
      in_stock: true,
    }
  })
  if (!q) {
    pesticideSearchResults.value = invItems
    return
  }
  pesticideSearchResults.value = invItems.filter(p =>
    (p.commercial_name && p.commercial_name.toLowerCase().includes(q)) ||
    (p.active_substances && p.active_substances.toLowerCase().includes(q)) ||
    String(p.registration_number).includes(q)
  )
}

async function triggerGlobalPesticideSearch() {
  const q = (pesticideSearch.value || '').trim()
  if (q.length < 2) return
  isLocalPesticideSearch.value = false
  showTreatmentPesticideDropdown.value = true
  try {
    const res = await fetch(`${API_URL}/pesticides?search=${encodeURIComponent(q)}`)
    if (res.ok) {
      const results = await res.json()
      const inventoryRegNums = new Set(activeInventory.value.map(item => item.registration_number))
      const refDate = new Date(treatmentForm.value.treatment_date || new Date().toISOString().split('T')[0])
      // Exclude expired/revoked products ONLY if they are not in stock
      const filtered = results.filter(p => {
        if (inventoryRegNums.has(p.registration_number)) return true
        return !p.revocation_date || new Date(p.revocation_date) >= refDate
      })
      filtered.sort((a, b) => {
        const aIn = inventoryRegNums.has(a.registration_number) ? 1 : 0
        const bIn = inventoryRegNums.has(b.registration_number) ? 1 : 0
        return bIn - aIn
      })
      pesticideSearchResults.value = filtered.map(p => ({
        ...p,
        in_stock: inventoryRegNums.has(p.registration_number),
      }))
    }
  } catch (err) {
    console.error(err)
  }
}

function closePesticideDropdown() {
  if (pesticideBlurTimer) clearTimeout(pesticideBlurTimer)
  pesticideBlurTimer = setTimeout(() => {
    pesticideSearchResults.value = []
    showTreatmentPesticideDropdown.value = false
  }, 250)
}

const isLocalEppoSearch = ref(true)
let eppoBlurTimer = null

const showBbchDropdown = ref(false)
let bbchBlurTimer = null

const standardBbchStages = [
  { code: 'BBCH 00', it: 'Seme secco / Riposo vegetativo', en: 'Dry seed / Dormancy' },
  { code: 'BBCH 09', it: 'Emergenza / Germogliamento', en: 'Emergence / Bud burst' },
  { code: 'BBCH 11', it: 'Prima foglia distesa', en: 'First leaf unfolded' },
  { code: 'BBCH 15', it: '5 foglie distese', en: '5 leaves unfolded' },
  { code: 'BBCH 31', it: 'Inizio allungamento fusto / tralci', en: 'Beginning of stem elongation' },
  { code: 'BBCH 51', it: 'Comparsa infiorescenze / bottoni', en: 'Inflorescence emergence' },
  { code: 'BBCH 55', it: 'Bottoni fiorali ingrossati', en: 'Flower buds swollen' },
  { code: 'BBCH 61', it: 'Inizio fioritura (10% fiori aperti)', en: 'Beginning of flowering (10%)' },
  { code: 'BBCH 65', it: 'Piena fioritura (50% fiori aperti)', en: 'Full flowering (50%)' },
  { code: 'BBCH 69', it: 'Fine fioritura / Allegagione', en: 'End of flowering / Fruit set' },
  { code: 'BBCH 71', it: 'Inizio sviluppo frutti / acini', en: 'Fruit development begins' },
  { code: 'BBCH 75', it: 'Frutti / acini a metà dimensione', en: 'Fruits at 50% final size' },
  { code: 'BBCH 79', it: 'Chiusura grappolo / pre-invaiatura', en: 'Majority of fruits final size' },
  { code: 'BBCH 81', it: 'Inizio maturazione / invaiatura', en: 'Beginning of ripening / veraison' },
  { code: 'BBCH 85', it: 'Maturazione avanzata', en: 'Advanced ripening' },
  { code: 'BBCH 89', it: 'Maturazione di raccolta', en: 'Fully ripe for harvest' },
  { code: 'BBCH 91', it: 'Post-raccolta / riposo autunnale', en: 'Post-harvest / senescence' },
]

const filteredBbchStages = computed(() => {
  const q = (treatmentForm.value.bbch_stage || '').trim().toLowerCase()
  if (!q) return standardBbchStages
  return standardBbchStages.filter(s =>
    s.code.toLowerCase().includes(q) ||
    s.it.toLowerCase().includes(q) ||
    s.en.toLowerCase().includes(q)
  )
})

function openBbchDropdown() {
  if (bbchBlurTimer) {
    clearTimeout(bbchBlurTimer)
    bbchBlurTimer = null
  }
  showBbchDropdown.value = true
}

function closeBbchDropdown() {
  if (bbchBlurTimer) clearTimeout(bbchBlurTimer)
  bbchBlurTimer = setTimeout(() => {
    showBbchDropdown.value = false
  }, 200)
}

function selectBbchStage(stage) {
  treatmentForm.value.bbch_stage = stage.code
  showBbchDropdown.value = false
}

async function triggerGlobalEPPOSearch() {
  if (eppoBlurTimer) {
    clearTimeout(eppoBlurTimer)
    eppoBlurTimer = null
  }
  const query = (treatmentForm.value.eppo_crop_code || '').trim()
  if (query.length < 2) return
  isLocalEppoSearch.value = false
  showEppoDropdown.value = true
  try {
    const res = await fetch(`${API_URL}/eppo?q=${encodeURIComponent(query)}&type=crop`, {
      headers: { 'Authorization': `Bearer ${token.value}` }
    })
    if (res.ok) {
      const results = await res.json()
      const farmCodes = new Set(plotCrops.value.filter(c => c.status === 'active' && c.crop_eppo_code).map(c => c.crop_eppo_code))
      results.sort((a, b) => (farmCodes.has(b.code) ? 1 : 0) - (farmCodes.has(a.code) ? 1 : 0))
      eppoSearchResults.value = results.map(item => ({
        ...item,
        in_farm: farmCodes.has(item.code),
      }))
    }
  } catch (err) {
    console.error(err)
  }
}

// Search EPPO Crop Codes (Plants) - defaults to farm crops first
async function searchEPPOCodes(query) {
  if (eppoBlurTimer) {
    clearTimeout(eppoBlurTimer)
    eppoBlurTimer = null
  }
  const q = (query || '').toLowerCase().trim()
  isLocalEppoSearch.value = true
  showEppoDropdown.value = true

  const activeCrops = plotCrops.value.filter(c => c.status === 'active' && c.crop_eppo_code)
  const matchedCrops = q.length >= 1
    ? activeCrops.filter(c =>
        c.crop_eppo_code.toLowerCase().includes(q) ||
        c.crop_name.toLowerCase().includes(q)
      )
    : activeCrops

  const uniqueMatches = []
  const seenCodes = new Set()
  for (const crop of matchedCrops) {
    if (!seenCodes.has(crop.crop_eppo_code)) {
      seenCodes.add(crop.crop_eppo_code)
      uniqueMatches.push({
        code: crop.crop_eppo_code,
        scientific_name: crop.crop_name,
        italian_name: '',
        english_name: '',
        in_farm: true,
      })
    }
  }
  eppoSearchResults.value = uniqueMatches
}

function selectEPPOCode(item) {
  treatmentForm.value.eppo_crop_code = item.code
  selectedEppoCropName.value = `${item.italian_name || item.english_name || item.scientific_name} (${item.code})`
  showEppoDropdown.value = false
}

function closeCropEppoDropdown() {
  setTimeout(() => {
    eppoCodeSearchResults.value = []
  }, 250)
}

function closeTreatmentEppoDropdown() {
  if (eppoBlurTimer) clearTimeout(eppoBlurTimer)
  eppoBlurTimer = setTimeout(() => {
    showEppoDropdown.value = false
  }, 250)
}

let pestBlurTimer = null
const isLocalPestSearch = ref(true)

function getFavoritePestsStorageKey() {
  return `agrireg_fav_pests_${selectedFarmId.value || 'default'}`
}

const favoritePests = ref([])

function loadFavoritePests() {
  try {
    const raw = localStorage.getItem(getFavoritePestsStorageKey())
    favoritePests.value = raw ? JSON.parse(raw) : []
  } catch {
    favoritePests.value = []
  }
}

watch(selectedFarmId, () => {
  loadFavoritePests()
}, { immediate: true })

function getPestKey(item) {
  return (item.label || item.italian_name || item.english_name || item.scientific_name || item.code || '').trim().toLowerCase()
}

function isPestFavorite(item) {
  const key = getPestKey(item)
  return favoritePests.value.some(f => getPestKey(f) === key)
}

function toggleFavoritePest(item) {
  const key = getPestKey(item)
  if (!key) return
  const idx = favoritePests.value.findIndex(f => getPestKey(f) === key)
  if (idx >= 0) {
    favoritePests.value.splice(idx, 1)
  } else {
    favoritePests.value.unshift({
      code: item.code || '',
      label: item.label || item.italian_name || item.english_name || item.scientific_name,
      italian_name: item.italian_name || '',
      english_name: item.english_name || '',
      scientific_name: item.scientific_name || '',
    })
  }
  try {
    localStorage.setItem(getFavoritePestsStorageKey(), JSON.stringify(favoritePests.value))
  } catch (e) {
    console.error(e)
  }
  if (isLocalPestSearch.value) {
    searchPestEPPOCodes(treatmentForm.value.target_pest)
  }
}

function closeTreatmentPestDropdown() {
  if (pestBlurTimer) clearTimeout(pestBlurTimer)
  pestBlurTimer = setTimeout(() => {
    showPestDropdown.value = false
  }, 250)
}

// Search EPPO Pest Codes (Diseases / Pathogens) - defaults to favorites + farm history
function searchPestEPPOCodes(query) {
  if (pestBlurTimer) {
    clearTimeout(pestBlurTimer)
    pestBlurTimer = null
  }
  isLocalPestSearch.value = true
  showPestDropdown.value = true
  const q = (query || '').trim().toLowerCase()

  const countsMap = new Map()
  for (const t of (treatments.value || [])) {
    const label = (t.target_pest || '').trim()
    if (!label) continue
    const k = label.toLowerCase()
    const prev = countsMap.get(k)
    countsMap.set(k, { label, count: prev ? prev.count + 1 : 1 })
  }

  const combined = []
  const seen = new Set()

  // 1. Favorites first
  for (const fav of favoritePests.value) {
    const k = getPestKey(fav)
    if (!k || seen.has(k)) continue
    seen.add(k)
    const hist = countsMap.get(k)
    combined.push({
      code: fav.code || '',
      label: fav.label || fav.italian_name || fav.english_name || fav.scientific_name,
      italian_name: fav.italian_name || fav.label || '',
      english_name: fav.english_name || '',
      scientific_name: fav.scientific_name || '',
      count: hist ? hist.count : 0,
      is_favorite: true,
    })
  }

  // 2. Farm treatment history sorted by frequency
  const historyList = Array.from(countsMap.values()).sort((a, b) => b.count - a.count)
  for (const h of historyList) {
    const k = h.label.toLowerCase()
    if (seen.has(k)) continue
    seen.add(k)
    combined.push({
      code: '',
      label: h.label,
      italian_name: h.label,
      english_name: '',
      scientific_name: '',
      count: h.count,
      is_favorite: false,
    })
  }

  pestSearchResults.value = q
    ? combined.filter(item =>
        (item.label && item.label.toLowerCase().includes(q)) ||
        (item.code && item.code.toLowerCase().includes(q)) ||
        (item.scientific_name && item.scientific_name.toLowerCase().includes(q))
      )
    : combined
}

async function triggerGlobalPestSearch() {
  const query = (treatmentForm.value.target_pest || '').trim()
  if (query.length < 2) return
  if (pestBlurTimer) {
    clearTimeout(pestBlurTimer)
    pestBlurTimer = null
  }
  isLocalPestSearch.value = false
  showPestDropdown.value = true
  try {
    const res = await fetch(`${API_URL}/eppo?q=${encodeURIComponent(query)}&type=pest`, {
      headers: { 'Authorization': `Bearer ${token.value}` }
    })
    if (res.ok) {
      pestSearchResults.value = await res.json()
    }
  } catch (err) {
    console.error(err)
  }
}

function selectPestEPPOCode(item) {
  const name = item.label || item.italian_name || item.english_name || item.scientific_name
  treatmentForm.value.target_pest = name
  selectedPestName.value = item.code ? `${name} (${item.code})` : name
  showPestDropdown.value = false
}

function formatEppoType(type) {
  if (!type) return '-'
  const t = type.toUpperCase()
  
  if (currentLang.value === 'it') {
    switch (t) {
      case 'PFL': return '🌱 Pianta / Coltura'
      case 'GAF':
      case 'FUN': return '🍄 Fungo'
      case 'INS': return '🐛 Insetto'
      case 'BAC': return '🧫 Batterio'
      case 'VIR': return '🧬 Virus'
      case 'NEM': return '🪱 Nematode'
      case 'MOL': return '🐌 Mollusco'
      case 'AMP': return '🐦 Animale nocivo'
      default: return `🦠 Patogeno / Altro (${type})`
    }
  } else {
    switch (t) {
      case 'PFL': return '🌱 Plant / Crop'
      case 'GAF':
      case 'FUN': return '🍄 Fungus'
      case 'INS': return '🐛 Insect'
      case 'BAC': return '🧫 Bacterium'
      case 'VIR': return '🧬 Virus'
      case 'NEM': return '🪱 Nematode'
      case 'MOL': return '🐌 Mollusc'
      case 'AMP': return '🐦 Animal pest'
      default: return `🦠 Pathogen / Other (${type})`
    }
  }
}


// Handle Form Submissions
async function submitFarm() {
  try {
    const res = await fetch(`${API_URL}/farms`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(farmForm.value)
    })
    if (res.ok) {
      const newFarm = await res.json()
      farms.value.push(newFarm)
      selectedFarmId.value = newFarm.id
      showFarmModal.value = false
      farmForm.value = { company_name: '', vat_number: '', tax_code: '', owner_name: '', address: '', municipality: '', postal_code: '', province: '' }
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
}

function openEditFarmModal() {
  if (!activeFarm.value) return
  editFarmForm.value = {
    id: activeFarm.value.id,
    company_name: activeFarm.value.company_name,
    vat_number: activeFarm.value.vat_number || '',
    tax_code: activeFarm.value.tax_code || '',
    owner_name: activeFarm.value.owner_name,
    address: activeFarm.value.address || '',
    municipality: activeFarm.value.municipality,
    postal_code: activeFarm.value.postal_code,
    province: activeFarm.value.province,
    farm_type: activeFarm.value.farm_type || 'professional'
  }
  showEditFarmModal.value = true
}

async function submitEditFarm() {
  try {
    const res = await fetch(`${API_URL}/farms/${editFarmForm.value.id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(editFarmForm.value)
    })
    if (res.ok) {
      const updatedFarm = await res.json()
      const index = farms.value.findIndex(f => f.id === updatedFarm.id)
      if (index !== -1) {
        farms.value[index] = updatedFarm
      }
      showEditFarmModal.value = false
      alert(t('successFarmUpdated'))
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
}

function openAddOperatorModal() {
  editingOperatorId.value = ''
  operatorForm.value = {
    name: '',
    license_number: '',
    license_expiration_date: '',
    fiscal_code: '',
    phone_number: '',
    email: '',
    operator_type: 'dipendente',
    license_issuance_date: '',
    license_attachment_path: '',
    medical_expiration_date: '',
    safety_course_expiration_date: '',
    no_license_pfnpo: false,
    is_active: true
  }
  isUploadingLicense.value = false
  licenseUploadSuccess.value = false
  showOperatorModal.value = true
}

function editOperator(o) {
  editingOperatorId.value = o.id
  operatorForm.value = {
    name: o.name,
    license_number: o.license_number,
    license_expiration_date: o.license_expiration_date,
    fiscal_code: o.fiscal_code || '',
    phone_number: o.phone_number || '',
    email: o.email || '',
    operator_type: o.operator_type || 'dipendente',
    license_issuance_date: o.license_issuance_date || '',
    license_attachment_path: o.license_attachment_path || '',
    medical_expiration_date: o.medical_expiration_date || '',
    safety_course_expiration_date: o.safety_course_expiration_date || '',
    no_license_pfnpo: Boolean(o.no_license_pfnpo),
    is_active: o.is_active !== undefined ? o.is_active : true
  }
  isUploadingLicense.value = false
  licenseUploadSuccess.value = o.license_attachment_path ? true : false
  showOperatorModal.value = true
}

const isUploadingLicense = ref(false)
const licenseUploadSuccess = ref(false)

async function onLicenseFileChange(event) {
  const file = event.target.files[0]
  if (!file) return

  isUploadingLicense.value = true
  licenseUploadSuccess.value = false

  try {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('farm_id', selectedFarmId.value)
    formData.append('category', 'licenses')

    const res = await fetch(`${API_URL}/storage/upload`, {
      method: 'POST',
      body: formData
    })

    if (res.ok) {
      const data = await res.json()
      operatorForm.value.license_attachment_path = data.file_path
      licenseUploadSuccess.value = true
    } else {
      const err = await res.json()
      alert(err.error || t('errGenericApi'))
    }
  } catch (err) {
    alert(err.message)
  } finally {
    isUploadingLicense.value = false
  }
}

async function downloadLicense(path) {
  try {
    const res = await fetch(`${API_URL}/storage/url?path=${encodeURIComponent(path)}`)
    if (res.ok) {
      const data = await res.json()
      window.open(data.url, '_blank')
    } else {
      const err = await res.json()
      alert(err.error || t('errGenericApi'))
    }
  } catch (err) {
    alert(err.message)
  }
}

async function deleteOperator(id) {
  if (!confirm(t('confirmDeleteOperator'))) return
  try {
    const res = await fetch(`${API_URL}/operators?id=${id}&farm_id=${selectedFarmId.value}`, {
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

async function submitOperator() {
  try {
    const data = { ...operatorForm.value, farm_id: selectedFarmId.value }
    let res
    if (editingOperatorId.value) {
      data.id = editingOperatorId.value
      res = await fetch(`${API_URL}/operators`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    } else {
      res = await fetch(`${API_URL}/operators`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    }
    if (res.ok) {
      showOperatorModal.value = false
      editingOperatorId.value = ''
      operatorForm.value = {
        name: '',
        license_number: '',
        license_expiration_date: '',
        fiscal_code: '',
        phone_number: '',
        email: '',
        operator_type: 'dipendente',
        license_issuance_date: '',
        license_attachment_path: '',
        medical_expiration_date: '',
        safety_course_expiration_date: '',
        is_active: true
      }
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
}

function openAddSprayerModal() {
  editingSprayerId.value = ''
  sprayerForm.value = { brand: '', model: '', last_calibration_date: '', average_water_volume: 300, sprayer_type: '', tank_capacity_liters: null, serial_number: '', calibration_certificate_num: '', next_calibration_date: '' }
  showSprayerModal.value = true
}

function editSprayer(s) {
  editingSprayerId.value = s.id
  sprayerForm.value = {
    brand: s.brand,
    model: s.model,
    last_calibration_date: s.last_calibration_date,
    average_water_volume: s.average_water_volume,
    sprayer_type: s.sprayer_type || '',
    tank_capacity_liters: s.tank_capacity_liters || null,
    serial_number: s.serial_number || '',
    calibration_certificate_num: s.calibration_certificate_num || '',
    next_calibration_date: s.next_calibration_date || ''
  }
  showSprayerModal.value = true
}

async function deleteSprayer(id) {
  if (!confirm(t('confirmDeleteSprayer'))) return
  try {
    const res = await fetch(`${API_URL}/sprayers?id=${id}&farm_id=${selectedFarmId.value}`, {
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

async function submitSprayer() {
  try {
    const data = { ...sprayerForm.value, farm_id: selectedFarmId.value }
    let res
    if (editingSprayerId.value) {
      data.id = editingSprayerId.value
      res = await fetch(`${API_URL}/sprayers`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    } else {
      res = await fetch(`${API_URL}/sprayers`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    }
    if (res.ok) {
      showSprayerModal.value = false
      editingSprayerId.value = ''
      sprayerForm.value = { brand: '', model: '', last_calibration_date: '', average_water_volume: 300, sprayer_type: '', tank_capacity_liters: null, serial_number: '', calibration_certificate_num: '', next_calibration_date: '' }
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
}

const {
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
} = useWasteDisposals({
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
})

watch(showWasteDisposalModal, (newVal) => {
  if (!newVal) {
    associatedPurchaseId.value = null
  }
})
const {
  harvests,
  harvestYearFilter,
  harvestSearch,
  showHarvestModal,
  editingHarvestId,
  harvestForm,
  toKgEquivalent,
  computeHarvestYield,
  harvestYears,
  filteredHarvests,
  harvestSummaryMetrics,
  getHarvestSafetyWarning,
  openAddHarvestModal,
  editHarvest,
  onHarvestPlotCropChange,
  submitHarvest,
  deleteHarvest,
  exportHarvestsCSV,
  harvestCropFilter,
  harvestCrops,
  harvestModalSafetyWarning,
  harvestModalYieldPreview,
  harvestPlotCropsOptions,
  harvestYearlySummary,
  showHarvestYearlySummary,
} = useHarvests({
  API_URL,
  currentLang,
  selectedFarmId,
  plots,
  treatments,
  getPlotCrops,
  apiError,
  apiSuccess,
  pesticides,
  plotCrops,
})

const {
  agronomicLogs,
  agronomicCategoryFilter,
  agronomicPlotFilter,
  agronomicYearFilter,
  agronomicSearch,
  showAgronomicModal,
  editingAgronomicId,
  agronomicForm,
  agronomicCategories,
  agronomicCategoryPresets,
  getAgronomicCategoryInfo,
  agronomicYears,
  filteredAgronomicLogs,
  computeLogNitrogenKg,
  agronomicModalNitrogenPreview,
  openAddAgronomicModal,
  editAgronomicLog,
  onAgronomicCategoryChange,
  submitAgronomicLog,
  deleteAgronomicLog,
  exportAgronomicLogsCSV,
  openAddFertilizationModal,
  exportZvnFertilizationsCSV,
  agronomicSummaryMetrics,
  zvnFertilizationsList,
  zvnOnlyFilter,
  zvnPlotBalances,
  zvnSummaryMetrics,
  zvnYearFilter,
} = useAgronomic({
  API_URL,
  currentLang,
  selectedFarmId,
  plots,
  tractors,
  operators,
  fetchData,
  apiError,
  apiSuccess,
  onAgronomicLogCreated: (createdLog) => linkAgronomicLogToPendingTask(createdLog),
})

const {
  fieldTasks,
  fieldTaskSearch,
  fieldTaskStatusFilter,
  fieldTaskPriorityFilter,
  fieldTaskCategoryFilter,
  fieldTaskCategoriesInUse,
  fieldTaskCategorySuggestions,
  filteredFieldTasks,
  fieldTaskMetrics,
  showFieldTaskModal,
  editingFieldTaskId,
  fieldTaskForm,
  pendingDiaryTask,
  openAddFieldTaskModal,
  editFieldTask,
  onFieldTaskPlotChange,
  submitFieldTask,
  updateFieldTaskStatus,
  deleteFieldTask,
  sendTaskToAgronomicDiary,
  linkAgronomicLogToPendingTask,
} = useFieldTasks({
  API_URL,
  currentLang,
  selectedFarmId,
  plots,
  agronomicForm,
  editingAgronomicId,
  showAgronomicModal,
  fetchData,
  t,
})

const {
  machineryMaintenance,
  maintenanceAssetFilter,
  maintenanceTypeFilter,
  maintenanceSearch,
  showMaintenanceModal,
  editingMaintenanceId,
  maintenanceAssetChoice,
  maintenanceForm,
  maintenanceTypes,
  getMaintenanceTypeInfo,
  getMaintenanceAssetName,
  filteredMaintenance,
  maintenanceSummaryMetrics,
  unifiedDeadlines,
  urgentDeadlinesCount,
  onMaintenanceAssetChange,
  openAddMaintenanceModal,
  openQuickMaintenanceForDeadline,
  editMaintenance,
  submitMaintenance,
  deleteMaintenance,
  exportMaintenanceCSV,
  deadlineCategoryFilter,
  deadlineStatusFilter,
  filteredUnifiedDeadlines,
} = useMaintenance({
  API_URL,
  currentLang,
  selectedFarmId,
  isHobbyist,
  tractors,
  sprayers,
  operators,
  purchases,
  activeTab,
  fetchData,
  apiError,
  apiSuccess,
  plots,
  fieldTasks,
})

const {
  farmTransactions,
  financeTypeFilter,
  financeCategoryFilter,
  financeSearch,
  financeYearFilter,
  showTransactionModal,
  editingTransactionId,
  transactionForm,
  incomeCategories,
  expenseCategories,
  availableModalFinanceCategories,
  getFinanceCategoryInfo,
  combinedFinancialEntries,
  financeYears,
  filteredFinancialEntries,
  financeSummaryMetrics,
  financeExpenseBreakdown,
  financeYearlyComparison,
  openAddTransactionModal,
  onTransactionTypeChange,
  editTransaction,
  submitTransaction,
  deleteTransaction,
  exportTransactionsCSV,
} = useFinances({
  API_URL,
  currentLang,
  selectedFarmId,
  isHobbyist,
  plots,
  machineryMaintenance,
  harvests,
  getMaintenanceAssetName,
  toKgEquivalent,
  apiError,
  apiSuccess,
})
async function deleteCatalogPesticide(regNum) {
  if (!confirm(currentLang.value === 'it'
    ? `Sei sicuro di voler eliminare il fitofarmaco Reg. ${regNum} dal catalogo di riferimento?`
    : `Are you sure you want to delete pesticide Reg. ${regNum} from the reference catalog?`)) {
    return
  }
  try {
    const res = await fetch(`${API_URL}/pesticides?registration_number=${regNum}`, {
      method: 'DELETE'
    })
    if (res.ok) {
      pesticides.value = pesticides.value.filter(p => p.registration_number !== regNum)
      if (totalPesticidesCount.value > 0) totalPesticidesCount.value--
    } else {
      const errData = await res.json().catch(() => ({}))
      alert(errData.error || t('errGenericApi'))
    }
  } catch (err) {
    alert(err.message)
  }
}

async function deleteEppoCode(code) {
  if (!confirm(currentLang.value === 'it'
    ? `Sei sicuro di voler eliminare il codice EPPO ${code} dalla banca dati?`
    : `Are you sure you want to delete EPPO code ${code}?`)) {
    return
  }
  try {
    const res = await fetch(`${API_URL}/eppo?code=${encodeURIComponent(code)}`, {
      method: 'DELETE'
    })
    if (res.ok) {
      masterdataEppoResults.value = masterdataEppoResults.value.filter(e => e.code !== code)
      if (totalEPPOCount.value > 0) totalEPPOCount.value--
    } else {
      const errData = await res.json().catch(() => ({}))
      alert(errData.error || t('errGenericApi'))
    }
  } catch (err) {
    alert(err.message)
  }
}

function openAddTractorModal() {
  editingTractorId.value = ''
  tractorForm.value = { brand: '', model: '', license_plate: '', serial_number: '', year: null, power_hp: null, traction_type: '4WD', fuel_type: 'Gasolio', hourly_consumption: null, insurance_expiration_date: '', last_revision_date: '', next_revision_date: '', uma_code: '', working_hours: 0, last_service_hours: null, next_service_hours: null, status: 'Attivo' }
  showTractorModal.value = true
}

function editTractor(t) {
  editingTractorId.value = t.id
  tractorForm.value = {
    brand: t.brand,
    model: t.model,
    license_plate: t.license_plate || '',
    serial_number: t.serial_number || '',
    year: t.year || null,
    power_hp: t.power_hp || null,
    traction_type: t.traction_type || '4WD',
    fuel_type: t.fuel_type || 'Gasolio',
    hourly_consumption: t.hourly_consumption || null,
    insurance_expiration_date: t.insurance_expiration_date || '',
    last_revision_date: t.last_revision_date || '',
    next_revision_date: t.next_revision_date || '',
    uma_code: t.uma_code || '',
    working_hours: t.working_hours || 0,
    last_service_hours: t.last_service_hours || null,
    next_service_hours: t.next_service_hours || null,
    status: t.status || 'Attivo'
  }
  showTractorModal.value = true
}

async function deleteTractor(id) {
  if (!confirm(t('confirmDeleteTractor'))) return
  try {
    const res = await fetch(`${API_URL}/tractors?id=${id}&farm_id=${selectedFarmId.value}`, {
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

async function submitTractor() {
  try {
    const data = { ...tractorForm.value, farm_id: selectedFarmId.value }
    data.year = data.year ? parseInt(data.year) : null
    data.power_hp = data.power_hp ? parseFloat(data.power_hp) : null
    data.hourly_consumption = data.hourly_consumption ? parseFloat(data.hourly_consumption) : null
    data.working_hours = data.working_hours ? parseFloat(data.working_hours) : 0
    data.last_service_hours = data.last_service_hours ? parseFloat(data.last_service_hours) : null
    data.next_service_hours = data.next_service_hours ? parseFloat(data.next_service_hours) : null

    let res
    if (editingTractorId.value) {
      data.id = editingTractorId.value
      res = await fetch(`${API_URL}/tractors`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    } else {
      res = await fetch(`${API_URL}/tractors`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    }
    if (res.ok) {
      showTractorModal.value = false
      editingTractorId.value = ''
      tractorForm.value = { brand: '', model: '', license_plate: '', serial_number: '', year: null, power_hp: null, traction_type: '4WD', fuel_type: 'Gasolio', hourly_consumption: null, insurance_expiration_date: '', last_revision_date: '', next_revision_date: '', uma_code: '', working_hours: 0, last_service_hours: null, next_service_hours: null, status: 'Attivo' }
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
}

function getTractorStatus(t) {
  if (!t) return 'ok'
  const now = new Date()
  let status = 'ok'
  
  if (t.insurance_expiration_date) {
    const insExp = new Date(t.insurance_expiration_date)
    const diffTime = insExp - now
    const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
    if (diffDays <= 0) {
      return 'expired_insurance'
    } else if (diffDays <= 30) {
      status = 'warning_insurance'
    }
  }

  if (t.next_revision_date) {
    const revExp = new Date(t.next_revision_date)
    const diffTime = revExp - now
    const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
    if (diffDays <= 0) {
      return 'expired_revision'
    } else if (diffDays <= 60 && status !== 'warning_insurance') {
      status = 'warning_revision'
    }
  }

  return status
}

function getCardStyleForTractor(t) {
  const status = getTractorStatus(t)
  if (status.startsWith('expired_')) {
    return 'border-left: 5px solid #ef5350; background: #fffcfc;'
  } else if (status.startsWith('warning_')) {
    return 'border-left: 5px solid #ffb74d; background: #fffdfa;'
  }
  return 'border-left: 5px solid var(--primary);'
}

const {
  getGoogleMapsLinkForWKT,
  viewPlotMap,
  initLeafletMap,
  closeMapModal,
  openDrawModal,
  closeDrawModal,
  calculatePolygonAreaHectares,
  initLeafletDrawMap,
  applyDrawnPolygon,
} = useLeafletMap({
  currentLang,
  farms,
  selectedFarmId,
  plotForm,
  cropForm,
  showMapModal,
  activeMapPlot,
  showDrawModal,
  drawingContext,
  plots,
  parentPlotGeometry,
})
async function searchEppoByCode() {
  const query = cropForm.value.crop_eppo_code.trim()
  if (query.length < 2) {
    eppoCodeSearchResults.value = []
    return
  }
  try {
    const res = await fetch(`${API_URL}/eppo?q=${encodeURIComponent(query)}&type=crop`, {
      headers: { 'Authorization': `Bearer ${token.value}` }
    })
    if (res.ok) {
      eppoCodeSearchResults.value = (await res.json()) || []
    }
  } catch (err) {
    console.error('Failed to search EPPO by code:', err)
  }
}

function selectEppoCropFromCodeSearch(item) {
  cropForm.value.crop_eppo_code = item.code
  if (!cropForm.value.crop_name) {
    cropForm.value.crop_name = item.italian_name || item.english_name || item.scientific_name
  }
  eppoCodeSearchResults.value = []
}

function openAddPlotModal() {
  editingPlotId.value = ''
  plotForm.value = { 
    name: '', 
    gsaa_code: '', 
    municipality: '', 
    cadastral_sheet: '', 
    cadastral_parcel: '', 
    area_hectares: 0, 
    soil_type: '', 
    irrigation_type: '', 
    cultivation_regime: '', 
    is_nitrate_vulnerable: false, 
    possession_type: 'Proprietà',
    contract_registration_number: '',
    contract_start_date: '',
    contract_end_date: '',
    wkt_geom: '' 
  }
  showPlotModal.value = true
}

function editPlot(p) {
  editingPlotId.value = p.id
  plotForm.value = {
    name: p.name,
    gsaa_code: p.gsaa_code || '',
    municipality: p.municipality,
    cadastral_sheet: p.cadastral_sheet,
    cadastral_parcel: p.cadastral_parcel,
    area_hectares: p.area_hectares,
    soil_type: p.soil_type || '',
    irrigation_type: p.irrigation_type || '',
    cultivation_regime: p.cultivation_regime || '',
    is_nitrate_vulnerable: !!p.is_nitrate_vulnerable,
    possession_type: p.possession_type || 'Proprietà',
    contract_registration_number: p.contract_registration_number || '',
    contract_start_date: p.contract_start_date || '',
    contract_end_date: p.contract_end_date || '',
    wkt_geom: p.wkt_geom || ''
  }
  showPlotModal.value = true
}

async function deletePlot(id) {
  if (!confirm(currentLang.value === 'it' ? 'Sei sicuro di voler eliminare questo lotto di terreno?' : 'Are you sure you want to delete this land plot?')) return
  try {
    const res = await fetch(`${API_URL}/plots?id=${id}`, {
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

async function submitPlot() {
  try {
    const data = { ...plotForm.value, farm_id: selectedFarmId.value }
    if (data.wkt_geom === '') delete data.wkt_geom
    
    let res
    if (editingPlotId.value) {
      data.id = editingPlotId.value
      res = await fetch(`${API_URL}/plots`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    } else {
      res = await fetch(`${API_URL}/plots`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    }
    
    if (res.ok) {
      showPlotModal.value = false
      editingPlotId.value = ''
      plotForm.value = { 
        name: '', 
        gsaa_code: '', 
        municipality: '', 
        cadastral_sheet: '', 
        cadastral_parcel: '', 
        area_hectares: 0, 
        soil_type: '', 
        irrigation_type: '', 
        cultivation_regime: '', 
        is_nitrate_vulnerable: false, 
        possession_type: 'Proprietà',
        contract_registration_number: '',
        contract_start_date: '',
        contract_end_date: '',
        wkt_geom: '' 
      }
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
}

const {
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
  sianSelectedPlots,
  sianSelectedTractors,
} = useSian({
  API_URL,
  currentLang,
  selectedFarmId,
  farms,
  plots,
  tractors,
  activeTab,
  fetchData,
})
async function fetchPlotCrops() {
  try {
    const res = await fetch(`${API_URL}/plots/crops?farm_id=${selectedFarmId.value}`)
    if (res.ok) {
      plotCrops.value = (await res.json()) || []
    }
  } catch (err) {
    console.error('Failed to fetch plot crops:', err)
  }
}

function openAddCropModal(plot) {
  editingCropId.value = ''
  selectedPlotForCrops.value = plot
  cropForm.value = {
    plot_id: plot.id,
    crop_name: '',
    crop_eppo_code: '',
    area_hectares: 0,
    sowing_date: new Date().toISOString().split('T')[0],
    harvest_date: '',
    status: 'active',
    wkt_geom: ''
  }
  cropSearchQuery.value = ''
  cropSearchResults.value = []
  eppoCodeSearchResults.value = []
  showCropModal.value = true
}

function editCrop(crop, plot) {
  editingCropId.value = crop.id
  selectedPlotForCrops.value = plot
  cropForm.value = {
    plot_id: crop.plot_id,
    crop_name: crop.crop_name,
    crop_eppo_code: crop.crop_eppo_code || '',
    area_hectares: crop.area_hectares,
    sowing_date: crop.sowing_date,
    harvest_date: crop.harvest_date || '',
    status: crop.status,
    wkt_geom: crop.wkt_geom || ''
  }
  cropSearchQuery.value = crop.crop_name
  cropSearchResults.value = []
  eppoCodeSearchResults.value = []
  showCropModal.value = true
}

async function deleteCrop(id) {
  if (!confirm(t('confirmDeleteCrop'))) return
  try {
    const res = await fetch(`${API_URL}/plots/crops?id=${id}&farm_id=${selectedFarmId.value}`, {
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

async function submitCrop() {
  try {
    const data = { ...cropForm.value }
    if (data.harvest_date === '') delete data.harvest_date
    
    let res
    if (editingCropId.value) {
      data.id = editingCropId.value
      res = await fetch(`${API_URL}/plots/crops`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    } else {
      res = await fetch(`${API_URL}/plots/crops`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    }
    
    if (res.ok) {
      showCropModal.value = false
      editingCropId.value = ''
      selectedPlotForCrops.value = null
      await fetchData()
    } else {
      const errData = await res.json()
      alert(errData.error || t('errGenericApi'))
    }
  } catch (err) {
    alert(err.message)
  }
}

async function searchEppoCrops() {
  const query = cropSearchQuery.value.trim()
  if (query.length < 2) {
    cropSearchResults.value = []
    return
  }
  try {
    const res = await fetch(`${API_URL}/eppo?q=${encodeURIComponent(query)}&type=crop`, {
      headers: { 'Authorization': `Bearer ${token.value}` }
    })
    if (res.ok) {
      cropSearchResults.value = (await res.json()) || []
    }
  } catch (err) {
    console.error('Failed to search EPPO crops:', err)
  }
}

function selectEppoCropForForm(item) {
  cropForm.value.crop_name = item.scientific_name + (item.italian_name ? ` (${item.italian_name})` : '')
  cropForm.value.crop_eppo_code = item.code
  cropSearchResults.value = []
  cropSearchQuery.value = cropForm.value.crop_name
}

function getPlotCrops(plotId) {
  return plotCrops.value.filter(c => c.plot_id === plotId)
}

function getPlotFreeArea(plot) {
  const activeArea = plotCrops.value
    .filter(c => c.plot_id === plot.id && c.status === 'active')
    .reduce((sum, c) => sum + c.area_hectares, 0)
  return Math.max(0, plot.area_hectares - activeArea)
}

function getTreatmentArea(t_item) {
  if (t_item.eppo_crop_code) {
    let crop = plotCrops.value.find(c => c.plot_id === t_item.plot_id && c.crop_eppo_code === t_item.eppo_crop_code && c.status === 'active')
    if (!crop) {
      crop = plotCrops.value.find(c => c.plot_id === t_item.plot_id && c.crop_eppo_code === t_item.eppo_crop_code)
    }
    if (crop) return crop.area_hectares
  }
  const plot = plots.value.find(p => p.id === t_item.plot_id)
  return plot ? plot.area_hectares : 0
}

function getTreatmentCropSuffix(t_item) {
  if (t_item.eppo_crop_code) {
    let crop = plotCrops.value.find(c => c.plot_id === t_item.plot_id && c.crop_eppo_code === t_item.eppo_crop_code && c.status === 'active')
    if (!crop) {
      crop = plotCrops.value.find(c => c.plot_id === t_item.plot_id && c.crop_eppo_code === t_item.eppo_crop_code)
    }
    if (crop) {
      // Split to avoid double parenthesized code
      const nameOnly = crop.crop_name.split(' (')[0]
      return ` (${nameOnly})`
    }
  }
  return ''
}

async function submitPurchase() {
  try {
    const data = { ...purchaseForm.value, farm_id: selectedFarmId.value }
    let res
    if (editingPurchaseId.value) {
      data.id = editingPurchaseId.value
      res = await fetch(`${API_URL}/purchases`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    } else {
      res = await fetch(`${API_URL}/purchases`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    }
    if (res.ok) {
      showPurchaseModal.value = false
      editingPurchaseId.value = ''
      purchaseForm.value = { purchase_date: new Date().toISOString().split('T')[0], registration_number: null, purchased_quantity: 0, invoice_number: '', expiration_date: '', status: 'in_stock', discharge_date: '' }
      pesticideSearch.value = ''
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
}

function editPurchase(p) {
  editingPurchaseId.value = p.id
  purchaseForm.value = {
    purchase_date: p.purchase_date,
    registration_number: p.registration_number,
    purchased_quantity: p.purchased_quantity,
    invoice_number: p.invoice_number,
    expiration_date: p.expiration_date || '',
    status: p.status || 'in_stock',
    discharge_date: p.discharge_date || ''
  }
  pesticideSearch.value = pesticides.value.find(pest => pest.registration_number === p.registration_number)?.commercial_name || ''
  showPurchaseModal.value = true
}

function onPurchaseStatusChange() {
  if (purchaseForm.value.status === 'removed') {
    if (!purchaseForm.value.discharge_date) {
      purchaseForm.value.discharge_date = new Date().toISOString().split('T')[0]
    }
  } else {
    purchaseForm.value.discharge_date = ''
  }
}

async function deletePurchase(id) {
  if (!confirm(currentLang.value === 'it' ? 'Sei sicuro di voler eliminare questo acquisto?' : 'Are you sure you want to delete this purchase?')) return
  try {
    const res = await fetch(`${API_URL}/purchases?id=${id}&farm_id=${selectedFarmId.value}`, {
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

// Submit Treatment (with Edit and Offline capability)
async function submitTreatment() {
  treatmentModalError.value = ''
  
  if (isPesticideRevoked.value) {
    treatmentModalError.value = t('errRevokedBlocked')
    return
  }
  if (isOperatorLicenseExpired.value) {
    treatmentModalError.value = t('errLicenseExpired')
    return
  }
  if (isPlotLeaseExpired.value) {
    treatmentModalError.value = currentLang.value === 'it' 
      ? 'CRITICAL COMPLIANCE VIOLATION: Il contratto di affitto/comodato del terreno risulta scaduto alla data del trattamento.' 
      : 'CRITICAL COMPLIANCE VIOLATION: The lease contract for the selected plot has expired on the treatment date.'
    return
  }
  if (isPlotLeaseNotStarted.value) {
    treatmentModalError.value = currentLang.value === 'it' 
      ? 'CRITICAL COMPLIANCE VIOLATION: Il contratto di affitto/comodato del terreno non è ancora iniziato alla data del trattamento.' 
      : 'CRITICAL COMPLIANCE VIOLATION: The lease contract for the selected plot has not started on the treatment date.'
    return
  }
  if (isSprayerCalibrationExpired.value) {
    treatmentModalError.value = t('errSprayerCalibrationExpired')
    return
  }

  if (treatmentValidationErrors.value.length > 0) {
    showSubmitValidationErrors.value = true
    return
  }

  const data = { ...treatmentForm.value, farm_id: selectedFarmId.value }
  const isEditing = !!editingTreatmentId.value
  
  if (!isOnline.value) {
    if (isEditing) {
      if (editingTreatmentId.value.startsWith('offline-')) {
        const idx = offlineTreatments.value.findIndex(item => item.id === editingTreatmentId.value)
        if (idx !== -1) {
          offlineTreatments.value[idx] = {
            ...offlineTreatments.value[idx],
            ...data,
            safe_harvest_date: calculatedSafeHarvestDate.value,
            alert_late_recording: isTreatmentDateLate.value
          }
          localStorage.setItem('offline_treatments', JSON.stringify(offlineTreatments.value))
          showTreatmentModal.value = false
          resetTreatmentForm()
          apiSuccess.value = 'Offline treatment updated locally.'
        }
      } else {
        treatmentModalError.value = 'Cannot edit server-saved treatments while offline.'
      }
      return
    }

    // Offline mode: store in local storage buffer
    const localData = {
      ...data,
      id: 'offline-' + Date.now(),
      created_at: new Date().toISOString(),
      offline: true,
      safe_harvest_date: calculatedSafeHarvestDate.value,
      alert_late_recording: isTreatmentDateLate.value
    }
    offlineTreatments.value.push(localData)
    localStorage.setItem('offline_treatments', JSON.stringify(offlineTreatments.value))
    showTreatmentModal.value = false
    resetTreatmentForm()
    apiSuccess.value = t('workingOffline') + ': Treatment saved locally.'
    return
  }

  try {
    const url = isEditing ? `${API_URL}/treatments/${editingTreatmentId.value}` : `${API_URL}/treatments`
    const method = isEditing ? 'PUT' : 'POST'
    const res = await fetch(url, {
      method: method,
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    if (res.ok) {
      showTreatmentModal.value = false
      resetTreatmentForm()
      apiSuccess.value = isEditing ? t('successTreatmentUpdated') : t('successTreatment')
      await fetchData()
    } else {
      const errData = await res.json()
      treatmentModalError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    if (isEditing) {
      treatmentModalError.value = 'Failed to connect to server.'
      return
    }
    treatmentModalError.value = 'Network error. Saving to offline buffer.'
    // Network failed, save offline
    const localData = {
      ...data,
      id: 'offline-' + Date.now(),
      created_at: new Date().toISOString(),
      offline: true,
      safe_harvest_date: calculatedSafeHarvestDate.value,
      alert_late_recording: isTreatmentDateLate.value
    }
    offlineTreatments.value.push(localData)
    localStorage.setItem('offline_treatments', JSON.stringify(offlineTreatments.value))
    showTreatmentModal.value = false
    resetTreatmentForm()
  }
}

function resetTreatmentForm() {
  treatmentForm.value = { plot_id: '', operator_id: '', sprayer_id: '', tractor_id: '', treatment_date: new Date().toISOString().split('T')[0], start_time: '', registration_number: null, total_quantity_used: 0, dosage_per_hectare: 0, target_pest: '', eppo_crop_code: '', bbch_stage: '', is_contractor: false, contractor_name: '', notes: '' }
  selectedPlotCropId.value = ''
  isDosageManuallyEdited.value = false
  isLocalEppoSearch.value = false
  selectedPesticideForBarcode.value = null
  editingTreatmentId.value = ''
  selectedPesticide.value = null
  selectedOperator.value = null
  pesticideSearch.value = ''
  treatmentModalError.value = ''
  showSubmitValidationErrors.value = false
  eppoSearchQuery.value = ''
  eppoSearchResults.value = []
  showEppoDropdown.value = false
  selectedEppoCropName.value = ''
  pestSearchQuery.value = ''
  pestSearchResults.value = []
  showPestDropdown.value = false
  selectedPestName.value = ''
}

function editTreatment(treatment) {
  editingTreatmentId.value = treatment.id
  isDosageManuallyEdited.value = true
  selectedPlotCropId.value = ''
  treatmentForm.value = {
    plot_id: treatment.plot_id,
    operator_id: treatment.operator_id,
    sprayer_id: treatment.sprayer_id || '',
    tractor_id: treatment.tractor_id || '',
    treatment_date: treatment.treatment_date,
    start_time: treatment.start_time || '',
    registration_number: treatment.registration_number,
    total_quantity_used: treatment.total_quantity_used,
    dosage_per_hectare: treatment.dosage_per_hectare,
    target_pest: treatment.target_pest,
    eppo_crop_code: treatment.eppo_crop_code,
    bbch_stage: treatment.bbch_stage || '',
    is_contractor: treatment.is_contractor,
    contractor_name: treatment.contractor_name || '',
    notes: treatment.notes || ''
  }
  
  // Set selected pesticide for dynamic compliance checker
  const pesticide = pesticides.value.find(p => p.registration_number === treatment.registration_number)
  if (pesticide) {
    selectedPesticide.value = pesticide
    pesticideSearch.value = pesticide.commercial_name
  } else {
    selectedPesticide.value = null
    pesticideSearch.value = 'Reg. ' + treatment.registration_number
  }
  
  // Set selected operator for dynamic license check
  const operator = operators.value.find(o => o.id === treatment.operator_id)
  if (operator) {
    selectedOperator.value = operator
  } else {
    selectedOperator.value = null
  }

  // Load EPPO description from DB
  if (treatment.eppo_crop_code) {
    selectedEppoCropName.value = treatment.eppo_crop_code
    fetch(`${API_URL}/eppo?q=${encodeURIComponent(treatment.eppo_crop_code)}`)
      .then(res => res.json())
      .then(data => {
        const found = data.find(item => item.code === treatment.eppo_crop_code)
        if (found) {
          selectedEppoCropName.value = `${found.italian_name || found.english_name} (${found.scientific_name})`
        }
      })
      .catch(err => console.error(err))
  } else {
    selectedEppoCropName.value = ''
  }
  
  eppoSearchQuery.value = treatment.eppo_crop_code || ''
  eppoSearchResults.value = []
  showEppoDropdown.value = false

  selectedPestName.value = treatment.target_pest || ''
  pestSearchQuery.value = treatment.target_pest || ''
  pestSearchResults.value = []
  showPestDropdown.value = false
  
  apiError.value = ''
  showTreatmentModal.value = true
}

async function deleteTreatment(treatment) {
  if (!confirm(t('confirmDeleteTreatment'))) return
  
  if (treatment.offline) {
    offlineTreatments.value = offlineTreatments.value.filter(item => item.id !== treatment.id)
    localStorage.setItem('offline_treatments', JSON.stringify(offlineTreatments.value))
    apiSuccess.value = t('successTreatmentDeleted')
    return
  }

  try {
    const res = await fetch(`${API_URL}/treatments/${treatment.id}`, {
      method: 'DELETE'
    })
    if (res.ok) {
      apiSuccess.value = t('successTreatmentDeleted')
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    console.error('Delete treatment error:', err)
    apiError.value = 'Failed to connect to server'
  }
}

// Sync Offline Buffer with Backend
async function syncOfflineTreatments() {
  if (offlineTreatments.value.length === 0) return
  
  const toSync = [...offlineTreatments.value]
  let successCount = 0

  for (const t of toSync) {
    // Remove local metadata
    const cleanData = { ...t }
    delete cleanData.id
    delete cleanData.created_at
    delete cleanData.offline
    delete cleanData.safe_harvest_date
    delete cleanData.alert_late_recording

    try {
      const res = await fetch(`${API_URL}/treatments`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(cleanData)
      })
      if (res.ok) {
        successCount++
        offlineTreatments.value = offlineTreatments.value.filter(item => item.id !== t.id)
      }
    } catch (e) {
      console.error('Failed to sync offline item', e)
      break // Stop syncing on first network failure
    }
  }

  localStorage.setItem('offline_treatments', JSON.stringify(offlineTreatments.value))
  if (successCount > 0) {
    apiSuccess.value = `Successfully synced ${successCount} offline treatments!`
    await fetchData()
  }
}

// Export Register to JSON
async function exportRegister() {
  if (!selectedFarmId.value) return
  
  apiError.value = ''
  try {
    let urlStr = `${API_URL}/treatments/export?farm_id=${selectedFarmId.value}`
    if (exportStartDate.value) {
      urlStr += `&start_date=${exportStartDate.value}`
    }
    if (exportEndDate.value) {
      urlStr += `&end_date=${exportEndDate.value}`
    }
    const res = await fetch(urlStr, {
      headers: { 'Authorization': `Bearer ${token.value}` }
    })
    if (!res.ok) {
      throw new Error('Failed to fetch export data')
    }
    
    const data = await res.json()
    const jsonStr = JSON.stringify(data, null, 2)
    const blob = new Blob([jsonStr], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    
    const a = document.createElement('a')
    a.href = url
    const vat = activeFarm.value ? activeFarm.value.vat_number : 'farm'
    a.download = `AgriReg_RegisterExport_${vat}_${new Date().toISOString().split('T')[0].replace(/-/g, '')}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
    notifyExportSuccess(currentLang.value === 'it' ? 'Registro esportato in JSON!' : 'Register exported as JSON!', currentLang.value)
  } catch (err) {
    console.error('Failed to export JSON:', err)
    apiError.value = 'Failed to export JSON: ' + err.message
  }
}

// Download Register as PDF
async function downloadTreatmentsPDF() {
  if (!selectedFarmId.value) return

  apiError.value = ''
  try {
    let urlStr = `${API_URL}/treatments/export?farm_id=${selectedFarmId.value}`
    if (exportStartDate.value) {
      urlStr += `&start_date=${exportStartDate.value}`
    }
    if (exportEndDate.value) {
      urlStr += `&end_date=${exportEndDate.value}`
    }
    const res = await fetch(urlStr, {
      headers: { 'Authorization': `Bearer ${token.value}` }
    })
    if (!res.ok) {
      throw new Error('Failed to fetch export data')
    }

    const payload = await res.json()
    await generateTreatmentRegisterPDF({ payload, lang: currentLang.value })
    notifyExportSuccess(currentLang.value === 'it' ? 'Registro trattamenti PDF pronto!' : 'Treatment register PDF ready!', currentLang.value)
  } catch (err) {
    console.error('Failed to export PDF:', err)
    apiError.value = 'Failed to generate PDF: ' + err.message
  }
}

// Run Ministry Open Data Import
async function triggerPesticidesImport() {
  apiError.value = ''
  apiSuccess.value = ''
  try {
    const res = await fetch(`${API_URL}/pesticides/import`, { method: 'POST' })
    if (res.ok) {
      const data = await res.json()
      apiSuccess.value = t('successImport', { count: data.count })
      await fetchData()
    } else {
      const err = await res.json()
      apiError.value = err.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = 'Failed to connect to backend'
  }
}

// Upload and Import manually downloaded Pesticides CSV
async function handleCSVUpload(event) {
  const file = event.target.files[0]
  if (!file) return

  apiError.value = ''
  apiSuccess.value = ''

  const formData = new FormData()
  formData.append('file', file)

  try {
    const res = await fetch(`${API_URL}/pesticides/upload`, {
      method: 'POST',
      body: formData
    })
    if (res.ok) {
      const data = await res.json()
      apiSuccess.value = t('successUpload', { count: data.count })
      await fetchData()
    } else {
      const err = await res.json()
      apiError.value = err.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = 'Network error during file upload.'
  } finally {
    // Clear input
    event.target.value = ''
  }
}

async function handleBarcodeCSVUpload(event) {
  const file = event.target.files[0]
  if (!file) return

  apiError.value = ''
  apiSuccess.value = ''

  const formData = new FormData()
  formData.append('file', file)

  try {
    const res = await fetch(`${API_URL}/barcode/import`, {
      method: 'POST',
      body: formData
    })
    if (res.ok) {
      const data = await res.json()
      apiSuccess.value = currentLang.value === 'it' 
        ? `Mappature codici a barre importate con successo: ${data.count}` 
        : `Barcode mappings imported successfully: ${data.count}`
      alert(apiSuccess.value)
    } else {
      const err = await res.json()
      apiError.value = err.error || t('errGenericApi')
      alert(apiError.value)
    }
  } catch (err) {
    apiError.value = 'Network error during file upload.'
    alert(apiError.value)
  } finally {
    event.target.value = ''
  }
}

function downloadBarcodeExample() {
  const csvContent = "barcode,registration_number,product_name\n8012345678901,15420,TractorShield Pro\n8012345678918,12431,BioGlif Green\n8012345678925,16012,FungoStop Plus\n8012345678932,14321,RameActive 50\n8012345678949,15110,InsectOut 240\n8012345678956,12431,BioGlif Green (Formato Tanica 5L)\n";
  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
  const link = document.createElement("a");
  const url = URL.createObjectURL(blob);
  link.setAttribute("href", url);
  link.setAttribute("download", "barcodes_example.csv");
  link.style.visibility = 'hidden';
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
}

// Toggle sort order for pesticides catalog
function toggleCatalogSort(field) {
  if (catalogSortField.value === field) {
    catalogSortOrder.value = catalogSortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    catalogSortField.value = field
    catalogSortOrder.value = 'asc'
  }
}

// Barcode Scanning logic
function startBarcodeScanner(context = 'treatment') {
  barcodeScannerContext.value = context
  scannedBarcode.value = ''
  showBarcodeModal.value = true
  
  setTimeout(() => {
    if (Html5QrcodeScanner) {
      const html5QrcodeScanner = new Html5QrcodeScanner(
        "reader",
        { fps: 10, qrbox: { width: 250, height: 100 } },
        /* verbose= */ false
      )
      
      html5QrcodeScanner.render((decodedText) => {
        // Barcode detected
        scannedBarcode.value = decodedText
        html5QrcodeScanner.clear()
        
        if (barcodeScannerContext.value === 'mapping') {
          barcodeMappingForm.value.barcode = decodedText
          showBarcodeModal.value = false
        } else {
          handleBarcodeScannedResult(decodedText)
        }
      }, (error) => {
        // console.warn(error);
      })
    }
  }, 500)
}

async function handleBarcodeScannedResult(barcode) {
  try {
    const res = await fetch(`${API_URL}/barcode/scan?barcode=${barcode}`)
    if (res.status === 404) {
      // Barcode not mapped
      barcodeMappingForm.value.barcode = barcode
      showBarcodeModal.value = false
      
      if (barcodeScannerContext.value === 'mapping') {
        apiError.value = currentLang.value === 'it' 
          ? `Nessun prodotto associato al codice a barre ${barcode}. Compila il modulo qui sotto per associarlo.`
          : `No product associated with barcode ${barcode}. Fill the form below to associate it.`
      } else if (barcodeScannerContext.value === 'purchase') {
        // Open purchase modal even if barcode is not found
        purchaseForm.value = {
          purchase_date: new Date().toISOString().split('T')[0],
          registration_number: null,
          purchased_quantity: 0,
          invoice_number: ''
        }
        pesticideSearch.value = ''
        pesticideSearchResults.value = []
        purchaseModalError.value = currentLang.value === 'it'
          ? `Attenzione: il codice a barre ${barcode} non è associato a nessun fitofarmaco nel database.`
          : `Warning: the barcode ${barcode} is not associated with any phytosanitary product in the database.`
        purchaseModalSuccess.value = ''
        showPurchaseModal.value = true // Still open the purchase modal
      } else {
        // Do not open treatment modal, show warning to map it manually
        apiError.value = currentLang.value === 'it'
          ? `Attenzione: il codice a barre ${barcode} non è associato a nessun fitofarmaco. Vai nella sezione 'Inventario e Scorte' per associarlo manualmente.`
          : `Warning: the barcode ${barcode} is not associated with any product. Please go to the 'Inventory & Stock' section to associate it manually.`
      }
    } else if (res.ok) {
      const pesticide = await res.json()
      showBarcodeModal.value = false
      
      if (barcodeScannerContext.value === 'mapping') {
        apiSuccess.value = currentLang.value === 'it'
          ? `Codice a barre già associato al prodotto: ${pesticide.commercial_name} (Reg. ${pesticide.registration_number})`
          : `Barcode already associated with product: ${pesticide.commercial_name} (Reg. ${pesticide.registration_number})`
      } else if (barcodeScannerContext.value === 'purchase') {
        // Pre-fill purchaseForm
        purchaseForm.value = {
          purchase_date: new Date().toISOString().split('T')[0],
          registration_number: pesticide.registration_number,
          purchased_quantity: 0,
          invoice_number: ''
        }
        pesticideSearch.value = pesticide.commercial_name
        pesticideSearchResults.value = []
        purchaseModalSuccess.value = currentLang.value === 'it'
          ? `Prodotto identificato con successo: ${pesticide.commercial_name}`
          : `Product successfully identified: ${pesticide.commercial_name}`
        purchaseModalError.value = ''
        showPurchaseModal.value = true // Open purchase form
      } else {
        resetTreatmentForm()
        treatmentForm.value.registration_number = pesticide.registration_number
        pesticideSearch.value = pesticide.commercial_name
        showTreatmentModal.value = true // Open treatment form
        apiSuccess.value = `${t('detectedProduct')} ${pesticide.commercial_name}`
      }
    }
  } catch (err) {
    console.error(err)
    showBarcodeModal.value = false
  }
}

async function fetchBarcodeMappings() {
  try {
    const res = await fetch(`${API_URL}/barcode/mappings`)
    if (res.ok) {
      barcodeMappings.value = await res.json()
    }
  } catch (err) {
    console.error("Failed to fetch barcode mappings:", err)
  }
}

async function deleteBarcodeMapping(mapping) {
  const confirmMsg = currentLang.value === 'it'
    ? `Sei sicuro di voler eliminare l'associazione per il codice a barre ${mapping.barcode}?`
    : `Are you sure you want to delete the mapping for barcode ${mapping.barcode}?`
  if (!confirm(confirmMsg)) return

  try {
    const res = await fetch(`${API_URL}/barcode/mappings/${mapping.barcode}`, {
      method: 'DELETE'
    })
    if (res.ok) {
      await fetchBarcodeMappings()
      alert(currentLang.value === 'it' ? 'Associazione eliminata con successo!' : 'Mapping deleted successfully!')
    } else {
      const err = await res.json()
      alert(err.error || 'Failed to delete mapping')
    }
  } catch (err) {
    console.error(err)
  }
}

async function submitBarcodeMapping() {
  try {
    const res = await fetch(`${API_URL}/barcode/map`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(barcodeMappingForm.value)
    })
    if (res.ok) {
      treatmentForm.value.registration_number = barcodeMappingForm.value.registration_number
      apiSuccess.value = t('successMapping')
      barcodeMappingForm.value = { barcode: '', registration_number: null }
      pesticideSearch.value = ''
      await fetchData()
      await fetchBarcodeMappings()
    }
  } catch (e) {
    console.error(e)
  }
}

function selectPesticideForForm(p) {
  treatmentForm.value.registration_number = p.registration_number
  pesticideSearchResults.value = []
  pesticideSearch.value = p.commercial_name
}

function selectPesticideForMapping(p) {
  barcodeMappingForm.value.registration_number = p.registration_number
  pesticideSearchResults.value = []
  pesticideSearch.value = p.commercial_name
}
provide('agrireg', {
  themeMode,
  setTheme,
  API_URL,
  Html5QrcodeScanner,
  activateLicense,
  activeCropsForSelectedPlot,
  activeFarm,
  activeInventory,
  activeMapPlot,
  activePlotDetail,
  activeTab,
  addWasteDisposal,
  agronomicCategories,
  agronomicCategoryFilter,
  agronomicCategoryPresets,
  agronomicForm,
  agronomicLogs,
  agronomicModalNitrogenPreview,
  agronomicPlotFilter,
  agronomicSearch,
  agronomicSummaryMetrics,
  agronomicYearFilter,
  agronomicYears,
  apiError,
  apiSuccess,
  applyDrawnPolygon,
  associatedPurchaseId,
  authError,
  authSuccess,
  availableHazards,
  availableModalFinanceCategories,
  barcodeMappingForm,
  barcodeMappings,
  barcodeScannerContext,
  bbchBlurTimer,
  blockNegativeKey,
  calculatePolygonAreaHectares,
  calculatedSafeHarvestDate,
  catalogHazardFilter,
  catalogSearch,
  catalogSortField,
  catalogSortOrder,
  catalogStatusFilter,
  changeLanguage,
  checkLicenseStatus,
  checkSelfRegistrationStatus,
  clampTwoDecimals,
  closeBbchDropdown,
  closeCropEppoDropdown,
  closeDrawModal,
  closeMapModal,
  closePesticideDropdown,
  closeTreatmentEppoDropdown,
  closeTreatmentPestDropdown,
  combinedFinancialEntries,
  complianceAlerts,
  computeHarvestYield,
  computeLogNitrogenKg,
  confirmSianSync,
  copyMcpText,
  createMcpToken,
  cropForm,
  cropSearchQuery,
  cropSearchResults,
  currentLang,
  currentUser,
  deadlineCategoryFilter,
  deadlineStatusFilter,
  deleteAgronomicLog,
  deleteFieldTask,
  deleteBarcodeMapping,
  deleteCatalogPesticide,
  deleteCrop,
  deleteEppoCode,
  deleteHarvest,
  deleteMaintenance,
  deleteOperator,
  deletePlot,
  deletePurchase,
  deleteSprayer,
  deleteTractor,
  deleteTransaction,
  deleteTreatment,
  deleteUser,
  deleteWasteDisposal,
  downloadBarcodeExample,
  downloadLicense,
  downloadSianOriginalPDF,
  downloadTreatmentsPDF,
  drawingContext,
  editAgronomicLog,
  editFieldTask,
  editCrop,
  editFarmForm,
  editHarvest,
  editMaintenance,
  editOperator,
  editPlot,
  editPurchase,
  editSprayer,
  editTractor,
  editTransaction,
  editTreatment,
  editUser,
  editWasteDisposal,
  editingAgronomicId,
  editingFieldTaskId,
  editingCropId,
  editingHarvestId,
  editingMaintenanceId,
  editingOperatorId,
  editingPlotId,
  editingPurchaseId,
  editingSprayerId,
  editingTractorId,
  editingTransactionId,
  editingTreatmentId,
  editingWasteDisposalId,
  effectiveTreatmentArea,
  emailSettings,
  emailSettingsError,
  emailSettingsSuccess,
  emptyPesticides,
  eppoBlurTimer,
  eppoCodeSearchResults,
  eppoImporting,
  eppoSearchQuery,
  eppoSearchResults,
  eppoTimeout,
  expenseCategories,
  exportAgronomicLogsCSV,
  exportEndDate,
  exportHarvestsCSV,
  exportMaintenanceCSV,
  exportRegister,
  exportSianCSV,
  exportSianGSAA,
  exportSianPDF,
  exportStartDate,
  exportTransactionsCSV,
  exportZvnFertilizationsCSV,
  farmForm,
  farmTransactions,
  farms,
  favoritePests,
  fetchBarcodeMappings,
  fetchCatalog,
  fetchData,
  fetchEPPOCount,
  fetchEPPOMetadata,
  fetchEmailSettings,
  fetchMasterdataEPPOCodes,
  fetchMcpTokens,
  fetchMetadata,
  fetchPlotCrops,
  fetchSianHistory,
  fetchUsers,
  filteredAgronomicLogs,
  fieldTaskCategoriesInUse,
  fieldTaskCategoryFilter,
  fieldTaskCategorySuggestions,
  fieldTaskForm,
  fieldTaskMetrics,
  fieldTaskPriorityFilter,
  fieldTaskSearch,
  fieldTaskStatusFilter,
  fieldTasks,
  filteredFieldTasks,
  filteredBbchStages,
  filteredCatalog,
  filteredFinancialEntries,
  filteredHarvests,
  filteredMaintenance,
  filteredOperators,
  filteredPlots,
  filteredPurchases,
  filteredTractors,
  filteredUnifiedDeadlines,
  filteredWasteDisposals,
  financeCategoryFilter,
  financeExpenseBreakdown,
  financeSearch,
  financeSummaryMetrics,
  financeTypeFilter,
  financeYearFilter,
  financeYearlyComparison,
  financeYears,
  formatEppoType,
  formatTimeStr,
  getAgronomicCategoryInfo,
  getCardStyleForSprayer,
  getCardStyleForTractor,
  getExpirationStatus,
  getFavoritePestsStorageKey,
  getFinanceCategoryInfo,
  getGoogleMapsLinkForWKT,
  getHarvestSafetyWarning,
  getMaintenanceAssetName,
  getMaintenanceTypeInfo,
  getPestKey,
  getPlotCrops,
  getPlotFreeArea,
  getPossessionBadgeStyle,
  getPossessionLabel,
  getRowStyleForActiveStock,
  getRowStyleForPurchase,
  getSprayerCalibrationStatus,
  getStatusInlineStyle,
  getTractorStatus,
  getTreatmentArea,
  getTreatmentCropSuffix,
  globalSearch,
  globalSearchInput,
  globalSearchResults,
  handleBarcodeCSVUpload,
  handleBarcodeScannedResult,
  handleCSVUpload,
  handleEppoXmlUpload,
  handleResolveAlert,
  handleSianFileUpload,
  harvestCropFilter,
  harvestCrops,
  harvestForm,
  harvestModalSafetyWarning,
  harvestModalYieldPreview,
  harvestPlotCropsOptions,
  harvestSearch,
  harvestSummaryMetrics,
  harvestYearFilter,
  harvestYearlySummary,
  harvestYears,
  harvests,
  hasNoValidLicensedOperator,
  incomeCategories,
  initLeafletDrawMap,
  initLeafletMap,
  isDosageManuallyEdited,
  isGlobalSearchFocused,
  isHobbyist,
  isInitialLoading,
  isLocalEppoSearch,
  isLocalPestSearch,
  isLocalPesticideSearch,
  isMasterDataMenuOpen,
  isOnline,
  isOperatorLicenseExpired,
  isOperatorPfnpoWarning,
  isPestFavorite,
  isPesticideRevoked,
  isPlotLeaseExpired,
  isPlotLeaseNotStarted,
  isSidebarOpen,
  isSprayerCalibrationExpired,
  isSprayerCalibrationExpiringSoon,
  isTractorInsuranceExpired,
  isTractorRevisionExpired,
  isTreatmentDateLate,
  isUploadingLicense,
  lastEppoImportDate,
  lastEppoImportFilename,
  lastImportDate,
  lastImportFilename,
  licenseChecking,
  licenseError,
  licenseKeyInput,
  licenseLastChecked,
  licenseStatus,
  licenseUploadSuccess,
  licenseValid,
  limitedCatalog,
  loadFavoritePests,
  login,
  loginAsDemo,
  loginEmail,
  loginPassword,
  logout,
  machineryMaintenance,
  maintenanceAssetChoice,
  maintenanceAssetFilter,
  maintenanceForm,
  maintenanceSearch,
  maintenanceSummaryMetrics,
  maintenanceTypeFilter,
  maintenanceTypes,
  masterdataEppoResults,
  masterdataEppoSearch,
  masterdataEppoType,
  mcpAbort,
  mcpConfirmPassword,
  mcpEndpointUrl,
  mcpError,
  mcpNewPassword,
  mcpSubmitting,
  mcpTokenForm,
  mcpTokens,
  newlyCreatedMcpToken,
  offlineTreatments,
  onAgronomicCategoryChange,
  onHarvestPlotCropChange,
  onLicenseFileChange,
  onMaintenanceAssetChange,
  onPurchaseStatusChange,
  onTransactionTypeChange,
  openAddAgronomicModal,
  openAddFieldTaskModal,
  onFieldTaskPlotChange,
  openAddCropModal,
  openAddFertilizationModal,
  openAddHarvestModal,
  openAddMaintenanceModal,
  openAddOperatorModal,
  openAddPlotModal,
  openAddSprayerModal,
  openAddTractorModal,
  openAddTransactionModal,
  openAddUserModal,
  openBbchDropdown,
  openDrawModal,
  openEditFarmModal,
  openQuickMaintenanceForDeadline,
  operatorForm,
  operatorSearch,
  operators,
  parentPlotGeometry,
  pestBlurTimer,
  pestDonutSlices,
  pestSearchQuery,
  pestSearchResults,
  pesticideBlurTimer,
  pesticideSearch,
  pesticideSearchResults,
  pesticides,
  plotCrops,
  plotForm,
  plotSearch,
  plots,
  productDonutSlices,
  purchaseForm,
  purchaseModalError,
  purchaseModalSuccess,
  purchases,
  recalculateDosageFromTotal,
  register,
  registerDisposalForPurchase,
  registerEmail,
  registerPassword,
  registerPhone,
  registerRole,
  removeUserFromFarm,
  resetTreatmentForm,
  revokeMcpToken,
  saveEmailSettings,
  saveSelfRegistration,
  saveUser,
  savingEmailSettings,
  savingSelfRegistration,
  scannedBarcode,
  searchEPPOCodes,
  searchEppoByCode,
  searchEppoCrops,
  searchPestEPPOCodes,
  searchPesticides,
  searchTimeout,
  searchTreatmentPesticides,
  selectBbchStage,
  selectEPPOCode,
  selectEppoCropForForm,
  selectEppoCropFromCodeSearch,
  selectGlobalSearchResult,
  selectPestEPPOCode,
  selectPesticideForForm,
  selectPesticideForMapping,
  selectedEppoCropName,
  selectedFarmId,
  selectedOperator,
  selectedPestName,
  selectedPesticide,
  selectedPesticideForBarcode,
  selectedPlot,
  selectedPlotCropId,
  selectedPlotForCrops,
  selectedPlotId,
  selectedSprayer,
  selectedTractor,
  selfRegError,
  selfRegSuccess,
  selfRegistrationEnabled,
  showAgronomicModal,
  showFieldTaskModal,
  showBarcodeModal,
  showBbchDropdown,
  showCropModal,
  showDrawModal,
  showEditFarmModal,
  showEmptyDisposalDropdown,
  showEppoDropdown,
  showFarmModal,
  showGlobalSearchResults,
  showHarvestModal,
  showHarvestYearlySummary,
  showInventoryPesticidesOnFocus,
  showLandingPage,
  showMaintenanceModal,
  showMapModal,
  showMustChangePasswordModal,
  showOperatorModal,
  showPestDropdown,
  showPlotModal,
  showPurchaseModal,
  showRegisterForm,
  showRemovedPurchases,
  showSprayerModal,
  showSubmitValidationErrors,
  showTractorModal,
  showTransactionModal,
  showTreatmentModal,
  showTreatmentPesticideDropdown,
  showUserModal,
  showWasteDisposalModal,
  sianHistory,
  sianIsUploading,
  sianPreviewData,
  sianSelectedFile,
  sianSelectedPlots,
  sianSelectedTractors,
  sianUploadError,
  sprayerForm,
  sprayers,
  standardBbchStages,
  startBarcodeScanner,
  submitAgronomicLog,
  submitFieldTask,
  sendTaskToAgronomicDiary,
  updateFieldTaskStatus,
  submitBarcodeMapping,
  submitCrop,
  submitEditFarm,
  submitFarm,
  submitHarvest,
  submitMaintenance,
  submitOperator,
  submitPasswordChange,
  submitPlot,
  submitPurchase,
  submitSprayer,
  submitTractor,
  submitTransaction,
  submitTreatment,
  submitWasteDisposal,
  syncOfflineTreatments,
  t,
  toKgEquivalent,
  toggleCatalogSort,
  toggleFavoritePest,
  token,
  topPestsLastYear,
  topProductsLastYear,
  totalEPPOCount,
  totalPesticidesCount,
  totalTreatmentsLastYear,
  tractorForm,
  tractorSearch,
  tractors,
  transactionForm,
  treatmentForm,
  treatmentModalError,
  treatmentValidationErrors,
  treatments,
  treatmentsLastYear,
  triggerGlobalEPPOSearch,
  triggerGlobalPestSearch,
  triggerGlobalPesticideSearch,
  triggerPesticidesImport,
  unifiedDeadlines,
  updatePurchaseStatus,
  urgentDeadlinesCount,
  userForm,
  users,
  viewPlotMap,
  wasteDisposalForm,
  wasteDisposalSearch,
  wasteDisposals,
  zvnFertilizationsList,
  zvnOnlyFilter,
  zvnPlotBalances,
  zvnSummaryMetrics,
  zvnYearFilter
})
</script>

<template>
  <Toaster position="bottom-right" :rich-colors="true" :close-button="true" />
  <!-- 1. Landing Page -->
  <LandingAuthView v-if="!token" />

  <!-- 3. License Wall Screen (Authenticated but unlicensed) -->
  <OnboardingView v-else-if="token && !licenseValid" />

  <!-- 4. Authenticated Application UI -->
  <div v-else class="app-container" style="width: 100%;">
    <!-- CASE 0: Initial Data Loading -->
    <div v-if="isInitialLoading && !currentUser?.must_change_password" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; width: 100%; color: white; font-size: 18px; background: radial-gradient(circle at center, #1b4324, #0a1c10);">
      <div style="text-align: center;">
        <div style="font-size: 40px; animation: spin 1s linear infinite; margin-bottom: 12px; display: inline-block;">⏳</div>
        <div style="font-weight: 500;">{{ currentLang === 'it' ? 'Caricamento dati aziendali...' : 'Loading farm data...' }}</div>
      </div>
    </div>

    <!-- CASE A: Admin must create the first farm -->
    <OnboardingView v-else-if="!isInitialLoading && !currentUser?.must_change_password && currentUser && farms.length === 0" />

    <!-- CASE C: Normal application layout -->
    <template v-else>
      <!-- Full-width Top Horizontal Navbar -->
      <header class="top-navbar">
        <div class="top-navbar-left">
          <button
            ref="hamburgerBtnRef"
            type="button"
            class="top-hamburger-btn"
            @click="isSidebarOpen = !isSidebarOpen"
            :aria-expanded="isSidebarOpen"
            aria-controls="mobile-nav-drawer"
            aria-label="Menu"
          >
            <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round">
              <line x1="3" y1="12" x2="21" y2="12"></line>
              <line x1="3" y1="6" x2="21" y2="6"></line>
              <line x1="3" y1="18" x2="21" y2="18"></line>
            </svg>
          </button>
          <div class="top-navbar-brand">
            <svg class="hidden sm:block" viewBox="0 0 40 40" width="32" height="32" style="color: var(--secondary); fill: none; flex-shrink: 0;">
              <circle cx="20" cy="15" r="8" fill="#DCFCE7" opacity="0.25" />
              <path d="M 28,12 C 28,12 34,10 32,4 C 32,4 26,6 28,12 Z" fill="#86EFAC" />
              <path d="M 8,24 L 20,24 L 20,16 L 32,16 L 32,24 L 34,24" stroke="white" stroke-width="2" stroke-linecap="round" />
              <path d="M 20,16 L 24,8 L 30,8 L 32,16" stroke="white" stroke-width="2" stroke-linecap="round" />
              <circle cx="28" cy="28" r="7" stroke="white" stroke-width="2" fill="#14532D" />
              <circle cx="28" cy="28" r="2" fill="white" />
              <circle cx="12" cy="29" r="4" stroke="white" stroke-width="2" fill="#14532D" />
              <circle cx="12" cy="29" r="1.5" fill="white" />
              <line x1="14" y1="24" x2="14" y2="14" stroke="white" stroke-width="2" />
            </svg>
            <span class="logo-text" style="font-size: 20px;">{{ t('appName') }}</span>
          </div>
        </div>

        <!-- Global Quick-Search Trigger (Command Palette) -->
        <div class="flex-1 flex justify-end sm:justify-center mx-1 sm:mx-2 min-w-0">
          <button
            type="button"
            @click="openGlobalSearch"
            :aria-label="currentLang === 'it' ? 'Cerca nell\'applicazione (Ctrl+K)' : 'Search application (Ctrl+K)'"
            class="inline-flex items-center justify-center sm:justify-between gap-2 w-8 h-8 sm:h-9 px-0 sm:px-3 sm:w-[260px] rounded-lg bg-white/10 hover:bg-white/15 border border-white/15 text-white/80 text-xs cursor-pointer transition-colors shrink-0"
          >
            <span class="inline-flex items-center gap-2 truncate">
              <Search class="w-4 h-4 shrink-0" />
              <span class="hidden sm:inline truncate">{{ currentLang === 'it' ? 'Cerca...' : 'Search...' }}</span>
            </span>
            <kbd class="hidden sm:inline-block px-1.5 py-0.5 text-[10px] font-mono rounded bg-white/10 text-white/70 border border-white/15 shrink-0">Ctrl K</kbd>
          </button>
        </div>

        <!-- Right Controls: Support Pill, Quick Add, Alerts Bell, Status & User Dropdown Menu -->
        <div class="top-navbar-right">
          <!-- Buy Me a Coffee CTA -->
          <a
            href="https://buymeacoffee.com/lhackyup"
            target="_blank"
            rel="noopener noreferrer"
            :title="currentLang === 'it' ? 'Sostieni AgriReg — Offrimi un caffè' : 'Support AgriReg — Buy me a coffee'"
            :aria-label="currentLang === 'it' ? 'Offrimi un caffè' : 'Buy me a coffee'"
            class="inline-flex items-center gap-1.5 h-8 px-2.5 lg:px-3 rounded-lg bg-amber-400/90 hover:bg-amber-300 text-slate-900 text-xs font-bold shadow-sm transition-colors no-underline shrink-0"
          >
            <span aria-hidden="true">☕</span>
            <span class="hidden lg:inline whitespace-nowrap">{{ currentLang === 'it' ? 'Offrimi un caffè' : 'Buy me a coffee' }}</span>
          </a>

          <!-- Quick Add Menu -->
          <DropdownMenuRoot v-if="currentUser && currentUser.role !== 'read_only'">
            <DropdownMenuTrigger as-child>
              <button
                type="button"
                class="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg bg-[#16A34A] hover:bg-[#15803D] text-white text-xs font-semibold cursor-pointer transition-colors"
              >
                <Plus class="w-3.5 h-3.5" />
                <span class="hidden sm:inline">{{ currentLang === 'it' ? 'Nuova' : 'New' }}</span>
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuPortal>
              <DropdownMenuContent
                align="end"
                :side-offset="8"
                class="z-[300] min-w-[210px] rounded-[12px] border border-border bg-popover p-1.5 shadow-lg text-foreground"
              >
                <div class="px-2.5 py-1.5 text-[10.5px] font-bold uppercase tracking-wider text-muted-foreground">
                  {{ currentLang === 'it' ? 'Azione Rapida' : 'Quick Action' }}
                </div>
                <DropdownMenuItem @select="activeTab = 'treatments'; showTreatmentModal = true" class="flex items-center gap-2 px-2.5 py-2 rounded-md text-xs font-medium hover:bg-[#ECFDF5] hover:text-[#14532D] cursor-pointer outline-none">
                  <Plus class="w-3.5 h-3.5 text-[#16A34A]" />
                  <span>{{ t('btnLogTreatment') }}</span>
                </DropdownMenuItem>
                <DropdownMenuItem @select="activeTab = 'pesticides'; editingPurchaseId = ''; showPurchaseModal = true" class="flex items-center gap-2 px-2.5 py-2 rounded-md text-xs font-medium hover:bg-[#ECFDF5] hover:text-[#14532D] cursor-pointer outline-none">
                  <Plus class="w-3.5 h-3.5 text-[#16A34A]" />
                  <span>{{ t('btnLogPurchase') }}</span>
                </DropdownMenuItem>
                <DropdownMenuItem @select="activeTab = 'harvests'; openAddHarvestModal()" class="flex items-center gap-2 px-2.5 py-2 rounded-md text-xs font-medium hover:bg-[#ECFDF5] hover:text-[#14532D] cursor-pointer outline-none">
                  <Plus class="w-3.5 h-3.5 text-[#16A34A]" />
                  <span>{{ currentLang === 'it' ? 'Registra Raccolta' : 'Log Harvest' }}</span>
                </DropdownMenuItem>
                <DropdownMenuItem @select="activeTab = 'waste_disposals'; addWasteDisposal()" class="flex items-center gap-2 px-2.5 py-2 rounded-md text-xs font-medium hover:bg-[#ECFDF5] hover:text-[#14532D] cursor-pointer outline-none">
                  <Plus class="w-3.5 h-3.5 text-[#16A34A]" />
                  <span>{{ currentLang === 'it' ? 'Registra Smaltimento' : 'Log Waste Disposal' }}</span>
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenuPortal>
          </DropdownMenuRoot>

          <!-- Compliance Alerts Bell -->
          <DropdownMenuRoot>
            <DropdownMenuTrigger as-child>
              <button
                type="button"
                class="relative inline-flex items-center justify-center w-8 h-8 rounded-lg bg-white/10 hover:bg-white/15 border border-white/15 text-white cursor-pointer transition-colors"
                :title="t('complianceAlertsTitle')"
              >
                <Bell class="w-4 h-4" />
                <span v-if="complianceAlerts.length > 0" class="absolute -top-1 -right-1 min-w-[16px] h-4 px-1 rounded-full bg-red-600 text-white text-[10px] font-bold flex items-center justify-center">
                  {{ complianceAlerts.length }}
                </span>
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuPortal>
              <DropdownMenuContent
                align="end"
                :side-offset="8"
                class="z-[300] w-[300px] max-h-[340px] overflow-y-auto rounded-[12px] border border-border bg-popover p-2 shadow-lg text-foreground"
              >
                <div class="px-2 py-1.5 text-xs font-bold text-primary-dark border-b border-border mb-1 flex items-center justify-between">
                  <span>{{ t('complianceAlertsTitle') }}</span>
                  <Badge v-if="complianceAlerts.length > 0" variant="destructive">{{ complianceAlerts.length }}</Badge>
                </div>
                <div v-if="complianceAlerts.length > 0" class="flex flex-col gap-1">
                  <DropdownMenuItem
                    v-for="alert in complianceAlerts.slice(0, 6)"
                    :key="alert.id"
                    @select="handleResolveAlert(alert)"
                    class="flex flex-col items-start gap-0.5 px-2.5 py-2 rounded-lg hover:bg-[#F6F9F7] cursor-pointer outline-none"
                  >
                    <div class="flex items-center gap-1.5 w-full">
                      <span :class="alert.severity === 'danger' ? 'bg-red-500' : 'bg-amber-500'" class="w-2 h-2 rounded-full shrink-0"></span>
                      <span class="text-xs font-semibold text-primary-dark truncate">{{ alert.itemName }}</span>
                    </div>
                    <span class="text-[11px] text-muted-foreground line-clamp-2">{{ alert.message }}</span>
                  </DropdownMenuItem>
                </div>
                <div v-else class="px-2 py-4 text-center text-xs text-muted-foreground">
                  {{ t('noComplianceAlerts') }}
                </div>
              </DropdownMenuContent>
            </DropdownMenuPortal>
          </DropdownMenuRoot>

          <div
            v-if="!isOnline"
            class="top-status-pill inline-flex items-center gap-1.5 badge-danger"
          >
            <WifiOff class="w-3.5 h-3.5" />
            <span>{{ t('workingOffline') }}</span>
          </div>
          <span
            v-else
            :title="t('connected')"
            :aria-label="t('connected')"
            class="hidden sm:inline-flex items-center justify-center w-6 h-6 rounded-full bg-white/10 border border-white/15"
          >
            <span class="w-2 h-2 rounded-full bg-[#4ADE80]"></span>
          </span>

          <DropdownMenuRoot v-if="currentUser">
            <DropdownMenuTrigger as-child>
              <button class="top-user-chip cursor-pointer hover:bg-white/15 transition-colors">
                <User class="w-3.5 h-3.5 text-[#DCFCE7] shrink-0" />
                <span class="top-user-email hidden sm:inline">{{ currentUser.email }}</span>
                <ChevronDown class="w-3.5 h-3.5 text-white/70 shrink-0" />
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuPortal>
              <DropdownMenuContent
                align="end"
                :side-offset="8"
                class="z-[300] min-w-[230px] rounded-[12px] border border-border bg-popover p-1.5 shadow-lg text-foreground"
              >
                <div class="px-2.5 py-2 border-b border-border mb-1">
                  <div class="text-xs font-bold text-foreground truncate">{{ currentUser.email }}</div>
                  <div class="text-[11px] text-muted-foreground uppercase tracking-wide mt-0.5">{{ currentUser.role }}</div>
                </div>

                <div class="px-2.5 py-1.5">
                  <div class="text-[10.5px] font-bold uppercase tracking-wider text-muted-foreground mb-1.5">
                    {{ currentLang === 'it' ? 'Lingua' : 'Language' }}
                  </div>
                  <div class="grid grid-cols-2 gap-1.5">
                    <button
                      type="button"
                      @click="changeLanguage('it')"
                      :class="currentLang === 'it' ? 'bg-accent text-accent-foreground border-[#16A34A] font-bold' : 'bg-card text-muted-foreground border-border hover:bg-muted'"
                      class="py-1.5 px-2 rounded-md border text-xs cursor-pointer transition-colors"
                    >
                      🇮🇹 IT
                    </button>
                    <button
                      type="button"
                      @click="changeLanguage('en')"
                      :class="currentLang === 'en' ? 'bg-accent text-accent-foreground border-[#16A34A] font-bold' : 'bg-card text-muted-foreground border-border hover:bg-muted'"
                      class="py-1.5 px-2 rounded-md border text-xs cursor-pointer transition-colors"
                    >
                      🇬🇧 EN
                    </button>
                  </div>
                </div>

                <div class="px-2.5 py-1.5">
                  <div class="text-[10.5px] font-bold uppercase tracking-wider text-muted-foreground mb-1.5">
                    {{ currentLang === 'it' ? 'Tema' : 'Theme' }}
                  </div>
                  <div class="grid grid-cols-3 gap-1">
                    <button
                      type="button"
                      @click="setTheme('system')"
                      :class="themeMode === 'system' ? 'bg-accent text-accent-foreground border-[#16A34A] font-bold' : 'bg-card text-muted-foreground border-border hover:bg-muted'"
                      class="py-1.5 px-1.5 rounded-md border text-[11px] cursor-pointer transition-colors"
                    >
                      💻 Auto
                    </button>
                    <button
                      type="button"
                      @click="setTheme('light')"
                      :class="themeMode === 'light' ? 'bg-accent text-accent-foreground border-[#16A34A] font-bold' : 'bg-card text-muted-foreground border-border hover:bg-muted'"
                      class="py-1.5 px-1.5 rounded-md border text-[11px] cursor-pointer transition-colors"
                    >
                      ☀️ {{ currentLang === 'it' ? 'Chiaro' : 'Light' }}
                    </button>
                    <button
                      type="button"
                      @click="setTheme('dark')"
                      :class="themeMode === 'dark' ? 'bg-accent text-accent-foreground border-[#16A34A] font-bold' : 'bg-card text-muted-foreground border-border hover:bg-muted'"
                      class="py-1.5 px-1.5 rounded-md border text-[11px] cursor-pointer transition-colors"
                    >
                      🌙 {{ currentLang === 'it' ? 'Scuro' : 'Dark' }}
                    </button>
                  </div>
                </div>

                <DropdownMenuSeparator class="h-px bg-border my-1" />

                <DropdownMenuItem
                  @select="logout(); isSidebarOpen = false"
                  class="flex items-center gap-2 px-2.5 py-2 rounded-md text-xs font-semibold text-destructive hover:bg-red-50 cursor-pointer outline-none"
                >
                  <LogOut class="w-3.5 h-3.5" />
                  <span>{{ t('btnLogout') }}</span>
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenuPortal>
          </DropdownMenuRoot>
        </div>
      </header>

    <!-- Mobile Drawer Backdrop -->
    <div
      v-if="isMobileViewport && isSidebarOpen"
      class="fixed inset-0 z-[190] bg-black/45 backdrop-blur-[1px]"
      @click="isSidebarOpen = false"
    />

    <!-- Sidebar Navigation (Hybrid Desktop Sidebar / Mobile Slide-In Drawer) -->
    <div
      id="mobile-nav-drawer"
      ref="drawerRef"
      class="sidebar-drawer"
      :class="{ 'is-open': isSidebarOpen }"
      :role="isMobileViewport ? 'dialog' : undefined"
      :aria-modal="isMobileViewport && isSidebarOpen ? 'true' : undefined"
      :aria-label="currentLang === 'it' ? 'Menu di navigazione' : 'Navigation drawer'"
    >
      <div ref="drawerScrollerRef" class="sidebar-drawer-scroller">
        <div ref="drawerSheetRef" class="sidebar">
      <!-- Workspace / Farm Switcher -->
      <div class="mb-3 pb-3 border-b border-border">
        <DropdownMenuRoot>
          <DropdownMenuTrigger as-child>
            <button
              type="button"
              class="w-full flex items-center gap-2.5 p-2 rounded-[10px] border border-border bg-muted hover:bg-accent hover:border-[#16A34A]/40 transition-colors text-left cursor-pointer"
              :aria-label="t('selectFarm')"
            >
              <div class="w-8 h-8 rounded-lg bg-[#14532D] text-white flex items-center justify-center shrink-0">
                <Building2 class="w-4 h-4" />
              </div>
              <div class="flex-1 min-w-0">
                <div class="text-xs font-bold text-foreground truncate">
                  {{ activeFarm ? activeFarm.company_name : t('selectFarm') }}
                </div>
                <div v-if="activeFarm" class="text-[10.5px] text-muted-foreground truncate">
                  {{ activeFarm.municipality }} · {{ activeFarm.vat_number }}
                </div>
              </div>
              <ChevronsUpDown class="w-4 h-4 text-muted-foreground shrink-0" />
            </button>
          </DropdownMenuTrigger>
          <DropdownMenuPortal>
            <DropdownMenuContent
              align="start"
              :side-offset="6"
              class="z-[300] w-[240px] rounded-[12px] border border-border bg-popover p-1.5 shadow-lg text-foreground"
            >
              <div class="px-2.5 py-1.5 text-[10.5px] font-bold uppercase tracking-wider text-muted-foreground">
                {{ t('selectFarm') }}
              </div>
              <DropdownMenuItem
                v-for="f in farms"
                :key="f.id"
                @select="selectedFarmId = f.id; fetchData(); isSidebarOpen = false"
                :class="selectedFarmId === f.id ? 'bg-accent text-accent-foreground font-semibold' : 'hover:bg-muted'"
                class="flex items-center justify-between gap-2 px-2.5 py-2 rounded-md text-xs cursor-pointer outline-none"
              >
                <div class="min-w-0 flex-1">
                  <div class="truncate">{{ f.company_name }}</div>
                  <div class="text-[10.5px] text-muted-foreground truncate">{{ f.municipality }}</div>
                </div>
                <Check v-if="selectedFarmId === f.id" class="w-3.5 h-3.5 text-[#16A34A] shrink-0" />
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenuPortal>
        </DropdownMenuRoot>
      </div>

      <nav :aria-label="currentLang === 'it' ? 'Navigazione principale' : 'Main navigation'">
        <div class="sidebar-section-label">{{ currentLang === 'it' ? 'Operativo' : 'Operations' }}</div>
        <button type="button" class="nav-item" :class="{ active: activeTab === 'dashboard' }" @click="activeTab = 'dashboard'; isSidebarOpen = false" style="display: flex; justify-content: space-between; align-items: center;">
          <div style="display: flex; align-items: center; gap: 10px;">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="9"></rect><rect x="14" y="3" width="7" height="5"></rect><rect x="14" y="12" width="7" height="9"></rect><rect x="3" y="16" width="7" height="5"></rect></svg>
            <span>{{ t('tabDashboard') }}</span>
          </div>
          <span v-if="complianceAlerts.length > 0" style="background-color: #DC2626; color: white; padding: 1px 6px; border-radius: 99px; font-size: 10.5px; font-weight: bold; margin-left: auto;">
            {{ complianceAlerts.length }}
          </span>
        </button>
        <button type="button" class="nav-item" :class="{ active: activeTab === 'treatments' || activeTab === 'pesticides' || activeTab === 'agronomic_logs' }" @click="if (activeTab !== 'treatments' && activeTab !== 'pesticides' && activeTab !== 'agronomic_logs') { activeTab = 'treatments'; } isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect><line x1="16" y1="2" x2="16" y2="6"></line><line x1="8" y1="2" x2="8" y2="6"></line><line x1="3" y1="10" x2="21" y2="10"></line></svg>
          <span>{{ t('tabFieldLogbook') }}</span>
        </button>
        <button type="button" class="nav-item" :class="{ active: activeTab === 'harvests' }" @click="activeTab = 'harvests'; isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 2L3 6v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6l-3-4z"></path><line x1="3" y1="6" x2="21" y2="6"></line><path d="M16 10a4 4 0 0 1-8 0"></path></svg>
          <span>{{ t('tabHarvests') }}</span>
        </button>
        <button type="button" class="nav-item" :class="{ active: activeTab === 'deadlines' }" @click="activeTab = 'deadlines'; isSidebarOpen = false" style="display: flex; justify-content: space-between; align-items: center;">
          <div style="display: flex; align-items: center; gap: 10px;">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"></circle><polyline points="12 6 12 12 16 14"></polyline></svg>
            <span>{{ t('tabDeadlines') }}</span>
          </div>
          <span v-if="urgentDeadlinesCount > 0" style="background-color: #D97706; color: white; padding: 2px 7px; border-radius: 99px; font-size: 11px; font-weight: bold; margin-left: auto;">
            {{ urgentDeadlinesCount }}
          </span>
        </button>
        <button type="button" class="nav-item" :class="{ active: activeTab === 'field_tasks' }" @click="activeTab = 'field_tasks'; isSidebarOpen = false" style="display: flex; justify-content: space-between; align-items: center;">
          <div style="display: flex; align-items: center; gap: 10px;">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 11l3 3L22 4"></path><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"></path></svg>
            <span>{{ t('tabFieldTasks') }}</span>
          </div>
          <span v-if="(fieldTaskMetrics.todo + fieldTaskMetrics.inProgress) > 0" style="background-color: #0284C7; color: white; padding: 2px 7px; border-radius: 99px; font-size: 11px; font-weight: bold; margin-left: auto;">
            {{ fieldTaskMetrics.todo + fieldTaskMetrics.inProgress }}
          </span>
        </button>

        <div class="sidebar-section-label">{{ currentLang === 'it' ? 'Gestione' : 'Management' }}</div>
        <button type="button" v-if="!isHobbyist" class="nav-item" :class="{ active: activeTab === 'waste_disposals' || activeTab === 'masterdata_sian' || activeTab === 'compliance_fertilizations' }" @click="if (activeTab !== 'waste_disposals' && activeTab !== 'masterdata_sian' && activeTab !== 'compliance_fertilizations') { activeTab = 'waste_disposals'; } isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 21h18"></path><path d="M3 10h18"></path><path d="M5 6h14"></path><path d="M4 10v11"></path><path d="M20 10v11"></path><path d="M8 14v3"></path><path d="M12 14v3"></path><path d="M16 14v3"></path></svg>
          <span>{{ t('tabCompliance') }}</span>
        </button>
        <button type="button" class="nav-item" :class="{ active: activeTab === 'finances' }" @click="activeTab = 'finances'; isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="1" x2="12" y2="23"></line><path d="M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"></path></svg>
          <span>{{ t('tabFinances') }}</span>
        </button>
        <button type="button" class="nav-item" :class="{ active: activeTab.startsWith('masterdata_') && activeTab !== 'masterdata_sian' && activeTab !== 'masterdata_catalog' && activeTab !== 'masterdata_eppo' }" @click="if (!activeTab.startsWith('masterdata_') || activeTab === 'masterdata_sian' || activeTab === 'masterdata_catalog' || activeTab === 'masterdata_eppo') { activeTab = 'masterdata_plots'; } isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"></path></svg>
          <span>{{ t('tabMasterData') }}</span>
        </button>

        <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="sidebar-section-label">{{ currentLang === 'it' ? 'Sistema' : 'System' }}</div>
        <button type="button" v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="nav-item" :class="{ active: activeTab === 'masterdata_catalog' || activeTab === 'masterdata_eppo' }" @click="if (activeTab !== 'masterdata_catalog' && activeTab !== 'masterdata_eppo') { activeTab = 'masterdata_catalog'; } isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><ellipse cx="12" cy="5" rx="9" ry="3"></ellipse><path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path><path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path></svg>
          <span>{{ t('tabDatabases') }}</span>
        </button>
        <button type="button" v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="nav-item" :class="{ active: activeTab === 'admin' || activeTab === 'settings' || activeTab.startsWith('admin_') }" @click="if (activeTab !== 'admin' && activeTab !== 'settings' && !activeTab.startsWith('admin_')) { activeTab = 'admin_farm'; } isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"></circle><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"></path></svg>
          <span>{{ t('tabAdmin') }}</span>
        </button>
      </nav>
        </div>
      </div>
    </div>

    <!-- Main Content Area -->
    <div class="main-content">
      <!-- Demo Mode / Read-Only Banner -->
      <div v-if="currentUser && currentUser.role === 'read_only'" style="margin-bottom: 24px; padding: 14px 20px; border-radius: var(--radius-sm); background: rgba(33, 150, 243, 0.08); border: 1px solid rgba(33, 150, 243, 0.35); color: #1565c0; display: flex; align-items: center; justify-content: space-between; gap: 16px; flex-wrap: wrap;">
        <div style="display: flex; align-items: center; gap: 10px;">
          <span style="font-size: 24px;">👁️</span>
          <div>
            <div style="font-weight: 700; font-size: 14px; color: #0d47a1;">{{ t('demoModeBannerTitle') }}</div>
            <div style="font-size: 13px; color: #1976d2; margin-top: 2px;">
              {{ t('demoModeBannerText') }}
            </div>
          </div>
        </div>
        <span style="background: rgba(33, 150, 243, 0.15); border: 1px solid rgba(33, 150, 243, 0.4); color: #0d47a1; font-weight: 700; font-size: 11px; letter-spacing: 0.5px; padding: 4px 10px; border-radius: 12px;">
          DEMO • READ-ONLY
        </span>
      </div>

      <!-- Horizontal Settings Submenu (inside main-content) -->
      <div v-if="(activeTab === 'settings' || activeTab === 'admin' || activeTab.startsWith('admin_')) && currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="masterdata-subnav" role="tablist">
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'admin_farm' || activeTab === 'admin' }" @click="activeTab = 'admin_farm'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 21h18"></path><path d="M5 21V7l8-4v18"></path><path d="M19 21V11l-6-4"></path><path d="M9 9v.01"></path><path d="M9 12v.01"></path><path d="M9 15v.01"></path><path d="M9 18v.01"></path></svg>
          <span>{{ t('tabAdminFarm') }}</span>
        </button>
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'admin_users' }" @click="activeTab = 'admin_users'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
          <span>{{ t('tabAdminUsers') }}</span>
        </button>
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'admin_notifications' }" @click="activeTab = 'admin_notifications'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path><path d="M13.73 21a2 2 0 0 1-3.46 0"></path></svg>
          <span>{{ t('tabAdminNotifications') }}</span>
        </button>
        <button type="button" role="tab" v-if="currentUser.role !== 'admin'" class="masterdata-subnav-item" :class="{ active: activeTab === 'admin_mcp' }" @click="activeTab = 'admin_mcp'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect><path d="M7 11V7a5 5 0 0 1 10 0v4"></path></svg>
          <span>{{ t('tabAdminMcp') }}</span>
        </button>
        <button type="button" role="tab" v-if="currentUser.role === 'admin'" class="masterdata-subnav-item" :class="{ active: activeTab === 'settings' }" @click="activeTab = 'settings'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="7 10 12 15 17 10"></polyline><line x1="12" y1="15" x2="12" y2="3"></line></svg>
          <span>{{ t('tabSettings') }}</span>
        </button>
      </div>

      <!-- Horizontal Field Logbook Submenu (inside main-content) -->
      <div v-if="activeTab === 'treatments' || activeTab === 'pesticides' || activeTab === 'agronomic_logs'" class="masterdata-subnav" role="tablist">
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'treatments' }" @click="activeTab = 'treatments'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect><line x1="16" y1="2" x2="16" y2="6"></line><line x1="8" y1="2" x2="8" y2="6"></line><line x1="3" y1="10" x2="21" y2="10"></line></svg>
          <span>{{ t('tabTreatments') }}</span>
        </button>
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'pesticides' }" @click="activeTab = 'pesticides'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 2v7.586l-4 4V19a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2v-5.414l-4-4V2z"></path><path d="M6 14h12"></path></svg>
          <span>{{ t('tabInventory') }}</span>
        </button>
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'agronomic_logs' }" @click="activeTab = 'agronomic_logs'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="16" y1="13" x2="8" y2="13"></line><line x1="16" y1="17" x2="8" y2="17"></line></svg>
          <span>{{ t('tabAgronomicDiary') }}</span>
        </button>
      </div>

      <!-- Horizontal Compliance Submenu (inside main-content) -->
      <div v-if="activeTab === 'waste_disposals' || activeTab === 'masterdata_sian' || activeTab === 'compliance_fertilizations'" class="masterdata-subnav" role="tablist">
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'waste_disposals' }" @click="activeTab = 'waste_disposals'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path><line x1="10" y1="11" x2="10" y2="17"></line><line x1="14" y1="11" x2="14" y2="17"></line></svg>
          <span>{{ t('tabWasteDisposals') }}</span>
        </button>
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'compliance_fertilizations' }" @click="activeTab = 'compliance_fertilizations'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"></path></svg>
          <span>{{ t('tabFertilizations') }}</span>
        </button>
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_sian' }" @click="activeTab = 'masterdata_sian'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 21h18"></path><path d="M3 10h18"></path><path d="M5 6h14"></path><path d="M4 10v11"></path><path d="M20 10v11"></path><path d="M8 14v3"></path><path d="M12 14v3"></path><path d="M16 14v3"></path></svg>
          <span>{{ t('tabSian') }}</span>
        </button>
      </div>

      <!-- Horizontal Reference Databases Submenu (inside main-content) -->
      <div v-if="(activeTab === 'masterdata_catalog' || activeTab === 'masterdata_eppo') && currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="masterdata-subnav" role="tablist">
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_catalog' }" @click="activeTab = 'masterdata_catalog'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"></path></svg>
          <span>{{ t('catalogTitle') }}</span>
        </button>
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_eppo' }" @click="activeTab = 'masterdata_eppo'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2a10 10 0 0 1 10 10c0 5.523-4.477 10-10 10S2 17.523 2 12c0-2.4 1.35-4.7 3.5-6"></path><path d="M12 6a6 6 0 0 1 6 6c0 3.3-2.7 6-6 6s-6-2.7-6-6"></path><circle cx="12" cy="12" r="2"></circle></svg>
          <span>{{ t('eppoCatalogTitle') }}</span>
        </button>
      </div>

      <!-- Horizontal Master Data Submenu (inside main-content) -->
      <div v-if="activeTab.startsWith('masterdata_') && activeTab !== 'masterdata_sian' && activeTab !== 'masterdata_catalog' && activeTab !== 'masterdata_eppo'" class="masterdata-subnav" role="tablist">
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_plots' }" @click="activeTab = 'masterdata_plots'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="3 6 9 3 15 6 21 3 21 18 15 21 9 18 3 21"></polygon><line x1="9" y1="3" x2="9" y2="18"></line><line x1="15" y1="6" x2="15" y2="21"></line></svg>
          <span>{{ t('plotsLabel') }}</span>
        </button>
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_operators' }" @click="activeTab = 'masterdata_operators'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
          <span>{{ t('operatorsLabel') }}</span>
        </button>
        <button type="button" role="tab" v-if="!isHobbyist" class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_sprayers' }" @click="activeTab = 'masterdata_sprayers'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"></circle><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"></path></svg>
          <span>{{ t('sprayersLabel') }}</span>
        </button>
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_tractors' }" @click="activeTab = 'masterdata_tractors'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="1" y="3" width="15" height="13"></rect><polygon points="16 8 20 8 23 11 23 16 16 16 16 8"></polygon><circle cx="5.5" cy="18.5" r="2.5"></circle><circle cx="18.5" cy="18.5" r="2.5"></circle></svg>
          <span>{{ t('tractorsLabel') }}</span>
        </button>
        <button type="button" role="tab" class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_maintenance' }" @click="activeTab = 'masterdata_maintenance'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"></path></svg>
          <span>{{ t('tabMaintenance') }}</span>
        </button>
      </div>

      <!-- TAB 1: DASHBOARD -->
      <DashboardView v-if="activeTab === 'dashboard'" />

      <!-- TAB 2: TREATMENTS LOG (CAMPANIA JOURNAL) -->
      <FieldLogbookView v-if="activeTab === 'treatments' || activeTab === 'pesticides' || activeTab === 'agronomic_logs'" />

      <!-- TAB: HARVESTS & TRANSFORMATIONS -->
      <HarvestsView v-if="activeTab === 'harvests'" />

      <!-- TAB 3.5: WASTE DISPOSALS REGISTER -->
      <ComplianceView v-if="activeTab === 'waste_disposals' || activeTab === 'compliance_fertilizations' || activeTab === 'masterdata_sian'" />

      <!-- TAB 4.1: MASTER DATA - PLOTS (SPLIT-VIEW) -->
      <MasterDataView v-if="activeTab.startsWith('masterdata_') && activeTab !== 'masterdata_sian'" />

      <!-- TAB: SIMPLIFIED FINANCES -->
      <FinancesView v-if="activeTab === 'finances'" />

      <!-- TAB: UNIFIED DEADLINES -->
      <DeadlinesView v-if="activeTab === 'deadlines'" />

      <!-- TAB: FIELD TASKS -->
      <FieldTasksView v-if="activeTab === 'field_tasks'" />

      <!-- TAB: MASTER DATA -> MACHINERY MAINTENANCE -->


      <!-- TAB: COMPLIANCE -> FERTILIZATIONS & ZVN NITROGEN BALANCE -->


      <!-- TAB 6d: SETTINGS -> MCP TOKENS -->
      <SettingsView v-if="(activeTab === 'admin' || activeTab === 'settings' || activeTab.startsWith('admin_')) && currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" />
    </div>

    <!-- MODAL 1: ADD FARM -->
    <AdminGlobalModals v-if="showFarmModal || showEditFarmModal || showUserModal || showMustChangePasswordModal" />
    <MasterDataModals v-if="showOperatorModal || showSprayerModal || showTractorModal || showPlotModal || showCropModal || showDrawModal || showMapModal" />
    <FieldLogbookModals v-if="showPurchaseModal || showTreatmentModal || showBarcodeModal" />
    <AgronomicModal v-if="showAgronomicModal" />
    <FieldTaskModal v-if="showFieldTaskModal" />
    <HarvestModal v-if="showHarvestModal" />
    <WasteModal v-if="showWasteDisposalModal" />
    <TransactionModal v-if="showTransactionModal" />
    <MaintenanceModal v-if="showMaintenanceModal" />
    <SearchPaletteModal v-if="showGlobalSearchResults" />

    <!-- Export Gratitude / Support Modal (shown once per session on export) -->
    <Dialog v-model:open="showExportSupportModal">
      <DialogContent class="max-w-[420px] w-[92vw] text-center p-6">
        <DialogHeader class="items-center text-center">
          <div class="mx-auto mb-2 flex h-12 w-12 items-center justify-center rounded-full bg-emerald-100 text-emerald-700">
            <CheckCircle2 class="h-6 w-6" />
          </div>
          <DialogTitle class="text-lg font-bold text-foreground">
            {{ exportSupportMessage || (currentLang === 'it' ? 'Documento esportato!' : 'Document exported!') }}
          </DialogTitle>
          <DialogDescription class="text-sm text-muted-foreground mt-1">
            {{ currentLang === 'it'
              ? 'AgriReg è gratuito e open source. Se ti fa risparmiare tempo, puoi sostenere lo sviluppo offrendomi un caffè!'
              : 'AgriReg is free and open source. If it saves you time, you can support development by buying me a coffee!' }}
          </DialogDescription>
        </DialogHeader>
        <div class="mt-5 flex flex-col sm:flex-row gap-2.5 justify-center">
          <a
            href="https://buymeacoffee.com/lhackyup"
            target="_blank"
            rel="noopener noreferrer"
            @click="showExportSupportModal = false"
            class="inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-lg bg-amber-400 hover:bg-amber-300 text-slate-900 font-bold text-sm shadow-sm transition-colors no-underline"
          >
            <span>☕</span>
            <span>{{ currentLang === 'it' ? 'Offrimi un caffè' : 'Buy me a coffee' }}</span>
          </a>
          <button
            type="button"
            @click="showExportSupportModal = false"
            class="inline-flex items-center justify-center px-4 py-2.5 rounded-lg border border-border bg-card hover:bg-accent text-foreground font-medium text-sm cursor-pointer transition-colors"
          >
            {{ currentLang === 'it' ? 'Chiudi' : 'Close' }}
          </button>
        </div>
      </DialogContent>
    </Dialog>
  </template>
</div>
</template>

<style scoped>
/* App.vue specific tweaks if necessary, main styles are in global style.css */
</style>
