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
    tabTreatments: 'Treatment Log',
    tabInventory: 'Inventory & Stock',
    tabMasterData: 'Master Data',
    tabSettings: 'Data Import',
    tabAdmin: 'Settings',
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
    recentPurchases: 'Recent Purchases',
    colInvoiceNum: 'Invoice Number',
    noPurchasesYet: 'No purchases logged yet.',
    mapBarcodeManually: 'Map Barcode',
    barcodeLabel: 'Barcode EAN-13',
    searchProductPlaceholder: 'Search Product for Association',
    typeBrandPlaceholder: 'Type commercial name...',
    selectedLabel: 'Selected:',
    btnSaveAssociation: 'Save Association',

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
    btnDownloadExample: 'Download Example Template (CSV)'
  },
  it: {
    appName: 'AgriReg',
    selectFarm: 'Seleziona Azienda',
    addNewFarm: 'Aggiungi Nuova Azienda',
    connected: 'Connesso',
    workingOffline: 'Modalità Offline',
    
    // Tabs
    tabDashboard: 'Cruscotto',
    tabTreatments: 'Registro Trattamenti',
    tabInventory: 'Inventario e Scorte',
    tabMasterData: 'Anagrafiche',
    tabSettings: 'Importazione Dati',
    tabAdmin: 'Impostazioni',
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
    recentPurchases: 'Acquisti Recenti',
    colInvoiceNum: 'Numero Fattura',
    noPurchasesYet: 'Nessun acquisto registrato.',
    mapBarcodeManually: 'Associa Barcode',
    barcodeLabel: 'Codice a Barre EAN-13',
    searchProductPlaceholder: 'Cerca Prodotto da Associare',
    typeBrandPlaceholder: 'Digita il nome commerciale...',
    selectedLabel: 'Selezionato:',
    btnSaveAssociation: 'Salva Associazione',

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
    btnDownloadExample: 'Scarica Modello di Esempio (CSV)'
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
const sprayers = ref([])
const plots = ref([])
const pesticides = ref([])
const purchases = ref([])
const treatments = ref([])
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

const filteredCatalog = computed(() => {
  return pesticides.value || []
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
const showMapModal = ref(false)
const activeMapPlot = ref(null)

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
  farm_ids: []
})

// Forms data models
const farmForm = ref({ company_name: '', vat_number: '', tax_code: '', owner_name: '', address: '', municipality: '', postal_code: '', province: '' })
const editFarmForm = ref({ id: '', company_name: '', vat_number: '', tax_code: '', owner_name: '', address: '', municipality: '', postal_code: '', province: '' })
const operatorForm = ref({ name: '', license_number: '', license_expiration_date: '' })
const sprayerForm = ref({ brand: '', model: '', last_calibration_date: '', average_water_volume: 300 })
const plotForm = ref({ name: '', gsaa_code: '', municipality: '', cadastral_sheet: '', cadastral_parcel: '', area_hectares: 0, wkt_geom: '' })
const purchaseForm = ref({ purchase_date: new Date().toISOString().split('T')[0], registration_number: null, purchased_quantity: 0, invoice_number: '' })
const treatmentForm = ref({ plot_id: '', operator_id: '', sprayer_id: '', treatment_date: new Date().toISOString().split('T')[0], start_time: '', registration_number: null, total_quantity_used: 0, dosage_per_hectare: 0, target_pest: '', eppo_crop_code: '', bbch_stage: '', is_contractor: false, contractor_name: '', notes: '' })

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
      token.value = data.token
      currentUser.value = data.user
      localStorage.setItem('token', data.token)
      localStorage.setItem('user', JSON.stringify(data.user))
      
      // Reset forms
      loginEmail.value = ''
      loginPassword.value = ''
      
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
      const [resOps, resSprayers, resPlots, resPurchases, resTreatments] = await Promise.all([
        fetch(`${API_URL}/operators${farmParam}`),
        fetch(`${API_URL}/sprayers${farmParam}`),
        fetch(`${API_URL}/plots${farmParam}`),
        fetch(`${API_URL}/purchases${farmParam}`),
        fetch(`${API_URL}/treatments${farmParam}`)
      ])

      if (resOps.ok) operators.value = (await resOps.json()) || []
      if (resSprayers.ok) sprayers.value = (await resSprayers.json()) || []
      if (resPlots.ok) plots.value = (await resPlots.json()) || []
      if (resPurchases.ok) purchases.value = (await resPurchases.json()) || []
      if (resTreatments.ok) treatments.value = (await resTreatments.json()) || []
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
  if (newTab === 'masterdata' && masterdataEppoResults.value.length === 0) {
    fetchMasterdataEPPOCodes()
  }
})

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

  if (token.value) {
    await checkLicenseStatus()
    if (licenseValid.value) {
      await fetchData()
      await fetchMasterdataEPPOCodes()
    }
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
      pesticideSearchResults.value = await res.json()
    }
  } catch (err) {
    console.error(err)
  }
}

