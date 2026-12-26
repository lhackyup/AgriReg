<script setup>
import { ref, onMounted, computed, watch, nextTick } from 'vue'
import { jsPDF } from 'jspdf'
import autoTable from 'jspdf-autotable'

// Import html5-qrcode scanner (safely imported on mount for PWA compatibility)
let Html5QrcodeScanner = null

// i18n - Internationalization Dictionary
const currentLang = ref('it')
const isSidebarOpen = ref(false)

const translations = {
  en: {
    appName: 'AgriReg',
    selectFarm: 'Select Farm',
    addNewFarm: 'Add New Farm',
    connected: 'Connected',
    workingOffline: 'Working Offline',
    
    // Tabs
    tabDashboard: 'Dashboard',
    tabFieldLogbook: 'Field Logbook',
    tabCompliance: 'Compliance',
    tabTreatments: 'Treatment Log',
    tabInventory: 'Inventory & Stock',
    tabWasteDisposals: 'Waste Disposal (FIR)',
    tabMasterData: 'Master Data',
    tabSettings: 'Data Import',
    tabAdmin: 'Settings',
    tabSian: 'Fascicolo SIAN',
    adminTitle: 'Settings',
    adminSubtitle: 'Manage active farm profile and user permissions',
    usersTitle: 'User & Permissions Management',
    btnEditFarm: 'Edit Profile',
    modalEditFarmTitle: 'Edit Farm Profile',
    successFarmUpdated: 'Farm profile updated successfully!',
    btnAddUser: 'Add User / Invite',
    colEmail: 'Email',
    colPhone: 'Phone Number',
    colRole: 'Role',
    colFarms: 'Associated Farms',
    colActions: 'Actions',
    btnEdit: 'Edit',
    btnDelete: 'Delete',
    btnRemove: 'Remove',
    btnRemoveFromFarm: 'Remove from this Farm',
    modalUserTitle: 'User Profile & Associations',
    fieldEmail: 'Email Address *',
    fieldPhone: 'Phone Number *',
    fieldPassword: 'Password *',
    fieldPasswordHelp: '(Leave blank to keep existing password when editing)',
    fieldRole: 'Role *',
    fieldFarms: 'Assign Farms *',
    successUserSaved: 'User saved and associated successfully!',
    successUserRemoved: 'User dissociated from farm successfully!',

    // Dashboard
    dashboardTitle: 'Dashboard',
    dashboardSubtitle: 'Overview for:',
    noFarmSelected: 'No farm selected',
    totalPlots: 'Total Land Plots',
    loggedTreatments: 'Logged Treatments',
    licensedOperators: 'Licensed Operators',
    pendingSyncs: 'Pending Offline Synchronizations',
    pendingSyncsText: 'You have {count} treatments recorded offline that need to be synced with the server.',
    syncNow: 'Sync Now',
    connectToSync: 'Connect to internet to Sync',
    recentActivity: 'Recent Activity',
    noTreatmentsYet: 'No treatments recorded yet.',
    colDate: 'Date',
    colPlot: 'Plot',
    colProduct: 'Product',
    colTargetPest: 'Target Pest',
    colSafeHarvest: 'Safe Harvest',

    // Treatment Log
    treatmentLogTitle: 'Treatment Log (Campania Journal)',
    treatmentLogSubtitle: 'Official register of phytosanitary applications',
    btnExport: 'Export Register (JSON)',
    btnLogTreatment: 'Log Treatment',
    offlineQueue: 'Offline Queue (Not Synced yet)',
    offlineBuffer: 'OFFLINE BUFFER',
    colTime: 'Time',
    colArea: 'Area (ha)',
    colPesticide: 'Pesticide (Reg. Num)',
    colDosage: 'Dosage / ha',
    colTotalQty: 'Total Qty',
    colOperator: 'Operator',
    colCompliance: 'Compliance Status',
    recordedLate: 'Recorded Late (>30d)',
    statusOk: 'OK',
    noTreatmentsInDb: 'No treatments recorded in database.',

    // Inventory & Stock
    inventoryTitle: 'Inventory & Pesticide Stock',
    inventorySubtitle: 'Track purchases, invoices, and bind barcodes',
    btnScanBarcode: 'Scan Bottle Barcode',
    btnLogPurchase: 'Log Purchase',
    recentPurchases: 'Warehouse Stock',
    colInvoiceNum: 'Invoice Number',
    noPurchasesYet: 'No purchases logged yet.',
    mapBarcodeManually: 'Map Barcode',
    barcodeLabel: 'Barcode EAN-13',
    searchProductPlaceholder: 'Search Product for Association',
    typeBrandPlaceholder: 'Type commercial name...',
    selectedLabel: 'Selected:',
    btnSaveAssociation: 'Save Association',
    statusInStock: 'In Stock',
    statusRemoved: 'Discharged',
    statusDisposed: 'Empty for disposal',
    colStatus: 'Status',
    colExpiration: 'Expiration Date',
    colEarliestExpiration: 'Earliest Expiry',
    statusExpired: 'Expired',
    statusExpiringSoon: 'Expiring Soon',
    activeStockTitle: 'Active Stock in Warehouse',
    activeStockSubtitle: 'Total quantities currently available in storage',
    colBatches: 'Active Batches',
    noActiveStock: 'No pesticide products currently in stock.',

    // Master Data
    masterDataTitle: 'Master Data Management',
    plotsLabel: 'Land Plots',
    btnAdd: 'Add',
    cadastreLabel: 'Cadastre:',
    sheetLabel: 'Sheet',
    parcelLabel: 'Parcel',
    gsaaLabel: 'GSAA:',
    operatorsLabel: 'Operators',
    licenseLabel: 'License (Patentino):',
    expiresLabel: 'Expires:',
    sprayersLabel: 'Sprayers',
    lastCalibrationLabel: 'Last calibration:',
    avgVolumeLabel: 'Avg Volume:',
    fieldFiscalCode: 'Fiscal Code',
    fieldPhoneNumber: 'Phone Number',
    fieldEmail: 'Email Address',
    fieldOperatorType: 'Operator Type',
    fieldLicenseIssuance: 'License Issuance Date',
    fieldLicenseAttachment: 'License File/URL',
    fieldMedicalExp: 'Medical Exam Expiry',
    fieldSafetyCourseExp: 'Safety Course Expiry',
    fieldIsActive: 'Active Status',
    statusActive: 'Active',
    statusInactive: 'Inactive',
    typeTitolare: 'Owner',
    typeDipendente: 'Employee',
    typeCollaboratore: 'Family Collaborator',
    typeContoterzista: 'External Contractor',
    searchOperatorPlaceholder: 'Search operators by name, license, tax code...',
    searchPlotPlaceholder: 'Search land plots by name, sheet, parcel, GSAA...',

    // Settings
    settingsTitle: 'Data Imports',
    farmProfileLabel: 'Active Farm Profile',
    compNameLabel: 'Company Name:',
    vatLabel: 'VAT Number:',
    taxCodeLabel: 'Tax Code:',
    ownerLabel: 'Owner:',
    addressLabel: 'Address:',
    cityLabel: 'City:',
    noActiveFarm: 'No active farm. Create one from the sidebar.',
    openDataImporterLabel: 'Phytosanitary Open Data Importer',
    importerDesc: 'Download and updates the local reference list of pesticides directly using Italian Ministry of Health open datasets, avoiding commercial API costs.',
    btnImportOpenData: 'Synchronize/Import Ministry Open Data (CSV)',
    importerInstructionsTitle: 'Manual CSV Import Instructions',
    importerInstructionsDesc: 'If the automatic download from the Ministry website fails (e.g. due to server downtime or TLS handshake errors), you can manually download the CSV file and upload it here:',
    importerStep1: '1. Go to the official Italian Open Data portal page: {link}.',
    importerStep2: '2. Scroll down to the CSV resource section and click "Scarica" (Download).',
    importerStep3: '3. Choose the downloaded CSV file (e.g., PROD_FTS_6_XXXXXXXX.csv) using the form below.',
    btnUploadCSV: 'Upload Pesticides CSV File',
    successUpload: 'Successfully imported {count} pesticides from uploaded CSV!',
    registeredProductsCount: '{count} registered products',
    btnDownloadPDF: 'Download PDF Register',
    lastImportDateLabel: 'Last Update:',
    exportSectionTitle: 'Export Treatment Register',
    exportSectionDesc: 'Export the treatment log for the selected farm. You can optionally filter by a date range.',
    labelStartDate: 'Start Date',
    labelEndDate: 'End Date',
    btnExportJson: 'Export JSON',
    btnExportPdf: 'Download PDF',
    lastImportFileLabel: 'Source File:',
    catalogTitle: 'Reference Pesticides Catalog',
    catalogSearchPlaceholder: 'Search by name, reg. number, active substance...',
    catalogShowing: 'Showing first {count} matching products',
    catalogTotal: 'Total matching: {total}',
    colRegNum: 'Reg. Number',
    colActiveSubstances: 'Active Substances',
    colSafetyInterval: 'Safety Interval (Days)',
    colHazard: 'Hazard Class',
    eppoCatalogTitle: 'Reference EPPO Codes (Crops)',
    colEppoCode: 'EPPO Code',
    colScientificName: 'Scientific Name',
    colItalianName: 'Italian Name',
    colEnglishName: 'English Name',
    colEppoType: 'Type',
    eppoSearchPlaceholder: 'Search crop by name or EPPO code...',
    pestSearchPlaceholder: 'Search target pest by name or EPPO code...',
    eppoImporterTitle: 'Reference EPPO Codes Importer (XML)',
    eppoImporterDesc: 'Import and update crop EPPO codes from the official XML file.',
    btnUploadXmlEppo: 'Upload EPPO XML File',
    eppoCountLabel: 'EPPO codes registered:',
    successEppoImport: 'Successfully imported {count} active EPPO codes!',
    importingEppo: 'Importing EPPO codes, please wait... (this may take a few seconds)',
    eppoImporterInstructionsTitle: 'EPPO Portal Download Instructions',
    eppoImporterInstructionsDesc: 'To obtain the official EPPO codes file, follow these steps:',
    eppoStep1: '1. Go to the EPPO Data Services site: {link}.',
    eppoStep2: '2. Register for a free account and login.',
    eppoStep3: '3. Navigate to the "Downloads" section in the menu.',
    eppoStep4: '4. Locate "EPPO Codes in XML format" (full export) and download the ZIP file.',
    eppoStep5: '5. Extract the ZIP archive to obtain the "fullcodes.xml" file.',
    eppoStep6: '6. Upload "fullcodes.xml" using the upload form below.',




    // Modals
    modalFarmTitle: 'Create Farm Profile',
    modalOperatorTitle: 'Add Operator',
    modalSprayerTitle: 'Add Sprayer',
    modalPlotTitle: 'Add Land Plot',
    modalPurchaseTitle: 'Record Pesticide Purchase',
    modalTreatmentTitle: 'Log Pesticide Treatment',
    modalBarcodeTitle: 'Scan Pesticide Barcode',
    btnDrawOnMap: 'Draw on Map',
    modalDrawTitle: 'Draw Boundaries',
    btnApply: 'Apply',
    drawInstruction: 'Click on the map to place polygon vertices. Click the first vertex to close it.',
    drawCropInstruction: 'Draw the crop boundaries keeping inside the dashed gray plot boundaries.',
    
    // Buttons
    btnCancel: 'Cancel',
    btnSave: 'Save',
    btnSaveProfile: 'Save Profile',
    btnSaveStock: 'Save Stock',
    btnSavePlot: 'Save Plot',
    btnCloseScanner: 'Close Scanner',
    btnCheckBarcode: 'Check Barcode',
    btnDelete: 'Delete',
    confirmDeleteTreatment: 'Are you sure you want to delete this treatment?',
    confirmDeleteOperator: 'Are you sure you want to delete this operator?',
    confirmDeleteSprayer: 'Are you sure you want to delete this sprayer?',
    confirmDeleteTractor: 'Are you sure you want to delete this tractor?',
    modalOperatorEditTitle: 'Edit Operator',
    modalSprayerEditTitle: 'Edit Sprayer',
    modalTractorTitle: 'Add Tractor',
    modalTractorEditTitle: 'Edit Tractor',
    tractorsLabel: 'Tractors',
    fieldTractorEquip: 'Tractor',
    fieldTractorNone: 'None / Hand pushed',
    formAlertTractorInsurance: '🚨 CRITICAL WARNING: Selected tractor insurance expired on {date}!',
    formAlertTractorRevision: '🚨 CRITICAL WARNING: Selected tractor revision expired on {date}!',
    fieldTractorBrand: 'Brand *',
    fieldTractorModel: 'Model *',
    fieldTractorLicensePlate: 'License Plate',
    fieldTractorSerialNumber: 'Serial Number',
    fieldTractorYear: 'Year',
    fieldTractorPowerHP: 'Power (HP)',
    fieldTractorTractionType: 'Traction Type',
    fieldTractorFuelType: 'Fuel Type',
    fieldTractorHourlyConsumption: 'Hourly Consumption (l/h)',
    fieldTractorUmaCode: 'UMA Code',
    fieldTractorWorkingHours: 'Working Hours',
    fieldTractorLastServiceHours: 'Last Service Hours',
    fieldTractorNextServiceHours: 'Next Service Hours',
    fieldTractorStatus: 'Status',
    fieldTractorInsuranceDate: 'Insurance Expiration Date',
    fieldTractorRevisionDate: 'Next Revision Date',
    fieldTractorLastRevisionDate: 'Last Revision Date',
    colSoilType: 'Soil Type',
    colIrrigationType: 'Irrigation',
    colCultivationRegime: 'Cultivation Regime',
    colNitrateVulnerable: 'Nitrate Vulnerable (ZVN)',
    labelZvnYes: 'Vulnerable (ZVN)',
    labelZvnNo: 'Not Vulnerable',
    labelSoilType: 'Soil Type',
    labelIrrigationType: 'Irrigation Type',
    labelCultivationRegime: 'Cultivation Regime',
    labelNitrateVulnerable: 'Nitrate Vulnerable Zone',
    plotsFreeArea: 'Free Area',
    tabCrops: 'Crops / Cultivations',
    btnCropsManage: 'Manage Crops',
    modalCropTitle: 'Add Crop',
    modalCropEditTitle: 'Edit Crop',
    fieldCropName: 'Crop Name',
    fieldCropEPPO: 'EPPO Code',
    fieldCropArea: 'Area (hectares)',
    fieldSowingDate: 'Sowing/Planting Date (Optional)',
    fieldHarvestDate: 'Harvest Date',
    fieldCropStatus: 'Status',
    statusActive: 'Active',
    statusHarvested: 'Harvested',
    confirmDeleteCrop: 'Are you sure you want to delete this crop cycle?',
    errPlotAreaExceeded: 'Insufficient free area on this plot!',
    successTreatmentDeleted: 'Treatment deleted successfully!',
    successTreatmentUpdated: 'Treatment updated successfully!',

    // Validation/Alerts
    errMissingPlot: 'Land plot is required',
    errMissingOperator: 'Operator is required',
    errMissingDate: 'Treatment date is required',
    errMissingPesticide: 'Pesticide is required',
    errMissingQty: 'Total quantity used must be greater than 0',
    errMissingDosage: 'Dosage per hectare must be greater than 0',
    errMissingTargetPest: 'Target pest is required',
    errMissingEppo: 'EPPO crop code is required',
    validationErrorsTitle: 'Please correct the following errors before saving:',
    errFillMandatory: 'Missing mandatory fields',
    errInvalidDate: 'Invalid date format (must be YYYY-MM-DD)',
    errPesticideNotFound: 'Pesticide not found in reference database',
    errRevokedBlocked: 'CRITICAL: Revoked pesticides cannot be applied!',
    errLicenseExpired: 'CRITICAL: Operators with expired license cannot perform treatments!',
    errSprayerCalibrationExpired: 'COMPLIANCE ERROR: Sprayers with expired calibration cannot be used for treatments!',
    errGenericApi: 'API Request failed',
    warnLateRecord: 'Warning: Treatment recorded late. Delay: {days} days (> 30 days limit)',
    successImport: 'Successfully imported {count} pesticides from Open Data!',
    successTreatment: 'Treatment recorded successfully!',
    successMapping: 'Barcode mapped successfully!',
    detectedProduct: 'Detected product:',
    barcodeNotMapped: 'Barcode {barcode} not mapped to a pesticide. Select product to map it.',
    
    // Warnings in treatment form
    formAlertRevoked: '🚨 CRITICAL WARNING: The selected pesticide was revoked on {date}. You cannot record treatments with banned products.',
    formAlertLicense: '🚨 CRITICAL WARNING: Operator {name}\'s patentino expired on {date}. Cannot execute treatments.',
    formAlertSprayerCalibration: '🚨 CRITICAL WARNING: The selected sprayer calibration expired on {date}. Cannot execute treatments.',
    formAlertSprayerCalibrationWarning: '⚠️ WARNING: The selected sprayer calibration is expiring soon on {date}.',
    formAlertLate: '⚠️ Legal Alert: This treatment date is older than 30 days. Late recording will be flagged in the registry.',
    formAlertCarenza: 'ℹ️ PHI Safety: Product requires a safety waiting period of {days} days. Earliest safe harvest: {date}.',

    // Forms Labels/Fields
    fieldCompName: 'Company Name *',
    fieldVat: 'VAT Number *',
    fieldTaxCode: 'Tax Code',
    fieldOwner: 'Owner Name *',
    fieldAddress: 'Address',
    fieldMunicipality: 'Municipality *',
    fieldPostalCode: 'Postal Code *',
    fieldProvince: 'Province *',
    fieldFullName: 'Full Name *',
    fieldLicenseNum: 'License Number (Patentino) *',
    fieldLicenseExp: 'License Expiration Date *',
    fieldBrand: 'Brand *',
    fieldModel: 'Model *',
    fieldLastCalibration: 'Last Calibration Date *',
    fieldAvgVolume: 'Avg Spraying Volume (liters/ha)',
    fieldSprayerType: 'Sprayer Type *',
    fieldTankCapacity: 'Tank Capacity (liters) *',
    fieldSerialNumber: 'Serial Number / Registration Plate *',
    fieldCalibrationCertificate: 'Calibration Certificate Number *',
    fieldNextCalibration: 'Next Calibration Expiry Date *',
    colSprayerType: 'Type',
    colTankCapacity: 'Capacity',
    colSerialNumber: 'Serial Num.',
    colCalibrationCertificate: 'Certificate',
    colNextCalibration: 'Next Calibration',
    fieldInternalName: 'Internal Name * (e.g. Vigna Nuova)',
    fieldPlotPlaceholder: 'Plot nickname...',
    fieldGsaaCode: 'GSAA Code (Geospatial Aid Application code)',
    fieldGsaaPlaceholder: 'GSAA ID...',
    fieldCadastralSheet: 'Cadastral Sheet *',
    fieldCadastralParcel: 'Cadastral Parcel *',
    fieldAreaHectares: 'Area in Hectares *',
    fieldWktGeom: 'Geospatial Geometry (Optional - WKT Polygon)',
    fieldWktPlaceholder: 'POLYGON((lon lat, ...))',
    fieldPurchaseDate: 'Purchase Date *',
    fieldPesticideSearch: 'Search and Select Pesticide *',
    fieldBrandPlaceholder: 'Type brand name...',
    fieldQtyPurchased: 'Quantity purchased (kg-l) *',
    fieldInvoiceNumber: 'Invoice Number *',
    fieldLandPlot: 'Land Plot *',
    fieldOperator: 'Operator *',
    fieldTreatmentDate: 'Date of Treatment *',
    fieldStartTime: 'Start Time (HH:MM)',
    fieldDosageHectare: 'Dosage per hectare (kg-l/ha) *',
    fieldTotalQtyUsed: 'Total Quantity Used (kg-l) *',
    fieldTargetPest: 'Target Pest * (e.g. Peronospora)',
    fieldEppoCode: 'EPPO Crop Code *',
    fieldEppoPlaceholder: 'e.g. VITIS',
    fieldSprayerEquip: 'Sprayer Equipment',
    fieldSprayerNone: 'None / Manual sprayer',
    fieldBbchStage: 'BBCH Growth Stage (Optional)',
    fieldBbchPlaceholder: 'e.g. BBCH 61',
    fieldIsContractor: 'Performed by Contractor (Contoterzista)',
    fieldContractorPlaceholder: 'Enter Contractor company name...',
    fieldNotes: 'Notes / Environmental conditions',
    barcodeScannerDesc: 'Position the barcode of the product bottle in the camera window.',
    barcodeScannerFallback: 'If camera scan fails, write code manually:',
    barcodeFallbackPlaceholder: 'e.g. 10001 or commercial EAN',
    loginTitle: 'Access to AgriReg',
    passwordLabel: 'Password',
    phoneLabel: 'Phone Number (for MFA)',
    roleLabel: 'Role',
    roleOwner: 'Farm Owner (Imprenditore)',
    roleOperator: 'Farm Operator',
    roleReadOnly: 'Read Only User',
    btnLogin: 'Login',
    btnDemoLogin: 'Explore as Guest (Demo Read-Only)',
    demoModeBannerTitle: 'Demonstration Mode (Read-Only)',
    demoModeBannerText: 'You are browsing AgriReg as a guest user. All consultation, filtering, and register export features (PDF, Excel, GSAA) are active, while data modifications are disabled.',
    sianReadOnlyNotice: 'In read-only mode, importing new SIAN files is disabled. You can view sync status and export PDF / Excel / GSAA reports.',
    btnRegister: 'Register',
    noAccountText: "Don't have an account?",
    haveAccountText: 'Already have an account?',
    btnGoToRegister: 'Register here',
    btnGoToLogin: 'Login here',
    btnLogout: 'Logout',
    userRoleLabel: 'Role:',
    setupFirstFarmTitle: 'Setup Your First Farm',
    setupFirstFarmDesc: 'Welcome to AgriReg! As an administrator, you must register the first agricultural farm before you can start using the application.',
    noFarmsUserTitle: 'No Farm Associated',
    noFarmsUserDesc: 'There are no farms associated with this account. An administrator must first create a farm and link your account to it before you can access the application.',
    barcodeImporterTitle: 'Barcode Mappings Importer (CSV)',
    barcodeImporterDesc: 'Upload a CSV file containing barcode (EAN-13) mappings to official registration numbers. The CSV file must contain at least "barcode" and "registration_number" headers.',
    btnUploadBarcodeCSV: 'Select Barcode CSV File',
    btnDownloadExample: 'Download Example Template (CSV)',
    complianceAlertsTitle: 'Compliance Calendar & Alerts',
    complianceAlertsSubtitle: 'Pending compliance checks on operators, sprayers, tractors, and stock.',
    noComplianceAlerts: 'All compliance checks passed. No alerts detected!',
    categoryTractor: 'Tractor',
    categoryOperator: 'Operator',
    categorySprayer: 'Sprayer',
    categoryStock: 'Inventory / Product',
    actionResolve: 'Resolve ➔',
    alertTypeExpired: 'EXPIRED',
    alertTypeWarning: 'WARNING',
    btnDisposeStock: 'Dispose stock',
    btnDisposeStockTooltip: 'Log waste disposal for this empty container'
  },
  it: {
    appName: 'AgriReg',
    selectFarm: 'Seleziona Azienda',
    addNewFarm: 'Aggiungi Nuova Azienda',
    connected: 'Connesso',
    workingOffline: 'Modalità Offline',
    
    // Tabs
    tabDashboard: 'Cruscotto',
    tabFieldLogbook: 'Quaderno di Campagna',
    tabCompliance: 'Adempimenti',
    tabTreatments: 'Registro Trattamenti',
    tabInventory: 'Inventario e Scorte',
    tabWasteDisposals: 'Registro Rifiuti (FIR)',
    tabMasterData: 'Anagrafiche',
    tabSettings: 'Importazione Dati',
    tabAdmin: 'Impostazioni',
    tabSian: 'Fascicolo SIAN',
    adminTitle: 'Impostazioni',
    adminSubtitle: 'Gestisci il profilo dell\'azienda attiva e i permessi degli utenti',
    usersTitle: 'Gestione Utenti e Permessi',
    btnEditFarm: 'Modifica Profilo',
    modalEditFarmTitle: 'Modifica Profilo Azienda',
    successFarmUpdated: 'Profilo azienda aggiornato con successo!',
    btnAddUser: 'Aggiungi / Invita Utente',
    colEmail: 'Email',
    colPhone: 'Telefono',
    colRole: 'Ruolo',
    colFarms: 'Aziende Associate',
    colActions: 'Azioni',
    btnEdit: 'Modifica',
    btnDelete: 'Elimina',
    btnRemove: 'Rimuovi',
    btnRemoveFromFarm: 'Rimuovi da questa azienda',
    modalUserTitle: 'Profilo Utente e Associazioni',
    fieldEmail: 'Indirizzo Email *',
    fieldPhone: 'Numero di Telefono *',
    fieldPassword: 'Password *',
    fieldPasswordHelp: '(Lascia vuoto per mantenere la password esistente in modifica)',
    fieldRole: 'Ruolo *',
    fieldFarms: 'Assegna ad Aziende *',
    successUserSaved: 'Utente salvato ed associato correttamente!',
    successUserRemoved: 'Utente rimosso dall\'azienda correttamente!',

    // Dashboard
    dashboardTitle: 'Cruscotto',
    dashboardSubtitle: 'Panoramica per:',
    noFarmSelected: 'Nessuna azienda selezionata',
    totalPlots: 'Totale Lotti Terreno',
    loggedTreatments: 'Trattamenti Registrati',
    licensedOperators: 'Operatori con Patentino',
    pendingSyncs: 'Sincronizzazioni Offline Pendenti',
    pendingSyncsText: 'Hai {count} trattamenti registrati offline che devono essere sincronizzati con il server.',
    syncNow: 'Sincronizza Ora',
    connectToSync: 'Connettiti a internet per Sincronizzare',
    recentActivity: 'Attività Recente',
    noTreatmentsYet: 'Nessun trattamento registrato.',
    colDate: 'Data',
    colPlot: 'Lotto',
    colProduct: 'Prodotto',
    colTargetPest: 'Avversità Bersaglio',
    colSafeHarvest: 'Raccolta Sicura',

    // Treatment Log
    treatmentLogTitle: 'Registro dei Trattamenti (Giornale di Campagna)',
    treatmentLogSubtitle: 'Registro ufficiale dei trattamenti fitosanitari dell\'azienda',
    btnExport: 'Esporta Registro (JSON)',
    btnLogTreatment: 'Registra Trattamento',
    offlineQueue: 'Coda Offline (Non Sincronizzata)',
    offlineBuffer: 'BUFFER OFFLINE',
    colTime: 'Ora',
    colArea: 'Area (ha)',
    colPesticide: 'Fitosanitario (N. Reg.)',
    colDosage: 'Dose / ha',
    colTotalQty: 'Quantità Tot.',
    colOperator: 'Operatore',
    colCompliance: 'Stato Conformità',
    recordedLate: 'Registrato in Ritardo (>30gg)',
    statusOk: 'OK',
    noTreatmentsInDb: 'Nessun trattamento registrato nel database.',

    // Inventory & Stock
    inventoryTitle: 'Magazzino e Scorte Fitofarmaci',
    inventorySubtitle: 'Traccia gli acquisti, le fatture e associa i codici a barre',
    btnScanBarcode: 'Scansiona Barcode Flacone',
    btnLogPurchase: 'Registra Acquisto',
    recentPurchases: 'Scorte in Magazzino',
    colInvoiceNum: 'Numero Fattura',
    noPurchasesYet: 'Nessun acquisto registrato.',
    mapBarcodeManually: 'Associa Barcode',
    barcodeLabel: 'Codice a Barre EAN-13',
    searchProductPlaceholder: 'Cerca Prodotto da Associare',
    typeBrandPlaceholder: 'Digita il nome commerciale...',
    selectedLabel: 'Selezionato:',
    btnSaveAssociation: 'Salva Associazione',
    statusInStock: 'In magazzino',
    statusRemoved: 'Uscito dal magazzino',
    statusDisposed: 'Vuoto a smaltire',
    colStatus: 'Stato',
    colExpiration: 'Data di Scadenza',
    colEarliestExpiration: 'Scadenza più vicina',
    statusExpired: 'Scaduto',
    statusExpiringSoon: 'In Scadenza',
    activeStockTitle: 'Scorte Attive in Magazzino',
    activeStockSubtitle: 'Quantità totali attualmente disponibili per i trattamenti',
    colBatches: 'Lotti Attivi',
    noActiveStock: 'Nessun fitofarmaco attualmente disponibile in magazzino.',

    // Master Data
    masterDataTitle: 'Gestione Anagrafiche di Base',
    plotsLabel: 'Lotti di Terreno',
    btnAdd: 'Aggiungi',
    cadastreLabel: 'Catasto:',
    sheetLabel: 'Foglio',
    parcelLabel: 'Mappale/Part.',
    gsaaLabel: 'GSAA:',
    operatorsLabel: 'Operatori (Abilitati)',
    licenseLabel: 'N. Abilitazione (Patentino):',
    expiresLabel: 'Scade il:',
    sprayersLabel: 'Attrezzature (Irroratrici)',
    lastCalibrationLabel: 'Ultima Taratura:',
    avgVolumeLabel: 'Volume Medio:',
    fieldFiscalCode: 'Codice Fiscale',
    fieldPhoneNumber: 'Numero di Telefono',
    fieldEmail: 'Indirizzo Email',
    fieldOperatorType: 'Tipo Operatore',
    fieldLicenseIssuance: 'Data Rilascio Patentino',
    fieldLicenseAttachment: 'Allegato Patentino (File/URL)',
    fieldMedicalExp: 'Scadenza Visita Medica',
    fieldSafetyCourseExp: 'Scadenza Corso Sicurezza',
    fieldIsActive: 'Operatore Attivo',
    statusActive: 'Attivo',
    statusInactive: 'Non Attivo',
    typeTitolare: 'Titolare',
    typeDipendente: 'Dipendente',
    typeCollaboratore: 'Coadiuvante Familiare',
    typeContoterzista: 'Contoterzista',
    searchOperatorPlaceholder: 'Cerca operatori per nome, patentino, codice fiscale...',
    searchPlotPlaceholder: 'Cerca lotti di terreno per nome, foglio, mappale, GSAA...',

    // Settings
    settingsTitle: 'Importazione Dati',
    farmProfileLabel: 'Profilo Azienda Attiva',
    compNameLabel: 'Ragione Sociale:',
    vatLabel: 'Partita IVA:',
    taxCodeLabel: 'Codice Fiscale:',
    ownerLabel: 'Titolare:',
    addressLabel: 'Indirizzo:',
    cityLabel: 'Sede:',
    noActiveFarm: 'Nessuna azienda attiva. Creane una dalla barra laterale.',
    openDataImporterLabel: 'Importatore Open Data Fitofarmaci',
    importerDesc: 'Scarica e aggiorna l\'elenco di riferimento dei fitofarmaci registrati in Italia utilizzando i dataset settimanali gratuiti del Ministero della Salute, senza costi di API.',
    btnImportOpenData: 'Sincronizza/Importa Open Data Ministero (CSV)',
    importerInstructionsTitle: 'Istruzioni Importazione Manuale CSV',
    importerInstructionsDesc: 'In caso di errore di collegamento automatico con il portale del Ministero (es. disservizi del server ministeriale o errori di handshake TLS), puoi scaricare manualmente il file CSV ufficiale e caricarlo qui sotto:',
    importerStep1: '1. Accedi alla pagina ufficiale del dataset sul portale Open Data: {link}.',
    importerStep2: '2. Trova la risorsa contrassegnata come "CSV" e premi su "Scarica".',
    importerStep3: '3. Seleziona il file CSV scaricato dal tuo computer (es. PROD_FTS_6_XXXXXXXX.csv) nel modulo sottostante.',
    btnUploadCSV: 'Carica File CSV Fitofarmaci',
    successUpload: 'Importazione completata con successo! Inseriti {count} fitofarmaci dal file CSV caricato!',
    registeredProductsCount: '{count} prodotti registrati',
    btnDownloadPDF: 'Scarica Registro PDF',
    lastImportDateLabel: 'Ultimo Aggiornamento:',
    exportSectionTitle: 'Esportazione Registro Trattamenti',
    exportSectionDesc: 'Esporta il registro dei trattamenti dell\'azienda attiva. È possibile facoltativamente filtrare per un intervallo di date.',
    labelStartDate: 'Data Inizio',
    labelEndDate: 'Data Fine',
    btnExportJson: 'Esporta JSON',
    btnExportPdf: 'Scarica PDF',
    lastImportFileLabel: 'File Sorgente:',
    catalogTitle: 'Catalogo Fitosanitari di Riferimento',
    catalogSearchPlaceholder: 'Cerca per nome, n. registrazione, sostanza attiva...',
    catalogShowing: 'Mostrati i primi {count} prodotti corrispondenti',
    catalogTotal: 'Totale corrispondenti: {total}',
    colRegNum: 'N. Registrazione',
    colActiveSubstances: 'Sostanze Attive',
    colSafetyInterval: 'Tempo di Carenza (Giorni)',
    colHazard: 'Classe di Pericolo',
    eppoCatalogTitle: 'Codici EPPO di Riferimento (Colture)',
    colEppoCode: 'Codice EPPO',
    colScientificName: 'Nome Scientifico',
    colItalianName: 'Nome Italiano',
    colEnglishName: 'Nome Inglese',
    colEppoType: 'Tipologia',
    eppoSearchPlaceholder: 'Cerca coltura per nome o codice EPPO...',
    pestSearchPlaceholder: 'Cerca avversità bersaglio per nome o codice EPPO...',
    eppoImporterTitle: 'Importatore Codici EPPO (XML)',
    eppoImporterDesc: 'Importa ed aggiorna i codici EPPO delle colture dal file XML ufficiale.',
    btnUploadXmlEppo: 'Carica File XML EPPO',
    eppoCountLabel: 'Codici EPPO registrati:',
    successEppoImport: 'Importazione completata: {count} codici EPPO attivi caricati!',
    importingEppo: 'Importazione dei codici EPPO in corso... (potrebbe richiedere alcuni secondi)',
    eppoImporterInstructionsTitle: 'Istruzioni per il Download dal Portale EPPO',
    eppoImporterInstructionsDesc: 'Per scaricare il file ufficiale dei codici EPPO, segui questi passaggi:',
    eppoStep1: '1. Vai sul sito EPPO Data Services: {link}.',
    eppoStep2: '2. Registrati per un account gratuito ed effettua il login.',
    eppoStep3: '3. Naviga nella sezione "Downloads" dal menu.',
    eppoStep4: '4. Trova la voce "EPPO Codes in XML format" (esportazione completa) e scarica il file ZIP.',
    eppoStep5: '5. Estrai l\'archivio ZIP per ottenere il file "fullcodes.xml".',
    eppoStep6: '6. Carica il file "fullcodes.xml" tramite il form sottostante.',




    // Modals
    modalFarmTitle: 'Crea Profilo Azienda Agricola',
    modalOperatorTitle: 'Aggiungi Operatore',
    modalSprayerTitle: 'Aggiungi Attrezzatura (Irroratrice)',
    modalPlotTitle: 'Aggiungi Lotto di Terreno',
    modalPurchaseTitle: 'Registra Acquisto Fitosanitario',
    modalTreatmentTitle: 'Registra Trattamento Fitosanitario',
    modalBarcodeTitle: 'Scansiona Codice a Barre',
    btnDrawOnMap: 'Disegna su Mappa',
    modalDrawTitle: 'Disegna Confini',
    btnApply: 'Applica',
    drawInstruction: 'Fai clic sulla mappa per posizionare i vertici del poligono. Fai clic sul primo vertice per chiuderlo.',
    drawCropInstruction: 'Disegna i confini della coltura rimanendo all\'interno dei confini tratteggiati in grigio del lotto.',
    
    // Buttons
    btnCancel: 'Annulla',
    btnSave: 'Salva',
    btnSaveProfile: 'Salva Profilo',
    btnSaveStock: 'Salva Scorta',
    btnSavePlot: 'Salva Lotto',
    btnCloseScanner: 'Chiudi Scanner',
    btnCheckBarcode: 'Verifica Codice',
    btnDelete: 'Elimina',
    confirmDeleteTreatment: 'Sei sicuro di voler eliminare questo trattamento?',
    confirmDeleteOperator: 'Sei sicuro di voler eliminare questo operatore?',
    confirmDeleteSprayer: 'Sei sicuro di voler eliminare questa attrezzatura?',
    confirmDeleteTractor: 'Sei sicuro di voler eliminare questo trattore?',
    modalOperatorEditTitle: 'Modifica Operatore',
    modalSprayerEditTitle: 'Modifica Attrezzatura',
    modalTractorTitle: 'Aggiungi Trattore',
    modalTractorEditTitle: 'Modifica Trattore',
    tractorsLabel: 'Trattori',
    fieldTractorEquip: 'Trattore',
    fieldTractorNone: 'Nessuno / Manuale',
    formAlertTractorInsurance: '🚨 VIOLAZIONE NORMATIVA: L\'assicurazione del trattore selezionato è scaduta in data {date}!',
    formAlertTractorRevision: '🚨 VIOLAZIONE NORMATIVA: La revisione del trattore selezionato è scaduta in data {date}!',
    fieldTractorBrand: 'Marca *',
    fieldTractorModel: 'Modello *',
    fieldTractorLicensePlate: 'Targa',
    fieldTractorSerialNumber: 'N. Telaio / Serie',
    fieldTractorYear: 'Anno',
    fieldTractorPowerHP: 'Potenza (CV)',
    fieldTractorTractionType: 'Tipo Trazione',
    fieldTractorFuelType: 'Alimentazione',
    fieldTractorHourlyConsumption: 'Consumo Orario (l/h)',
    fieldTractorUmaCode: 'Codice UMA',
    fieldTractorWorkingHours: 'Ore Lavoro Attuali',
    fieldTractorLastServiceHours: 'Ore Ultimo Tagliando',
    fieldTractorNextServiceHours: 'Ore Prossimo Tagliando',
    fieldTractorStatus: 'Stato',
    fieldTractorInsuranceDate: 'Scadenza Assicurazione',
    fieldTractorRevisionDate: 'Prossima Revisione',
    fieldTractorLastRevisionDate: 'Ultima Revisione',
    colSoilType: 'Tipo Terreno',
    colIrrigationType: 'Irrigazione',
    colCultivationRegime: 'Regime Coltivazione',
    colNitrateVulnerable: 'Vulnerabile Nitrati (ZVN)',
    labelZvnYes: 'Vulnerabile (ZVN)',
    labelZvnNo: 'Non Vulnerabile',
    labelSoilType: 'Tipo Terreno',
    labelIrrigationType: 'Tipo Irrigazione',
    labelCultivationRegime: 'Regime di Coltivazione',
    labelNitrateVulnerable: 'Zona Vulnerabile Nitrati (ZVN)',
    plotsFreeArea: 'Superficie Libera',
    tabCrops: 'Colture / Coltivazioni',
    btnCropsManage: 'Gestisci Coltivazioni',
    modalCropTitle: 'Aggiungi Coltivazione',
    modalCropEditTitle: 'Modifica Coltivazione',
    fieldCropName: 'Nome Coltura',
    fieldCropEPPO: 'Codice EPPO',
    fieldCropArea: 'Superficie (ettari)',
    fieldSowingDate: 'Data di Semina/Impianto (Opzionale)',
    fieldHarvestDate: 'Data di Raccolta',
    fieldCropStatus: 'Stato',
    statusActive: 'Attiva',
    statusHarvested: 'Raccolta',
    confirmDeleteCrop: 'Sei sicuro di voler eliminare questo ciclo colturale?',
    errPlotAreaExceeded: 'Superficie libera insufficiente su questo lotto!',
    successTreatmentDeleted: 'Trattamento eliminato con successo!',
    successTreatmentUpdated: 'Trattamento aggiornato con successo!',

    // Validation/Alerts
    errMissingPlot: 'Il lotto di terreno è obbligatorio',
    errMissingOperator: 'L\'operatore è obbligatorio',
    errMissingDate: 'La data del trattamento è obbligatoria',
    errMissingPesticide: 'Il fitofarmaco è obbligatorio',
    errMissingQty: 'La quantità totale utilizzata deve essere maggiore di 0',
    errMissingDosage: 'La dose per ettaro deve essere maggiore di 0',
    errMissingTargetPest: 'L\'avversità bersaglio è obbligatoria',
    errMissingEppo: 'Il codice coltura EPPO è obbligatorio',
    validationErrorsTitle: 'Correggi i seguenti errori prima di salvare:',
    errFillMandatory: 'Compila tutti i campi obbligatori',
    errInvalidDate: 'Formato data non valido (richiesto AAAA-MM-GG)',
    errPesticideNotFound: 'Fitofarmaco non trovato nella banca dati locale',
    errRevokedBlocked: 'ERRORE DI COMPLIANCE: I fitofarmaci revocati/vietati non possono essere applicati!',
    errLicenseExpired: 'ERRORE DI COMPLIANCE: Gli operatori con patentino scaduto non possono eseguire trattamenti!',
    errSprayerCalibrationExpired: 'ERRORE DI COMPLIANCE: Le irroratrici con taratura scaduta non possono essere impiegate per i trattamenti!',
    errGenericApi: 'Richiesta API fallita',
    warnLateRecord: 'Allerta Legale: Trattamento inserito con oltre 30 giorni di ritardo ({days} giorni trascorsi)',
    successImport: 'Importazione completata con successo! Inseriti {count} fitofarmaci Open Data!',
    successTreatment: 'Trattamento registrato con successo nel giornale di campagna!',
    successMapping: 'Codice a barre associato con successo al fitofarmaco!',
    detectedProduct: 'Prodotto rilevato:',
    barcodeNotMapped: 'Codice {barcode} non associato a nessun fitofarmaco. Seleziona il prodotto per associarlo.',
    
    // Warnings in treatment form
    formAlertRevoked: '🚨 VIOLAZIONE NORMATIVA: Il fitofarmaco selezionato è stato revocato in data {date}. Non è consentito l\'uso di prodotti revocati.',
    formAlertLicense: '🚨 VIOLAZIONE NORMATIVA: L\'abilitazione (patentino) dell\'operatore {name} è scaduta in data {date}. Non può eseguire il trattamento.',
    formAlertSprayerCalibration: '🚨 VIOLAZIONE NORMATIVA: La taratura dell\'irroratrice selezionata è scaduta in data {date}. Non può essere impiegata per il trattamento.',
    formAlertSprayerCalibrationWarning: '⚠️ ATTENZIONE: La taratura dell\'irroratrice selezionata scadrà a breve in data {date}.',
    formAlertLate: '⚠️ Allerta Legale: La data di questo trattamento è antecedente di oltre 30 giorni. Il ritardo verrà segnalato a registro.',
    formAlertCarenza: 'ℹ️ Tempo di Carenza: Il prodotto richiede un periodo di sicurezza di {days} giorni. Raccolta sicura a partire dal: {date}.',

    // Forms Labels/Fields
    fieldCompName: 'Ragione Sociale *',
    fieldVat: 'Partita IVA *',
    fieldTaxCode: 'Codice Fiscale',
    fieldOwner: 'Nome Titolare *',
    fieldAddress: 'Indirizzo Sede',
    fieldMunicipality: 'Comune *',
    fieldPostalCode: 'CAP *',
    fieldProvince: 'Provincia *',
    fieldFullName: 'Nome e Cognome *',
    fieldLicenseNum: 'Numero Abilitazione (Patentino) *',
    fieldLicenseExp: 'Data Scadenza Abilitazione *',
    fieldBrand: 'Produttore/Marca *',
    fieldModel: 'Modello *',
    fieldLastCalibration: 'Data Ultima Taratura *',
    fieldAvgVolume: 'Volume di Distribuzione Medio (litri/ha)',
    fieldSprayerType: 'Tipologia Irroratrice *',
    fieldTankCapacity: 'Capacità Cisterna (litri) *',
    fieldSerialNumber: 'Numero di Serie / Matricola *',
    fieldCalibrationCertificate: 'Numero Certificato Taratura *',
    fieldNextCalibration: 'Data Prossima Taratura *',
    colSprayerType: 'Tipo',
    colTankCapacity: 'Capacità',
    colSerialNumber: 'Matricola',
    colCalibrationCertificate: 'Certificato',
    colNextCalibration: 'Scadenza Taratura',
    fieldInternalName: 'Denominazione Interna * (es. Vigna Nuova)',
    fieldPlotPlaceholder: 'Nome lotto o campo...',
    fieldGsaaCode: 'Codice Unità GSAA (Domanda Geospaziale)',
    fieldGsaaPlaceholder: 'Codice GSAA...',
    fieldCadastralSheet: 'Foglio Catastale *',
    fieldCadastralParcel: 'Mappale/Particella *',
    fieldAreaHectares: 'Superficie in Ettari (ha) *',
    fieldWktGeom: 'Geometria Territoriale (Opzionale - WKT Polygon)',
    fieldWktPlaceholder: 'POLYGON((lon lat, ...))',
    fieldPurchaseDate: 'Data Acquisto *',
    fieldPesticideSearch: 'Cerca e Seleziona Fitosanitario *',
    fieldBrandPlaceholder: 'Cerca per nome o n. registrazione...',
    fieldQtyPurchased: 'Quantità acquistata (kg/lt) *',
    fieldInvoiceNumber: 'Numero Fattura *',
    fieldLandPlot: 'Lotto di Terreno *',
    fieldOperator: 'Operatore Autorizzato *',
    fieldTreatmentDate: 'Data Trattamento *',
    fieldStartTime: 'Ora Inizio (HH:MM)',
    fieldDosageHectare: 'Dose per Ettaro (kg-l/ha) *',
    fieldTotalQtyUsed: 'Quantità Totale Distribuita (kg-l) *',
    fieldTargetPest: 'Avversità Bersaglio * (es. Peronospora)',
    fieldEppoCode: 'Codice Coltura EPPO *',
    fieldEppoPlaceholder: 'es. VITIS',
    fieldSprayerEquip: 'Macchina Irroratrice',
    fieldSprayerNone: 'Nessuna / Irroratrice manuale',
    fieldBbchStage: 'Stadio Vegetativo BBCH (Opzionale)',
    fieldBbchPlaceholder: 'es. BBCH 61',
    fieldIsContractor: 'Trattamento eseguito da Contoterzista',
    fieldContractorPlaceholder: 'Ragione sociale del contoterzista...',
    fieldNotes: 'Note aggiuntive / Condizioni meteo',
    barcodeScannerDesc: 'Inquadra il codice a barre del flacone per identificarlo al volo.',
    barcodeScannerFallback: 'Se la fotocamera non si avvia, inserisci il codice a mano:',
    barcodeFallbackPlaceholder: 'es. 10001 o codice a barre commerciale EAN',
    loginTitle: 'Accedi ad AgriReg',
    passwordLabel: 'Password',
    phoneLabel: 'Numero di Telefono (per MFA)',
    roleLabel: 'Ruolo',
    roleOwner: 'Imprenditore Agricolo (Owner)',
    roleOperator: 'Operatore Agricolo (Operator)',
    roleReadOnly: 'Sola Lettura (Read Only)',
    btnLogin: 'Accedi',
    btnDemoLogin: 'Accedi come Visitatore (Demo Sola Lettura)',
    demoModeBannerTitle: 'Modalità Dimostrativa (Sola Lettura)',
    demoModeBannerText: 'Stai esplorando AgriReg come utente ospite. Tutte le funzionalità di consultazione, filtri ed esportazione registri (PDF, Excel, GSAA) sono attive, mentre le modifiche sono disabilitate.',
    sianReadOnlyNotice: 'In modalità sola lettura l\'importazione di nuovi fascicoli SIAN è disabilitata. Puoi consultare l\'allineamento dei terreni e scaricare i report PDF / Excel / GSAA.',
    btnRegister: 'Registrati',
    noAccountText: 'Non hai un account?',
    haveAccountText: 'Hai già un account?',
    btnGoToRegister: 'Registrati qui',
    btnGoToLogin: 'Accedi qui',
    btnLogout: 'Esci / Logout',
    userRoleLabel: 'Ruolo:',
    setupFirstFarmTitle: 'Configura la prima azienda',
    setupFirstFarmDesc: 'Benvenuto in AgriReg! Come amministratore, devi registrare la prima azienda agricola per poter iniziare ad utilizzare l\'applicazione.',
    noFarmsUserTitle: 'Nessuna azienda associata',
    noFarmsUserDesc: 'Non risultano aziende agricole associate a questo account. Prima di poter accedere all\'applicazione, un amministratore deve creare un\'azienda e associare il tuo utente ad essa.',
    barcodeImporterTitle: 'Importatore Codici a Barre (CSV)',
    barcodeImporterDesc: 'Carica un file CSV contenente l\'associazione dei codici a barre (EAN-13) ai numeri di registrazione ministeriali. Il file deve contenere almeno le intestazioni "barcode" e "registration_number".',
    btnUploadBarcodeCSV: 'Seleziona CSV Codici a Barre',
    btnDownloadExample: 'Scarica Modello di Esempio (CSV)',
    complianceAlertsTitle: 'Scadenzario e Allarmi di Compliance',
    complianceAlertsSubtitle: 'Controlli pendenti su operatori, attrezzature, trattori e magazzino.',
    noComplianceAlerts: 'Tutti i controlli di compliance superati. Nessuna anomalia!',
    categoryTractor: 'Trattore',
    categoryOperator: 'Operatore',
    categorySprayer: 'Irroratrice',
    categoryStock: 'Scorte / Fitosanitario',
    actionResolve: 'Risolvi ➔',
    alertTypeExpired: 'SCADUTO',
    alertTypeWarning: 'IN SCADENZA',
    btnDisposeStock: 'Smaltisci da magazzino',
    btnDisposeStockTooltip: 'Registra smaltimento per questo flacone vuoto'
  }
}

// i18n helper function
function t(key, params = {}) {
  let text = translations[currentLang.value][key] || key
  for (const [k, v] of Object.entries(params)) {
    text = text.replace(`{${k}}`, v)
  }
  return text
}

// Language selector detection
const detectLanguage = () => {
  const saved = localStorage.getItem('agrireg_lang')
  if (saved) return saved
  
  const browserLang = navigator.language || navigator.userLanguage || ''
  if (browserLang.toLowerCase().startsWith('en')) {
    return 'en'
  }
  return 'it' // Default to Italian for all other cases
}

currentLang.value = detectLanguage()

function changeLanguage(lang) {
  currentLang.value = lang
  localStorage.setItem('agrireg_lang', lang)
}

// Active navigation tab
const activeTab = ref('dashboard')

// API Base URL
const API_URL = import.meta.env.DEV ? 'http://localhost:8080/api/v1' : '/api/v1'

// Auth State
const token = ref(localStorage.getItem('token') || '')
const currentUser = ref(null)
if (localStorage.getItem('user')) {
  try {
    currentUser.value = JSON.parse(localStorage.getItem('user'))
  } catch (e) {
    currentUser.value = null
  }
}

// License & Landing Page State
const showLandingPage = ref(true)
const licenseValid = ref(true)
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

// Global Fetch Interceptor for Authentication
const originalFetch = window.fetch
window.fetch = async function (url, options = {}) {
  const urlStr = typeof url === 'string' ? url : (url && url.url ? url.url : '')
  if (urlStr.includes('/api/v1') && !urlStr.includes('/auth/login') && !urlStr.includes('/auth/register')) {
    if (!options.headers) {
      options.headers = {}
    }
    const savedToken = localStorage.getItem('token')
    if (savedToken) {
      if (options.headers instanceof Headers) {
        options.headers.set('Authorization', `Bearer ${savedToken}`)
      } else if (Array.isArray(options.headers)) {
        options.headers.push(['Authorization', `Bearer ${savedToken}`])
      } else {
        options.headers['Authorization'] = `Bearer ${savedToken}`
      }
    }
  }
  
  const response = await originalFetch(url, options)
  
  if (response.status === 401 && urlStr.includes('/api/v1') && !urlStr.includes('/auth/login')) {
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    token.value = ''
    currentUser.value = null
  }

  if (response.status === 402 && urlStr.includes('/api/v1') && !urlStr.includes('/license/status') && !urlStr.includes('/license/activate')) {
    licenseValid.value = false
  }
  
  return response
}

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

const wasteDisposals = ref([])
const wasteDisposalSearch = ref('')
const filteredWasteDisposals = computed(() => {
  const query = wasteDisposalSearch.value.trim().toLowerCase()
  if (!query) return wasteDisposals.value
  return wasteDisposals.value.filter(wd => {
    return (
      (wd.cer_code && wd.cer_code.toLowerCase().includes(query)) ||
      (wd.waste_description && wd.waste_description.toLowerCase().includes(query)) ||
      (wd.fir_number && wd.fir_number.toLowerCase().includes(query)) ||
      (wd.carrier_name && wd.carrier_name.toLowerCase().includes(query)) ||
      (wd.disposal_site && wd.disposal_site.toLowerCase().includes(query))
    )
  })
})

const showWasteDisposalModal = ref(false)
const editingWasteDisposalId = ref('')
const wasteDisposalForm = ref({
  disposal_date: '',
  cer_code: '',
  waste_description: '',
  quantity: null,
  unit_of_measure: 'kg',
  fir_number: '',
  carrier_name: '',
  disposal_site: '',
  notes: ''
})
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

    // Medical Check
    if (o.medical_expiration_date) {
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

    // Safety Course
    if (o.safety_course_expiration_date) {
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

  // 3. Sprayers
  const spList = sprayers.value || [];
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
const showUserModal = ref(false)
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

// Email Verification Settings State
const emailSettings = ref({
  enabled: false,
  smtp_host: '',
  smtp_port: 587,
  smtp_user: '',
  smtp_password: '',
  smtp_from: '',
  smtp_security: 'tls',
  app_url_base: window.location.origin
})
const emailSettingsSuccess = ref('')
const emailSettingsError = ref('')
const savingEmailSettings = ref(false)
const authSuccess = ref('')

// User Management State
const users = ref([])
const userForm = ref({
  id: '',
  email: '',
  phone_number: '',
  password: '',
  role: 'operator',
  is_approved: true,
  farm_ids: []
})

// Forms data models
const farmForm = ref({ company_name: '', vat_number: '', tax_code: '', owner_name: '', address: '', municipality: '', postal_code: '', province: '' })
const editFarmForm = ref({ id: '', company_name: '', vat_number: '', tax_code: '', owner_name: '', address: '', municipality: '', postal_code: '', province: '' })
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

// Error / Alert feedback state
const apiError = ref('')
const apiSuccess = ref('')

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
  const expDate = new Date(selectedOperator.value.license_expiration_date)
  const treatDate = new Date(treatmentForm.value.treatment_date)
  return treatDate > expDate
})

const selectedPlot = computed(() => {
  if (!treatmentForm.value.plot_id) return null
  return plots.value.find(p => p.id === treatmentForm.value.plot_id)
})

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
})

watch(() => treatmentForm.value.target_pest, (newVal) => {
  if (!newVal) {
    selectedPestName.value = ''
  }
})