// Search EPPO Crop Codes (Plants)
async function searchEPPOCodes(query) {
  if (!query || query.trim().length < 2) {
    eppoSearchResults.value = []
    showEppoDropdown.value = false
    return
  }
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

function selectEPPOCode(item) {
  treatmentForm.value.eppo_crop_code = item.code
  selectedEppoCropName.value = `${item.italian_name || item.english_name || item.scientific_name} (${item.code})`
  showEppoDropdown.value = false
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

async function submitOperator() {
  try {
    const data = { ...operatorForm.value, farm_id: selectedFarmId.value }
    const res = await fetch(`${API_URL}/operators`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    if (res.ok) {
      showOperatorModal.value = false
      operatorForm.value = { name: '', license_number: '', license_expiration_date: '' }
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
}

async function submitSprayer() {
  try {
    const data = { ...sprayerForm.value, farm_id: selectedFarmId.value }
    const res = await fetch(`${API_URL}/sprayers`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    if (res.ok) {
      showSprayerModal.value = false
      sprayerForm.value = { brand: '', model: '', last_calibration_date: '', average_water_volume: 300 }
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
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
  
  leafletMap.fitBounds(leafletPolygon.getBounds())
}

function closeMapModal() {
  showMapModal.value = false
  if (leafletMap) {
    leafletMap.remove()
    leafletMap = null
  }
}

function openAddPlotModal() {
  editingPlotId.value = ''
  plotForm.value = { name: '', gsaa_code: '', municipality: '', cadastral_sheet: '', cadastral_parcel: '', area_hectares: 0, wkt_geom: '' }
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
      plotForm.value = { name: '', gsaa_code: '', municipality: '', cadastral_sheet: '', cadastral_parcel: '', area_hectares: 0, wkt_geom: '' }
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
  }
}

async function submitPurchase() {
  try {
    const data = { ...purchaseForm.value, farm_id: selectedFarmId.value }
    const res = await fetch(`${API_URL}/purchases`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    if (res.ok) {
      showPurchaseModal.value = false
      purchaseForm.value = { purchase_date: new Date().toISOString().split('T')[0], registration_number: null, purchased_quantity: 0, invoice_number: '' }
      await fetchData()
    } else {
      const errData = await res.json()
      apiError.value = errData.error || t('errGenericApi')
    }
  } catch (err) {
    apiError.value = err.message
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
  treatmentForm.value = { plot_id: '', operator_id: '', sprayer_id: '', treatment_date: new Date().toISOString().split('T')[0], start_time: '', registration_number: null, total_quantity_used: 0, dosage_per_hectare: 0, target_pest: '', eppo_crop_code: '', bbch_stage: '', is_contractor: false, contractor_name: '', notes: '' }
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

function editTreatment(t) {
  editingTreatmentId.value = t.id
  treatmentForm.value = {
    plot_id: t.plot_id,
    operator_id: t.operator_id,
    sprayer_id: t.sprayer_id || '',
    treatment_date: t.treatment_date,
    start_time: t.start_time || '',
    registration_number: t.registration_number,
    total_quantity_used: t.total_quantity_used,
    dosage_per_hectare: t.dosage_per_hectare,
    target_pest: t.target_pest,
    eppo_crop_code: t.eppo_crop_code,
    bbch_stage: t.bbch_stage || '',
    is_contractor: t.is_contractor,
    contractor_name: t.contractor_name || '',
    notes: t.notes || ''
  }
  
  // Set selected pesticide for dynamic compliance checker
  const pesticide = pesticides.value.find(p => p.registration_number === t.registration_number)
  if (pesticide) {
    selectedPesticide.value = pesticide
    pesticideSearch.value = pesticide.commercial_name
  } else {
    selectedPesticide.value = null
    pesticideSearch.value = 'Reg. ' + t.registration_number
  }
  
  // Set selected operator for dynamic license check
  const operator = operators.value.find(o => o.id === t.operator_id)
  if (operator) {
    selectedOperator.value = operator
  } else {
    selectedOperator.value = null
  }

  // Load EPPO description from DB
  if (t.eppo_crop_code) {
    selectedEppoCropName.value = t.eppo_crop_code
    fetch(`${API_URL}/eppo?q=${encodeURIComponent(t.eppo_crop_code)}`)
      .then(res => res.json())
      .then(data => {
        const found = data.find(item => item.code === t.eppo_crop_code)
        if (found) {
          selectedEppoCropName.value = `${found.italian_name || found.english_name} (${found.scientific_name})`
        }
      })
      .catch(err => console.error(err))
  } else {
    selectedEppoCropName.value = ''
  }
  
  eppoSearchQuery.value = t.eppo_crop_code || ''
  eppoSearchResults.value = []
  showEppoDropdown.value = false

  selectedPestName.value = t.target_pest || ''
  pestSearchQuery.value = t.target_pest || ''
  pestSearchResults.value = []
  showPestDropdown.value = false
  
  apiError.value = ''
  showTreatmentModal.value = true
}

async function deleteTreatment(t) {
  if (!confirm(t('confirmDeleteTreatment'))) return
  
  if (t.offline) {
    offlineTreatments.value = offlineTreatments.value.filter(item => item.id !== t.id)
    localStorage.setItem('offline_treatments', JSON.stringify(offlineTreatments.value))
    apiSuccess.value = t('successTreatmentDeleted')
    return
  }

  try {
    const res = await fetch(`${API_URL}/treatments/${t.id}`, {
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
        pesticide: { cellWidth: 50 },
        plot: { cellWidth: 32 },
        operator: { cellWidth: 28 }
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
        <button @click="showLandingPage = false; showRegisterForm = true;" class="btn-accent" style="padding: 14px 32px; font-size: 16px; font-weight: 700; border-radius: 10px;">
          {{ currentLang === 'it' ? 'Inizia la prova gratuita di 14 giorni' : 'Start 14-day free trial' }}
        </button>
        <button @click="showLandingPage = false; showRegisterForm = false;" class="btn-secondary" style="padding: 14px 28px; font-size: 16px; background: transparent; border-color: rgba(255,255,255,0.2); color: white;">
          {{ currentLang === 'it' ? 'Hai già una licenza? Accedi' : 'Already have a license? Login' }}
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
      </div>
    </section>

    <!-- Pricing Section -->
    <section style="max-width: 800px; margin: 60px auto 40px; padding: 0 20px;">
      <h2 style="text-align: center; font-size: 32px; margin-bottom: 12px; color: white;">{{ currentLang === 'it' ? 'Pricing semplice ed onesto' : 'Simple, transparent pricing' }}</h2>
      <p style="text-align: center; color: #94a3b8; margin-bottom: 30px;">{{ currentLang === 'it' ? 'Tutti i dati rimangono sulla tua infrastruttura. Tu detieni il controllo assoluto.' : 'Deploy locally or in the cloud. You own and control 100% of your data.' }}</p>
      
      <div class="glass-panel" style="background: rgba(255,255,255,0.03); border: 2px solid var(--secondary); border-radius: 16px; padding: 40px; max-width: 500px; margin: 0 auto; text-align: center; color: white;">
        <span style="background: var(--secondary); color: var(--primary-dark); font-size: 12px; font-weight: 700; text-transform: uppercase; padding: 4px 12px; border-radius: 12px; display: inline-block; margin-bottom: 16px;">
          {{ currentLang === 'it' ? 'LICENZA SELF-HOSTED' : 'SELF-HOSTED LICENSE' }}
        </span>
        <h3 style="font-size: 24px; font-weight: 600; margin-bottom: 12px;">AgriReg Self-Hosted</h3>
        <div style="margin: 20px 0;">
          <span style="font-size: 48px; font-weight: 800; color: white;">€24,99</span>
          <span style="font-size: 16px; color: #94a3b8;">{{ currentLang === 'it' ? ' una tantum' : ' one-off' }}</span>
          <div style="font-size: 14px; color: #cbd5e1; margin-top: 6px; font-weight: 600;">
            {{ currentLang === 'it' ? '+ €5 / anno per gli aggiornamenti' : '+ €5 / year for updates' }}
          </div>
        </div>
        <p style="font-size: 14px; color: #94a3b8; margin-bottom: 24px; line-height: 1.5;">
          {{ currentLang === 'it' ? 'Include 14 giorni di prova gratuita completi. Non è richiesta alcuna carta di credito per la registrazione iniziale.' : 'Includes 14-day fully featured free trial. No credit card required to register and test.' }}
        </p>
        
        <ul style="text-align: left; max-width: 320px; margin: 0 auto 30px; list-style: none; display: flex; flex-direction: column; gap: 10px; font-size: 14px; color: #cbd5e1;">
          <li style="display: flex; gap: 10px; align-items: center;">
            <svg viewBox="0 0 24 24" width="16" height="16" stroke="#4ade80" stroke-width="3" fill="none"><polyline points="20 6 9 17 4 12"/></svg>
            {{ currentLang === 'it' ? 'Installazione autonoma illimitata' : 'Unlimited local/cloud installs' }}
          </li>
          <li style="display: flex; gap: 10px; align-items: center;">
            <svg viewBox="0 0 24 24" width="16" height="16" stroke="#4ade80" stroke-width="3" fill="none"><polyline points="20 6 9 17 4 12"/></svg>
            {{ currentLang === 'it' ? 'Aggiornamenti automatici fitofarmaci' : 'Auto-updates for pesticide database' }}
          </li>
          <li style="display: flex; gap: 10px; align-items: center;">
            <svg viewBox="0 0 24 24" width="16" height="16" stroke="#4ade80" stroke-width="3" fill="none"><polyline points="20 6 9 17 4 12"/></svg>
            {{ currentLang === 'it' ? 'Gestione multi-azienda e multi-utente' : 'Multi-farm and multi-user RBAC' }}
          </li>
          <li style="display: flex; gap: 10px; align-items: center;">
            <svg viewBox="0 0 24 24" width="16" height="16" stroke="#4ade80" stroke-width="3" fill="none"><polyline points="20 6 9 17 4 12"/></svg>
            {{ currentLang === 'it' ? 'Esportazione PDF conforme e JSON' : 'Compliant PDF/JSON reports' }}
          </li>
        </ul>
        
        <button @click="showLandingPage = false; showRegisterForm = true;" class="btn-accent" style="width: 100%; padding: 12px; font-size: 15px; font-weight: 700; border-radius: 8px;">
          {{ currentLang === 'it' ? 'Attiva Prova Gratuita' : 'Activate Free Trial' }}
        </button>
      </div>
    </section>

    <!-- FAQ Section -->
    <section style="max-width: 800px; margin: 40px auto 0; padding: 0 20px;">
      <h2 style="text-align: center; font-size: 28px; margin-bottom: 30px; color: white;">FAQ</h2>
      <div style="display: flex; flex-direction: column; gap: 16px;">
        <div style="background: rgba(255,255,255,0.02); border: 1px solid rgba(255,255,255,0.05); padding: 20px; border-radius: 10px;">
          <h4 style="font-size: 16px; margin-bottom: 6px; color: var(--secondary);">{{ currentLang === 'it' ? 'Come funziona il meccanismo di licenza?' : 'How does the license key validation work?' }}</h4>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' ? 'Dopo l\'acquisto su Lemon Squeezy, riceverai una chiave di licenza via email. Inserendola nel pannello di attivazione della tua istanza AgriReg sbloccherai il software. L\'applicazione verifica la validità della chiave in background una volta al giorno.' : 'After purchase on Lemon Squeezy, you will receive a license key via email. Inputting this key into your self-hosted AgriReg instance unlocks the application. The instance validates it online once a day.' }}
          </p>
        </div>
        <div style="background: rgba(255,255,255,0.02); border: 1px solid rgba(255,255,255,0.05); padding: 20px; border-radius: 10px;">
          <h4 style="font-size: 16px; margin-bottom: 6px; color: var(--secondary);">{{ currentLang === 'it' ? 'Posso usare AgriReg completamente offline?' : 'Can AgriReg run completely offline?' }}</h4>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' ? 'Sì, l\'applicazione è offline-first per l\'inserimento dei trattamenti sul campo. Per la verifica periodica della licenza (ogni 24 ore) e per l\'aggiornamento dell\'anagrafica dei fitofarmaci, è richiesta una connessione a internet. Abbiamo previsto un periodo di tolleranza di 7 giorni in caso di blackout della rete.' : 'Yes, logging treatments in the field works 100% offline. However, the server requires a network connection to pull updates from the Ministry and validate the license key. If the network goes down, the app remains fully unlocked for a 7-day grace period.' }}
          </p>
        </div>
        <div style="background: rgba(255,255,255,0.02); border: 1px solid rgba(255,255,255,0.05); padding: 20px; border-radius: 10px;">
          <h4 style="font-size: 16px; margin-bottom: 6px; color: var(--secondary);">{{ currentLang === 'it' ? 'Cosa succede se non rinnovo l\'abbonamento?' : 'What happens if I cancel my annual subscription?' }}</h4>
          <p style="font-size: 14px; color: #94a3b8; line-height: 1.5;">
            {{ currentLang === 'it' ? 'Se l\'abbonamento scade, l\'applicazione mostrerà una schermata di blocco richiedendo l\'inserimento di una chiave attiva. Nessun dato inserito sul tuo database locale verrà cancellato o modificato.' : 'If your license expires, the instance locks itself and prompts for a renewed license key. Since the database is hosted locally by you, all your recorded data remains safe and intact on your disk.' }}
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
          <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: rgba(255,255,255,0.8);">Email *</label>
          <input type="email" v-model="loginEmail" placeholder="email@esempio.com" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid rgba(255,255,255,0.2); background: rgba(0,0,0,0.2); color: white;" />
        </div>
        <div>
          <label style="display: block; margin-bottom: 6px; font-size: 13px; font-weight: 500; color: rgba(255,255,255,0.8);">{{ t('passwordLabel') }} *</label>
          <input type="password" v-model="loginPassword" placeholder="••••••••" required style="width: 100%; padding: 10px; border-radius: 6px; border: 1px solid rgba(255,255,255,0.2); background: rgba(0,0,0,0.2); color: white;" />
        </div>
        <button type="submit" class="btn-primary" style="margin-top: 8px; width: 100%; font-size: 15px; font-weight: 600; padding: 12px;">{{ t('btnLogin') }}</button>
        <p style="font-size: 13px; text-align: center; color: rgba(255,255,255,0.6); margin-top: 12px;">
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
    <!-- CASE A: Admin must create the first farm -->
    <div v-if="currentUser && currentUser.role === 'admin' && farms.length === 0" class="setup-farm-container" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; width: 100%; background: radial-gradient(circle at center, #1b4324, #0a1c10); padding: 20px; box-sizing: border-box;">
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
    <div v-else-if="currentUser && farms.length === 0" class="no-farms-container" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; width: 100%; background: radial-gradient(circle at center, #5c2a2a, #230b0b); padding: 20px; box-sizing: border-box;">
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
      <!-- Mobile overlay for sidebar -->
      <div v-if="isSidebarOpen" class="sidebar-overlay" @click="isSidebarOpen = false"></div>

    <!-- Sidebar Navigation -->
    <div class="sidebar" :class="{ 'sidebar-open': isSidebarOpen }">
      <div class="logo-container">
        <!-- Styled Tractor Logo Vector SVG -->
        <svg viewBox="0 0 40 40" width="40" height="40" style="color: var(--secondary); fill: none;">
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
        <span class="logo-text">{{ t('appName') }}</span>
      </div>

      <!-- Language Selector -->
      <div style="display: flex; gap: 8px; margin-bottom: 24px; padding-bottom: 12px; border-bottom: 1px solid rgba(255,255,255,0.1)">
        <button @click="changeLanguage('it')" :style="{ color: currentLang === 'it' ? 'var(--secondary)' : 'white', fontWeight: currentLang === 'it' ? 'bold' : 'normal' }" style="background: none; font-size: 14px;">
          🇮🇹 IT
        </button>
        <span style="color: rgba(255,255,255,0.3)">|</span>
        <button @click="changeLanguage('en')" :style="{ color: currentLang === 'en' ? 'var(--secondary)' : 'white', fontWeight: currentLang === 'en' ? 'bold' : 'normal' }" style="background: none; font-size: 14px;">
          🇬🇧 EN
        </button>
      </div>

      <!-- Farm Selector -->
      <div style="margin-bottom: 24px;">
        <label style="color: white; opacity: 0.8;">{{ t('selectFarm') }}</label>
        <select v-model="selectedFarmId" @change="fetchData(); isSidebarOpen = false" style="background: rgba(255,255,255,0.1); color: white; border-color: rgba(255,255,255,0.2);">
          <option v-for="f in farms" :key="f.id" :value="f.id" style="color: black;">
            {{ f.company_name }}
          </option>
        </select>
        <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="showFarmModal = true; isSidebarOpen = false" style="margin-top: 8px; font-size: 13px; color: var(--secondary); background: none; text-align: left; border: none; cursor: pointer;">
          + {{ t('addNewFarm') }}
        </button>
      </div>

      <nav>
        <div class="nav-item" :class="{ active: activeTab === 'dashboard' }" @click="activeTab = 'dashboard'; isSidebarOpen = false">
          <span>📊 {{ t('tabDashboard') }}</span>
        </div>
        <div class="nav-item" :class="{ active: activeTab === 'treatments' }" @click="activeTab = 'treatments'; isSidebarOpen = false">
          <span>🚜 {{ t('tabTreatments') }}</span>
        </div>
        <div class="nav-item" :class="{ active: activeTab === 'pesticides' }" @click="activeTab = 'pesticides'; isSidebarOpen = false">
          <span>🧪 {{ t('tabInventory') }}</span>
        </div>
        <div class="nav-item" :class="{ active: activeTab === 'masterdata' }" @click="activeTab = 'masterdata'; isSidebarOpen = false">
          <span>📁 {{ t('tabMasterData') }}</span>
        </div>
        <div v-if="currentUser && currentUser.role === 'admin'" class="nav-item" :class="{ active: activeTab === 'settings' }" @click="activeTab = 'settings'; isSidebarOpen = false">
          <span>📥 {{ t('tabSettings') }}</span>
        </div>
        <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" class="nav-item" :class="{ active: activeTab === 'admin' }" @click="activeTab = 'admin'; isSidebarOpen = false">
          <span>⚙️ {{ t('tabAdmin') }}</span>
        </div>
      </nav>

      <!-- Offline Indicator -->
      <div style="margin-top: auto; padding: 12px; border-radius: var(--radius-sm); text-align: center; font-size: 13px;" :class="isOnline ? 'badge-success' : 'badge-danger'">
        {{ isOnline ? '🟢 ' + t('connected') : '🔴 ' + t('workingOffline') }}
      </div>

      <!-- User profile & Logout -->
      <div v-if="currentUser" style="margin-top: 16px; padding: 12px; border-top: 1px solid rgba(255,255,255,0.1); font-size: 13px; color: white;">
        <div style="font-weight: bold; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">👤 {{ currentUser.email }}</div>
        <div style="font-size: 11px; opacity: 0.7; margin-top: 2px;">{{ t('userRoleLabel') }} {{ currentUser.role }}</div>
        <button @click="logout(); isSidebarOpen = false" style="margin-top: 12px; width: 100%; padding: 8px; font-size: 12px; font-weight: 600; border-radius: 4px; background: rgba(239, 83, 80, 0.2); color: #ff8a80; border: 1px solid rgba(239, 83, 80, 0.4); cursor: pointer;">
          ↩️ {{ t('btnLogout') }}
        </button>
      </div>
    </div>

    <!-- Main Content Area -->
    <div class="main-content">
      <!-- Mobile Top Bar -->
      <div class="mobile-header">
        <button class="hamburger-btn" @click="isSidebarOpen = true">
          <svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round">
            <line x1="3" y1="12" x2="21" y2="12"></line>
            <line x1="3" y1="6" x2="21" y2="6"></line>
            <line x1="3" y1="18" x2="21" y2="18"></line>
          </svg>
        </button>
        <span class="mobile-logo-text">{{ t('appName') }}</span>
      </div>
      <!-- Error/Success Feedbacks -->
      <div v-if="apiError" class="alert alert-danger animated-fade-in" @click="apiError = ''">
        <span>⚠️ {{ apiError }}</span>
      </div>
      <div v-if="apiSuccess" class="alert alert-success animated-fade-in" @click="apiSuccess = ''">
        <span>✅ {{ apiSuccess }}</span>
      </div>

      <!-- TAB 1: DASHBOARD -->
      <div v-if="activeTab === 'dashboard'" class="animated-fade-in">
        <h1 style="margin-bottom: 8px; color: var(--primary-dark)">{{ t('dashboardTitle') }}</h1>
        <p style="color: var(--text-light); margin-bottom: 30px;">{{ t('dashboardSubtitle') }} <strong>{{ activeFarm ? activeFarm.company_name : t('noFarmSelected') }}</strong></p>
        
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 24px; margin-bottom: 40px;">
          <div class="glass-panel" style="border-left: 5px solid var(--primary)">
            <h3 style="color: var(--text-light); font-size: 14px; text-transform: uppercase;">{{ t('totalPlots') }}</h3>
            <p style="font-size: 32px; font-weight: 700; color: var(--primary-dark)">{{ plots.length }}</p>
          </div>
          <div class="glass-panel" style="border-left: 5px solid var(--secondary)">
            <h3 style="color: var(--text-light); font-size: 14px; text-transform: uppercase;">{{ t('loggedTreatments') }}</h3>
            <p style="font-size: 32px; font-weight: 700; color: var(--primary-dark)">{{ treatments.length }}</p>
          </div>
          <div class="glass-panel" style="border-left: 5px solid var(--success)">
            <h3 style="color: var(--text-light); font-size: 14px; text-transform: uppercase;">{{ t('licensedOperators') }}</h3>
            <p style="font-size: 32px; font-weight: 700; color: var(--primary-dark)">{{ operators.length }}</p>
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

        <!-- Section: Charts (Top Products and Top Pests in the last year) -->
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 24px; margin-bottom: 40px;">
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
          <table v-if="treatments.length > 0">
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
                <td>{{ t_item.treatment_date }}</td>
                <td>{{ plots.find(p => p.id === t_item.plot_id)?.name || 'Unknown' }}</td>
                <td>{{ pesticides.find(p => p.registration_number === t_item.registration_number)?.commercial_name || 'Product ' + t_item.registration_number }}</td>
                <td>{{ t_item.target_pest }}</td>
                <td>
                  <span class="badge badge-success">{{ t_item.safe_harvest_date }}</span>
                </td>
              </tr>
            </tbody>
          </table>
          <p v-else style="text-align: center; padding: 20px; color: var(--text-light)">{{ t('noTreatmentsYet') }}</p>
        </div>
      </div>

      <!-- TAB 2: TREATMENTS LOG (CAMPANIA JOURNAL) -->
      <div v-if="activeTab === 'treatments'" class="animated-fade-in">
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 30px;">
          <div>
            <h1 style="color: var(--primary-dark)">{{ t('treatmentLogTitle') }}</h1>
            <p style="color: var(--text-light)">{{ t('treatmentLogSubtitle') }}</p>
          </div>
          <div style="display: flex; gap: 12px;">
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="startBarcodeScanner('treatment')" class="btn-accent">
              📷 {{ t('btnScanBarcode') }}
            </button>
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="showTreatmentModal = true" class="btn-primary">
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
        <div class="glass-panel" style="overflow-x: auto;">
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
                <th>{{ t('colSafeHarvest') }}</th>
                <th>{{ t('colCompliance') }}</th>
                <th v-if="currentUser && currentUser.role !== 'read_only'">{{ t('colActions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="t_item in treatments" :key="t_item.id">
                <td><strong>{{ t_item.treatment_date }}</strong></td>
                <td>{{ formatTimeStr(t_item.start_time) }}</td>
                <td>{{ plots.find(p => p.id === t_item.plot_id)?.name }}</td>
                <td>{{ plots.find(p => p.id === t_item.plot_id)?.area_hectares }} ha</td>
                <td>
                  {{ pesticides.find(p => p.registration_number === t_item.registration_number)?.commercial_name }} 
                  <small style="display: block; color: var(--text-light);">Reg: {{ t_item.registration_number }}</small>
                </td>
                <td>{{ t_item.dosage_per_hectare }} kg-l/ha</td>
                <td>{{ t_item.total_quantity_used }} kg-l</td>
                <td>{{ t_item.target_pest }}</td>
                <td>{{ operators.find(o => o.id === t_item.operator_id)?.name }}</td>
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
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 30px;">
          <div>
            <h1 style="color: var(--primary-dark)">{{ t('inventoryTitle') }}</h1>
            <p style="color: var(--text-light)">{{ t('inventorySubtitle') }}</p>
          </div>
          <div style="display: flex; gap: 12px; flex-wrap: wrap;">
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="startBarcodeScanner('purchase')" class="btn-accent" style="display: inline-flex; align-items: center; gap: 8px;">
              📷 {{ currentLang === 'it' ? 'Registra Acquisto con barcode' : 'Register Purchase with barcode' }}
            </button>
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="showPurchaseModal = true; purchaseModalError = ''; purchaseModalSuccess = ''; purchaseForm = { purchase_date: new Date().toISOString().split('T')[0], registration_number: null, purchased_quantity: 0, invoice_number: '' }; pesticideSearch = ''" class="btn-primary">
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

        <!-- Sezione Inferiore: Registro Acquisti Recenti (Visibile a tutti) -->
        <div class="glass-panel">
          <h2 style="color: var(--primary-dark); margin-bottom: 16px;">{{ t('recentPurchases') }}</h2>
          <table v-if="purchases.length > 0">
            <thead>
              <tr>
                <th>{{ t('colDate') }}</th>
                <th>{{ t('colProduct') }}</th>
                <th>{{ t('colTotalQty') }}</th>
                <th>{{ t('colInvoiceNum') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in purchases" :key="p.id">
                <td>{{ p.purchase_date }}</td>
                <td>
                  {{ pesticides.find(pest => pest.registration_number === p.registration_number)?.commercial_name || 'Pesticide ' + p.registration_number }}
                </td>
                <td>{{ p.purchased_quantity }} kg-l</td>
                <td>{{ p.invoice_number }}</td>
              </tr>
            </tbody>
          </table>
          <p v-else style="text-align: center; padding: 20px; color: var(--text-light)">{{ t('noPurchasesYet') }}</p>
        </div>
      </div>

      <!-- TAB 4: MASTER DATA -->
      <div v-if="activeTab === 'masterdata'" class="animated-fade-in">
        <h1 style="color: var(--primary-dark); margin-bottom: 30px;">{{ t('masterDataTitle') }}</h1>
 
        <!-- Sub Tabs inside Master Data -->
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 30px;">
          <!-- 1. Plots -->
          <div class="glass-panel">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px;">
              <h2 style="color: var(--primary-dark)">{{ t('plotsLabel') }}</h2>
              <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="openAddPlotModal" style="color: var(--primary); font-weight: 600; background: none; border: none; cursor: pointer;">+ {{ t('btnAdd') }}</button>
            </div>
            <div v-for="p in plots" :key="p.id" style="padding: 12px; border: 1px solid var(--border); border-radius: var(--radius-sm); margin-bottom: 8px; background: white; display: flex; justify-content: space-between; align-items: flex-start;">
              <div>
                <strong>{{ p.name }}</strong> ({{ p.area_hectares }} ha)
                <div style="font-size: 13px; color: var(--text-light); margin-top: 4px;">
                  {{ t('cadastreLabel') }} {{ t('sheetLabel') }} {{ p.cadastral_sheet }}, {{ t('parcelLabel') }} {{ p.cadastral_parcel }}
                </div>
                <div v-if="p.gsaa_code" style="font-size: 12px; color: var(--primary); margin-top: 2px;">
                  {{ t('gsaaLabel') }} {{ p.gsaa_code }}
                </div>
                <div v-if="p.wkt_geom" style="margin-top: 6px; display: flex; align-items: center; gap: 12px; flex-wrap: wrap;">
                  <button @click="viewPlotMap(p)" style="background: none; border: none; cursor: pointer; padding: 0; font-size: 12px; color: var(--primary); font-weight: 600; display: inline-flex; align-items: center; gap: 4px;">
                    🗺️ {{ currentLang === 'it' ? 'Mostra Confini Mappa' : 'Show Map Boundaries' }}
                  </button>
                  <a :href="getGoogleMapsLinkForWKT(p.wkt_geom)" target="_blank" style="text-decoration: none; font-size: 12px; color: var(--text-light); display: inline-flex; align-items: center; gap: 4px;">
                    ↗️ Google Maps
                  </a>
                </div>
              </div>
              <div v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" style="display: flex; gap: 8px;">
                <button @click="editPlot(p)" style="background: none; border: none; cursor: pointer; font-size: 14px;" :title="currentLang === 'it' ? 'Modifica' : 'Edit'">✏️</button>
                <button @click="deletePlot(p.id)" style="background: none; border: none; cursor: pointer; font-size: 14px;" :title="currentLang === 'it' ? 'Elimina' : 'Delete'">🗑️</button>
              </div>
            </div>
          </div>
 
          <!-- 2. Operators -->
          <div class="glass-panel">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px;">
              <h2 style="color: var(--primary-dark)">{{ t('operatorsLabel') }}</h2>
              <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="showOperatorModal = true" style="color: var(--primary); font-weight: 600; background: none; border: none; cursor: pointer;">+ {{ t('btnAdd') }}</button>
            </div>
            <div v-for="o in operators" :key="o.id" style="padding: 12px; border: 1px solid var(--border); border-radius: var(--radius-sm); margin-bottom: 8px; background: white;">
              <strong>{{ o.name }}</strong>
              <div style="font-size: 13px; color: var(--text-light); margin-top: 4px;">
                {{ t('licenseLabel') }} {{ o.license_number }}
              </div>
              <div style="font-size: 13px; margin-top: 2px;" :class="new Date(o.license_expiration_date) < new Date() ? 'badge-danger' : 'badge-success'">
                {{ t('expiresLabel') }} {{ o.license_expiration_date }}
              </div>
            </div>
          </div>
 
          <!-- 3. Sprayers -->
          <div class="glass-panel">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px;">
              <h2 style="color: var(--primary-dark)">{{ t('sprayersLabel') }}</h2>
              <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="showSprayerModal = true" style="color: var(--primary); font-weight: 600; background: none; border: none; cursor: pointer;">+ {{ t('btnAdd') }}</button>
            </div>
            <div v-for="s in sprayers" :key="s.id" style="padding: 12px; border: 1px solid var(--border); border-radius: var(--radius-sm); margin-bottom: 8px; background: white;">
              <strong>{{ s.brand }} {{ s.model }}</strong>
              <div style="font-size: 13px; color: var(--text-light); margin-top: 4px;">
                {{ t('lastCalibrationLabel') }} {{ s.last_calibration_date }}
              </div>
              <div style="font-size: 12px; color: var(--primary); margin-top: 2px;">
                {{ t('avgVolumeLabel') }} {{ s.average_water_volume }} l/ha
              </div>
            </div>
          </div>
        </div>
 
        <!-- Catalog panel (full width) in basso -->
        <div class="glass-panel" style="margin-top: 30px;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 12px;">
            <div>
              <h2 style="color: var(--primary-dark)">{{ t('catalogTitle') }}</h2>
              <p style="color: var(--text-light); font-size: 13px; margin-top: 4px;">
                {{ t('catalogTotal', { total: totalPesticidesCount }) }} - {{ t('catalogShowing', { count: limitedCatalog.length }) }}
              </p>
            </div>
            <div style="width: 350px; max-width: 100%;">
              <input v-model="catalogSearch" type="text" :placeholder="t('catalogSearchPlaceholder')" style="margin: 0; padding: 10px 14px;" />
            </div>
          </div>
 
          <div style="overflow-x: auto; max-height: 450px;">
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
          </div>
        </div>

        <!-- EPPO Catalog panel (full width) in basso -->
        <div class="glass-panel" style="margin-top: 30px;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 12px;">
            <div>
              <h2 style="color: var(--primary-dark)">🌱 {{ t('eppoCatalogTitle') }}</h2>
              <p style="color: var(--text-light); font-size: 13px; margin-top: 4px;">
                {{ t('catalogTotal', { total: masterdataEppoResults.length }) }} {{ currentLang === 'it' ? 'codici EPPO trovati' : 'EPPO codes found' }}
              </p>
            </div>
            <div style="display: flex; gap: 10px; width: 500px; max-width: 100%; flex-wrap: wrap;">
              <select v-model="masterdataEppoType" style="flex: 1; min-width: 160px; margin: 0; padding: 10px 14px; border: 1px solid var(--border); border-radius: var(--radius-sm); background-color: var(--bg-input); font-size: 14px;">
                <option value="">{{ currentLang === 'it' ? 'Tutte le tipologie' : 'All types' }}</option>
                <option value="crop">{{ currentLang === 'it' ? 'Colture (🌱)' : 'Crops (🌱)' }}</option>
                <option value="pest">{{ currentLang === 'it' ? 'Avversità (🦠/🐛/🍄)' : 'Pests (🦠/🐛/🍄)' }}</option>
              </select>
              <input v-model="masterdataEppoSearch" type="text" :placeholder="t('eppoSearchPlaceholder')" style="flex: 2; min-width: 200px; margin: 0; padding: 10px 14px;" />
            </div>
          </div>

          <div style="overflow-x: auto; max-height: 400px;">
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

      <!-- TAB 5: DATA IMPORT -->
      <div v-if="activeTab === 'settings' && currentUser && currentUser.role === 'admin'" class="animated-fade-in">
        <h1 style="color: var(--primary-dark); margin-bottom: 30px;">{{ t('settingsTitle') }}</h1>
        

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
        <h1 style="color: var(--primary-dark); margin-bottom: 30px;">{{ t('adminTitle') }}</h1>
        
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
                      <th>{{ currentLang === 'it' ? 'Stato' : 'Status' }}</th>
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
      <div class="modal-content glass-panel" style="width: 450px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ t('modalOperatorTitle') }}</h2>
        <form @submit.prevent="submitOperator">
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldFullName') }}</label>
            <input v-model="operatorForm.name" type="text" required />
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldLicenseNum') }}</label>
            <input v-model="operatorForm.license_number" type="text" required />
          </div>
          <div style="margin-bottom: 20px;">
            <label>{{ t('fieldLicenseExp') }}</label>
            <input v-model="operatorForm.license_expiration_date" type="date" required />
          </div>
          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <button type="button" @click="showOperatorModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSave') }}</button>
          </div>
        </form>
      </div>
    </div>

    <!-- MODAL 3: ADD SPRAYER -->
    <div v-if="showSprayerModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 450px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ t('modalSprayerTitle') }}</h2>
        <form @submit.prevent="submitSprayer">
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldBrand') }}</label>
            <input v-model="sprayerForm.brand" type="text" required />
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldModel') }}</label>
            <input v-model="sprayerForm.model" type="text" required />
          </div>
          <div style="margin-bottom: 12px;">
            <label>{{ t('fieldLastCalibration') }}</label>
            <input v-model="sprayerForm.last_calibration_date" type="date" required />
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
          <div style="margin-bottom: 20px;">
            <label>{{ t('fieldWktGeom') }}</label>
            <textarea v-model="plotForm.wkt_geom" :placeholder="t('fieldWktPlaceholder')" rows="3"></textarea>
          </div>
          <div style="display: flex; justify-content: flex-end; gap: 12px;">
            <button type="button" @click="showPlotModal = false" class="btn-secondary">{{ t('btnCancel') }}</button>
            <button type="submit" class="btn-primary">{{ t('btnSavePlot') }}</button>
          </div>
        </form>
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
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ t('modalPurchaseTitle') }}</h2>
        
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

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 20px;">
            <div>
              <label>{{ t('fieldQtyPurchased') }}</label>
              <input v-model="purchaseForm.purchased_quantity" type="number" step="0.01" required />
            </div>
            <div>
              <label>{{ t('fieldInvoiceNumber') }}</label>
              <input v-model="purchaseForm.invoice_number" type="text" required />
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
              <label>{{ t('fieldLandPlot') }}</label>
              <select v-model="treatmentForm.plot_id" required>
                <option value="" disabled>Select plot...</option>
                <option v-for="p in plots" :key="p.id" :value="p.id">{{ p.name }} ({{ p.area_hectares }} ha)</option>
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

          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 10px;">
            <div>
              <label>{{ t('fieldTreatmentDate') }}</label>
              <input v-model="treatmentForm.treatment_date" type="date" required />
            </div>
            <div>
              <label>{{ t('fieldStartTime') }}</label>
              <input v-model="treatmentForm.start_time" type="time" />
            </div>
          </div>

          <div style="margin-bottom: 10px; position: relative;">
            <label>{{ t('fieldPesticideSearch') }}</label>
            <input v-model="pesticideSearch" @input="searchPesticides(pesticideSearch)" type="text" :placeholder="t('fieldBrandPlaceholder')" />
            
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
                @blur="setTimeout(() => showPestDropdown = false, 250)"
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
                @input="searchEPPOCodes(treatmentForm.eppo_crop_code)"
                @focus="showEppoDropdown = true"
                @blur="setTimeout(() => showEppoDropdown = false, 250)"
                type="text" 
                :placeholder="t('fieldEppoPlaceholder')" 
                required 
              />
              <div v-if="selectedEppoCropName" style="font-size: 11px; color: var(--primary-dark); margin-top: 4px; font-weight: 500;">
                🌱 {{ selectedEppoCropName }}
              </div>
              
              <div v-if="showEppoDropdown && eppoSearchResults.length > 0" class="glass-panel" style="position: absolute; width: 100%; z-index: 30; max-height: 140px; overflow-y: auto; padding: 4px; background: white; border: 1px solid var(--border); border-radius: 4px; box-shadow: 0 4px 10px rgba(0,0,0,0.15);">
                <div v-for="item in eppoSearchResults" :key="item.code" @mousedown="selectEPPOCode(item)" style="padding: 6px 8px; cursor: pointer; border-bottom: 1px solid var(--border); font-size: 12px; color: var(--text);">
                  <strong>{{ item.code }}</strong> - {{ item.italian_name || item.english_name }} <span style="font-style: italic; color: var(--text-light);">({{ item.scientific_name }})</span>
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
              <label>{{ t('fieldBbchStage') }}</label>
              <input v-model="treatmentForm.bbch_stage" type="text" :placeholder="t('fieldBbchPlaceholder')" />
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
            <button type="submit" class="btn-primary" :disabled="isPesticideRevoked || isOperatorLicenseExpired">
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
  </template>
</div>
</template>

<style scoped>
/* App.vue specific tweaks if necessary, main styles are in global style.css */
</style>