watch(showWasteDisposalModal, (newVal) => {
  if (!newVal) {
    associatedPurchaseId.value = null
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
  if (registerPassword.value.length < 6) {
    authError.value = 'Password must be at least 6 characters long'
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
      } else {
        token.value = data.token
        currentUser.value = data.user
        localStorage.setItem('token', data.token)
        localStorage.setItem('user', JSON.stringify(data.user))
        authSuccess.value = ''
        
        // Check license status before loading data
        await checkLicenseStatus()
        if (licenseValid.value) {
          await fetchData()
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
  if (mcpNewPassword.value.length < 6) {
    mcpError.value = currentLang.value === 'it' ? 'La password deve contenere almeno 6 caratteri' : 'Password must be at least 6 characters'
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
      const [resOps, resSprayers, resTractors, resPlots, resPurchases, resTreatments, resWastes] = await Promise.all([
        fetch(`${API_URL}/operators${farmParam}`),
        fetch(`${API_URL}/sprayers${farmParam}`),
        fetch(`${API_URL}/tractors${farmParam}`),
        fetch(`${API_URL}/plots${farmParam}`),
        fetch(`${API_URL}/purchases${farmParam}`),
        fetch(`${API_URL}/treatments${farmParam}`),
        fetch(`${API_URL}/waste-disposals${farmParam}`)
      ])

      if (resOps.ok) operators.value = (await resOps.json()) || []
      if (resSprayers.ok) sprayers.value = (await resSprayers.json()) || []
      if (resTractors.ok) tractors.value = (await resTractors.json()) || []
      if (resPlots.ok) plots.value = (await resPlots.json()) || []
      await fetchPlotCrops()
      if (resPurchases.ok) purchases.value = (await resPurchases.json()) || []
      if (resTreatments.ok) treatments.value = (await resTreatments.json()) || []
      if (resWastes.ok) wasteDisposals.value = (await resWastes.json()) || []
      await fetchSianHistory()
    }

    if (currentUser.value && (currentUser.value.role === 'admin' || currentUser.value.role === 'owner')) {
      await fetchUsers()
      await fetchBarcodeMappings()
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

// User management helpers
async function fetchUsers() {
  try {
    const res = await fetch(`${API_URL}/users`)
    if (res.ok) {
      users.value = await res.json()
    }
  } catch (err) {
    console.error('Failed to fetch users:', err)
  }
}

async function fetchEmailSettings() {
  try {
    const res = await fetch(`${API_URL}/admin/email-settings`)
    if (res.ok) {
      const data = await res.json()
      emailSettings.value = {
        enabled: data.enabled || false,
        smtp_host: data.smtp_host || '',
        smtp_port: data.smtp_port || 587,
        smtp_user: data.smtp_user || '',
        smtp_password: data.smtp_password || '',
        smtp_from: data.smtp_from || '',
        smtp_security: data.smtp_security || 'tls',
        app_url_base: data.app_url_base || window.location.origin
      }
    }
  } catch (err) {
    console.error('Failed to fetch email settings:', err)
  }
}

async function saveEmailSettings() {
  savingEmailSettings.value = true
  emailSettingsSuccess.value = ''
  emailSettingsError.value = ''
  try {
    const res = await fetch(`${API_URL}/admin/email-settings`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token.value}`
      },
      body: JSON.stringify(emailSettings.value)
    })
    if (res.ok) {
      emailSettingsSuccess.value = currentLang.value === 'it'
        ? 'Configurazione salvata e test di connessione SMTP superato con successo!'
        : 'Configuration saved and SMTP connection test passed successfully!'
    } else {
      const data = await res.json()
      emailSettingsError.value = data.error || 'Failed to save settings'
    }
  } catch (err) {
    emailSettingsError.value = currentLang.value === 'it'
      ? 'Errore di connessione al server.'
      : 'Connection error to the server.'
  } finally {
    savingEmailSettings.value = false
  }
}

async function deleteUser(user) {
  if (currentUser.value && user.id === currentUser.value.id) {
    alert(currentLang.value === 'it' ? 'Non puoi cancellare il tuo stesso account!' : 'You cannot delete your own account!')
    return
  }

  const confirmMsg = currentLang.value === 'it' 
    ? `Sei sicuro di voler eliminare definitivamente l'utente ${user.email}?` 
    : `Are you sure you want to permanently delete user ${user.email}?`
    
  if (!confirm(confirmMsg)) {
    return
  }

  try {
    const res = await fetch(`${API_URL}/users/${user.id}`, {
      method: 'DELETE'
    })
    if (res.ok) {
      await fetchUsers()
      alert(currentLang.value === 'it' ? 'Utente eliminato con successo!' : 'User deleted successfully!')
    } else {
      const errData = await res.json()
      apiError.value = errData.error || 'Failed to delete user'
    }
  } catch (err) {
    apiError.value = err.message
  }
}

async function saveUser() {
  if (!userForm.value.email || !userForm.value.phone_number || !userForm.value.role) {
    apiError.value = t('errFillMandatory')
    return
  }
  
  const isEditing = !!userForm.value.id
  if (!isEditing && !userForm.value.password) {
    apiError.value = t('errFillMandatory')
    return
  }

  try {
    const payload = {
      id: userForm.value.id,
      email: userForm.value.email,
      phone_number: userForm.value.phone_number,
      role: userForm.value.role,
      is_approved: userForm.value.is_approved,
      farm_ids: userForm.value.farm_ids
    }
    if (userForm.value.password) {
      payload.password = userForm.value.password
    }

    const res = await fetch(`${API_URL}/users`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(payload)
    })
    
    if (res.ok) {
      showUserModal.value = false
      await fetchUsers()
      alert(t('successUserSaved'))
    } else {
      const errData = await res.json()
      apiError.value = errData.error || 'Failed to save user'
    }
  } catch (err) {
    console.error('Save user error:', err)
    apiError.value = 'Failed to connect to server'
  }
}

async function removeUserFromFarm(user, farmId) {
  const farm = farms.value.find(f => f.id === farmId)
  const farmName = farm ? farm.company_name : farmId
  const confirmMsg = currentLang.value === 'it' 
    ? `Dissociare l'utente ${user.email} dall'azienda ${farmName}?`
    : `Dissociate user ${user.email} from farm ${farmName}?`
  if (!confirm(confirmMsg)) {
    return
  }
  
  try {
    const res = await fetch(`${API_URL}/users/${user.id}/farms/${farmId}`, {
      method: 'DELETE'
    })
    if (res.ok) {
      await fetchUsers()
      alert(t('successUserRemoved'))
    } else {
      const errData = await res.json()
      apiError.value = errData.error || 'Failed to remove association'
    }
  } catch (err) {
    console.error('Dissociate user error:', err)
    apiError.value = 'Failed to connect to server'
  }
}

function openAddUserModal() {
  userForm.value = {
    id: '',
    email: '',
    phone_number: '',
    password: '',
    role: 'operator',
    is_approved: true,
    farm_ids: []
  }
  apiError.value = ''
  showUserModal.value = true
}

function editUser(user) {
  userForm.value = {
    id: user.id,
    email: user.email,
    phone_number: user.phone_number,
    password: '',
    role: user.role,
    is_approved: user.is_approved !== undefined ? user.is_approved : true,
    farm_ids: user.farm_ids ? [...user.farm_ids] : []
  }
  apiError.value = ''
  showUserModal.value = true
}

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

function closePesticideDropdown() {
  setTimeout(() => {
    pesticideSearchResults.value = []
  }, 250)
}

const isLocalEppoSearch = ref(false)

async function triggerGlobalEPPOSearch() {
  const query = treatmentForm.value.eppo_crop_code
  if (!query || query.trim().length < 2) return
  isLocalEppoSearch.value = false
  try {
    const res = await fetch(`${API_URL}/eppo?q=${encodeURIComponent(query)}&type=crop`, {
      headers: { 'Authorization': `Bearer ${token.value}` }
    })
    if (res.ok) {
      eppoSearchResults.value = await res.json()
      showEppoDropdown.value = eppoSearchResults.value.length > 0
    }
  } catch (err) {
    console.error(err)
  }
}

// Search EPPO Crop Codes (Plants)
async function searchEPPOCodes(query) {
  const q = (query || '').toLowerCase().trim()
  
  if (!selectedPlotCropId.value) {
    isLocalEppoSearch.value = true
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
          english_name: ''
        })
      }
    }
    eppoSearchResults.value = uniqueMatches
    showEppoDropdown.value = true
  } else {
    if (q.length < 2) {
      eppoSearchResults.value = []
      showEppoDropdown.value = false
      isLocalEppoSearch.value = false
      return
    }
    isLocalEppoSearch.value = false
    try {
      const res = await fetch(`${API_URL}/eppo?q=${encodeURIComponent(query)}&type=crop`, {
        headers: { 'Authorization': `Bearer ${token.value}` }
      })
      if (res.ok) {
        eppoSearchResults.value = await res.json()
        showEppoDropdown.value = eppoSearchResults.value.length > 0
      }
    } catch (err) {
      console.error(err)
    }
  }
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
  setTimeout(() => {
    showEppoDropdown.value = false
  }, 250)
}

function closeTreatmentPestDropdown() {
  setTimeout(() => {
    showPestDropdown.value = false
  }, 250)
}

// Search EPPO Pest Codes (Diseases / Pathogens)
async function searchPestEPPOCodes(query) {
  if (!query || query.trim().length < 2) {
    pestSearchResults.value = []
    showPestDropdown.value = false
    return
  }
  try {
    const res = await fetch(`${API_URL}/eppo?q=${encodeURIComponent(query)}&type=pest`, {
      headers: { 'Authorization': `Bearer ${token.value}` }
    })
    if (res.ok) {
      pestSearchResults.value = await res.json()
      showPestDropdown.value = pestSearchResults.value.length > 0
    }
  } catch (err) {
    console.error(err)
  }
}

function selectPestEPPOCode(item) {
  const name = item.italian_name || item.english_name || item.scientific_name
  treatmentForm.value.target_pest = name
  selectedPestName.value = `${name} (${item.code})`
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
    vat_number: activeFarm.value.vat_number,
    tax_code: activeFarm.value.tax_code || '',
    owner_name: activeFarm.value.owner_name,
    address: activeFarm.value.address || '',
    municipality: activeFarm.value.municipality,
    postal_code: activeFarm.value.postal_code,
    province: activeFarm.value.province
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

function addWasteDisposal() {
  associatedPurchaseId.value = null
  editingWasteDisposalId.value = ''
  wasteDisposalForm.value = {
    disposal_date: new Date().toISOString().split('T')[0],
    cer_code: '',
    waste_description: '',
    quantity: null,
    unit_of_measure: 'kg',
    fir_number: '',
    carrier_name: '',
    disposal_site: '',
    notes: ''
  }
  showWasteDisposalModal.value = true
}

function registerDisposalForPurchase(p) {
  associatedPurchaseId.value = p.id
  const pestName = pesticides.value.find(pest => pest.registration_number === p.registration_number)?.commercial_name || `Pesticide ${p.registration_number}`
  
  wasteDisposalForm.value = {
    disposal_date: new Date().toISOString().split('T')[0],
    cer_code: '15 01 10*',
    waste_description: pestName,
    quantity: null,
    unit_of_measure: 'kg',
    fir_number: '',
    carrier_name: '',
    disposal_site: '',
    notes: ''
  }
  editingWasteDisposalId.value = ''
  showWasteDisposalModal.value = true
}

function editWasteDisposal(wd) {
  associatedPurchaseId.value = null
  editingWasteDisposalId.value = wd.id
  wasteDisposalForm.value = {
    disposal_date: wd.disposal_date,
    cer_code: wd.cer_code,
    waste_description: wd.waste_description,
    quantity: wd.quantity,
    unit_of_measure: wd.unit_of_measure || 'kg',
    fir_number: wd.fir_number,
    carrier_name: wd.carrier_name,
    disposal_site: wd.disposal_site,
    notes: wd.notes || ''
  }
  showWasteDisposalModal.value = true
}

async function deleteWasteDisposal(id) {
  if (!confirm(currentLang.value === 'it' ? 'Sei sicuro di voler eliminare questo smaltimento?' : 'Are you sure you want to delete this waste disposal?')) return
  try {
    const res = await fetch(`${API_URL}/waste-disposals?id=${id}&farm_id=${selectedFarmId.value}`, {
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

async function submitWasteDisposal() {
  try {
    const data = { ...wasteDisposalForm.value, farm_id: selectedFarmId.value }
    let res
    if (editingWasteDisposalId.value) {
      data.id = editingWasteDisposalId.value
      res = await fetch(`${API_URL}/waste-disposals`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    } else {
      res = await fetch(`${API_URL}/waste-disposals`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      })
    }
    if (res.ok) {
      showWasteDisposalModal.value = false
      editingWasteDisposalId.value = ''
      
      if (associatedPurchaseId.value) {
        const purchase = purchases.value.find(pr => pr.id === associatedPurchaseId.value)
        if (purchase) {
          await updatePurchaseStatus(purchase, 'removed', wasteDisposalForm.value.disposal_date)
        }
        associatedPurchaseId.value = null
      }
      
      wasteDisposalForm.value = { disposal_date: '', cer_code: '', waste_description: '', quantity: 0.0, unit_of_measure: 'kg', fir_number: '', carrier_name: '', disposal_site: '', notes: '' }
      await fetchData()
    } else {
      const errData = await res.json()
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

function getGoogleMapsLinkForWKT(wkt) {
  if (!wkt) return null
  const match = wkt.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
  if (!match) return null
  const coordsStr = match[1]
  const pairs = coordsStr.split(',').map(pair => pair.trim().split(/\s+/))
  if (pairs.length === 0) return null
  
  let totalLat = 0
  let totalLon = 0
  let count = 0
  pairs.forEach(pair => {
    if (pair.length >= 2) {
      const lon = parseFloat(pair[0])
      const lat = parseFloat(pair[1])
      if (!isNaN(lon) && !isNaN(lat)) {
        totalLon += lon
        totalLat += lat
        count++
      }
    }
  })
  
  if (count === 0) return null
  const centerLat = totalLat / count
  const centerLon = totalLon / count
  
  return `https://www.google.com/maps/search/?api=1&query=${centerLat},${centerLon}`
}

let leafletMap = null
let leafletPolygon = null

function viewPlotMap(p) {
  activeMapPlot.value = p
  showMapModal.value = true
  nextTick(() => {
    initLeafletMap(p)
  })
}

function initLeafletMap(p) {
  if (leafletMap) {
    leafletMap.remove()
    leafletMap = null
  }
  
  const wkt = p.wkt_geom
  if (!wkt) return
  
  const match = wkt.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
  if (!match) return
  
  const coordsStr = match[1]
  const pairs = coordsStr.split(',').map(pair => pair.trim().split(/\s+/))
  
  const latLngs = []
  let totalLat = 0
  let totalLon = 0
  let count = 0
  
  pairs.forEach(pair => {
    if (pair.length >= 2) {
      const lon = parseFloat(pair[0])
      const lat = parseFloat(pair[1])
      if (!isNaN(lon) && !isNaN(lat)) {
        latLngs.push([lat, lon])
        totalLon += lon
        totalLat += lat
        count++
      }
    }
  })
  
  if (latLngs.length === 0) return
  
  const centerLat = totalLat / count
  const centerLon = totalLon / count
  
  // Initialize Leaflet Map
  leafletMap = L.map('leaflet-map-container').setView([centerLat, centerLon], 16)
  
  // Use Google Hybrid/Satellite View for premium map presentation
  L.tileLayer('https://mt1.google.com/vt/lyrs=y&x={x}&y={y}&z={z}', {
    maxZoom: 20,
    attribution: '© Google Maps Satellite'
  }).addTo(leafletMap)
  
  // Draw the land plot polygon
  leafletPolygon = L.polygon(latLngs, {
    color: '#2e7d32',
    fillColor: '#81c784',
    fillOpacity: 0.4,
    weight: 3
  }).addTo(leafletMap)
  
  leafletPolygon.bindPopup(`<strong>${p.name}</strong><br>${p.area_hectares} ha`).openPopup()
  
  // Draw active crops inside this plot if they have geometry
  const colors = ['#e65100', '#1565c0', '#6a1b9a', '#00838f', '#2e7d32', '#c62828']
  let colorIdx = 0
  
  getPlotCrops(p.id).forEach(c => {
    if (c.status === 'active' && c.wkt_geom) {
      const match = c.wkt_geom.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
      if (match) {
        const cropLatLngs = []
        const pairs = match[1].split(',').map(pair => pair.trim().split(/\s+/))
        pairs.forEach(pair => {
          if (pair.length >= 2) {
            const lon = parseFloat(pair[0])
            const lat = parseFloat(pair[1])
            if (!isNaN(lon) && !isNaN(lat)) {
              cropLatLngs.push([lat, lon])
            }
          }
        })
        if (cropLatLngs.length > 0) {
          const color = colors[colorIdx % colors.length]
          colorIdx++
          const cropPoly = L.polygon(cropLatLngs, {
            color: color,
            fillColor: color,
            fillOpacity: 0.35,
            weight: 2,
            dashArray: '3, 3'
          }).addTo(leafletMap)
          
          cropPoly.bindPopup(`<strong>${currentLang.value === 'it' ? 'Coltura' : 'Crop'}: ${c.crop_name}</strong><br>${c.area_hectares} ha`)
        }
      }
    }
  })

  leafletMap.fitBounds(leafletPolygon.getBounds())
}

function closeMapModal() {
  showMapModal.value = false
  if (leafletMap) {
    leafletMap.remove()
    leafletMap = null
  }
}


let leafletDrawMap = null
let drawFeatureGroup = null
let drawControlInstance = null
let drawnPolygonWkt = ref('')

function openDrawModal(context, parentWkt) {
  drawingContext.value = context
  parentPlotGeometry.value = parentWkt || ''
  drawnPolygonWkt.value = context === 'plot' ? plotForm.value.wkt_geom : cropForm.value.wkt_geom
  showDrawModal.value = true
  nextTick(() => {
    initLeafletDrawMap()
  })
}

function closeDrawModal() {
  showDrawModal.value = false
  if (leafletDrawMap) {
    leafletDrawMap.remove()
    leafletDrawMap = null
  }
  drawFeatureGroup = null
  drawControlInstance = null
}

function calculatePolygonAreaHectares(latLngs) {
  let area = 0
  const numPoints = latLngs.length
  if (numPoints < 3) return 0
  const centerLat = latLngs.reduce((sum, ll) => sum + ll.lat, 0) / numPoints
  const latToMeters = 111132.95
  const lngToMeters = 111132.95 * Math.cos(centerLat * Math.PI / 180)
  for (let i = 0; i < numPoints; i++) {
    const j = (i + 1) % numPoints
    const xi = latLngs[i].lng * lngToMeters
    const yi = latLngs[i].lat * latToMeters
    const xj = latLngs[j].lng * lngToMeters
    const yj = latLngs[j].lat * latToMeters
    area += xi * yj - xj * yi
  }
  return Math.abs(area / 2.0) / 10000.0
}

function initLeafletDrawMap() {
  if (leafletDrawMap) {
    leafletDrawMap.remove()
    leafletDrawMap = null
  }

  let parentLatLngs = []
  let center = [43.4720, 11.2918]
  let centerCount = 0
  let totalLat = 0
  let totalLon = 0

  if (parentPlotGeometry.value) {
    const match = parentPlotGeometry.value.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
    if (match) {
      const pairs = match[1].split(',').map(pair => pair.trim().split(/\s+/))
      pairs.forEach(pair => {
        if (pair.length >= 2) {
          const lon = parseFloat(pair[0])
          const lat = parseFloat(pair[1])
          if (!isNaN(lon) && !isNaN(lat)) {
            parentLatLngs.push([lat, lon])
            totalLat += lat
            totalLon += lon
            centerCount++
          }
        }
      })
    }
  }

  if (centerCount > 0) {
    center = [totalLat / centerCount, totalLon / centerCount]
  } else {
    if (plots.value.length > 0) {
      const firstPlotWkt = plots.value[0].wkt_geom
      if (firstPlotWkt) {
        const match = firstPlotWkt.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
        if (match) {
          const pairs = match[1].split(',').map(pair => pair.trim().split(/\s+/))
          let plotLat = 0, plotLon = 0, plotCount = 0
          pairs.forEach(pair => {
            if (pair.length >= 2) {
              const lon = parseFloat(pair[0])
              const lat = parseFloat(pair[1])
              if (!isNaN(lon) && !isNaN(lat)) {
                plotLat += lat
                plotLon += lon
                plotCount++
              }
            }
          })
          if (plotCount > 0) {
            center = [plotLat / plotCount, plotLon / plotCount]
          }
        }
      }
    }
  }

  leafletDrawMap = L.map('leaflet-draw-container').setView(center, centerCount > 0 ? 17 : 13)

  L.tileLayer('https://mt1.google.com/vt/lyrs=y&x={x}&y={y}&z={z}', {
    maxZoom: 20,
    attribution: '© Google Maps Satellite'
  }).addTo(leafletDrawMap)

  if (parentLatLngs.length > 0) {
    const parentPolygon = L.polygon(parentLatLngs, {
      color: '#ffffff',
      dashArray: '5, 10',
      fill: false,
      weight: 3
    }).addTo(leafletDrawMap)
    
    leafletDrawMap.fitBounds(parentPolygon.getBounds())
  }

  drawFeatureGroup = new L.FeatureGroup().addTo(leafletDrawMap)

  const currentWkt = drawnPolygonWkt.value
  if (currentWkt) {
    const match = currentWkt.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
    if (match) {
      const coords = []
      const pairs = match[1].split(',').map(pair => pair.trim().split(/\s+/))
      pairs.forEach(pair => {
        if (pair.length >= 2) {
          const lon = parseFloat(pair[0])
          const lat = parseFloat(pair[1])
          if (!isNaN(lon) && !isNaN(lat)) {
            coords.push([lat, lon])
          }
        }
      })
      if (coords.length > 0) {
        const existingPolygon = L.polygon(coords, {
          color: '#2e7d32',
          fillColor: '#81c784',
          fillOpacity: 0.4,
          weight: 3
        })
        drawFeatureGroup.addLayer(existingPolygon)
        leafletDrawMap.fitBounds(existingPolygon.getBounds())
      }
    }
  }

  drawControlInstance = new L.Control.Draw({
    edit: {
      featureGroup: drawFeatureGroup,
      remove: true
    },
    draw: {
      polygon: {
        allowIntersection: false,
        showArea: true,
        metric: true,
        shapeOptions: {
          color: '#2e7d32',
          fillColor: '#81c784',
          fillOpacity: 0.4,
          weight: 3
        }
      },
      polyline: false,
      rectangle: false,
      circle: false,
      marker: false,
      circlemarker: false
    }
  })
  
  leafletDrawMap.addControl(drawControlInstance)

  leafletDrawMap.on(L.Draw.Event.CREATED, function(e) {
    drawFeatureGroup.clearLayers()
    const layer = e.layer
    drawFeatureGroup.addLayer(layer)
  })
}

function applyDrawnPolygon() {
  const layers = drawFeatureGroup.getLayers()
  if (layers.length === 0) {
    alert(currentLang.value === 'it' ? 'Nessun poligono disegnato!' : 'No polygon drawn!')
    return
  }

  const layer = layers[0]
  const latLngsRaw = layer.getLatLngs()
  const latLngs = Array.isArray(latLngsRaw[0]) ? latLngsRaw[0] : latLngsRaw

  if (latLngs.length < 3) return

  const wktCoords = latLngs.map(ll => `${ll.lng.toFixed(6)} ${ll.lat.toFixed(6)}`)
  wktCoords.push(`${latLngs[0].lng.toFixed(6)} ${latLngs[0].lat.toFixed(6)}`)
  const wkt = `POLYGON((${wktCoords.join(',')}))`

  const area = calculatePolygonAreaHectares(latLngs)

  if (drawingContext.value === 'plot') {
    plotForm.value.wkt_geom = wkt
    plotForm.value.area_hectares = parseFloat(area.toFixed(4))
  } else if (drawingContext.value === 'crop') {
    cropForm.value.wkt_geom = wkt
    cropForm.value.area_hectares = parseFloat(area.toFixed(4))
  }

  closeDrawModal()
}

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

function exportSianPDF() {
  if (!selectedFarmId.value) return
  const farm = farms.value.find(f => f.id === selectedFarmId.value)
  if (!farm) return

  try {
    const doc = new jsPDF({
      orientation: 'portrait',
      unit: 'mm',
      format: 'a4'
    })

    const primaryColor = [46, 125, 50] // #2E7D32
    const textColor = [51, 51, 51]

    // Barra del Titolo principale
    doc.setFillColor(...primaryColor)
    doc.rect(15, 12, 180, 10, 'F')

    doc.setFont('helvetica', 'bold')
    doc.setFontSize(13)
    doc.setTextColor(255, 255, 255)
    doc.text(currentLang.value === 'it' 
      ? 'FASCICOLO AZIENDALE - REPORT DI ALLINEAMENTO INTERNO' 
      : 'FARM FILE - INTERNAL SYNC REPORT', 20, 19)

    // Sezione 1: Anagrafica Aziendale
    doc.setFontSize(10)
    doc.setTextColor(...textColor)
    
    doc.setFont('helvetica', 'bold')
    doc.text(currentLang.value === 'it' ? 'DATI AZIENDALI:' : 'FARM DETAILS:', 15, 30)
    doc.setFont('helvetica', 'normal')
    doc.text(`${farm.company_name}`, 15, 35)
    doc.text(`${currentLang.value === 'it' ? 'Rappresentante Legale' : 'Legal Representative'}: ${farm.legal_representative || '-'}`, 15, 40)
    doc.text(`${farm.address || ''}`, 15, 45)
    
    doc.setFont('helvetica', 'bold')
    doc.text(currentLang.value === 'it' ? 'IDENTIFICATIVI SIAN:' : 'SIAN IDENTIFIERS:', 110, 30)
    doc.setFont('helvetica', 'normal')
    doc.text(`P.IVA: ${farm.vat_number || '-'}`, 110, 35)
    doc.text(`C.F. / CUAA: ${farm.tax_code || '-'}`, 110, 40)
    doc.text(`IBAN PAC: ${farm.pac_iban || '-'}`, 110, 45)

    // Linea divisoria
    doc.setDrawColor(200, 200, 200)
    doc.line(15, 50, 195, 50)

    // Sezione Terreni
    doc.setFont('helvetica', 'bold')
    doc.setFontSize(11)
    doc.setTextColor(...primaryColor)
    doc.text(currentLang.value === 'it' ? '1. Terreni e Titoli di Conduzione catastali' : '1. Land Plots and Cadastral Lease Details', 15, 56)

    const plotColumns = currentLang.value === 'it' ? [
      { header: 'Foglio', dataKey: 'sheet' },
      { header: 'Particella', dataKey: 'parcel' },
      { header: 'Comune', dataKey: 'municipality' },
      { header: 'Superficie', dataKey: 'area' },
      { header: 'Possesso', dataKey: 'possession' },
      { header: 'Estremi Contratto / Scadenze', dataKey: 'contract' }
    ] : [
      { header: 'Sheet', dataKey: 'sheet' },
      { header: 'Parcel', dataKey: 'parcel' },
      { header: 'Municipality', dataKey: 'municipality' },
      { header: 'Area', dataKey: 'area' },
      { header: 'Possession', dataKey: 'possession' },
      { header: 'Lease Contract Details / Expiry', dataKey: 'contract' }
    ]

    const plotRows = plots.value.map(p => {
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
        contract: contractDetails
      }
    })

    autoTable(doc, {
      startY: 59,
      columns: plotColumns,
      body: plotRows,
      theme: 'striped',
      headStyles: { fillColor: primaryColor, textColor: [255, 255, 255], fontStyle: 'bold', fontSize: 9 },
      bodyStyles: { fontSize: 8, textColor: textColor },
      margin: { left: 15, right: 15 }
    })

    // Sezione Macchinari UMA
    const finalY = doc.lastAutoTable.finalY + 10

    doc.setFont('helvetica', 'bold')
    doc.setFontSize(11)
    doc.setTextColor(...primaryColor)
    doc.text(currentLang.value === 'it' ? '2. Parco Macchine Agricole (UMA)' : '2. Agricultural Machinery & Tractors (UMA)', 15, finalY)

    const tractorColumns = currentLang.value === 'it' ? [
      { header: 'Marca', dataKey: 'brand' },
      { header: 'Modello', dataKey: 'model' },
      { header: 'Targa UMA', dataKey: 'plate' },
      { header: 'Telaio / Matricola', dataKey: 'serial' },
      { header: 'Stato', dataKey: 'status' }
    ] : [
      { header: 'Brand', dataKey: 'brand' },
      { header: 'Model', dataKey: 'model' },
      { header: 'UMA Plate', dataKey: 'plate' },
      { header: 'Serial Number / Chassis', dataKey: 'serial' },
      { header: 'Status', dataKey: 'status' }
    ]

    const tractorRows = tractors.value.map(t => ({
      brand: t.brand,
      model: t.model,
      plate: t.license_plate || '-',
      serial: t.serial_number || '-',
      status: t.status || 'Attivo'
    }))

    autoTable(doc, {
      startY: finalY + 3,
      columns: tractorColumns,
      body: tractorRows,
      theme: 'striped',
      headStyles: { fillColor: primaryColor, textColor: [255, 255, 255], fontStyle: 'bold', fontSize: 9 },
      bodyStyles: { fontSize: 8, textColor: textColor },
      margin: { left: 15, right: 15 }
    })

    // Footer con data di generazione
    const finalPageY = doc.lastAutoTable.finalY + 12
    doc.setFont('helvetica', 'italic')
    doc.setFontSize(8)
    doc.setTextColor(120, 120, 120)
    doc.text(currentLang.value === 'it' 
      ? `Report autogenerato da AgriReg in data ${new Date().toLocaleString()}. Questo documento ha scopi puramente informativi ed interni.`
      : `Report autogenerated by AgriReg on ${new Date().toLocaleString()}. This document is for informational and internal use only.`, 15, finalPageY)

    const fileDate = new Date().toISOString().split('T')[0].replace(/-/g, '')
    doc.save(`AgriReg_Fascicolo_${farm.tax_code || 'export'}_${fileDate}.pdf`)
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
    const farm = payload.farm_details
    const treatmentsLog = payload.treatments_log || []
    
    // Inizializza jsPDF in orientamento orizzontale (A4 Landscape)
    const doc = new jsPDF({
      orientation: 'landscape',
      unit: 'mm',
      format: 'a4'
    })
    
    // Palette Colori
    const primaryColor = [46, 125, 50] // #2E7D32
    const textColor = [51, 51, 51]
    const lightTextColor = [102, 102, 102]
    
    // Titolo Principale
    doc.setFillColor(...primaryColor)
    doc.rect(15, 12, 267, 10, 'F')
    
    doc.setFont('helvetica', 'bold')
    doc.setFontSize(14)
    doc.setTextColor(255, 255, 255)
    doc.text(currentLang.value === 'it' ? 'REGISTRO DEI TRATTAMENTI (CAMPANIA JOURNAL)' : 'TREATMENT REGISTER (CAMPANIA JOURNAL)', 20, 19)
    
    // Sezione 1: Dettagli Azienda
    doc.setFontSize(10)
    doc.setTextColor(...textColor)
    
    // Colonna Sinistra Azienda
    doc.setFont('helvetica', 'bold')
    doc.text(currentLang.value === 'it' ? 'AZIENDA AGRICOLA:' : 'FARM DETAILS:', 15, 30)
    doc.setFont('helvetica', 'normal')
    doc.text(`${farm.company_name}`, 15, 35)
    doc.text(`${currentLang.value === 'it' ? 'Titolare' : 'Owner'}: ${farm.owner_name}`, 15, 40)
    doc.text(`${farm.address || ''}`, 15, 45)
    doc.text(`${farm.postal_code} - ${farm.municipality} (${farm.province})`, 15, 50)
    
    // Colonna Destra Azienda
    doc.setFont('helvetica', 'bold')
    doc.text(currentLang.value === 'it' ? 'IDENTIFICATIVI:' : 'IDENTIFIERS:', 160, 30)
    doc.setFont('helvetica', 'normal')
    doc.text(`P.IVA: ${farm.vat_number}`, 160, 35)
    doc.text(`C.F.: ${farm.tax_code || '-'}`, 160, 40)
    doc.text(`${currentLang.value === 'it' ? 'Regolamento' : 'Regulation'}: EU 2023/564 & D.Lgs. 150/2012`, 160, 45)
    doc.text(`${currentLang.value === 'it' ? 'Data Esportazione' : 'Export Date'}: ${new Date(payload.export_date).toLocaleString()}`, 160, 50)
    
    // Linea divisoria
    doc.setDrawColor(200, 200, 200)
    doc.line(15, 55, 282, 55)
    
    // Preparazione Dati Tabella
    const columns = currentLang.value === 'it' ? [
      { header: 'Data', dataKey: 'date' },
      { header: 'Appezzamento', dataKey: 'plot' },
      { header: 'Operatore', dataKey: 'operator' },
      { header: 'Macchinari', dataKey: 'machinery' },
      { header: 'Prodotto Fitosanitario', dataKey: 'pesticide' },
      { header: 'Reg. N.', dataKey: 'regNum' },
      { header: 'Q.tà Usata', dataKey: 'qty' },
      { header: 'Dose/ha', dataKey: 'dosage' },
      { header: 'Avversità Bersaglio', dataKey: 'pest' },
      { header: 'Carenza Sicura', dataKey: 'safeHarvest' }
    ] : [
      { header: 'Date', dataKey: 'date' },
      { header: 'Plot', dataKey: 'plot' },
      { header: 'Operator', dataKey: 'operator' },
      { header: 'Equipment', dataKey: 'machinery' },
      { header: 'Pesticide Product', dataKey: 'pesticide' },
      { header: 'Reg. No.', dataKey: 'regNum' },
      { header: 'Qty Used', dataKey: 'qty' },
      { header: 'Dosage/ha', dataKey: 'dosage' },
      { header: 'Target Pest', dataKey: 'pest' },
      { header: 'Safe Harvest', dataKey: 'safeHarvest' }
    ]
    
    const rows = treatmentsLog.map(t => ({
      date: t.treatment_date,
      plot: `${t.plot_name} (${t.plot_area_hectares} ha)`,
      operator: t.operator_name,
      machinery: `${t.sprayer_brand_model ? 'Irr: ' + t.sprayer_brand_model : ''}${t.tractor_brand_model ? '\nTrat: ' + t.tractor_brand_model : ''}` || '-',
      pesticide: `${t.pesticide_name}\n(${t.active_substances})`,
      regNum: t.pesticide_registration_number,
      qty: `${t.total_quantity_used}`,
      dosage: `${t.dosage_per_hectare}`,
      pest: t.target_pest,
      safeHarvest: t.safe_harvest_date
    }))
    
    // Disegna la tabella
    autoTable(doc, {
      startY: 58,
      columns: columns,
      body: rows,
      theme: 'striped',
      headStyles: {
        fillColor: primaryColor,
        textColor: [255, 255, 255],
        fontStyle: 'bold',
        fontSize: 9
      },
      bodyStyles: {
        fontSize: 8,
        textColor: textColor
      },
      columnStyles: {
        pesticide: { cellWidth: 42 },
        plot: { cellWidth: 26 },
        operator: { cellWidth: 24 },
        machinery: { cellWidth: 28 }
      },
      margin: { left: 15, right: 15 },
      didDrawPage: function(data) {
        // Piè di pagina
        const pageCount = doc.internal.getNumberOfPages()
        doc.setFont('helvetica', 'italic')
        doc.setFontSize(8)
        doc.setTextColor(...lightTextColor)
        
        // Pagina corrente
        const str = (currentLang.value === 'it' ? 'Pagina ' : 'Page ') + doc.internal.getCurrentPageInfo().pageNumber + ' / ' + pageCount
        doc.text(str, doc.internal.pageSize.width - 30, doc.internal.pageSize.height - 10)
        doc.text('AgriReg (Advanced Farm Compliance Platform)', 15, doc.internal.pageSize.height - 10)
      }
    })
    
    // Salva il PDF
    const filename = `AgriReg_RegistroTrattamenti_${farm.vat_number}_${new Date().toISOString().split('T')[0]}.pdf`
    doc.save(filename)
    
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
</script>

<template>
  <!-- 1. Landing Page -->
  <div v-if="!token && showLandingPage" class="landing-wrapper" style="background: linear-gradient(135deg, #0d2011 0%, #061109 100%); color: #f1f5f9; min-height: 100vh; font-family: 'Outfit', sans-serif; overflow-x: hidden; padding-bottom: 80px;">
    <!-- Navigation -->
    <header style="max-width: 1200px; margin: 0 auto; display: flex; justify-content: space-between; align-items: center; padding: 24px 20px;">
      <div style="display: flex; align-items: center; gap: 10px;">
        <svg viewBox="0 0 40 40" width="36" height="36" style="color: var(--secondary); fill: none;">
          <circle cx="20" cy="15" r="8" fill="#FFF9C4" opacity="0.3" />
          <path d="M 28,12 C 28,12 34,10 32,4 C 32,4 26,6 28,12 Z" fill="#81C784" />
          <path d="M 8,24 L 20,24 L 20,16 L 32,16 L 32,24 L 34,24" stroke="white" stroke-width="2" stroke-linecap="round" />
          <path d="M 20,16 L 24,8 L 30,8 L 32,16" stroke="white" stroke-width="2" stroke-linecap="round" />
          <circle cx="28" cy="28" r="7" stroke="white" stroke-width="2" fill="#2A5C37" />
          <circle cx="28" cy="28" r="2" fill="white" />
          <circle cx="12" cy="29" r="4" stroke="white" stroke-width="2" fill="#2A5C37" />
          <circle cx="12" cy="29" r="1.5" fill="white" />
          <line x1="14" y1="24" x2="14" y2="14" stroke="white" stroke-width="2" />
        </svg>
        <span style="font-size: 22px; font-weight: 700; background: linear-gradient(135deg, #fff 0%, var(--secondary) 100%); -webkit-background-clip: text; -webkit-text-fill-color: transparent;">AgriReg</span>
      </div>
      
      <div style="display: flex; align-items: center; gap: 20px;">
        <button @click="changeLanguage(currentLang === 'it' ? 'en' : 'it')" style="background: none; border: 1px solid rgba(255,255,255,0.2); color: white; padding: 6px 12px; border-radius: 8px; font-size: 13px;">
          {{ currentLang === 'it' ? '🇬🇧 English' : '🇮🇹 Italiano' }}
        </button>
        <button @click="showLandingPage = false; showRegisterForm = false;" class="btn-secondary" style="padding: 8px 16px; font-size: 14px; background: rgba(255,255,255,0.08); border-color: rgba(255,255,255,0.15); color: white;">
          {{ currentLang === 'it' ? 'Accedi' : 'Login' }}
        </button>
      </div>
    </header>

    <!-- Hero Section -->
    <section style="max-width: 1000px; margin: 60px auto 40px; text-align: center; padding: 0 20px;">
      <span style="background: rgba(249, 168, 37, 0.15); color: var(--secondary); padding: 6px 16px; border-radius: 20px; font-size: 13px; font-weight: 600; text-transform: uppercase; letter-spacing: 1px; display: inline-block; margin-bottom: 20px; border: 1px solid rgba(249, 168, 37, 0.3);">
        {{ currentLang === 'it' ? 'Quaderno di Campagna Digitale Conformità UE' : 'Digital Farm Register - EU Compliant' }}
      </span>
      <h1 style="font-size: clamp(32px, 5vw, 54px); font-weight: 800; line-height: 1.15; letter-spacing: -1px; margin-bottom: 20px; background: linear-gradient(135deg, #fff 30%, #a7f3d0 100%); -webkit-background-clip: text; -webkit-text-fill-color: transparent;">
        {{ currentLang === 'it' ? 'Il tuo registro agricolo digitale, in totale autonomia.' : 'Your digital farm register, fully autonomous.' }}
      </h1>
      <p style="font-size: clamp(16px, 2.5vw, 19px); color: #94a3b8; max-width: 720px; margin: 0 auto 36px; line-height: 1.6;">
        {{ currentLang === 'it' 
          ? 'Conforme ai Regolamenti CE 1107/2009 e UE 2023/564. Installabile sul tuo server aziendale o cloud in un click. Nessun costo ricorrente per API esterne di fitofarmaci.' 
          : 'Fully compliant with EC 1107/2009 and EU 2023/564 regulations. Install on your local hardware or cloud. Built-in direct synchronization with Ministry Open Data.' 
        }}
      </p>
      
      <div style="display: flex; flex-wrap: wrap; justify-content: center; gap: 16px; margin-bottom: 50px;">
        <button v-if="selfRegistrationEnabled" @click="showLandingPage = false; showRegisterForm = true;" class="btn-accent" style="padding: 14px 32px; font-size: 16px; font-weight: 700; border-radius: 10px;">
          {{ currentLang === 'it' ? 'Registrati e Inizia Ora' : 'Register and Start Now' }}
        </button>
        <button @click="showLandingPage = false; showRegisterForm = false;" :class="selfRegistrationEnabled ? 'btn-secondary' : 'btn-accent'" style="padding: 14px 32px; font-size: 16px; font-weight: 700; border-radius: 10px; color: white;">
          {{ currentLang === 'it' ? 'Accedi all\'Applicazione' : 'Login to Application' }}
        </button>
      </div>
    </section>

    <!-- Features Grid -->
    <section style="max-width: 1100px; margin: 40px auto; padding: 0 20px;">
      <h2 style="text-align: center; font-size: 28px; margin-bottom: 40px; color: white;">
        {{ currentLang === 'it' ? 'Progettato per semplificare gli adempimenti legali' : 'Designed for legal compliance simplicity' }}
      </h2>
      <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 24px;">
        <!-- Card 1 -->
        <div class="glass-panel" style="background: rgba(255,255,255,0.03); border-color: rgba(255,255,255,0.06); border-radius: 12px; padding: 24px; color: white;">
          <div style="background: rgba(42, 92, 55, 0.3); width: 44px; height: 44px; display: flex; align-items: center; justify-content: center; border-radius: 10px; margin-bottom: 16px;">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="var(--secondary)" stroke-width="2" fill="none"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>
          </div>
          <h3 style="font-size: 18px; margin-bottom: 8px;">{{ currentLang === 'it' ? 'Conformità Ufficiale' : 'Official Compliance' }}</h3>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' ? 'Esporta registri in formato PDF ed elettronico JSON pronti per essere esibiti durante le ispezioni ufficiali della ASL.' : 'Export fully formatted PDF and JSON registers compliant with official state inspector requirements.' }}
          </p>
        </div>
        <!-- Card 2 -->
        <div class="glass-panel" style="background: rgba(255,255,255,0.03); border-color: rgba(255,255,255,0.06); border-radius: 12px; padding: 24px; color: white;">
          <div style="background: rgba(42, 92, 55, 0.3); width: 44px; height: 44px; display: flex; align-items: center; justify-content: center; border-radius: 10px; margin-bottom: 16px;">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="var(--secondary)" stroke-width="2" fill="none"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>
          </div>
          <h3 style="font-size: 18px; margin-bottom: 8px;">{{ currentLang === 'it' ? 'Scanner Barcode Smart' : 'Smart Barcode Scanner' }}</h3>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' ? 'Inquadra il codice a barre delle bottiglie di fitofarmaco con la fotocamera del telefono per popolare istantaneamente la scheda acquisto.' : 'Scan pesticide bottle barcodes using your smartphone camera to fetch chemical details instantly.' }}
          </p>
        </div>
        <!-- Card 3 -->
        <div class="glass-panel" style="background: rgba(255,255,255,0.03); border-color: rgba(255,255,255,0.06); border-radius: 12px; padding: 24px; color: white;">
          <div style="background: rgba(42, 92, 55, 0.3); width: 44px; height: 44px; display: flex; align-items: center; justify-content: center; border-radius: 10px; margin-bottom: 16px;">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="var(--secondary)" stroke-width="2" fill="none"><path d="M12 2v20M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"/></svg>
          </div>
          <h3 style="font-size: 18px; margin-bottom: 8px;">{{ currentLang === 'it' ? 'Zero Costi per Dati' : 'Zero Commercial API Costs' }}</h3>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' ? 'L\'applicazione sincronizza direttamente l\'intero database dei fitofarmaci dagli Open Data del Ministero della Salute, senza abbonamenti a database terzi.' : 'Directly downloads registry lists from official Ministry open data, saving you from expensive database subscriptions.' }}
          </p>
        </div>
        <!-- Card 4 -->
        <div class="glass-panel" style="background: rgba(255,255,255,0.03); border-color: rgba(255,255,255,0.06); border-radius: 12px; padding: 24px; color: white;">
          <div style="background: rgba(42, 92, 55, 0.3); width: 44px; height: 44px; display: flex; align-items: center; justify-content: center; border-radius: 10px; margin-bottom: 16px;">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="var(--secondary)" stroke-width="2" fill="none"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0zM12 9v4M12 17h.01"/></svg>
          </div>
          <h3 style="font-size: 18px; margin-bottom: 8px;">{{ currentLang === 'it' ? 'Controlli e Alert di Legge' : 'Legal Safety Alerts' }}</h3>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' ? 'Avvisi automatici se il patentino dell\'operatore è scaduto, se un prodotto è stato revocato/bannato o se si tenta di raccogliere prima del tempo di carenza.' : 'Real-time warning alerts for expired application licenses, banned pesticide formulations, and safety intervals.' }}
          </p>
        </div>
        <!-- Card 5 -->
        <div class="glass-panel" style="background: rgba(255,255,255,0.03); border-color: rgba(255,255,255,0.06); border-radius: 12px; padding: 24px; color: white;">
          <div style="background: rgba(42, 92, 55, 0.3); width: 44px; height: 44px; display: flex; align-items: center; justify-content: center; border-radius: 10px; margin-bottom: 16px;">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="var(--secondary)" stroke-width="2" fill="none"><path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="8.5" cy="7" r="4"/><polyline points="17 11 19 13 23 9"/></svg>
          </div>
          <h3 style="font-size: 18px; margin-bottom: 8px;">{{ currentLang === 'it' ? 'Approvazione & Sicurezza' : 'Approval & Security' }}</h3>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' ? 'L\'autoregistrazione è disattivata di default. Se abilitata, richiede l\'approvazione esplicita dell\'amministratore e l\'assegnazione alle specifiche aziende.' : 'Self-registration is disabled by default. When enabled, new users require explicit admin approval and manual assignment to specific farms.' }}
          </p>
        </div>
        <!-- Card 6 -->
        <div class="glass-panel" style="background: rgba(255,255,255,0.03); border-color: rgba(255,255,255,0.06); border-radius: 12px; padding: 24px; color: white;">
          <div style="background: rgba(42, 92, 55, 0.3); width: 44px; height: 44px; display: flex; align-items: center; justify-content: center; border-radius: 10px; margin-bottom: 16px;">
            <svg viewBox="0 0 24 24" width="24" height="24" stroke="var(--secondary)" stroke-width="2" fill="none"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
          </div>
          <h3 style="font-size: 18px; margin-bottom: 8px;">{{ currentLang === 'it' ? 'Accesso Sicuro Forzato' : 'Forced Secure Login' }}</h3>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' ? 'Al primo avvio, l\'utenza admin predefinita richiede obbligatoriamente la configurazione di una password personalizzata per garantire la sicurezza del sistema.' : 'At first boot, the default admin account requires a mandatory password change on login to ensure immediate system security.' }}
          </p>
        </div>
      </div>
    </section>

    <!-- Project Site & Resources Section -->
    <section style="max-width: 800px; margin: 60px auto 40px; padding: 0 20px;">
      <h2 style="text-align: center; font-size: 32px; margin-bottom: 12px; color: white;">
        {{ currentLang === 'it' ? 'Risorse e Supporto del Progetto' : 'Project Resources & Support' }}
      </h2>
      <p style="text-align: center; color: #94a3b8; margin-bottom: 30px;">
        {{ currentLang === 'it' 
          ? 'Visita il sito ufficiale del progetto per scaricare documentazione, manuali e guide di installazione.' 
          : 'Visit the official project website to download documentation, manuals, and installation guides.' 
        }}
      </p>
      
      <div class="glass-panel" style="background: rgba(255,255,255,0.03); border: 2px solid var(--secondary); border-radius: 16px; padding: 40px; max-width: 550px; margin: 0 auto; text-align: center; color: white;">
        <span style="background: var(--secondary); color: var(--primary-dark); font-size: 12px; font-weight: 700; text-transform: uppercase; padding: 4px 12px; border-radius: 12px; display: inline-block; margin-bottom: 16px;">
          {{ currentLang === 'it' ? 'Sito Web AgriReg' : 'AgriReg Website' }}
        </span>
        <h3 style="font-size: 24px; font-weight: 600; margin-bottom: 12px; color: white;">www.agrireg.com</h3>
        <p style="font-size: 14px; color: #94a3b8; margin-bottom: 24px; line-height: 1.5;">
          {{ currentLang === 'it' 
            ? 'Sul sito web del progetto troverai tutte le risorse necessarie per configurare ed utilizzare l\'applicazione:' 
            : 'On the project website you will find all the resources required to configure and run the application:' 
          }}
        </p>
        
        <ul style="text-align: left; max-width: 380px; margin: 0 auto 30px; list-style: none; display: flex; flex-direction: column; gap: 12px; font-size: 14px; color: #cbd5e1;">
          <li style="display: flex; gap: 10px; align-items: flex-start;">
            <span style="color: var(--secondary); font-size: 16px;">🌐</span>
            <span>
              <strong>{{ currentLang === 'it' ? 'Informazioni su AgriReg' : 'Information about AgriReg' }}</strong>: 
              {{ currentLang === 'it' ? 'Ulteriori dettagli sul quaderno di campagna digitale conformità UE.' : 'Further details on the EU compliant digital farm register.' }}
            </span>
          </li>
          <li style="display: flex; gap: 10px; align-items: flex-start;">
            <span style="color: var(--secondary); font-size: 16px;">🚀</span>
            <span>
              <strong>{{ currentLang === 'it' ? 'Opzioni di Installazione' : 'Installation Options' }}</strong>: 
              {{ currentLang === 'it' ? 'Guida passo-passo per deploy locale, server aziendale, Docker o Cloud.' : 'Step-by-step guides for local, on-premise, Docker or Cloud deployments.' }}
            </span>
          </li>
          <li style="display: flex; gap: 10px; align-items: flex-start;">
            <span style="color: var(--secondary); font-size: 16px;">📖</span>
            <span>
              <strong>{{ currentLang === 'it' ? 'Manuali Utente' : 'User Manuals' }}</strong>: 
              {{ currentLang === 'it' ? 'Istruzioni complete per l\'uso operativo del registro e degli adempimenti legali.' : 'Full documentation for operating the register and ensuring legal compliance.' }}
            </span>
          </li>
          <li style="display: flex; gap: 10px; align-items: flex-start;">
            <span style="color: var(--secondary); font-size: 16px;">💡</span>
            <span>
              <strong>{{ currentLang === 'it' ? 'FAQ ed Altre Risorse' : 'FAQs & Resources' }}</strong>: 
              {{ currentLang === 'it' ? 'Risoluzione dei problemi comuni, aggiornamenti fitofarmaci open-data e materiali di supporto.' : 'Common troubleshooting, open-data pesticide updates, and support assets.' }}
            </span>
          </li>
        </ul>
        
        <a href="http://www.agrireg.com" target="_blank" class="btn-accent" style="display: inline-flex; align-items: center; justify-content: center; width: 100%; padding: 12px; font-size: 15px; font-weight: 700; border-radius: 8px; text-decoration: none; color: var(--primary-dark);">
          {{ currentLang === 'it' ? 'Visita il Sito Web' : 'Visit the Website' }}
        </a>
      </div>
    </section>

    <!-- FAQ Section -->
    <section style="max-width: 800px; margin: 40px auto 0; padding: 0 20px;">
      <h2 style="text-align: center; font-size: 28px; margin-bottom: 30px; color: white;">FAQ</h2>
      <div style="display: flex; flex-direction: column; gap: 16px;">
        <div style="background: rgba(255,255,255,0.02); border: 1px solid rgba(255,255,255,0.05); padding: 20px; border-radius: 10px;">
          <h4 style="font-size: 16px; margin-bottom: 6px; color: var(--secondary);">{{ currentLang === 'it' ? 'Quali sono le opzioni di installazione disponibili?' : 'What installation options are available?' }}</h4>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' 
              ? 'AgriReg può essere eseguito localmente sul computer aziendale o distribuito su server locali e cloud privati utilizzando Docker. Le guide dettagliate per ciascuna opzione di installazione sono disponibili all\'indirizzo www.agrireg.com.' 
              : 'AgriReg can run locally on an office computer or be deployed to local servers and private clouds using Docker. Detailed deployment guides for each installation option are available at www.agrireg.com.' 
            }}
          </p>
        </div>
        <div style="background: rgba(255,255,255,0.02); border: 1px solid rgba(255,255,255,0.05); padding: 20px; border-radius: 10px;">
          <h4 style="font-size: 16px; margin-bottom: 6px; color: var(--secondary);">{{ currentLang === 'it' ? 'Posso usare AgriReg completamente offline?' : 'Can AgriReg run completely offline?' }}</h4>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' 
              ? 'Sì, l\'applicazione è offline-first per l\'inserimento dei trattamenti sul campo. È richiesta una connessione di rete solo per gli aggiornamenti anagrafici dal Ministero della Salute e per la configurazione iniziale.' 
              : 'Yes, logging treatments in the field works 100% offline. A network connection is only needed during initial setup and to download database updates from the Ministry.' 
            }}
          </p>
        </div>
        <div style="background: rgba(255,255,255,0.02); border: 1px solid rgba(255,255,255,0.05); padding: 20px; border-radius: 10px;">
          <h4 style="font-size: 16px; margin-bottom: 6px; color: var(--secondary);">{{ currentLang === 'it' ? 'Dove posso trovare i manuali utenti?' : 'Where can I find user manuals?' }}</h4>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' 
              ? 'I manuali d\'uso completi, le guide operative e altre risorse di supporto per la conformità legale sono disponibili gratuitamente sul sito web del progetto www.agrireg.com.' 
              : 'Complete user manuals, operating guides, and other support resources for legal compliance are hosted for free on the project website at www.agrireg.com.' 
            }}
          </p>
        </div>
      </div>
    </section>
  </div>

  <!-- 2. Authentication Screen (Login / Register) -->
  <div v-else-if="!token && !showLandingPage" class="auth-wrapper" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; background: radial-gradient(circle at center, #1b4324, #0a1c10); padding: 20px;">
    <div class="glass-panel" style="width: 100%; max-width: 400px; padding: 32px; border-radius: 16px; border: 1px solid rgba(255,255,255,0.1); backdrop-filter: blur(12px); background: rgba(255, 255, 255, 0.05); color: white;">
      
      <!-- Back to Landing Page & Language Selector -->
      <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 24px; padding-bottom: 12px; border-bottom: 1px solid rgba(255,255,255,0.1)">
        <a href="#" @click.prevent="showLandingPage = true" style="color: rgba(255,255,255,0.6); font-size: 13px; text-decoration: none; display: flex; align-items: center; gap: 4px;">
          <svg viewBox="0 0 24 24" width="14" height="14" stroke="currentColor" stroke-width="2" fill="none"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
          {{ currentLang === 'it' ? 'Torna al sito' : 'Back to site' }}
        </a>
        <div style="display: flex; gap: 8px;">
          <button @click="changeLanguage('it')" :style="{ color: currentLang === 'it' ? 'var(--secondary)' : 'white', fontWeight: currentLang === 'it' ? 'bold' : 'normal' }" style="background: none; border: none; font-size: 14px; cursor: pointer;">
            🇮🇹 IT
          </button>
          <span style="color: rgba(255,255,255,0.3)">|</span>
          <button @click="changeLanguage('en')" :style="{ color: currentLang === 'en' ? 'var(--secondary)' : 'white', fontWeight: currentLang === 'en' ? 'bold' : 'normal' }" style="background: none; border: none; font-size: 14px; cursor: pointer;">
            🇬🇧 EN
          </button>
        </div>
      </div>

      <div style="text-align: center; margin-bottom: 32px;">
        <svg viewBox="0 0 40 40" width="64" height="64" style="color: var(--secondary); fill: none; margin-bottom: 12px;">
          <circle cx="20" cy="15" r="8" fill="#FFF9C4" opacity="0.3" />
          <path d="M 28,12 C 28,12 34,10 32,4 C 32,4 26,6 28,12 Z" fill="#81C784" />
          <path d="M 8,24 L 20,24 L 20,16 L 32,16 L 32,24 L 34,24" stroke="white" stroke-width="2" stroke-linecap="round" />
          <path d="M 20,16 L 24,8 L 30,8 L 32,16" stroke="white" stroke-width="2" stroke-linecap="round" />
          <circle cx="28" cy="28" r="7" stroke="white" stroke-width="2" fill="#2A5C37" />
          <circle cx="28" cy="28" r="2" fill="white" />
          <circle cx="12" cy="29" r="4" stroke="white" stroke-width="2" fill="#2A5C37" />
          <circle cx="12" cy="29" r="1.5" fill="white" />
          <line x1="14" y1="24" x2="14" y2="14" stroke="white" stroke-width="2" />
        </svg>
        <h1 style="font-size: 28px; font-weight: 700; margin: 0; color: white;">AgriReg</h1>
        <p style="font-size: 13px; color: var(--text-light); margin-top: 4px;">Digital Agricultural Compliance Register</p>
      </div>

      <div v-if="authSuccess" style="background: rgba(76, 175, 80, 0.2); color: #81c784; border: 1px solid rgba(76, 175, 80, 0.4); padding: 12px; border-radius: 8px; font-size: 14px; margin-bottom: 20px; line-height: 1.4;">
        {{ authSuccess }}
      </div>

      <div v-if="authError" style="background: rgba(239, 83, 80, 0.2); color: #ff8a80; border: 1px solid rgba(239, 83, 80, 0.4); padding: 12px; border-radius: 8px; font-size: 14px; margin-bottom: 20px; line-height: 1.4;">
        {{ authError }}
      </div>

      <!-- Login Form -->
      <form v-if="!showRegisterForm" @submit.prevent="login" style="display: flex; flex-direction: column; gap: 16px;">
        <div>
          <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: rgba(255,255,255,0.8);">{{ currentLang === 'it' ? 'Email o Username' : 'Email or Username' }} *</label>
          <input type="text" v-model="loginEmail" placeholder="email@esempio.com" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid rgba(255,255,255,0.2); background: rgba(0,0,0,0.2); color: white;" />
        </div>
        <div>
          <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: rgba(255,255,255,0.8);">{{ t('passwordLabel') }} *</label>
          <input type="password" v-model="loginPassword" placeholder="••••••••" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid rgba(255,255,255,0.2); background: rgba(0,0,0,0.2); color: white;" />
        </div>
        <button type="submit" class="btn-primary" style="margin-top: 8px; width: 100%; font-size: 15px; font-weight: 600; padding: 12px;">{{ t('btnLogin') }}</button>

        <div style="display: flex; align-items: center; gap: 10px; margin: 4px 0;">
          <div style="flex: 1; height: 1px; background: rgba(255,255,255,0.2);"></div>
          <span style="font-size: 11px; color: rgba(255,255,255,0.6); text-transform: uppercase;">{{ currentLang === 'it' ? 'oppure' : 'or' }}</span>
          <div style="flex: 1; height: 1px; background: rgba(255,255,255,0.2);"></div>
        </div>

        <button type="button" @click="loginAsDemo" class="btn-secondary" style="width: 100%; padding: 11px; display: inline-flex; align-items: center; justify-content: center; gap: 8px; font-weight: 600; font-size: 14px; background: rgba(255,255,255,0.08); border: 1px solid rgba(255,255,255,0.3); color: white; cursor: pointer; border-radius: 6px; transition: background 0.2s;">
          👁️ {{ t('btnDemoLogin') }}
        </button>
        <p v-if="selfRegistrationEnabled" style="font-size: 13px; text-align: center; color: rgba(255,255,255,0.6); margin-top: 12px;">
          {{ t('noAccountText') }}
          <a href="#" @click.prevent="showRegisterForm = true; authError = ''; authSuccess = ''" style="color: var(--secondary); font-weight: 600; text-decoration: underline;">{{ t('btnGoToRegister') }}</a>
        </p>
      </form>

      <!-- Register Form -->
      <form v-else @submit.prevent="register" style="display: flex; flex-direction: column; gap: 16px;">
        <div>
          <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: rgba(255,255,255,0.8);">Email *</label>
          <input type="email" v-model="registerEmail" placeholder="email@esempio.com" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid rgba(255,255,255,0.2); background: rgba(0,0,0,0.2); color: white;" />
        </div>
        <div>
          <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: rgba(255,255,255,0.8);">{{ t('phoneLabel') }} *</label>
          <input type="tel" v-model="registerPhone" placeholder="+39 333 1234567" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid rgba(255,255,255,0.2); background: rgba(0,0,0,0.2); color: white;" />
        </div>
        <div>
          <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: rgba(255,255,255,0.8);">{{ t('passwordLabel') }} *</label>
          <input type="password" v-model="registerPassword" placeholder="••••••••" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid rgba(255,255,255,0.2); background: rgba(0,0,0,0.2); color: white;" />
        </div>
        <div>
          <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: rgba(255,255,255,0.8);">{{ t('roleLabel') }} *</label>
          <select v-model="registerRole" style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid rgba(255,255,255,0.2); background: rgba(0,0,0,0.2); color: black;">
            <option value="owner">{{ t('roleOwner') }}</option>
            <option value="operator">{{ t('roleOperator') }}</option>
            <option value="read_only">{{ t('roleReadOnly') }}</option>
          </select>
        </div>
        <button type="submit" class="btn-primary" style="margin-top: 8px; width: 100%; font-size: 15px; font-weight: 600; padding: 12px;">{{ t('btnRegister') }}</button>
        <p style="font-size: 13px; text-align: center; color: rgba(255,255,255,0.6); margin-top: 12px;">
          {{ t('haveAccountText') }}
          <a href="#" @click.prevent="showRegisterForm = false; authError = ''; authSuccess = ''" style="color: var(--secondary); font-weight: 600; text-decoration: underline;">{{ t('btnGoToLogin') }}</a>
        </p>
      </form>
    </div>
  </div>

  <!-- 3. License Wall Screen (Authenticated but unlicensed) -->
  <div v-else-if="token && !licenseValid" class="license-wall-wrapper" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; background: radial-gradient(circle at center, #1b4324, #0a1c10); padding: 20px; box-sizing: border-box; font-family: 'Outfit', sans-serif;">
    <div class="glass-panel animated-fade-in" style="width: 100%; max-width: 460px; padding: 36px; border-radius: 16px; border: 1px solid rgba(255,255,255,0.1); backdrop-filter: blur(16px); background: rgba(255, 255, 255, 0.05); color: white; box-shadow: 0 10px 40px rgba(0,0,0,0.3);">
      
      <!-- Top header with lock icon -->
      <div style="text-align: center; margin-bottom: 24px;">
        <div style="background: rgba(249, 168, 37, 0.1); width: 64px; height: 64px; display: inline-flex; align-items: center; justify-content: center; border-radius: 50%; margin-bottom: 16px; border: 1px solid rgba(249, 168, 37, 0.25);">
          <svg viewBox="0 0 24 24" width="32" height="32" stroke="var(--secondary)" stroke-width="2" fill="none" stroke-linecap="round" stroke-linejoin="round">
            <rect x="3" y="11" width="18" height="11" rx="2" ry="2"/>
            <path d="M7 11V7a5 5 0 0 1 10 0v4"/>
          </svg>
        </div>
        <h2 style="font-size: 24px; font-weight: 700; margin: 0; color: white;">
          {{ currentLang === 'it' ? 'Licenza Richiesta' : 'License Required' }}
        </h2>
        <p style="font-size: 13px; color: #94a3b8; margin-top: 4px;">
          {{ licenseStatus === 'trial_expired' 
            ? (currentLang === 'it' ? 'Il periodo di prova gratuito di 14 giorni è scaduto.' : 'Your 14-day free trial has expired.')
            : (currentLang === 'it' ? 'Questa istanza di AgriReg richiede un codice licenza.' : 'This instance of AgriReg requires a license key.')
          }}
        </p>
      </div>

      <!-- Error alert -->
      <div v-if="licenseError" style="background: rgba(239, 83, 80, 0.15); color: #ff8a80; border: 1px solid rgba(239, 83, 80, 0.3); padding: 12px; border-radius: 8px; font-size: 13px; margin-bottom: 20px; line-height: 1.4; text-align: center;">
        {{ licenseError }}
      </div>

      <!-- Form for Activation -->
      <form @submit.prevent="activateLicense" style="display: flex; flex-direction: column; gap: 16px; margin-bottom: 24px;">
        <div>
          <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: rgba(255,255,255,0.8);">
            {{ currentLang === 'it' ? 'Chiave di Licenza Lemon Squeezy' : 'Lemon Squeezy License Key' }} *
          </label>
          <input type="text" v-model="licenseKeyInput" placeholder="XXXX-XXXX-XXXX-XXXX" required :disabled="licenseChecking" style="width: 100%; padding: 12px; border-radius: 8px; border: 1px solid rgba(255,255,255,0.15); background: rgba(0,0,0,0.3); color: white; font-family: monospace; font-size: 14px; text-transform: uppercase; text-align: center; letter-spacing: 1px;" />
        </div>
        <button type="submit" class="btn-accent" :disabled="licenseChecking || !licenseKeyInput" style="width: 100%; font-size: 15px; font-weight: 700; padding: 12px; border-radius: 8px;">
          <span v-if="licenseChecking">{{ currentLang === 'it' ? 'Verifica in corso...' : 'Verifying...' }}</span>
          <span v-else>{{ currentLang === 'it' ? 'Attiva Applicazione' : 'Activate Application' }}</span>
        </button>
      </form>

      <!-- Purchase / Action options -->
      <div style="display: flex; flex-direction: column; gap: 10px; border-top: 1px solid rgba(255,255,255,0.1); padding-top: 20px; text-align: center;">
        <p style="font-size: 13px; color: #94a3b8; margin-bottom: 6px;">
          {{ currentLang === 'it' ? 'Non hai ancora una chiave?' : 'Don\'t have a key yet?' }}
        </p>
        <button @click="window.open('https://lemonsqueezy.com', '_blank')" class="btn-secondary" style="width: 100%; padding: 10px; font-size: 14px; border-radius: 8px; background: rgba(255,255,255,0.06); border-color: rgba(255,255,255,0.15); color: white;">
          {{ currentLang === 'it' ? 'Acquista Licenza' : 'Purchase License' }}
        </button>
        <button @click="logout" style="background: none; border: none; color: rgba(255,255,255,0.5); font-size: 13px; text-decoration: underline; margin-top: 10px; cursor: pointer;">
          {{ currentLang === 'it' ? 'Disconnetti account' : 'Logout from account' }}
        </button>
      </div>

    </div>
  </div>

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
    <div v-else-if="!isInitialLoading && !currentUser?.must_change_password && currentUser && currentUser.role === 'admin' && farms.length === 0" class="setup-farm-container" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; width: 100%; background: radial-gradient(circle at center, #1b4324, #0a1c10); padding: 20px; box-sizing: border-box;">
      <div class="glass-panel animated-fade-in" style="width: 100%; max-width: 500px; padding: 32px; color: white;">
        <h2 style="color: var(--secondary); margin-bottom: 12px; text-align: center;">{{ t('setupFirstFarmTitle') }}</h2>
        <p style="font-size: 14px; color: rgba(255,255,255,0.8); margin-bottom: 24px; text-align: center; line-height: 1.5;">
          {{ t('setupFirstFarmDesc') }}
        </p>
        
        <form @submit.prevent="submitFarm">
          <div style="margin-bottom: 12px;">
            <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldCompName') }} *</label>
            <input v-model="farmForm.company_name" type="text" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
          </div>
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldVat') }} *</label>
              <input v-model="farmForm.vat_number" type="text" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
            </div>
            <div>
              <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldTaxCode') }}</label>
              <input v-model="farmForm.tax_code" type="text" style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
            </div>
          </div>
          <div style="margin-bottom: 12px;">
            <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldOwner') }} *</label>
            <input v-model="farmForm.owner_name" type="text" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
          </div>
          <div style="margin-bottom: 12px;">
            <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldAddress') }}</label>
            <input v-model="farmForm.address" type="text" style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
          </div>
          <div style="display: grid; grid-template-columns: 2fr 1fr 1fr; gap: 12px; margin-bottom: 24px;">
            <div>
              <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldMunicipality') }} *</label>
              <input v-model="farmForm.municipality" type="text" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
            </div>
            <div>
              <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldPostalCode') }} *</label>
              <input v-model="farmForm.postal_code" type="text" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
            </div>
            <div>
              <label style="color: white; display: block; margin-bottom: 6px;">{{ t('fieldProvince') }} *</label>
              <input v-model="farmForm.province" type="text" maxlength="2" required style="background: rgba(0,0,0,0.2); color: white; border-color: rgba(255,255,255,0.2);" />
            </div>
          </div>
          <div style="display: flex; gap: 12px;">
            <button type="button" @click="logout" class="btn-secondary" style="flex: 1; border: 1px solid rgba(255,255,255,0.2); color: white; background: rgba(255,255,255,0.1)">↩️ {{ t('btnLogout') }}</button>
            <button type="submit" class="btn-primary" style="flex: 2;">💾 {{ t('btnSave') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- CASE B: Non-admin user with no farms associated -->
    <div v-else-if="!isInitialLoading && !currentUser?.must_change_password && currentUser && farms.length === 0" class="no-farms-container" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; width: 100%; background: radial-gradient(circle at center, #5c2a2a, #230b0b); padding: 20px; box-sizing: border-box;">
      <div class="glass-panel animated-fade-in" style="width: 100%; max-width: 450px; padding: 32px; color: white; text-align: center; border-color: rgba(239, 83, 80, 0.4);">
        <svg viewBox="0 0 24 24" width="64" height="64" fill="none" stroke="#ff8a80" stroke-width="2" style="margin-bottom: 20px; display: inline-block;">
          <circle cx="12" cy="12" r="10"></circle>
          <line x1="12" y1="8" x2="12" y2="12"></line>
          <line x1="12" y1="16" x2="12.01" y2="16"></line>
        </svg>
        <h2 style="color: #ff8a80; margin-bottom: 12px;">{{ t('noFarmsUserTitle') }}</h2>
        <p style="font-size: 14px; color: rgba(255,255,255,0.8); margin-bottom: 28px; line-height: 1.6;">
          {{ t('noFarmsUserDesc') }}
        </p>
        <button @click="logout" class="btn-primary" style="background: linear-gradient(135deg, #d84315 0%, #ab2200 100%); box-shadow: 0 4px 12px rgba(216,67,21,0.3); width: 100%;">
          ↩️ {{ t('btnLogout') }}
        </button>
      </div>
    </div>

    <!-- CASE C: Normal application layout -->
    <template v-else>
      <!-- Full-width Top Horizontal Navbar -->
      <header class="top-navbar">
        <div class="top-navbar-left">
          <button class="top-hamburger-btn" @click="isSidebarOpen = !isSidebarOpen" aria-label="Menu">
            <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round">
              <line x1="3" y1="12" x2="21" y2="12"></line>
              <line x1="3" y1="6" x2="21" y2="6"></line>
              <line x1="3" y1="18" x2="21" y2="18"></line>
            </svg>
          </button>
          <div class="top-navbar-brand">
            <svg viewBox="0 0 40 40" width="32" height="32" style="color: var(--secondary); fill: none; flex-shrink: 0;">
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

        <!-- Farm Selector -->
        <div class="top-navbar-farm">
          <select v-model="selectedFarmId" @change="fetchData(); isSidebarOpen = false" class="top-farm-select" :aria-label="t('selectFarm')">
            <option v-for="f in farms" :key="f.id" :value="f.id" style="color: black;">
              {{ f.company_name }}
            </option>
          </select>
          <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="showFarmModal = true; isSidebarOpen = false" class="top-add-farm-btn">
            + {{ t('addNewFarm') }}
          </button>
        </div>

        <!-- Right Controls: Language, Status, User, Logout -->
        <div class="top-navbar-right">
          <div class="top-lang-switch">
            <button @click="changeLanguage('it')" class="top-lang-btn" :class="{ active: currentLang === 'it' }">🇮🇹 IT</button>
            <button @click="changeLanguage('en')" class="top-lang-btn" :class="{ active: currentLang === 'en' }">🇬🇧 EN</button>
          </div>

          <div class="top-status-pill" :class="isOnline ? 'badge-success' : 'badge-danger'">
            {{ isOnline ? '🟢 ' + t('connected') : '🔴 ' + t('workingOffline') }}
          </div>

          <div v-if="currentUser" class="top-user-chip">
            <span>👤</span>
            <span class="top-user-email">{{ currentUser.email }}</span>
            <span class="top-user-role">({{ currentUser.role }})</span>
          </div>

          <button v-if="currentUser" @click="logout(); isSidebarOpen = false" class="top-logout-btn">
            ↩️ {{ t('btnLogout') }}
          </button>
        </div>
      </header>

      <!-- Mobile overlay for sidebar -->
      <div v-if="isSidebarOpen" class="sidebar-overlay" @click="isSidebarOpen = false"></div>

    <!-- Sidebar Navigation -->
    <div class="sidebar" :class="{ 'sidebar-open': isSidebarOpen }">
      <nav>
        <div class="nav-item" :class="{ active: activeTab === 'dashboard' }" @click="activeTab = 'dashboard'; isSidebarOpen = false" style="display: flex; justify-content: space-between; align-items: center;">
          <div style="display: flex; align-items: center; gap: 12px;">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="9"></rect><rect x="14" y="3" width="7" height="5"></rect><rect x="14" y="12" width="7" height="9"></rect><rect x="3" y="16" width="7" height="5"></rect></svg>
            <span>{{ t('tabDashboard') }}</span>
          </div>
          <span v-if="complianceAlerts.length > 0" style="background-color: #DC2626; color: white; padding: 2px 7px; border-radius: 99px; font-size: 11px; font-weight: bold; margin-left: auto;">
            {{ complianceAlerts.length }}
          </span>
        </div>
        <div class="nav-item" :class="{ active: activeTab === 'treatments' || activeTab === 'pesticides' }" @click="if (activeTab !== 'treatments' && activeTab !== 'pesticides') { activeTab = 'treatments'; } isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect><line x1="16" y1="2" x2="16" y2="6"></line><line x1="8" y1="2" x2="8" y2="6"></line><line x1="3" y1="10" x2="21" y2="10"></line></svg>
          <span>{{ t('tabFieldLogbook') }}</span>
        </div>
        <div class="nav-item" :class="{ active: activeTab === 'waste_disposals' || activeTab === 'masterdata_sian' }" @click="if (activeTab !== 'waste_disposals' && activeTab !== 'masterdata_sian') { activeTab = 'waste_disposals'; } isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 21h18"></path><path d="M3 10h18"></path><path d="M5 6h14"></path><path d="M4 10v11"></path><path d="M20 10v11"></path><path d="M8 14v3"></path><path d="M12 14v3"></path><path d="M16 14v3"></path></svg>
          <span>{{ t('tabCompliance') }}</span>
        </div>
        <div class="nav-item" :class="{ active: activeTab.startsWith('masterdata_') && activeTab !== 'masterdata_sian' }" @click="if (!activeTab.startsWith('masterdata_') || activeTab === 'masterdata_sian') { activeTab = 'masterdata_plots'; } isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"></path></svg>
          <span>{{ t('tabMasterData') }}</span>
        </div>
        <div v-if="currentUser && currentUser.role === 'admin'" class="nav-item" :class="{ active: activeTab === 'settings' }" @click="activeTab = 'settings'; isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="7 10 12 15 17 10"></polyline><line x1="12" y1="15" x2="12" y2="3"></line></svg>
          <span>{{ t('tabSettings') }}</span>
        </div>
        <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="nav-item" :class="{ active: activeTab === 'admin' }" @click="activeTab = 'admin'; isSidebarOpen = false">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"></circle><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"></path></svg>
          <span>{{ t('tabAdmin') }}</span>
        </div>
      </nav>
    </div>

    <!-- Main Content Area -->
    <div class="main-content">
      <!-- Error/Success Feedbacks -->
      <div v-if="apiError" class="alert alert-danger animated-fade-in" @click="apiError = ''">
        <span>⚠️ {{ apiError }}</span>
      </div>
      <div v-if="apiSuccess" class="alert alert-success animated-fade-in" @click="apiSuccess = ''">
        <span>✅ {{ apiSuccess }}</span>
      </div>

      <!-- Demo Mode / Read-Only Banner -->
      <div v-if="currentUser && currentUser.role === 'read_only'" style="margin-bottom: 24px; padding: 14px 20px; border-radius: var(--radius-sm); background: rgba(33, 150, 243, 0.08); border: 1px solid rgba(33, 150, 243, 0.35); color: #1565c0; display: flex; align-items: center; justify-content: space-between; gap: 16px; flex-wrap: wrap;">
        <div style="display: flex; align-items: center; gap: 12px;">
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

      <!-- Horizontal Field Logbook Submenu (inside main-content) -->
      <div v-if="activeTab === 'treatments' || activeTab === 'pesticides'" class="masterdata-subnav">
        <div class="masterdata-subnav-item" :class="{ active: activeTab === 'treatments' }" @click="activeTab = 'treatments'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect><line x1="16" y1="2" x2="16" y2="6"></line><line x1="8" y1="2" x2="8" y2="6"></line><line x1="3" y1="10" x2="21" y2="10"></line></svg>
          <span>{{ t('tabTreatments') }}</span>
        </div>
        <div class="masterdata-subnav-item" :class="{ active: activeTab === 'pesticides' }" @click="activeTab = 'pesticides'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 2v7.586l-4 4V19a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2v-5.414l-4-4V2z"></path><path d="M6 14h12"></path></svg>
          <span>{{ t('tabInventory') }}</span>
        </div>
      </div>

      <!-- Horizontal Compliance Submenu (inside main-content) -->
      <div v-if="activeTab === 'waste_disposals' || activeTab === 'masterdata_sian'" class="masterdata-subnav">
        <div class="masterdata-subnav-item" :class="{ active: activeTab === 'waste_disposals' }" @click="activeTab = 'waste_disposals'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path><line x1="10" y1="11" x2="10" y2="17"></line><line x1="14" y1="11" x2="14" y2="17"></line></svg>
          <span>{{ t('tabWasteDisposals') }}</span>
        </div>
        <div class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_sian' }" @click="activeTab = 'masterdata_sian'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 21h18"></path><path d="M3 10h18"></path><path d="M5 6h14"></path><path d="M4 10v11"></path><path d="M20 10v11"></path><path d="M8 14v3"></path><path d="M12 14v3"></path><path d="M16 14v3"></path></svg>
          <span>{{ t('tabSian') }}</span>
        </div>
      </div>

      <!-- Horizontal Master Data Submenu (inside main-content) -->
      <div v-if="activeTab.startsWith('masterdata_') && activeTab !== 'masterdata_sian'" class="masterdata-subnav">
        <div class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_plots' }" @click="activeTab = 'masterdata_plots'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="3 6 9 3 15 6 21 3 21 18 15 21 9 18 3 21"></polygon><line x1="9" y1="3" x2="9" y2="18"></line><line x1="15" y1="6" x2="15" y2="21"></line></svg>
          <span>{{ t('plotsLabel') }}</span>
        </div>
        <div class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_operators' }" @click="activeTab = 'masterdata_operators'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
          <span>{{ t('operatorsLabel') }}</span>
        </div>
        <div class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_sprayers' }" @click="activeTab = 'masterdata_sprayers'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"></circle><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"></path></svg>
          <span>{{ t('sprayersLabel') }}</span>
        </div>
        <div class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_tractors' }" @click="activeTab = 'masterdata_tractors'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="1" y="3" width="15" height="13"></rect><polygon points="16 8 20 8 23 11 23 16 16 16 16 8"></polygon><circle cx="5.5" cy="18.5" r="2.5"></circle><circle cx="18.5" cy="18.5" r="2.5"></circle></svg>
          <span>{{ t('tractorsLabel') }}</span>
        </div>
        <div class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_catalog' }" @click="activeTab = 'masterdata_catalog'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"></path></svg>
          <span>{{ t('catalogTitle') }}</span>
        </div>
        <div class="masterdata-subnav-item" :class="{ active: activeTab === 'masterdata_eppo' }" @click="activeTab = 'masterdata_eppo'">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2a10 10 0 0 1 10 10c0 5.523-4.477 10-10 10S2 17.523 2 12c0-2.4 1.35-4.7 3.5-6"></path><path d="M12 6a6 6 0 0 1 6 6c0 3.3-2.7 6-6 6s-6-2.7-6-6"></path><circle cx="12" cy="12" r="2"></circle></svg>
          <span>{{ t('eppoCatalogTitle') }}</span>
        </div>
      </div>

      <!-- TAB 1: DASHBOARD -->
      <div v-if="activeTab === 'dashboard'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div style="position: relative; z-index: 1;">
            <div style="display: inline-flex; align-items: center; gap: 8px; background: rgba(52, 211, 153, 0.16); border: 1px solid rgba(52, 211, 153, 0.35); color: #A7F3D0; font-size: 12px; font-weight: 700; padding: 4px 12px; border-radius: 99px; margin-bottom: 10px; letter-spacing: 0.04em; text-transform: uppercase;">
              <span>🌿</span>
              <span>{{ activeFarm ? `${activeFarm.municipality || ''} (${activeFarm.province || ''})` : t('noFarmSelected') }}</span>
            </div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(24px, 3vw, 32px); font-weight: 800;">{{ t('dashboardTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.8); font-size: 15px;">
              {{ t('dashboardSubtitle') }} <strong style="color: #6EE7B7;">{{ activeFarm ? activeFarm.company_name : t('noFarmSelected') }}</strong>
            </p>
          </div>
          <div style="display: flex; gap: 12px; flex-wrap: wrap; position: relative; z-index: 1;">
            <button @click="activeTab = 'treatments'" class="btn-accent" style="padding: 11px 20px; font-size: 14px;">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>
              <span>{{ t('tabTreatments') }}</span>
            </button>
            <button @click="activeTab = 'masterdata_plots'; isMasterDataMenuOpen = true" style="background: rgba(255,255,255,0.12); color: white; border: 1px solid rgba(255,255,255,0.24); padding: 11px 18px; border-radius: 12px; font-size: 14px;">
              <span>{{ t('plotsLabel') }}</span>
            </button>
          </div>
        </div>
        
        <div class="grid-dashboard">
          <div class="glass-panel kpi-card">
            <div>
              <h3 class="kpi-label">{{ t('totalPlots') }}</h3>
              <p class="kpi-value">{{ plots.length }}</p>
            </div>
            <div class="kpi-icon">
              <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="3 6 9 3 15 6 21 3 21 18 15 21 9 18 3 21"></polygon><line x1="9" y1="3" x2="9" y2="18"></line><line x1="15" y1="6" x2="15" y2="21"></line></svg>
            </div>
          </div>
          <div class="glass-panel kpi-card kpi-mint">
            <div>
              <h3 class="kpi-label">{{ t('loggedTreatments') }}</h3>
              <p class="kpi-value">{{ treatments.length }}</p>
            </div>
            <div class="kpi-icon">
              <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect><line x1="16" y1="2" x2="16" y2="6"></line><line x1="8" y1="2" x2="8" y2="6"></line><line x1="3" y1="10" x2="21" y2="10"></line></svg>
            </div>
          </div>
          <div class="glass-panel kpi-card kpi-lime">
            <div>
              <h3 class="kpi-label">{{ t('licensedOperators') }}</h3>
              <p class="kpi-value">{{ operators.length }}</p>
            </div>
            <div class="kpi-icon">
              <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path><circle cx="9" cy="7" r="4"></circle><path d="M23 21v-2a4 4 0 0 0-3-3.87"></path><path d="M16 3.13a4 4 0 0 1 0 7.75"></path></svg>
            </div>
          </div>
        </div>

        <!-- Offline Queue Status -->
        <div v-if="offlineTreatments.length > 0" class="glass-panel" style="background: var(--warning-bg); border-color: var(--warning); margin-bottom: 40px;">
          <h3 style="color: var(--warning); margin-bottom: 8px;">{{ t('pendingSyncs') }}</h3>
          <p style="margin-bottom: 12px;">{{ t('pendingSyncsText', { count: offlineTreatments.length }) }}</p>
          <button @click="syncOfflineTreatments" :disabled="!isOnline" class="btn-accent">
            {{ isOnline ? t('syncNow') : t('connectToSync') }}
          </button>
        </div>

        <!-- Compliance Alerts Calendar Widget -->
        <div class="glass-panel" style="margin-bottom: 40px; padding: 24px; background: rgba(255, 255, 255, 0.7); backdrop-filter: blur(12px); border-radius: var(--radius); border-top: 5px solid var(--secondary);">
          <h2 style="color: var(--primary-dark); margin-bottom: 8px; font-size: 18px; font-weight: 700; display: flex; align-items: center; gap: 8px;">
            ⚠️ {{ t('complianceAlertsTitle') }}
            <span v-if="complianceAlerts.length > 0" class="badge" style="font-size: 12px; padding: 4px 8px; border-radius: 20px; font-weight: bold; background: #fce8e6; color: #c5221f; border: 1px solid #fad2cf;">
              {{ complianceAlerts.length }}
            </span>
          </h2>
          <p style="color: var(--text-light); margin-bottom: 20px; font-size: 14px;">{{ t('complianceAlertsSubtitle') }}</p>

          <div v-if="complianceAlerts.length > 0" style="display: flex; flex-direction: column; gap: 12px; max-height: 350px; overflow-y: auto; padding-right: 8px;">
            <div 
              v-for="alert in complianceAlerts" 
              :key="alert.id"
              :style="{
                borderLeft: alert.severity === 'danger' ? '5px solid #ef5350' : '5px solid #ffb74d',
                backgroundColor: alert.severity === 'danger' ? 'rgba(239, 83, 80, 0.04)' : 'rgba(255, 183, 77, 0.04)'
              }"
              style="padding: 12px 16px; border: 1px solid var(--border); border-radius: var(--radius-sm); display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 12px; background: white;"
            >
              <div>
                <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-bottom: 4px;">
                  <span class="badge" :style="{
                    backgroundColor: alert.severity === 'danger' ? '#fce8e6' : '#fef7e0',
                    color: alert.severity === 'danger' ? '#c5221f' : '#b06000',
                    border: alert.severity === 'danger' ? '1px solid #fad2cf' : '1px solid #f0dcad',
                    fontSize: '10px',
                    fontWeight: 'bold',
                    padding: '2px 6px',
                    borderRadius: '4px'
                  }">
                    {{ alert.severity === 'danger' ? t('alertTypeExpired') : t('alertTypeWarning') }}
                  </span>
                  <span class="badge" style="background: var(--bg-light); border: 1px solid var(--border); color: var(--text-light); font-size: 10px; font-weight: bold; padding: 2px 6px; border-radius: 4px;">
                    {{
                      alert.category === 'tractor' ? t('categoryTractor') :
                      alert.category === 'operator' ? t('categoryOperator') :
                      alert.category === 'sprayer' ? t('categorySprayer') : t('categoryStock')
                    }}
                  </span>
                  <strong style="color: var(--primary-dark); font-size: 14px;">{{ alert.itemName }}</strong>
                </div>
                <div style="font-size: 13px; color: var(--text);">
                  {{ alert.message }}
                </div>
                <div style="font-size: 11px; color: var(--text-light); margin-top: 2px;">
                  {{ currentLang === 'it' ? 'Scadenza' : 'Expiry' }}: <strong>{{ alert.date }}</strong>
                </div>
              </div>
              <button 
                @click="handleResolveAlert(alert)" 
                class="btn"
                :style="{
                  color: alert.severity === 'danger' ? '#c5221f' : '#b06000',
                  background: 'none',
                  border: 'none',
                  cursor: 'pointer',
                  fontWeight: '600',
                  fontSize: '13px',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '4px',
                  padding: '4px 8px'
                }"
              >
                {{ t('actionResolve') }}
              </button>
            </div>
          </div>
          
          <div v-else style="display: flex; align-items: center; gap: 12px; padding: 16px; background: rgba(76, 175, 80, 0.05); border: 1px solid rgba(76, 175, 80, 0.15); border-radius: var(--radius-sm);">
            <span style="font-size: 20px;">✅</span>
            <span style="color: #2e7d32; font-weight: 500; font-size: 14px;">{{ t('noComplianceAlerts') }}</span>
          </div>
        </div>

        <!-- Section: Charts (Top Products and Top Pests in the last year) -->
        <div class="grid-equal-2">
          <!-- Card 1: Top Products -->
          <div class="glass-panel" style="padding: 24px; background: rgba(255, 255, 255, 0.7); backdrop-filter: blur(12px); border-radius: var(--radius);">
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
          </div>
          
          <!-- Card 2: Top Diseases -->
          <div class="glass-panel" style="padding: 24px; background: rgba(255, 255, 255, 0.7); backdrop-filter: blur(12px); border-radius: var(--radius);">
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
          </div>
        </div>

        <!-- Recent Logs -->
        <div class="glass-panel">
          <h2 style="color: var(--primary-dark)">{{ t('recentActivity') }}</h2>
          <div class="table-responsive-cards" v-if="treatments.length > 0">
            <table>
              <thead>
                <tr>
                  <th>{{ t('colDate') }}</th>
                  <th>{{ t('colPlot') }}</th>
                  <th>{{ t('colProduct') }}</th>
                  <th>{{ t('colTargetPest') }}</th>
                  <th>{{ t('colSafeHarvest') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="t_item in treatments.slice(0, 5)" :key="t_item.id">
                  <td :data-label="t('colDate')">{{ t_item.treatment_date }}</td>
                  <td :data-label="t('colPlot')">{{ plots.find(p => p.id === t_item.plot_id)?.name || 'Unknown' }}</td>
                  <td :data-label="t('colProduct')">{{ pesticides.find(p => p.registration_number === t_item.registration_number)?.commercial_name || 'Product ' + t_item.registration_number }}</td>
                  <td :data-label="t('colTargetPest')">{{ t_item.target_pest }}</td>
                  <td :data-label="t('colSafeHarvest')">
                    <span class="badge badge-success">{{ t_item.safe_harvest_date }}</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else style="text-align: center; padding: 20px; color: var(--text-light)">{{ t('noTreatmentsYet') }}</p>
        </div>
      </div>

      <!-- TAB 2: TREATMENTS LOG (CAMPANIA JOURNAL) -->
      <div v-if="activeTab === 'treatments'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">{{ t('treatmentLogTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ t('treatmentLogSubtitle') }}</p>
          </div>
          <div style="display: flex; gap: 12px; flex-wrap: wrap;">
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="startBarcodeScanner('treatment')" class="btn-accent">
              📷 {{ t('btnScanBarcode') }}
            </button>
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="showTreatmentModal = true" style="background: rgba(255,255,255,0.14); color: white; border: 1px solid rgba(255,255,255,0.28); padding: 12px 22px; border-radius: 10px; font-size: 14.5px;">
              + {{ t('btnLogTreatment') }}
            </button>
          </div>
        </div>

        <!-- Offline buffered items list -->
        <div v-if="offlineTreatments.length > 0" style="margin-bottom: 24px;">
          <h3 style="color: var(--warning); margin-bottom: 8px;">{{ t('offlineQueue') }}</h3>
          <div v-for="ot in offlineTreatments" :key="ot.id" class="alert alert-warning" style="margin-bottom: 8px; justify-content: space-between;">
            <div>
              <strong>{{ ot.treatment_date }}</strong> - Plot: {{ plots.find(p => p.id === ot.plot_id)?.name }} - Product Reg Num: {{ ot.registration_number }} - Target: {{ ot.target_pest }}
            </div>
            <span class="badge badge-warning">{{ t('offlineBuffer') }}</span>
          </div>
        </div>

        <!-- Main Register Table -->
        <div class="glass-panel">
          <div class="table-responsive" v-if="treatments.length > 0">
            <table v-if="treatments.length > 0">
            <thead>
              <tr>
                <th>{{ t('colDate') }}</th>
                <th>{{ t('colTime') }}</th>
                <th>{{ t('colPlot') }}</th>
                <th>{{ t('colArea') }}</th>
                <th>{{ t('colPesticide') }}</th>
                <th>{{ t('colDosage') }}</th>
                <th>{{ t('colTotalQty') }}</th>
                <th>{{ t('colTargetPest') }}</th>
                <th>{{ t('colOperator') }}</th>
                <th>{{ currentLang === 'it' ? 'Macchinari' : 'Equipment' }}</th>
                <th>{{ t('colSafeHarvest') }}</th>
                <th>{{ t('colCompliance') }}</th>
                <th v-if="currentUser && currentUser.role !== 'read_only'">{{ t('colActions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="t_item in treatments" :key="t_item.id">
                <td><strong>{{ t_item.treatment_date }}</strong></td>
                <td>{{ formatTimeStr(t_item.start_time) }}</td>
                <td>{{ plots.find(p => p.id === t_item.plot_id)?.name }}{{ getTreatmentCropSuffix(t_item) }}</td>
                <td>{{ getTreatmentArea(t_item) }} ha</td>
                <td>
                  {{ pesticides.find(p => p.registration_number === t_item.registration_number)?.commercial_name }} 
                  <small style="display: block; color: var(--text-light);">Reg: {{ t_item.registration_number }}</small>
                </td>
                <td>{{ t_item.dosage_per_hectare }} kg-l/ha</td>
                <td>{{ t_item.total_quantity_used }} kg-l</td>
                <td>{{ t_item.target_pest }}</td>
                <td>{{ operators.find(o => o.id === t_item.operator_id)?.name }}</td>
                <td>
                  <div style="font-size: 11px; line-height: 1.3; min-width: 100px;">
                    <div v-if="t_item.sprayer_id">⚙️ {{ sprayers.find(s => s.id === t_item.sprayer_id)?.brand }} {{ sprayers.find(s => s.id === t_item.sprayer_id)?.model }}</div>
                    <div v-if="t_item.tractor_id">🚜 {{ tractors.find(tr => tr.id === t_item.tractor_id)?.brand }} {{ tractors.find(tr => tr.id === t_item.tractor_id)?.model }}</div>
                    <div v-if="!t_item.sprayer_id && !t_item.tractor_id" style="color: var(--text-light); font-style: italic;">--</div>
                  </div>
                </td>
                <td>
                  <span class="badge badge-success">{{ t_item.safe_harvest_date }}</span>
                </td>
                <td>
                  <div style="display: flex; flex-direction: column; gap: 4px;">
                    <span v-if="t_item.alert_late_recording" class="badge badge-warning">{{ t('recordedLate') }}</span>
                    <span v-else class="badge badge-success">{{ t('statusOk') }}</span>
                  </div>
                </td>
                <td v-if="currentUser && currentUser.role !== 'read_only'">
                  <div style="display: flex; gap: 6px;">
                    <button @click="editTreatment(t_item)" class="btn-secondary" style="padding: 4px 8px; font-size: 12px; cursor: pointer;" title="Edit">✏️</button>
                    <button @click="deleteTreatment(t_item)" class="btn-secondary" style="padding: 4px 8px; font-size: 12px; cursor: pointer; color: var(--danger); border-color: rgba(239, 83, 80, 0.4);" title="Delete">🗑️</button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          </div>
          <p v-else style="text-align: center; padding: 40px; color: var(--text-light)">{{ t('noTreatmentsInDb') }}</p>
        </div>

        <!-- Sezione Esportazione Registro con Filtro Temporale -->
        <div class="glass-panel" style="margin-top: 30px;">
          <h2 style="color: var(--primary-dark); margin-bottom: 8px;">📊 {{ t('exportSectionTitle') }}</h2>
          <p style="color: var(--text-light); font-size: 14px; margin-bottom: 20px; line-height: 1.5;">
            {{ t('exportSectionDesc') }}
          </p>
          
          <div style="display: flex; flex-wrap: wrap; align-items: flex-end; gap: 20px; background: rgba(46, 125, 50, 0.03); padding: 15px; border-radius: 6px; border: 1px solid rgba(46, 125, 50, 0.1);">
            <div style="flex: 1; min-width: 200px;">
              <label style="display: block; font-weight: 600; font-size: 13px; color: var(--primary-dark); margin-bottom: 6px;">
                📅 {{ t('labelStartDate') }}
              </label>
              <input type="date" v-model="exportStartDate" style="width: 100%; padding: 8px 12px; border: 1px solid var(--border); border-radius: 4px; outline: none; background: white;" />
            </div>
            
            <div style="flex: 1; min-width: 200px;">
              <label style="display: block; font-weight: 600; font-size: 13px; color: var(--primary-dark); margin-bottom: 6px;">
                📅 {{ t('labelEndDate') }}
              </label>
              <input type="date" v-model="exportEndDate" style="width: 100%; padding: 8px 12px; border: 1px solid var(--border); border-radius: 4px; outline: none; background: white;" />
            </div>
            
            <div style="display: flex; gap: 12px; margin-left: auto;">
              <button @click="exportRegister" class="btn-secondary" style="display: inline-flex; align-items: center; gap: 8px; padding: 10px 20px; font-weight: 600; background: white;" title="Export filtered register as JSON">
                📥 {{ t('btnExportJson') }}
              </button>
              <button @click="downloadTreatmentsPDF" class="btn-secondary" style="display: inline-flex; align-items: center; gap: 8px; padding: 10px 20px; font-weight: 600; border-color: rgba(46, 125, 50, 0.4); color: var(--primary-dark); background: white;" title="Download filtered register as PDF">
                📄 {{ t('btnExportPdf') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- TAB 3: PESTICIDES STOCK & PURCHASES -->
      <div v-if="activeTab === 'pesticides'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">{{ t('inventoryTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ t('inventorySubtitle') }}</p>
          </div>
          <div style="display: flex; gap: 12px; flex-wrap: wrap;">
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="startBarcodeScanner('purchase')" class="btn-accent" style="display: inline-flex; align-items: center; gap: 8px;">
              📷 {{ currentLang === 'it' ? 'Registra Acquisto con barcode' : 'Register Purchase with barcode' }}
            </button>
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="editingPurchaseId = ''; showPurchaseModal = true; purchaseModalError = ''; purchaseModalSuccess = ''; purchaseForm = { purchase_date: new Date().toISOString().split('T')[0], registration_number: null, purchased_quantity: 0, invoice_number: '', expiration_date: '' }; pesticideSearch = ''" style="background: rgba(255,255,255,0.14); color: white; border: 1px solid rgba(255,255,255,0.28); padding: 12px 22px; border-radius: 10px; font-size: 14.5px;">
              + {{ t('btnLogPurchase') }}
            </button>
          </div>
        </div>

        <!-- Sezione Superiore: Gestione Associazioni Barcode (Nascosta per operatori in sola lettura) -->
        <div v-if="currentUser && currentUser.role !== 'read_only'" style="display: grid; grid-template-columns: 1fr 1fr; gap: 30px; margin-bottom: 30px;">
          <!-- Box Sinistra: Associa Barcode -->
          <div class="glass-panel">
            <h2 style="color: var(--primary-dark); margin-bottom: 16px;">{{ t('mapBarcodeManually') }}</h2>
            <form @submit.prevent="submitBarcodeMapping">
              <div style="margin-bottom: 16px;">
                <label>{{ t('barcodeLabel') }}</label>
                <div style="display: flex; gap: 8px; align-items: center;">
                  <input v-model="barcodeMappingForm.barcode" type="text" placeholder="e.g. 8001234567890" style="margin: 0; flex: 1;" required />
                  <button type="button" @click="startBarcodeScanner('mapping')" class="btn-secondary" style="padding: 10px 14px; margin: 0; display: inline-flex; align-items: center; justify-content: center; gap: 6px;" title="Scan Barcode">
                    📷 {{ currentLang === 'it' ? 'Scansiona' : 'Scan' }}
                  </button>
                </div>
              </div>
              <div style="margin-bottom: 16px; position: relative;">
                <label>{{ t('searchProductPlaceholder') }}</label>
                <input v-model="pesticideSearch" @input="searchPesticides(pesticideSearch)" type="text" :placeholder="t('typeBrandPlaceholder')" style="margin: 0;" />
                
                <div v-if="pesticideSearchResults.length > 0" class="glass-panel" style="position: absolute; width: 100%; z-index: 10; max-height: 180px; overflow-y: auto; padding: 8px; background: white; margin-top: 4px;">
                  <div v-for="p in pesticideSearchResults" :key="p.registration_number" @click="selectPesticideForMapping(p)" style="padding: 8px; cursor: pointer; border-bottom: 1px solid var(--border); color: black;">
                    <strong>{{ p.commercial_name }}</strong> (Reg: {{ p.registration_number }})
                  </div>
                </div>
              </div>
              <p v-if="barcodeMappingForm.registration_number" style="font-size: 13px; color: var(--primary); margin-bottom: 16px; font-weight: 500;">
                {{ t('selectedLabel') }} Reg. {{ barcodeMappingForm.registration_number }}
              </p>
              <button type="submit" class="btn-primary" style="width: 100%;">
                {{ t('btnSaveAssociation') }}
              </button>
            </form>
          </div>

          <!-- Box Destra: Elenco Associazioni Esistenti -->
          <div class="glass-panel">
            <h2 style="color: var(--primary-dark); margin-bottom: 16px;">{{ currentLang === 'it' ? 'Associazioni Codici a Barre esistenti' : 'Existing Barcode Associations' }}</h2>
            <div style="max-height: 250px; overflow-y: auto; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white;">
              <table style="width: 100%; border-collapse: collapse; font-size: 13px; margin: 0;">
                <thead>
                  <tr style="background: var(--light); text-align: left;">
                    <th style="padding: 8px; border-bottom: 1px solid var(--border);">EAN-13</th>
                    <th style="padding: 8px; border-bottom: 1px solid var(--border);">{{ t('colProduct') }}</th>
                    <th v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" style="padding: 8px; border-bottom: 1px solid var(--border); text-align: center; width: 60px;">{{ t('colActions') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="m in barcodeMappings" :key="m.barcode" style="border-bottom: 1px solid var(--border);">
                    <td style="padding: 8px; font-family: monospace; font-weight: 600;">{{ m.barcode }}</td>
                    <td style="padding: 8px;"><strong>{{ m.commercial_name }}</strong> <span style="color: var(--text-light); font-size: 11px;">(Reg. {{ m.registration_number }})</span></td>
                    <td v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" style="padding: 8px; text-align: center;">
                      <button type="button" @click="deleteBarcodeMapping(m)" style="background: none; border: none; color: var(--danger); cursor: pointer; font-size: 14px; padding: 2px 6px;" title="Elimina associazione">
                        🗑️
                      </button>
                    </td>
                  </tr>
                  <tr v-if="barcodeMappings.length === 0">
                    <td colspan="3" style="padding: 16px; text-align: center; color: var(--text-light); font-style: italic;">
                      {{ currentLang === 'it' ? 'Nessun codice a barre associato' : 'No barcodes mapped yet' }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Sezione Scorte in Magazzino e Gestione Stato -->
        <div class="glass-panel">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; flex-wrap: wrap; gap: 12px;">
            <h2 style="color: var(--primary-dark); margin: 0;">{{ t('recentPurchases') }}</h2>
            <label style="display: inline-flex; align-items: center; gap: 6px; font-size: 14px; font-weight: 500; cursor: pointer; color: var(--text-dark);">
              <input type="checkbox" v-model="showRemovedPurchases" style="width: auto; margin: 0; cursor: pointer;" />
              {{ currentLang === 'it' ? 'Mostra anche usciti dal magazzino' : 'Show also discharged products' }}
            </label>
          </div>
          <div class="table-responsive" v-if="filteredPurchases.length > 0">
            <table>
            <thead>
              <tr>
                <th>{{ t('colDate') }}</th>
                <th>{{ t('colProduct') }}</th>
                <th>{{ t('colTotalQty') }}</th>
                <th>{{ t('colInvoiceNum') }}</th>
                <th>{{ t('colExpiration') }}</th>
                <th>{{ t('colStatus') }}</th>
                <th v-if="currentUser && currentUser.role !== 'read_only'" style="text-align: right;">{{ t('colActions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in filteredPurchases" :key="p.id" :style="getRowStyleForPurchase(p)">
                <td>{{ p.purchase_date }}</td>
                <td>
                  <strong>{{ pesticides.find(pest => pest.registration_number === p.registration_number)?.commercial_name || 'Pesticide ' + p.registration_number }}</strong>
                  <div style="font-size: 11px; color: var(--text-light); margin-top: 4px;">
                    Reg. {{ p.registration_number }} - {{ pesticides.find(pest => pest.registration_number === p.registration_number)?.active_substances }}
                  </div>
                </td>
                <td>{{ p.purchased_quantity }} kg-l</td>
                <td>{{ p.invoice_number }}</td>
                <td>
                  <span v-if="p.status === 'in_stock' && (pesticides.find(pest => pest.registration_number === p.registration_number)?.revocation_date && new Date(pesticides.find(pest => pest.registration_number === p.registration_number).revocation_date) < new Date())" class="badge badge-danger" style="font-size: 11px; padding: 4px 8px; border-radius: 4px; font-weight: bold; background-color: #fce8e6; border: 1px solid #fad2cf; color: #c5221f; display: inline-flex; align-items: center; gap: 4px;">
                    ⚠️ {{ currentLang === 'it' ? 'REVOCATO' : 'REVOKED' }}
                  </span>
                  <span v-else-if="p.expiration_date" style="font-weight: 600;">
                    {{ p.expiration_date }}
                    <span v-if="p.status === 'in_stock' && getExpirationStatus(p.expiration_date) === 'expired'" style="color: var(--danger); font-size: 11px; margin-left: 4px;">⚠️ {{ t('statusExpired') }}</span>
                    <span v-else-if="p.status === 'in_stock' && getExpirationStatus(p.expiration_date) === 'warning'" style="color: var(--warning); font-size: 11px; margin-left: 4px;">⚠️ {{ t('statusExpiringSoon') }}</span>
                  </span>
                  <span v-else>-</span>
                </td>
                <td>
                  <select 
                    v-model="p.status" 
                    @change="updatePurchaseStatus(p, p.status)"
                    :disabled="currentUser && currentUser.role === 'read_only'"
                    style="padding: 6px 12px; font-size: 12px; border-radius: var(--radius-sm); font-weight: 600; width: auto; margin: 0; border: 1px solid var(--border); cursor: pointer;"
                    :style="getStatusInlineStyle(p.status)"
                  >
                    <option value="in_stock">🟢 {{ t('statusInStock') }}</option>
                    <option value="removed">⚪ {{ t('statusRemoved') }}</option>
                    <option value="disposed">🔵 {{ t('statusDisposed') }}</option>
                  </select>
                  <div v-if="p.status === 'removed' && p.discharge_date" style="font-size: 11px; color: var(--text-light); margin-top: 4px; font-weight: 500;">
                    📅 {{ currentLang === 'it' ? 'Uscito il:' : 'Discharged:' }} {{ p.discharge_date }}
                  </div>
                </td>
                <td v-if="currentUser && currentUser.role !== 'read_only'" style="text-align: right;">
                  <div style="display: flex; gap: 8px; justify-content: flex-end; align-items: center;">
                    <button v-if="p.status === 'disposed'" @click="registerDisposalForPurchase(p)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px; display: inline-flex; align-items: center; justify-content: center;" :title="t('btnDisposeStockTooltip')">♻️</button>
                    <button @click="editPurchase(p)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnEdit')">✏️</button>
                    <button @click="deletePurchase(p.id)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnDelete')">🗑️</button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          </div>
          <p v-else style="text-align: center; padding: 20px; color: var(--text-light)">
            {{ currentLang === 'it' ? 'Nessun acquisto da visualizzare.' : 'No purchases to display.' }}
          </p>
        </div>
      </div>

      <!-- TAB 3.5: WASTE DISPOSALS REGISTER -->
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
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="addWasteDisposal" class="btn-primary" style="margin: 0;">
              + {{ currentLang === 'it' ? 'Registra Smaltimento' : 'Log Waste Disposal' }}
            </button>
          </div>
        </div>

        <!-- Search Bar -->
        <div class="glass-panel" style="margin-bottom: 30px; padding: 20px;">
          <div style="display: flex; gap: 16px; flex-wrap: wrap; align-items: center;">
            <div style="flex: 1; min-width: 250px; position: relative;">
              <span style="position: absolute; left: 12px; top: 50%; transform: translateY(-50%); color: var(--text-light)">🔍</span>
              <input 
                v-model="wasteDisposalSearch" 
                type="text" 
                :placeholder="currentLang === 'it' ? 'Cerca per codice CER, descrizione, FIR...' : 'Search by EWC code, description, FIR...'" 
                style="width: 100%; padding: 10px 12px 10px 36px; border: 1px solid var(--border); border-radius: var(--radius-sm); outline: none; font-size: 14px;"
              />
            </div>
          </div>
        </div>

        <!-- Waste Disposals List -->
        <div class="glass-panel">
          <div class="table-responsive" v-if="filteredWasteDisposals.length > 0">
            <table v-if="filteredWasteDisposals.length > 0" class="data-table">
            <thead>
              <tr>
                <th>📅 {{ currentLang === 'it' ? 'Data Smaltimento' : 'Disposal Date' }}</th>
                <th>🏷️ {{ currentLang === 'it' ? 'Codice CER' : 'EWC Code' }}</th>
                <th>📝 {{ currentLang === 'it' ? 'Descrizione Rifiuto' : 'Waste Description' }}</th>
                <th>⚖️ {{ currentLang === 'it' ? 'Quantità' : 'Quantity' }}</th>
                <th>📄 {{ currentLang === 'it' ? 'Numero FIR' : 'FIR Number' }}</th>
                <th>🚚 {{ currentLang === 'it' ? 'Trasportatore' : 'Carrier' }}</th>
                <th>🏢 {{ currentLang === 'it' ? 'Destinatario' : 'Disposal Site' }}</th>
                <th>Notes</th>
                <th v-if="currentUser && currentUser.role !== 'read_only'" style="text-align: right;">{{ t('colActions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="wd in filteredWasteDisposals" :key="wd.id">
                <td style="font-weight: 600;">{{ wd.disposal_date }}</td>
                <td>
                  <span class="badge" style="background: rgba(46,125,50,0.1); color: var(--primary-dark); font-weight: bold;">
                    {{ wd.cer_code }}
                  </span>
                </td>
                <td>{{ wd.waste_description }}</td>
                <td>{{ wd.quantity }} {{ wd.unit_of_measure }}</td>
                <td style="font-family: monospace; font-weight: bold;">{{ wd.fir_number }}</td>
                <td>{{ wd.carrier_name }}</td>
                <td>{{ wd.disposal_site }}</td>
                <td style="font-size: 12px; max-width: 150px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;" :title="wd.notes">
                  {{ wd.notes || '-' }}
                </td>
                <td v-if="currentUser && currentUser.role !== 'read_only'" style="text-align: right;">
                  <div style="display: flex; gap: 8px; justify-content: flex-end;">
                    <button @click="editWasteDisposal(wd)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnEdit')">✏️</button>
                    <button @click="deleteWasteDisposal(wd.id)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="t('btnDelete')">🗑️</button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
          </div>
          <p v-else style="text-align: center; padding: 40px; color: var(--text-light)">
            {{ currentLang === 'it' ? 'Nessuno smaltimento registrato.' : 'No waste disposals recorded yet.' }}
          </p>
        </div>
      </div>

      <!-- TAB 4.1: MASTER DATA - PLOTS -->
      <div v-if="activeTab === 'masterdata_plots'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">🗺️ {{ t('plotsLabel') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Gestione terreni, particelle catastali, colture e mappe' : 'Manage plots, cadastral parcels, crops and maps' }} ({{ plots.length }})</p>
          </div>
          <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="openAddPlotModal" class="btn-accent">+ {{ t('btnAdd') }}</button>
        </div>
        
        <!-- Search Bar -->
        <div style="margin-bottom: 20px; display: flex; align-items: center; gap: 8px;">
          <div style="position: relative; flex: 1; max-width: 400px;">
            <span style="position: absolute; left: 10px; top: 50%; transform: translateY(-50%); color: var(--text-light); font-size: 14px;">🔍</span>
            <input 
              v-model="plotSearch" 
              type="text" 
              :placeholder="t('searchPlotPlaceholder')" 
              style="width: 100%; padding: 10px 12px 10px 32px; border: 1px solid var(--border); border-radius: var(--radius-sm); font-size: 14px; box-sizing: border-box; background: white;"
            />
            <button 
              v-if="plotSearch" 
              type="button" 
              @click="plotSearch = ''" 
              style="position: absolute; right: 10px; top: 50%; transform: translateY(-50%); background: none; border: none; cursor: pointer; color: var(--text-light); font-size: 12px; padding: 4px;"
            >
              ❌
            </button>
          </div>
        </div>
        
        <div class="glass-panel">
          <div v-if="filteredPlots.length > 0" style="display: flex; flex-direction: column; gap: 20px;">
            <div v-for="p in filteredPlots" :key="p.id" style="padding: 16px; border: 1px solid var(--border); border-radius: var(--radius-sm); background: white; display: flex; justify-content: space-between; align-items: flex-start; box-shadow: var(--shadow-sm); transition: var(--transition);">
              <div style="flex: 1; min-width: 0; margin-right: 12px;">
                <strong style="font-size: 16px; color: var(--primary-dark);">{{ p.name }}</strong> ({{ p.area_hectares }} ha)
                <div style="font-size: 13px; color: var(--text-light); margin-top: 6px;">
                  {{ t('cadastreLabel') }} {{ t('sheetLabel') }} {{ p.cadastral_sheet }}, {{ t('parcelLabel') }} {{ p.cadastral_parcel }}
                </div>
                <div v-if="p.gsaa_code" style="font-size: 12px; color: var(--primary); margin-top: 4px; font-weight: 500;">
                  {{ t('gsaaLabel') }} {{ p.gsaa_code }}
                </div>

                <!-- Badges agronomici -->
                <div style="display: flex; flex-wrap: wrap; gap: 6px; margin-top: 8px;">
                  <span v-if="p.soil_type" class="badge" style="font-size: 11px; background-color: #f1f3f4; color: #5f6368; border: 1px solid #dadce0; padding: 2px 6px; border-radius: 4px;">🪨 {{ p.soil_type }}</span>
                  <span v-if="p.irrigation_type" class="badge" style="font-size: 11px; background-color: #e8f0fe; color: #1a73e8; border: 1px solid #d2e3fc; padding: 2px 6px; border-radius: 4px;">💧 {{ p.irrigation_type }}</span>
                  <span v-if="p.cultivation_regime" class="badge" style="font-size: 11px; background-color: #e6f4ea; color: #137333; border: 1px solid #ceead6; padding: 2px 6px; border-radius: 4px;">🌱 {{ p.cultivation_regime }}</span>
                  <span v-if="p.is_nitrate_vulnerable" class="badge" style="font-size: 11px; background-color: #fce8e6; color: #c5221f; border: 1px solid #fad2cf; padding: 2px 6px; border-radius: 4px;">⚠️ ZVN</span>
                  <span v-if="p.possession_type" class="badge" :style="getPossessionBadgeStyle(p)">📋 {{ getPossessionLabel(p) }}</span>
                </div>

                <div v-if="p.wkt_geom" style="margin-top: 10px; display: flex; align-items: center; gap: 12px; flex-wrap: wrap;">
                  <button @click="viewPlotMap(p)" style="background: none; border: none; cursor: pointer; padding: 0; font-size: 12px; color: var(--primary); font-weight: 600; display: inline-flex; align-items: center; gap: 4px;">
                    🗺️ {{ currentLang === 'it' ? 'Mostra Confini Mappa' : 'Show Map Boundaries' }}
                  </button>
                  <a :href="getGoogleMapsLinkForWKT(p.wkt_geom)" target="_blank" style="text-decoration: none; font-size: 12px; color: var(--text-light); display: inline-flex; align-items: center; gap: 4px;">
                    ↗️ Google Maps
                  </a>
                </div>

                <!-- Sezione Coltivazioni / Sotto-lotti -->
                <div style="margin-top: 14px; padding-top: 12px; border-top: 1px solid var(--border);">
                  <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
                    <span style="font-size: 13px; font-weight: 700; color: var(--primary-dark);">🌱 {{ t('tabCrops') }}</span>
                    <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="openAddCropModal(p)" style="background: none; border: none; color: var(--primary); font-size: 11px; font-weight: 700; cursor: pointer; padding: 0;">
                      + {{ t('btnAdd') }}
                    </button>
                  </div>
                  
                  <div style="display: flex; justify-content: space-between; align-items: center; font-size: 11px; color: var(--text-light); margin-bottom: 8px; background-color: var(--bg-input); padding: 6px 10px; border-radius: 4px;">
                    <span>{{ t('plotsFreeArea') }}:</span>
                    <strong style="color: var(--primary-dark);">{{ getPlotFreeArea(p).toFixed(4) }} / {{ p.area_hectares.toFixed(4) }} ha</strong>
                  </div>

                  <div v-if="getPlotCrops(p.id).length > 0" style="display: flex; flex-direction: column; gap: 6px; max-height: 180px; overflow-y: auto; padding-right: 4px;">
                    <div v-for="c in getPlotCrops(p.id)" :key="c.id" style="font-size: 12px; padding: 8px; border: 1px solid var(--border); border-radius: 4px; background-color: #fafafa; display: flex; justify-content: space-between; align-items: center;">
                      <div style="flex: 1; min-width: 0; padding-right: 8px;">
                        <div style="display: flex; align-items: center; gap: 6px; flex-wrap: wrap;">
                          <strong style="color: var(--text-dark); text-overflow: ellipsis; overflow: hidden; white-space: nowrap;">{{ c.crop_name }}</strong>
                          <span class="badge" :style="{ fontSize: '9px', padding: '2px 4px', backgroundColor: c.status === 'active' ? '#e6f4ea' : '#f1f3f4', color: c.status === 'active' ? '#137333' : '#5f6368', border: c.status === 'active' ? '1px solid #ceead6' : '1px solid #dadce0', borderRadius: '4px' }">
                            {{ c.status === 'active' ? t('statusActive') : t('statusHarvested') }}
                          </span>
                        </div>
                        <div style="font-size: 10px; color: var(--text-light); margin-top: 2px;">
                          <span>{{ c.area_hectares.toFixed(4) }} ha</span>
                          <span style="margin: 0 4px;">•</span>
                          <span>📅 {{ c.sowing_date }}</span>
                          <span v-if="c.harvest_date"> - {{ c.harvest_date }}</span>
                        </div>
                      </div>
                      <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" style="display: flex; gap: 4px;">
                        <button @click="editCrop(c, p)" style="background: none; border: none; cursor: pointer; font-size: 12px; padding: 2px;" title="Edit">✏️</button>
                        <button @click="deleteCrop(c.id)" style="background: none; border: none; cursor: pointer; font-size: 12px; padding: 2px;" title="Delete">🗑️</button>
                      </div>
                    </div>
                  </div>
                  <div v-else style="font-size: 12px; color: var(--text-light); text-align: center; padding: 8px 0;">
                    {{ currentLang === 'it' ? 'Nessuna coltura registrata.' : 'No crops recorded.' }}
                  </div>
                </div>
              </div>
              <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" style="display: flex; gap: 10px;">
                <button @click="editPlot(p)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="currentLang === 'it' ? 'Modifica' : 'Edit'">✏️</button>
                <button @click="deletePlot(p.id)" style="background: none; border: none; cursor: pointer; font-size: 16px; padding: 4px;" :title="currentLang === 'it' ? 'Elimina' : 'Delete'">🗑️</button>
              </div>
            </div>
          </div>
          <p v-else style="text-align: center; padding: 30px; color: var(--text-light); font-size: 15px;">
            {{ plots.length > 0 ? (currentLang === 'it' ? 'Nessun lotto di terreno corrisponde alla ricerca.' : 'No land plots match your search.') : (currentLang === 'it' ? 'Nessun lotto di terreno registrato.' : 'No land plots recorded.') }}
          </p>
        </div>
      </div>

      <!-- TAB 4.2: MASTER DATA - OPERATORS -->
      <div v-if="activeTab === 'masterdata_operators'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">👥 {{ t('operatorsLabel') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Operatori abilitati, patentini fitosanitari e scadenze' : 'Licensed operators, certificates and expiration dates' }} ({{ operators.length }})</p>
          </div>
          <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="openAddOperatorModal" class="btn-accent">+ {{ t('btnAdd') }}</button>
        </div>

        <!-- Search Bar -->
        <div style="margin-bottom: 20px; display: flex; align-items: center; gap: 8px;">
          <div style="position: relative; flex: 1; max-width: 400px;">
            <span style="position: absolute; left: 10px; top: 50%; transform: translateY(-50%); color: var(--text-light); font-size: 14px;">🔍</span>
            <input 
              v-model="operatorSearch" 
              type="text" 
              :placeholder="t('searchOperatorPlaceholder')" 
              style="width: 100%; padding: 10px 12px 10px 32px; border: 1px solid var(--border); border-radius: var(--radius-sm); font-size: 14px; box-sizing: border-box; background: white;"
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
          <div v-if="filteredOperators.length > 0" style="display: grid; grid-template-columns: repeat(auto-fill, minmax(360px, 1fr)); gap: 20px;">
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

      <!-- TAB 4.3: MASTER DATA - SPRAYERS -->
      <div v-if="activeTab === 'masterdata_sprayers'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">⚙️ {{ t('sprayersLabel') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Atomizzatori, barre irroratrici e tarature periodiche' : 'Sprayers, boom equipment and calibration certificates' }} ({{ sprayers.length }})</p>
          </div>
          <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="openAddSprayerModal" class="btn-accent">+ {{ t('btnAdd') }}</button>
        </div>

        <div class="glass-panel">
          <div v-if="sprayers.length > 0" style="display: grid; grid-template-columns: repeat(auto-fill, minmax(350px, 1fr)); gap: 20px;">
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

      <!-- TAB 4.3b: MASTER DATA - TRACTORS -->
      <div v-if="activeTab === 'masterdata_tractors'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">🚜 {{ t('tractorsLabel') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Parco macchine agricole, revisioni, assicurazioni e ore lavoro' : 'Farm fleet, inspections, insurance and working hours' }} ({{ tractors.length }})</p>
          </div>
          <div style="display: flex; gap: 12px; align-items: center; flex-wrap: wrap;">
            <input v-model="tractorSearch" type="text" :placeholder="currentLang === 'it' ? 'Cerca trattore...' : 'Search tractor...'" style="margin: 0; padding: 9px 12px; width: 220px; border: 1px solid rgba(255,255,255,0.28); border-radius: 8px;" />
            <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="openAddTractorModal" class="btn-accent">+ {{ t('btnAdd') }}</button>
          </div>
        </div>

        <div class="glass-panel">
          <div v-if="filteredTractors.length > 0" style="display: grid; grid-template-columns: repeat(auto-fill, minmax(360px, 1fr)); gap: 20px;">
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

      <!-- TAB 4.4: MASTER DATA - CATALOG -->
      <div v-if="activeTab === 'masterdata_catalog'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">🧪 {{ t('catalogTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ t('catalogTotal', { total: totalPesticidesCount }) }} - {{ t('catalogShowing', { count: limitedCatalog.length }) }}
            </p>
          </div>
        </div>
        <div class="glass-panel">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 12px;">
            <div style="display: flex; gap: 12px; flex-wrap: wrap; width: 100%;">
              <input v-model="catalogSearch" type="text" :placeholder="t('catalogSearchPlaceholder')" style="flex: 2; min-width: 200px; margin: 0; padding: 10px 14px;" />
              
              <!-- Filtro Stato -->
              <select v-model="catalogStatusFilter" style="flex: 1; min-width: 130px; padding: 10px 14px; border: 1px solid var(--border); border-radius: var(--radius-sm); background-color: var(--bg-input); font-size: 14px; font-weight: 500; height: 100%;">
                <option value="all">🟢 {{ currentLang === 'it' ? 'Tutti gli stati' : 'All statuses' }}</option>
                <option value="active">🟢 {{ currentLang === 'it' ? 'Attivi' : 'Active' }}</option>
                <option value="revoked">🔴 {{ currentLang === 'it' ? 'Revocati' : 'Revoked' }}</option>
              </select>
              
              <!-- Filtro Pericolo -->
              <select v-model="catalogHazardFilter" style="flex: 1; min-width: 160px; padding: 10px 14px; border: 1px solid var(--border); border-radius: var(--radius-sm); background-color: var(--bg-input); font-size: 14px; font-weight: 500; height: 100%;">
                <option value="all">⚠️ {{ currentLang === 'it' ? 'Tutti i pericoli' : 'All hazards' }}</option>
                <option v-for="h in availableHazards" :key="h" :value="h">⚠️ {{ h }}</option>
              </select>
            </div>
          </div>
  
          <div class="table-responsive" style="max-height: 500px;">
            <table v-if="limitedCatalog.length > 0" style="font-size: 14px;">
              <thead>
                <tr>
                  <th @click="toggleCatalogSort('reg_num')" style="cursor: pointer; user-select: none; transition: background 0.2s;">
                    {{ t('colRegNum') }}
                    <span v-if="catalogSortField === 'reg_num'" style="margin-left: 4px;">{{ catalogSortOrder === 'asc' ? '▲' : '▼' }}</span>
                  </th>
                  <th @click="toggleCatalogSort('name')" style="cursor: pointer; user-select: none; transition: background 0.2s;">
                    {{ t('colProduct') }}
                    <span v-if="catalogSortField === 'name'" style="margin-left: 4px;">{{ catalogSortOrder === 'asc' ? '▲' : '▼' }}</span>
                  </th>
                  <th>{{ t('colActiveSubstances') }}</th>
                  <th>{{ t('colSafetyInterval') }}</th>
                  <th>{{ t('colHazard') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="p in limitedCatalog" :key="p.registration_number" :style="{ opacity: p.revocation_date ? 0.65 : 1 }">
                  <td><strong>{{ p.registration_number }}</strong></td>
                  <td>
                    <strong>{{ p.commercial_name }}</strong>
                    <span v-if="p.revocation_date" class="badge badge-danger" style="margin-left: 8px; font-size: 11px;">
                      REVOKED ({{ p.revocation_date }})
                    </span>
                  </td>
                  <td>{{ p.active_substances }}</td>
                  <td>{{ p.safety_interval_days }} {{ currentLang === 'it' ? 'giorni' : 'days' }}</td>
                  <td>
                    <span v-if="p.hazard_classification" class="badge" :class="p.hazard_classification.toLowerCase().includes('danger') ? 'badge-danger' : 'badge-warning'">
                      {{ p.hazard_classification }}
                    </span>
                    <span v-else>-</span>
                  </td>
                </tr>
              </tbody>
            </table>
            <p v-else style="text-align: center; padding: 20px; color: var(--text-light)">{{ currentLang === 'it' ? 'Nessun fitofarmaco corrispondente' : 'No matching pesticides found' }}</p>
          </div>
        </div>
      </div>

      <!-- TAB 4.5: MASTER DATA - EPPO -->
      <div v-if="activeTab === 'masterdata_eppo'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">🌱 {{ t('eppoCatalogTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">
              {{ t('catalogTotal', { total: masterdataEppoResults.length }) }} {{ currentLang === 'it' ? 'codici EPPO trovati' : 'EPPO codes found' }}
            </p>
          </div>
        </div>
        <div class="glass-panel">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 12px;">
            <div style="display: flex; gap: 10px; width: 100%; flex-wrap: wrap;">
              <select v-model="masterdataEppoType" style="flex: 1; min-width: 160px; margin: 0; padding: 10px 14px; border: 1px solid var(--border); border-radius: var(--radius-sm); background-color: var(--bg-input); font-size: 14px;">
                <option value="">{{ currentLang === 'it' ? 'Tutte le tipologie' : 'All types' }}</option>
                <option value="crop">{{ currentLang === 'it' ? 'Colture (🌱)' : 'Crops (🌱)' }}</option>
                <option value="pest">{{ currentLang === 'it' ? 'Avversità (🦠/🐛/🍄)' : 'Pests (🦠/🐛/🍄)' }}</option>
              </select>
              <input v-model="masterdataEppoSearch" type="text" :placeholder="t('eppoSearchPlaceholder')" style="flex: 2; min-width: 200px; margin: 0; padding: 10px 14px;" />
            </div>
          </div>
  
          <div class="table-responsive" style="max-height: 450px;">
            <table v-if="masterdataEppoResults.length > 0" style="font-size: 14px;">
              <thead>
                <tr>
                  <th>{{ t('colEppoCode') }}</th>
                  <th>{{ t('colScientificName') }}</th>
                  <th>{{ t('colItalianName') }}</th>
                  <th>{{ t('colEnglishName') }}</th>
                  <th>{{ t('colEppoType') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="ec in masterdataEppoResults" :key="ec.code">
                  <td><strong style="font-family: monospace;">{{ ec.code }}</strong></td>
                  <td><em>{{ ec.scientific_name }}</em></td>
                  <td>{{ ec.italian_name || '-' }}</td>
                  <td>{{ ec.english_name || '-' }}</td>
                  <td>{{ formatEppoType(ec.eppo_type) }}</td>
                </tr>
              </tbody>
            </table>
            <p v-else style="text-align: center; padding: 20px; color: var(--text-light)">{{ currentLang === 'it' ? 'Nessun codice EPPO corrispondente' : 'No matching EPPO codes found' }}</p>
          </div>
        </div>
      </div>


      <!-- TAB: FASCICOLO SIAN -->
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


      <!-- TAB 5: DATA IMPORT -->
      <div v-if="activeTab === 'settings' && currentUser && currentUser.role === 'admin'" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">{{ t('settingsTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ currentLang === 'it' ? 'Sincronizzazione Open Data ministeriali, codici EPPO ed email' : 'Ministry Open Data sync, EPPO codes and email configuration' }}</p>
          </div>
        </div>
        

        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 30px;">
          <!-- Dataset loader (Sinistra) -->
          <div class="glass-panel" style="display: flex; flex-direction: column; gap: 20px;">
            <div v-if="currentUser && currentUser.role === 'admin'">
              <h2 style="color: var(--primary-dark); margin-bottom: 8px;">{{ t('openDataImporterLabel') }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin-bottom: 12px;">
                {{ t('importerDesc') }}
              </p>
              <button @click="triggerPesticidesImport" class="btn-primary" style="width: 100%;">
                🔄 {{ t('btnImportOpenData') }}
              </button>
            </div>
            
            <div v-if="currentUser && currentUser.role === 'admin'" style="border-top: 1px solid var(--border); padding-top: 16px;">
              <h3 style="color: var(--primary-dark); margin-bottom: 8px; font-size: 15px;">{{ t('importerInstructionsTitle') }}</h3>
              <p style="color: var(--text-light); font-size: 13px; margin-bottom: 12px; line-height: 1.4;">
                {{ t('importerInstructionsDesc') }}
              </p>
              <ul style="font-size: 13px; color: var(--text-light); padding-left: 20px; margin-bottom: 16px; line-height: 1.5;">
                <li style="margin-bottom: 6px;">
                  <span v-html="t('importerStep1', { link: '<a href=\'https://www.dati.salute.gov.it/dataset/fitosanitari.jsp\' target=\'_blank\' style=\'color: var(--primary); text-decoration: underline;\'>dati.salute.gov.it</a>' })"></span>
                </li>
                <li style="margin-bottom: 6px;">{{ t('importerStep2') }}</li>
                <li style="margin-bottom: 6px;">{{ t('importerStep3') }}</li>
              </ul>
              
              <!-- File Upload Form -->
              <div style="display: flex; flex-direction: column; gap: 8px;">
                <label class="btn-secondary" style="display: inline-flex; align-items: center; justify-content: center; gap: 8px; cursor: pointer; padding: 10px; text-align: center; margin: 0;">
                  📁 {{ t('btnUploadCSV') }}
                  <input type="file" accept=".csv" @change="handleCSVUpload" style="display: none;" />
                </label>
              </div>
            </div>
            
            <div style="margin-top: auto; border-top: 1px solid var(--border); padding-top: 16px; display: flex; flex-direction: column; gap: 8px;">
              <p style="font-size: 20px; font-weight: 700; color: var(--primary); margin: 0;">{{ t('registeredProductsCount', { count: totalPesticidesCount }) }}</p>
              <div v-if="lastImportDate" style="font-size: 12px; color: var(--text-light); line-height: 1.4; border-top: 1px dashed var(--border); padding-top: 8px; margin-top: 4px;">
                <div><strong>{{ t('lastImportDateLabel') }}</strong> {{ lastImportDate }}</div>
                <div style="word-break: break-all; margin-top: 2px;"><strong>{{ t('lastImportFileLabel') }}</strong> {{ lastImportFilename }}</div>
              </div>
            </div>
          </div>

          <!-- EPPO XML Importer (Centro) -->
          <div class="glass-panel" style="display: flex; flex-direction: column; gap: 20px;">
            <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')">
              <h2 style="color: var(--primary-dark); margin-bottom: 8px;">{{ t('eppoImporterTitle') }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin-bottom: 12px; line-height: 1.4;">
                {{ t('eppoImporterDesc') }}
              </p>
              
              
              <div style="border-top: 1px solid var(--border); padding-top: 16px; margin-bottom: 16px;">
                <h3 style="color: var(--primary-dark); margin-bottom: 8px; font-size: 15px;">{{ t('eppoImporterInstructionsTitle') }}</h3>
                <p style="color: var(--text-light); font-size: 13px; margin-bottom: 12px; line-height: 1.4;">
                  {{ t('eppoImporterInstructionsDesc') }}
                </p>
                <ul style="font-size: 13px; color: var(--text-light); padding-left: 20px; margin-bottom: 16px; line-height: 1.5;">
                  <li style="margin-bottom: 6px;">
                    <span v-html="t('eppoStep1', { link: '<a href=\'https://data.eppo.int/\' target=\'_blank\' style=\'color: var(--primary); text-decoration: underline;\'>data.eppo.int</a>' })"></span>
                  </li>
                  <li style="margin-bottom: 6px;">{{ t('eppoStep2') }}</li>
                  <li style="margin-bottom: 6px;">{{ t('eppoStep3') }}</li>
                  <li style="margin-bottom: 6px;">{{ t('eppoStep4') }}</li>
                  <li style="margin-bottom: 6px;">{{ t('eppoStep5') }}</li>
                  <li style="margin-bottom: 6px;">{{ t('eppoStep6') }}</li>
                </ul>
              </div>

              <div>
                <!-- Pulsante per caricare file XML -->
                <label class="btn-secondary" :class="{ disabled: eppoImporting }" style="display: inline-flex; align-items: center; justify-content: center; gap: 8px; cursor: pointer; padding: 10px; text-align: center; margin: 0; width: 100%;">
                  📤 {{ t('btnUploadXmlEppo') }}
                  <input type="file" accept=".xml" :disabled="eppoImporting" @change="handleEppoXmlUpload" style="display: none;" />
                </label>
              </div>

              <!-- Loading / Feedback di avanzamento -->
              <div v-if="eppoImporting" style="margin-top: 15px; padding: 12px; background: rgba(46, 125, 50, 0.05); border: 1px solid rgba(46, 125, 50, 0.1); border-radius: 6px; font-size: 13px; color: var(--primary-dark); text-align: center;">
                <div class="spinner" style="margin-bottom: 6px;">⏳</div>
                {{ t('importingEppo') }}
              </div>
            </div>

            <div style="margin-top: auto; border-top: 1px solid var(--border); padding-top: 16px; display: flex; flex-direction: column; gap: 8px;">
              <p style="font-size: 20px; font-weight: 700; color: var(--primary); margin: 0;">
                {{ t('eppoCountLabel') }} {{ totalEPPOCount }}
              </p>
              <div v-if="lastEppoImportDate" style="font-size: 12px; color: var(--text-light); line-height: 1.4; border-top: 1px dashed var(--border); padding-top: 8px; margin-top: 4px;">
                <div><strong>{{ t('lastImportDateLabel') }}</strong> {{ lastEppoImportDate }}</div>
                <div style="word-break: break-all; margin-top: 2px;"><strong>{{ t('lastImportFileLabel') }}</strong> {{ lastEppoImportFilename }}</div>
              </div>
            </div>
          </div>

          <!-- Barcode CSV Importer (Destra) -->
          <div style="display: flex; flex-direction: column; gap: 30px;">
            <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="glass-panel" style="height: 100%; display: flex; flex-direction: column;">
              <h2 style="color: var(--primary-dark); margin-bottom: 8px;">{{ t('barcodeImporterTitle') }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin-bottom: 16px; line-height: 1.4;">
                {{ t('barcodeImporterDesc') }}
              </p>
              
              <div style="display: flex; flex-direction: column; gap: 12px; margin-top: auto;">
                <label class="btn-secondary" style="display: inline-flex; align-items: center; justify-content: center; gap: 8px; cursor: pointer; padding: 10px; text-align: center; margin: 0; background: rgba(46, 125, 50, 0.1); color: var(--primary-dark); border-color: rgba(46, 125, 50, 0.2);">
                  📁 {{ t('btnUploadBarcodeCSV') }}
                  <input type="file" accept=".csv" @change="handleBarcodeCSVUpload" style="display: none;" />
                </label>
                
                <a href="#" style="font-size: 13px; color: var(--primary); text-align: center; text-decoration: underline; cursor: pointer; font-weight: 500;" @click.prevent="downloadBarcodeExample">
                  📥 {{ t('btnDownloadExample') }}
                </a>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- TAB 6: ADMINISTRATION -->
      <div v-if="activeTab === 'admin' && currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="animated-fade-in">
        <div class="dashboard-hero">
          <div>
            <h1 style="margin-bottom: 6px; color: #FFFFFF; font-size: clamp(22px, 3vw, 30px); font-weight: 800;">{{ t('adminTitle') }}</h1>
            <p style="color: rgba(236, 253, 245, 0.85); font-size: 14.5px;">{{ t('adminSubtitle') }}</p>
          </div>
        </div>
        
        <div style="display: flex; flex-direction: column; gap: 30px;">
          <!-- Sezione 1: Profilo Azienda Attiva -->
          <div class="glass-panel">
            <div style="display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 20px; border-bottom: 1px solid var(--border); padding-bottom: 15px;">
              <div>
                <h2 style="color: var(--primary-dark); margin: 0;">🏢 {{ t('farmProfileLabel') }}</h2>
                <p style="color: var(--text-light); font-size: 14px; margin: 4px 0 0 0;">{{ t('adminSubtitle') }}</p>
              </div>
              <button v-if="activeFarm" @click="openEditFarmModal" class="btn-secondary" style="display: inline-flex; align-items: center; gap: 6px; padding: 8px 16px; border-color: rgba(46, 125, 50, 0.3); color: var(--primary-dark);">
                ✏️ {{ t('btnEditFarm') }}
              </button>
            </div>
            
            <div v-if="activeFarm" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 20px; font-size: 15px;">
              <div style="background: rgba(46, 125, 50, 0.05); padding: 12px; border-radius: 6px; border-left: 3px solid var(--primary);">
                <div style="font-weight: 600; color: var(--primary-dark); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('compNameLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.company_name }}</div>
              </div>
              <div style="background: rgba(0, 0, 0, 0.02); padding: 12px; border-radius: 6px;">
                <div style="font-weight: 600; color: var(--text-light); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('vatLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.vat_number }}</div>
              </div>
              <div style="background: rgba(0, 0, 0, 0.02); padding: 12px; border-radius: 6px;">
                <div style="font-weight: 600; color: var(--text-light); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('taxCodeLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.tax_code || '-' }}</div>
              </div>
              <div style="background: rgba(0, 0, 0, 0.02); padding: 12px; border-radius: 6px;">
                <div style="font-weight: 600; color: var(--text-light); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('ownerLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.owner_name }}</div>
              </div>
              <div style="background: rgba(0, 0, 0, 0.02); padding: 12px; border-radius: 6px;">
                <div style="font-weight: 600; color: var(--text-light); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('addressLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.address || '-' }}</div>
              </div>
              <div style="background: rgba(0, 0, 0, 0.02); padding: 12px; border-radius: 6px;">
                <div style="font-weight: 600; color: var(--text-light); font-size: 13px; text-transform: uppercase; margin-bottom: 4px;">{{ t('cityLabel') }}</div>
                <div style="font-weight: 500; color: var(--text);">{{ activeFarm.municipality }} ({{ activeFarm.province }}), {{ activeFarm.postal_code }}</div>
              </div>
            </div>
            <div v-else style="padding: 20px 0; text-align: center;">
              <p style="color: var(--text-light); margin-bottom: 15px;">{{ t('noActiveFarm') }}</p>
              <button @click="showFarmModal = true" class="btn-primary">+ {{ t('addNewFarm') }}</button>
            </div>
          </div>

          <!-- Sezione 2: Gestione Utenti e Permessi -->
          <div>
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;">
              <h2 style="color: var(--primary-dark); margin: 0;">👤 {{ t('usersTitle') }}</h2>
              <button @click="openAddUserModal" class="btn-primary">
                + {{ t('btnAddUser') }}
              </button>
            </div>

            <div class="glass-panel">
              <div style="overflow-x: auto;">
                <table>
                  <thead>
                    <tr>
                      <th>{{ t('colEmail') }}</th>
                      <th>{{ t('colPhone') }}</th>
                      <th>{{ t('colRole') }}</th>
                      <th>{{ currentLang === 'it' ? 'Stato Email' : 'Email Status' }}</th>
                      <th>{{ currentLang === 'it' ? 'Approvazione' : 'Approval' }}</th>
                      <th>{{ t('colFarms') }}</th>
                      <th>{{ t('colActions') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="u in users" :key="u.id">
                      <td><strong>{{ u.email }}</strong></td>
                      <td>{{ u.phone_number }}</td>
                      <td>
                        <span class="badge" :class="{
                          'badge-success': u.role === 'admin',
                          'badge-warning': u.role === 'owner',
                          'badge-info': u.role === 'operator',
                          'badge-secondary': u.role === 'read_only'
                        }">
                          {{ u.role }}
                        </span>
                      </td>
                      <td>
                        <span class="badge" :class="u.is_verified ? 'badge-success' : 'badge-danger'" style="display: inline-flex; align-items: center; gap: 4px;">
                          <span>{{ u.is_verified ? '✅' : '✉️' }}</span>
                          <span>{{ u.is_verified ? (currentLang === 'it' ? 'Verificato' : 'Verified') : (currentLang === 'it' ? 'Da verificare' : 'Unverified') }}</span>
                        </span>
                      </td>
                      <td>
                        <span class="badge" :class="u.is_approved ? 'badge-success' : 'badge-warning'" style="display: inline-flex; align-items: center; gap: 4px;">
                          <span>{{ u.is_approved ? '✅' : '⏳' }}</span>
                          <span>{{ u.is_approved ? (currentLang === 'it' ? 'Approvato' : 'Approved') : (currentLang === 'it' ? 'In attesa' : 'Pending') }}</span>
                        </span>
                      </td>
                      <td>
                        <div style="display: flex; flex-wrap: wrap; gap: 6px;">
                          <span v-for="fId in u.farm_ids" :key="fId" class="badge" style="background: rgba(46, 125, 50, 0.1); color: var(--primary-dark); display: inline-flex; align-items: center; gap: 6px; padding: 4px 8px; border-radius: 4px;">
                            {{ farms.find(farm => farm.id === fId)?.company_name || fId }}
                            <span @click.stop="removeUserFromFarm(u, fId)" style="cursor: pointer; font-weight: bold; color: var(--danger); font-size: 14px; margin-left: 4px;" :title="t('btnRemove')">×</span>
                          </span>
                          <span v-if="!u.farm_ids || u.farm_ids.length === 0" style="color: var(--text-light); font-size: 13px; font-style: italic;">-</span>
                        </div>
                      </td>
                      <td>
                        <div style="display: flex; gap: 8px;">
                          <button @click="editUser(u)" class="btn-secondary" style="padding: 6px 12px; font-size: 13px; cursor: pointer;">
                            ✏️ {{ t('btnEdit') }}
                          </button>
                          <button 
                            v-if="currentUser && currentUser.role === 'admin'"
                            @click="deleteUser(u)" 
                            class="btn-secondary" 
                            style="padding: 6px 12px; font-size: 13px; cursor: pointer; color: var(--danger); border-color: rgba(239, 83, 80, 0.3);"
                            :disabled="u.id === currentUser.id"
                            :title="u.id === currentUser.id ? (currentLang === 'it' ? 'Non puoi cancellare te stesso' : 'You cannot delete yourself') : ''"
                          >
                            🗑️ {{ t('btnDelete') }}
                          </button>
                        </div>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <!-- Sezione 2b: Configurazione Autoregistrazione (Solo Admin) -->
          <div v-if="currentUser && currentUser.role === 'admin'" class="glass-panel">
            <div style="border-bottom: 1px solid var(--border); padding-bottom: 15px; margin-bottom: 20px;">
              <h2 style="color: var(--primary-dark); margin: 0;">🛡️ {{ currentLang === 'it' ? 'Autoregistrazione Utenti' : 'User Self-Registration' }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin: 4px 0 0 0;">
                {{ currentLang === 'it' ? 'Consenti o disabilita la possibilità per i visitatori esterni di registrarsi autonomamente alla piattaforma.' : 'Allow or disable the ability for external visitors to register on the platform by themselves.' }}
              </p>
            </div>

            <!-- Feedback Banners -->
            <div v-if="selfRegSuccess" class="alert alert-success animated-fade-in" style="margin-bottom: 20px; padding: 12px; font-size: 14px; border-radius: 6px;">
              <span>✅ {{ selfRegSuccess }}</span>
            </div>
            <div v-if="selfRegError" class="alert alert-danger animated-fade-in" style="margin-bottom: 20px; padding: 12px; font-size: 14px; border-radius: 6px;">
              <span>⚠️ {{ selfRegError }}</span>
            </div>

            <div style="display: flex; flex-direction: column; gap: 16px;">
              <div style="display: flex; align-items: center; gap: 10px; margin-bottom: 10px;">
                <input type="checkbox" id="self-registration-enabled-checkbox" v-model="selfRegistrationEnabled" style="width: 18px; height: 18px; cursor: pointer;" />
                <label for="self-registration-enabled-checkbox" style="font-weight: 600; cursor: pointer; color: var(--primary-dark);">
                  {{ currentLang === 'it' ? 'Abilita autoregistrazione pubblica' : 'Enable public self-registration' }}
                </label>
              </div>

              <div style="display: flex; justify-content: flex-end; margin-top: 10px;">
                <button type="button" @click="saveSelfRegistration" class="btn-primary" :disabled="savingSelfRegistration" style="display: inline-flex; align-items: center; gap: 8px; cursor: pointer;">
                  <span v-if="savingSelfRegistration">⏳</span>
                  <span>{{ currentLang === 'it' ? 'Salva Configurazione' : 'Save Configuration' }}</span>
                </button>
              </div>
            </div>
          </div>

          <!-- Sezione 3: Configurazione Email & Opt-In (Solo Admin) -->
          <div v-if="currentUser && currentUser.role === 'admin'" class="glass-panel">
            <div style="border-bottom: 1px solid var(--border); padding-bottom: 15px; margin-bottom: 20px;">
              <h2 style="color: var(--primary-dark); margin: 0;">✉️ {{ currentLang === 'it' ? 'Servizio Email & Opt-In' : 'Email Service & Opt-In' }}</h2>
              <p style="color: var(--text-light); font-size: 14px; margin: 4px 0 0 0;">
                {{ currentLang === 'it' ? 'Configura il server SMTP per inviare email di verifica alle nuove utenze.' : 'Configure the SMTP server to send verification emails to new users.' }}
              </p>
            </div>

            <!-- Feedback Banners -->
            <div v-if="emailSettingsSuccess" class="alert alert-success animated-fade-in" style="margin-bottom: 20px; padding: 12px; font-size: 14px; border-radius: 6px;">
              <span>✅ {{ emailSettingsSuccess }}</span>
            </div>
            <div v-if="emailSettingsError" class="alert alert-danger animated-fade-in" style="margin-bottom: 20px; padding: 12px; font-size: 14px; border-radius: 6px;">
              <span>⚠️ {{ emailSettingsError }}</span>
            </div>

            <form @submit.prevent="saveEmailSettings" style="display: flex; flex-direction: column; gap: 16px;">
              <div style="display: flex; align-items: center; gap: 10px; margin-bottom: 10px;">
                <input type="checkbox" id="email-opt-in-enabled" v-model="emailSettings.enabled" style="width: 18px; height: 18px; cursor: pointer;" />
                <label for="email-opt-in-enabled" style="font-weight: 600; cursor: pointer; color: var(--primary-dark);">
                  {{ currentLang === 'it' ? 'Richiedi verifica email (opt-in) per i nuovi utenti' : 'Require email verification (opt-in) for new users' }}
                </label>
              </div>

              <!-- SMTP Fields (show only if enabled is checked) -->
              <div v-if="emailSettings.enabled" style="display: flex; flex-direction: column; gap: 16px; border-top: 1px dashed var(--border); padding-top: 16px;">
                <div style="display: grid; grid-template-columns: 2fr 1fr; gap: 16px;">
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">SMTP Host *</label>
                    <input v-model="emailSettings.smtp_host" type="text" placeholder="smtp.esempio.com" required style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  </div>
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">SMTP Port *</label>
                    <input v-model.number="emailSettings.smtp_port" type="number" placeholder="587" required style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  </div>
                </div>

                <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 16px;">
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">Username / Email</label>
                    <input v-model="emailSettings.smtp_user" type="text" placeholder="utente@esempio.com" style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  </div>
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">Password</label>
                    <input v-model="emailSettings.smtp_password" type="password" placeholder="••••••••" style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  </div>
                </div>

                <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 16px;">
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">{{ currentLang === 'it' ? 'Email Mittente *' : 'Sender Email *' }}</label>
                    <input v-model="emailSettings.smtp_from" type="email" placeholder="noreply@esempio.com" required style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  </div>
                  <div>
                    <label style="display: block; margin-bottom: 6px; font-weight: 500;">{{ currentLang === 'it' ? 'Sicurezza Connessione' : 'Connection Security' }}</label>
                    <select v-model="emailSettings.smtp_security" style="width: 100%; padding: 8px; border-radius: 4px; border: 1px solid var(--border); background: white; color: black;">
                      <option value="tls">STARTTLS (Port 587)</option>
                      <option value="ssl">SSL/TLS (Port 465)</option>
                      <option value="none">{{ currentLang === 'it' ? 'Nessuna (Plain)' : 'None (Plain)' }}</option>
                    </select>
                  </div>
                </div>

                <div>
                  <label style="display: block; margin-bottom: 6px; font-weight: 500;">
                    {{ currentLang === 'it' ? 'Indirizzo Base dell\'Applicazione *' : 'Application Base URL *' }}
                  </label>
                  <input v-model="emailSettings.app_url_base" type="url" placeholder="http://localhost:8080" required style="width: 100%; padding: 8px; border: 1px solid var(--border); border-radius: 4px;" />
                  <small style="color: var(--text-light); display: block; margin-top: 4px;">
                    {{ currentLang === 'it' ? 'Utilizzato per generare il link di opt-in (es. https://agrireg.miodominio.it)' : 'Used to generate the opt-in link (e.g., https://agrireg.mydomain.com)' }}
                  </small>
                </div>
              </div>

              <div style="display: flex; justify-content: flex-end; margin-top: 10px;">
                <button type="submit" class="btn-primary" :disabled="savingEmailSettings" style="display: inline-flex; align-items: center; gap: 8px; cursor: pointer;">
                  <span v-if="savingEmailSettings">⏳</span>
                  <span>{{ currentLang === 'it' ? 'Salva Configurazione' : 'Save Configuration' }}</span>
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </div>

    <!-- MODAL 1: ADD FARM -->
    <div v-if="showFarmModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 500px; padding: 30px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ t('modalFarmTitle') }}</h2>
        <form @submit.prevent="submitFarm">
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldCompName') }}</label>
            <input v-model="farmForm.company_name" type="text" required />
          </div>
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldVat') }}</label>
              <input v-model="farmForm.vat_number" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldTaxCode') }}</label>
              <input v-model="farmForm.tax_code" type="text" />
            </div>
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldOwner') }}</label>
            <input v-model="farmForm.owner_name" type="text" required />
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldAddress') }}</label>
            <input v-model="farmForm.address" type="text" />
          </div>
          <div style="display: grid; grid-template-columns: 2fr 1fr 1fr; gap: 12px; margin-bottom: 24px;">
            <div>
              <label>{{ t('fieldMunicipality') }}</label>
              <input v-model="farmForm.municipality" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldPostalCode') }}</label>
              <input v-model="farmForm.postal_code" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldProvince') }}</label>
              <input v-model="farmForm.province" type="text" maxlength="2" required />
            </div>
          </div>
          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <button type="button" @click="showFarmModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSaveProfile') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL: EDIT FARM -->
    <div v-if="showEditFarmModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 500px; padding: 30px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ t('modalEditFarmTitle') }}</h2>
        <form @submit.prevent="submitEditFarm">
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldCompName') }}</label>
            <input v-model="editFarmForm.company_name" type="text" required />
          </div>
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldVat') }}</label>
              <input v-model="editFarmForm.vat_number" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldTaxCode') }}</label>
              <input v-model="editFarmForm.tax_code" type="text" />
            </div>
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldOwner') }}</label>
            <input v-model="editFarmForm.owner_name" type="text" required />
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldAddress') }}</label>
            <input v-model="editFarmForm.address" type="text" />
          </div>
          <div style="display: grid; grid-template-columns: 2fr 1fr 1fr; gap: 12px; margin-bottom: 24px;">
            <div>
              <label>{{ t('fieldMunicipality') }}</label>
              <input v-model="editFarmForm.municipality" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldPostalCode') }}</label>
              <input v-model="editFarmForm.postal_code" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldProvince') }}</label>
              <input v-model="editFarmForm.province" type="text" maxlength="2" required />
            </div>
          </div>
          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <button type="button" @click="showEditFarmModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSaveProfile') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL 2: ADD OPERATOR -->
    <div v-if="showOperatorModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 550px; max-height: 90vh; overflow-y: auto;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ editingOperatorId ? t('modalOperatorEditTitle') : t('modalOperatorTitle') }}</h2>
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

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldLicenseNum') }} *</label>
              <input v-model="operatorForm.license_number" type="text" required />
            </div>
            <div>
              <label>{{ t('fieldLicenseExp') }} *</label>
              <input v-model="operatorForm.license_expiration_date" type="date" required />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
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

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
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
            <button type="button" @click="showOperatorModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSave') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL 3: ADD SPRAYER -->
    <div v-if="showSprayerModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 450px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ editingSprayerId ? t('modalSprayerEditTitle') : t('modalSprayerTitle') }}</h2>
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
            <button type="button" @click="showSprayerModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSave') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL: ADD/EDIT WASTE DISPOSAL -->
    <div v-if="showWasteDisposalModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 480px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">
          {{ editingWasteDisposalId ? (currentLang === 'it' ? 'Modifica Smaltimento Rifiuti' : 'Edit Waste Disposal') : (currentLang === 'it' ? 'Registra Smaltimento Rifiuti' : 'Log Waste Disposal') }}
        </h2>
        <form @submit.prevent="submitWasteDisposal">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Data Smaltimento *' : 'Disposal Date *' }}</label>
              <input v-model="wasteDisposalForm.disposal_date" type="date" required />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Codice CER *' : 'EWC Code *' }}</label>
              <input 
                v-model="wasteDisposalForm.cer_code" 
                type="text" 
                placeholder="es: 15 01 10*" 
                required 
                list="cer-suggestions"
              />
              <datalist id="cer-suggestions">
                <option value="15 01 10*">15 01 10* (Imballaggi fitosanitari / pericolosi)</option>
                <option value="13 02 08*">13 02 08* (Oli esausti da motori/ingranaggi)</option>
                <option value="15 02 02*">15 02 02* (Filtri olio, stracci contaminati)</option>
                <option value="16 06 01*">16 06 01* (Batterie al piombo)</option>
                <option value="15 01 02">15 01 02 (Imballaggi in plastica non contaminati)</option>
                <option value="02 01 08*">02 01 08* (Rifiuti agrochimici contenenti sostanze pericolose)</option>
              </datalist>
            </div>
          </div>

          <div style="margin-bottom: 12px;">
            <label>{{ currentLang === 'it' ? 'Descrizione Rifiuto *' : 'Waste Description *' }}</label>
            <input v-model="wasteDisposalForm.waste_description" type="text" placeholder="es: Imballaggi vuoti in plastica bonificati" required />
          </div>

          <div style="display: grid; grid-template-columns: 2fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Quantità *' : 'Quantity *' }}</label>
              <input v-model="wasteDisposalForm.quantity" type="number" step="0.01" min="0.01" required />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Unità *' : 'Unit *' }}</label>
              <select v-model="wasteDisposalForm.unit_of_measure" required>
                <option value="kg">kg</option>
                <option value="litri">litri</option>
                <option value="ton">ton</option>
              </select>
            </div>
          </div>

          <div style="margin-bottom: 12px;">
            <label>{{ currentLang === 'it' ? 'Numero Formulario FIR *' : 'FIR Form Number *' }}</label>
            <input v-model="wasteDisposalForm.fir_number" type="text" placeholder="es: FIR-2026-0987" required />
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ currentLang === 'it' ? 'Trasportatore Autorizzato *' : 'Authorized Carrier *' }}</label>
              <input v-model="wasteDisposalForm.carrier_name" type="text" placeholder="es: EcoServizi Srl" required />
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Destinatario/Impianto *' : 'Disposal Site *' }}</label>
              <input v-model="wasteDisposalForm.disposal_site" type="text" placeholder="es: Impianto EcoRecuperi" required />
            </div>
          </div>

          <div style="margin-bottom: 20px;">
            <label>{{ t('fieldNotes') || 'Note' }}</label>
            <textarea v-model="wasteDisposalForm.notes" rows="2" style="width: 100%; border: 1px solid var(--border); border-radius: var(--radius-sm); padding: 8px; outline: none; background: white; resize: vertical;"></textarea>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <button type="button" @click="showWasteDisposalModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSave') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL 3b: ADD TRACTOR -->
    <div v-if="showTractorModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 550px; max-height: 90vh; overflow-y: auto;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ editingTractorId ? t('modalTractorEditTitle') : t('modalTractorTitle') }}</h2>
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
            <button type="button" @click="showTractorModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSave') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL 4: ADD PLOT -->
    <div v-if="showPlotModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 500px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">
          {{ editingPlotId ? (currentLang === 'it' ? 'Modifica Lotto di Terreno' : 'Edit Land Plot') : t('modalPlotTitle') }}
        </h2>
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
            <button type="button" @click="showPlotModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSavePlot') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL 4b: ADD/EDIT CROP -->
    <div v-if="showCropModal" class="modal-overlay" style="z-index: 9999;">
      <div class="modal-content glass-panel" style="width: 450px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">
          {{ editingCropId ? t('modalCropEditTitle') : t('modalCropTitle') }}
        </h2>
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
            <button type="button" @click="showCropModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSave') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL 4c: DRAW ON MAP MODAL -->
    <div v-if="showDrawModal" class="modal-overlay" style="z-index: 10001;">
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

    <!-- MAP MODAL (LEAFLET INTERACTIVE POLYGON MAP) -->
    <div v-if="showMapModal" class="modal-overlay" style="z-index: 10000;">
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

    <!-- MODAL 5: LOG PURCHASE -->
    <div v-if="showPurchaseModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 450px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">
          {{ editingPurchaseId ? (currentLang === 'it' ? 'Modifica Acquisto' : 'Edit Purchase') : t('modalPurchaseTitle') }}
        </h2>
        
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
              <label>{{ t('fieldInvoiceNumber') }}</label>
              <input v-model="purchaseForm.invoice_number" type="text" required />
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
            <button type="button" @click="showPurchaseModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSaveStock') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL 6: LOG TREATMENT (THE MAIN COMPLIANCE ENGINE FORM) -->
    <div v-if="showTreatmentModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 550px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 16px;">{{ t('modalTreatmentTitle') }}</h2>
        
        <!-- Live compliance checker panel & Validation errors -->
        <div style="margin-bottom: 16px;">
          <!-- Local API error in modal -->
          <div v-if="treatmentModalError" class="alert alert-danger" style="padding: 10px; font-size: 13px; margin-bottom: 12px;">
            ⚠️ <strong>{{ treatmentModalError }}</strong>
          </div>

          <!-- Live validation errors list -->
          <div v-if="showSubmitValidationErrors && treatmentValidationErrors.length > 0" class="alert alert-danger" style="padding: 10px; font-size: 13px; margin-bottom: 12px;">
            <strong>{{ t('validationErrorsTitle') }}</strong>
            <ul style="margin: 4px 0 0 16px; padding: 0; line-height: 1.4;">
              <li v-for="err in treatmentValidationErrors" :key="err" style="margin-bottom: 2px;">{{ err }}</li>
            </ul>
          </div>

          <!-- 1. Revoked validation (kept for visibility details) -->
          <div v-if="isPesticideRevoked" class="alert alert-danger" style="padding: 10px; font-size: 13px; margin-bottom: 8px;">
            {{ t('formAlertRevoked', { date: selectedPesticide.revocation_date }) }}
          </div>
          <!-- 2. Expired Operator license validation -->
          <div v-if="isOperatorLicenseExpired" class="alert alert-danger" style="padding: 10px; font-size: 13px; margin-bottom: 8px;">
            {{ t('formAlertLicense', { name: selectedOperator.name, date: selectedOperator.license_expiration_date }) }}
          </div>
          <!-- 2b. Expired Sprayer calibration validation -->
          <div v-if="isSprayerCalibrationExpired" class="alert alert-danger" style="padding: 10px; font-size: 13px; margin-bottom: 8px;">
            {{ t('formAlertSprayerCalibration', { date: selectedSprayer.next_calibration_date }) }}
          </div>
          <!-- 2bb. Expired Plot Lease validation -->
          <div v-if="isPlotLeaseExpired" class="alert alert-danger" style="padding: 10px; font-size: 13px; margin-bottom: 8px;">
            ⚠️ {{ currentLang === 'it' ? `Il contratto di affitto/comodato per il terreno ${selectedPlot ? selectedPlot.name : ''} risulta scaduto in data ${selectedPlot ? selectedPlot.contract_end_date : ''}.` : `The lease/loan contract for plot ${selectedPlot ? selectedPlot.name : ''} has expired on ${selectedPlot ? selectedPlot.contract_end_date : ''}.` }}
          </div>
          <!-- 2bc. Inactive Plot Lease validation (not started) -->
          <div v-if="isPlotLeaseNotStarted" class="alert alert-danger" style="padding: 10px; font-size: 13px; margin-bottom: 8px;">
            ⚠️ {{ currentLang === 'it' ? `Il contratto di affitto/comodato per il terreno ${selectedPlot ? selectedPlot.name : ''} non è ancora attivo (inizia in data ${selectedPlot ? selectedPlot.contract_start_date : ''}).` : `The lease/loan contract for plot ${selectedPlot ? selectedPlot.name : ''} starts on ${selectedPlot ? selectedPlot.contract_start_date : ''} and is not active yet.` }}
          </div>
          <!-- 2c. Expiring soon Sprayer calibration warning -->
          <div v-if="isSprayerCalibrationExpiringSoon" class="alert alert-warning" style="padding: 10px; font-size: 13px; margin-bottom: 8px;">
            {{ t('formAlertSprayerCalibrationWarning', { date: selectedSprayer.next_calibration_date }) }}
          </div>
          <!-- 2d. Expired Tractor Insurance validation -->
          <div v-if="isTractorInsuranceExpired" class="alert alert-danger" style="padding: 10px; font-size: 13px; margin-bottom: 8px;">
            {{ t('formAlertTractorInsurance', { date: selectedTractor.insurance_expiration_date }) }}
          </div>
          <!-- 2e. Expired Tractor Revision validation -->
          <div v-if="isTractorRevisionExpired" class="alert alert-danger" style="padding: 10px; font-size: 13px; margin-bottom: 8px;">
            {{ t('formAlertTractorRevision', { date: selectedTractor.next_revision_date }) }}
          </div>
          <!-- 3. Late recording warning -->
          <div v-if="isTreatmentDateLate" class="alert alert-warning" style="padding: 10px; font-size: 13px; margin-bottom: 8px;">
            {{ t('formAlertLate') }}
          </div>
          <!-- 4. Safe Harvest suggestion -->
          <div v-if="selectedPesticide && !isPesticideRevoked" class="alert alert-success" style="padding: 10px; font-size: 13px;">
            {{ t('formAlertCarenza', { days: selectedPesticide.safety_interval_days, date: calculatedSafeHarvestDate }) }}
          </div>
        </div>

        <form @submit.prevent="submitTreatment">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 10px;">
            <div>
              <label>{{ t('fieldLandPlot') }} *</label>
              <select v-model="treatmentForm.plot_id" required>
                <option value="" disabled>Select plot...</option>
                <option v-for="p in plots" :key="p.id" :value="p.id">{{ p.name }} ({{ p.area_hectares }} ha)</option>
              </select>
            </div>
            <div>
              <label>{{ currentLang === 'it' ? 'Lotto di terreno / Coltivazione' : 'Crop plot / Cultivation' }}</label>
              <select v-model="selectedPlotCropId" :disabled="!treatmentForm.plot_id">
                <option value="">{{ treatmentForm.plot_id ? (currentLang === 'it' ? 'Seleziona una coltivazione (Opzionale)' : 'Select crop (Optional)') : (currentLang === 'it' ? 'Scegli prima il terreno' : 'Choose plot first') }}</option>
                <option v-for="c in activeCropsForSelectedPlot" :key="c.id" :value="c.id">{{ c.crop_name }} ({{ c.area_hectares }} ha)</option>
              </select>
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 10px;">
            <div>
              <label>{{ t('fieldOperator') }} *</label>
              <select v-model="treatmentForm.operator_id" required>
                <option value="" disabled>Select operator...</option>
                <option v-for="o in operators" :key="o.id" :value="o.id">{{ o.name }}</option>
              </select>
            </div>
            <div>
              <label>{{ t('fieldTreatmentDate') }} *</label>
              <input v-model="treatmentForm.treatment_date" type="date" required />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 10px;">
            <div>
              <label>{{ t('fieldStartTime') }}</label>
              <input v-model="treatmentForm.start_time" type="time" />
            </div>
            <div>
              <!-- Empty spacer to keep grid aligned -->
            </div>
          </div>

          <div style="margin-bottom: 10px; position: relative;">
            <label>{{ t('fieldPesticideSearch') }}</label>
            <input v-model="pesticideSearch" @input="searchPesticides(pesticideSearch)" @focus="showInventoryPesticidesOnFocus" @blur="closePesticideDropdown" type="text" :placeholder="t('fieldBrandPlaceholder')" />
            
            <div v-if="pesticideSearchResults.length > 0" class="glass-panel" style="position: absolute; width: 100%; z-index: 30; max-height: 120px; overflow-y: auto; padding: 6px; background: white;">
              <div v-for="p in pesticideSearchResults" :key="p.registration_number" @click="selectPesticideForForm(p)" style="padding: 8px; cursor: pointer; border-bottom: 1px solid var(--border);">
                <strong>{{ p.commercial_name }}</strong> (Reg. {{ p.registration_number }}) - Active: {{ p.active_substances }}
              </div>
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 10px;">
            <div>
              <label>{{ t('fieldDosageHectare') }}</label>
              <input v-model="treatmentForm.dosage_per_hectare" type="number" step="0.001" required />
            </div>
            <div>
              <label>{{ t('fieldTotalQtyUsed') }}</label>
              <input v-model="treatmentForm.total_quantity_used" type="number" step="0.001" required />
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 10px;">
            <div style="position: relative;">
              <label>{{ t('fieldTargetPest') }}</label>
              <input 
                v-model="treatmentForm.target_pest" 
                @input="searchPestEPPOCodes(treatmentForm.target_pest)"
                @focus="showPestDropdown = true"
                @blur="closeTreatmentPestDropdown"
                type="text" 
                :placeholder="t('pestSearchPlaceholder')" 
                required 
              />
              <div v-if="selectedPestName" style="font-size: 11px; color: var(--primary-dark); margin-top: 4px; font-weight: 500;">
                🐛 {{ selectedPestName }}
              </div>
              
              <div v-if="showPestDropdown && pestSearchResults.length > 0" class="glass-panel" style="position: absolute; width: 100%; z-index: 30; max-height: 140px; overflow-y: auto; padding: 4px; background: white; border: 1px solid var(--border); border-radius: 4px; box-shadow: 0 4px 10px rgba(0,0,0,0.15);">
                <div v-for="item in pestSearchResults" :key="item.code" @mousedown="selectPestEPPOCode(item)" style="padding: 6px 8px; cursor: pointer; border-bottom: 1px solid var(--border); font-size: 12px; color: var(--text);">
                  <strong>{{ item.code }}</strong> - {{ item.italian_name || item.english_name }} <span style="font-style: italic; color: var(--text-light);">({{ item.scientific_name }})</span>
                </div>
              </div>
            </div>
            <div style="position: relative;">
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
              <div v-if="selectedEppoCropName" style="font-size: 11px; color: var(--primary-dark); margin-top: 4px; font-weight: 500;">
                🌱 {{ selectedEppoCropName }}
              </div>
              
              <div v-if="showEppoDropdown && (eppoSearchResults.length > 0 || isLocalEppoSearch)" class="glass-panel" style="position: absolute; width: 100%; z-index: 30; max-height: 180px; overflow-y: auto; padding: 4px; background: white; border: 1px solid var(--border); border-radius: 4px; box-shadow: 0 4px 10px rgba(0,0,0,0.15);">
                <div v-for="item in eppoSearchResults" :key="item.code" @mousedown="selectEPPOCode(item)" style="padding: 6px 8px; cursor: pointer; border-bottom: 1px solid var(--border); font-size: 12px; color: var(--text);">
                  <strong>{{ item.code }}</strong> - <span v-if="item.italian_name || item.english_name">{{ item.italian_name || item.english_name }} </span><span style="font-style: italic; color: var(--text-light);">({{ item.scientific_name }})</span>
                </div>
                <div v-if="isLocalEppoSearch && treatmentForm.eppo_crop_code && treatmentForm.eppo_crop_code.trim().length >= 2" @mousedown="triggerGlobalEPPOSearch" style="padding: 8px; cursor: pointer; font-size: 12px; color: var(--primary); font-weight: 600; text-align: center; background: var(--bg-light); border-top: 1px solid var(--border);">
                  🔍 {{ currentLang === 'it' ? `Cerca "${treatmentForm.eppo_crop_code}" in tutto il catalogo EPPO` : `Search "${treatmentForm.eppo_crop_code}" in global EPPO` }}
                </div>
              </div>
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldSprayerEquip') }}</label>
              <select v-model="treatmentForm.sprayer_id">
                <option value="">{{ t('fieldSprayerNone') }}</option>
                <option v-for="s in sprayers" :key="s.id" :value="s.id">{{ s.brand }} {{ s.model }}</option>
              </select>
            </div>
            <div>
              <label>{{ t('fieldTractorEquip') }}</label>
              <select v-model="treatmentForm.tractor_id">
                <option value="">{{ t('fieldTractorNone') }}</option>
                <option v-for="tr in tractors" :key="tr.id" :value="tr.id">{{ tr.brand }} {{ tr.model }} <span v-if="tr.license_plate">({{ tr.license_plate }})</span></option>
              </select>
            </div>
          </div>

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px;">
            <div>
              <label>{{ t('fieldBbchStage') }}</label>
              <input v-model="treatmentForm.bbch_stage" type="text" :placeholder="t('fieldBbchPlaceholder')" />
            </div>
            <div>
              <!-- Empty space for grid alignment -->
            </div>
          </div>

          <div style="margin-bottom: 16px;">
            <label style="display: inline-flex; align-items: center; gap: 8px;">
              <input v-model="treatmentForm.is_contractor" type="checkbox" style="width: auto;" />
              {{ t('fieldIsContractor') }}
            </label>
            <input v-if="treatmentForm.is_contractor" v-model="treatmentForm.contractor_name" type="text" :placeholder="t('fieldContractorPlaceholder')" style="margin-top: 8px;" required />
          </div>

          <div style="margin-bottom: 20px;">
            <label>{{ t('fieldNotes') }}</label>
            <textarea v-model="treatmentForm.notes" rows="2"></textarea>
          </div>

          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <button type="button" @click="showTreatmentModal = false; resetTreatmentForm()" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary" :disabled="isPesticideRevoked || isOperatorLicenseExpired || isPlotLeaseExpired || isPlotLeaseNotStarted">
              {{ t('btnLogTreatment') }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL 7: BARCODE SCANNER AND LOADER -->
    <div v-if="showBarcodeModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 400px; padding: 24px; text-align: center;">
        <h2 style="color: var(--primary-dark); margin-bottom: 16px;">{{ t('modalBarcodeTitle') }}</h2>
        
        <div id="reader" style="width: 100%; min-height: 250px; background: #EEE; border-radius: var(--radius-sm); border: 2px dashed var(--border); margin-bottom: 16px;"></div>
        
        <p style="font-size: 14px; color: var(--text-light); margin-bottom: 16px;">
          {{ t('barcodeScannerDesc') }}
        </p>

        <!-- Backup manual code insertion -->
        <div style="margin-top: 16px; border-top: 1px solid var(--border); padding-top: 16px;">
          <label style="text-align: left;">{{ t('barcodeScannerFallback') }}</label>
          <input v-model="scannedBarcode" type="text" :placeholder="t('barcodeFallbackPlaceholder')" style="margin-bottom: 12px;" />
          <button @click="handleBarcodeScannedResult(scannedBarcode)" class="btn-primary" style="width: 100%;">
            {{ barcodeScannerContext === 'mapping' ? t('btnCheckBarcode') : (barcodeScannerContext === 'purchase' ? (currentLang === 'it' ? 'Trova Prodotto' : 'Find Product') : (currentLang === 'it' ? 'Registra Trattamento' : 'Log Treatment')) }}
          </button>
        </div>

        <button @click="showBarcodeModal = false" class="btn-secondary" style="margin-top: 16px; width: 100%;">
          {{ t('btnCloseScanner') }}
        </button>
      </div>
    </div>

    <!-- MODAL 8: USER PROFILE & ASSOCIATIONS -->
    <div v-if="showUserModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 450px; padding: 24px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ t('modalUserTitle') }}</h2>
        <form @submit.prevent="saveUser">
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldEmail') }}</label>
            <input v-model="userForm.email" type="email" :disabled="!!userForm.id" style="margin-top: 4px;" required />
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldPhone') }}</label>
            <input v-model="userForm.phone_number" type="text" style="margin-top: 4px;" required />
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldPassword') }} <span v-if="userForm.id" style="font-size: 11px; font-weight: normal; color: var(--text-light);">{{ t('fieldPasswordHelp') }}</span></label>
            <input v-model="userForm.password" type="password" :required="!userForm.id" style="margin-top: 4px;" />
          </div>
          <div style="margin-bottom: 16px;">
            <label>{{ t('fieldRole') }}</label>
            <select v-model="userForm.role" style="margin-top: 4px;" required>
              <option v-if="currentUser && currentUser.role === 'admin'" value="admin">Admin</option>
              <option v-if="currentUser && currentUser.role === 'admin'" value="owner">{{ t('roleOwner') }}</option>
              <option value="operator">{{ t('roleOperator') }}</option>
              <option value="read_only">{{ t('roleReadOnly') }}</option>
            </select>
          </div>
          <div style="margin-bottom: 16px; display: flex; align-items: center; gap: 8px;">
            <input type="checkbox" id="user-approved-checkbox" v-model="userForm.is_approved" style="width: auto; margin: 0; cursor: pointer;" />
            <label for="user-approved-checkbox" style="margin: 0; font-weight: 500; cursor: pointer; color: var(--text);">
              {{ currentLang === 'it' ? 'Account Approvato' : 'Account Approved' }}
            </label>
          </div>
          <div style="margin-bottom: 20px;">
            <label>{{ t('fieldFarms') }}</label>
            <div style="max-height: 120px; overflow-y: auto; border: 1px solid var(--border); border-radius: var(--radius-sm); padding: 8px; background: white; margin-top: 4px;">
              <div v-for="f in farms" :key="f.id" style="display: flex; align-items: center; gap: 8px; margin-bottom: 6px;">
                <input type="checkbox" :value="f.id" v-model="userForm.farm_ids" style="width: auto; margin: 0;" />
                <span style="font-size: 14px;">{{ f.company_name }}</span>
              </div>
              <p v-if="farms.length === 0" style="font-size: 12px; color: var(--text-light); margin: 0; font-style: italic;">No farms available</p>
            </div>
          </div>
          
          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <button type="button" @click="showUserModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSave') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL 9: MANDATORY PASSWORD CHANGE -->
    <div v-if="showMustChangePasswordModal" class="modal-overlay" style="z-index: 12000; background: rgba(0, 0, 0, 0.85); backdrop-filter: blur(8px);">
      <div class="modal-content glass-panel" style="width: 450px; padding: 30px; text-align: left; box-shadow: 0 20px 40px rgba(0,0,0,0.5);">
        <h2 style="color: var(--primary-dark); margin: 0 0 10px 0; font-size: 22px;">🔒 {{ currentLang === 'it' ? 'Cambio Password Obbligatorio' : 'Password Change Required' }}</h2>
        <p style="color: var(--text-light); font-size: 14px; margin-bottom: 20px; line-height: 1.5;">
          {{ currentLang === 'it' 
            ? 'Stai effettuando l\'accesso con le credenziali predefinite. Per motivi di sicurezza, devi impostare una nuova password personalizzata prima di poter utilizzare l\'applicazione.' 
            : 'You are logging in with the default credentials. For security reasons, you must set a new custom password before you can use the application.' 
          }}
        </p>

        <div v-if="mcpError" class="alert alert-danger" style="margin-bottom: 16px; padding: 10px; font-size: 13px; border-radius: 6px;">
          ⚠️ {{ mcpError }}
        </div>

        <form @submit.prevent="submitPasswordChange" style="display: flex; flex-direction: column; gap: 16px;">
          <div>
            <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: var(--text);">{{ currentLang === 'it' ? 'Nuova Password *' : 'New Password *' }}</label>
            <input type="password" v-model="mcpNewPassword" placeholder="••••••••" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid var(--border); background: rgba(255,255,255,0.05); color: var(--text);" />
            <small style="color: var(--text-light); display: block; margin-top: 4px;">
              {{ currentLang === 'it' ? 'Minimo 6 caratteri' : 'Minimum 6 characters' }}
            </small>
          </div>
          <div>
            <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: var(--text);">{{ currentLang === 'it' ? 'Conferma Nuova Password *' : 'Confirm New Password *' }}</label>
            <input type="password" v-model="mcpConfirmPassword" placeholder="••••••••" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid var(--border); background: rgba(255,255,255,0.05); color: var(--text);" />
          </div>

          <div style="display: flex; gap: 12px; justify-content: flex-end; margin-top: 10px;">
            <button type="button" @click="mcpAbort" class="btn-secondary" style="padding: 10px 20px;">
              ❌ Logout
            </button>
            <button type="submit" class="btn-primary" :disabled="mcpSubmitting" style="padding: 10px 20px; display: inline-flex; align-items: center; gap: 6px;">
              <span v-if="mcpSubmitting">⏳</span>
              <span>{{ currentLang === 'it' ? 'Aggiorna Password' : 'Update Password' }}</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  </template>
</div>
</template>

<style scoped>
/* App.vue specific tweaks if necessary, main styles are in global style.css */
</style>
