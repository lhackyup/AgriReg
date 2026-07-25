<script setup>
import { ref, onMounted, computed, watch } from 'vue'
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
    fieldQtyPurchased: 'Quantità acquistata (kg o litri) *',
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
const showTreatmentModal = ref(false)
const showBarcodeModal = ref(false)
const barcodeScannerContext = ref('treatment') // 'treatment' or 'mapping'
const showUserModal = ref(false)
const editingTreatmentId = ref('')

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
      
      // Load data
      await fetchData()
    } else {
      const err = await res.json()
      authError.value = err.error || 'Login failed'
    }
  } catch (err) {
    authError.value = 'Failed to connect to authentication server'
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
      token.value = data.token
      currentUser.value = data.user
      localStorage.setItem('token', data.token)
      localStorage.setItem('user', JSON.stringify(data.user))
      
      // Reset forms
      registerEmail.value = ''
      registerPhone.value = ''
      registerPassword.value = ''
      showRegisterForm.value = false
      
      // Load data
      await fetchData()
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
    const res = await fetch(`${API_URL}/eppo?q=${encodeURIComponent(q)}`)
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
  if (token.value) {
    await fetchData()
    await fetchMasterdataEPPOCodes()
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

async function submitPlot() {
  try {
    const data = { ...plotForm.value, farm_id: selectedFarmId.value }
    if (data.wkt_geom === '') delete data.wkt_geom
    const res = await fetch(`${API_URL}/plots`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    if (res.ok) {
      showPlotModal.value = false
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
  <!-- Authentication Screen -->
  <div v-if="!token" class="auth-wrapper" style="display: flex; align-items: center; justify-content: center; min-height: 100vh; background: radial-gradient(circle at center, #1b4324, #0a1c10); padding: 20px;">
    <div class="glass-panel" style="width: 100%; max-width: 400px; padding: 32px; border-radius: 16px; border: 1px solid rgba(255,255,255,0.1); backdrop-filter: blur(12px); background: rgba(255, 255, 255, 0.05); color: white;">
      
      <!-- Language Selector -->
      <div style="display: flex; justify-content: flex-end; gap: 8px; margin-bottom: 24px; padding-bottom: 12px; border-bottom: 1px solid rgba(255,255,255,0.1)">
        <button @click="changeLanguage('it')" :style="{ color: currentLang === 'it' ? 'var(--secondary)' : 'white', fontWeight: currentLang === 'it' ? 'bold' : 'normal' }" style="background: none; border: none; font-size: 14px; cursor: pointer;">
          🇮🇹 IT
        </button>
        <span style="color: rgba(255,255,255,0.3)">|</span>
        <button @click="changeLanguage('en')" :style="{ color: currentLang === 'en' ? 'var(--secondary)' : 'white', fontWeight: currentLang === 'en' ? 'bold' : 'normal' }" style="background: none; border: none; font-size: 14px; cursor: pointer;">
          🇬🇧 EN
        </button>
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
          <a href="#" @click.prevent="showRegisterForm = true; authError = ''" style="color: var(--secondary); font-weight: 600; text-decoration: underline;">{{ t('btnGoToRegister') }}</a>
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
          <a href="#" @click.prevent="showRegisterForm = false; authError = ''" style="color: var(--secondary); font-weight: 600; text-decoration: underline;">{{ t('btnGoToLogin') }}</a>
        </p>
      </form>
    </div>
  </div>

  <!-- Authenticated Application UI -->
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
        <div class="nav-item" :class="{ active: activeTab === 'settings' }" @click="activeTab = 'settings'; isSidebarOpen = false">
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
          <div style="display: flex; gap: 12px;">
            <button v-if="currentUser && currentUser.role !== 'read_only'" @click="showPurchaseModal = true" class="btn-primary">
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
              <button v-if="currentUser && (currentUser.role === 'admin' || currentUser.role === 'owner')" @click="showPlotModal = true" style="color: var(--primary); font-weight: 600; background: none; border: none; cursor: pointer;">+ {{ t('btnAdd') }}</button>
            </div>
            <div v-for="p in plots" :key="p.id" style="padding: 12px; border: 1px solid var(--border); border-radius: var(--radius-sm); margin-bottom: 8px; background: white;">
              <strong>{{ p.name }}</strong> ({{ p.area_hectares }} ha)
              <div style="font-size: 13px; color: var(--text-light); margin-top: 4px;">
                {{ t('cadastreLabel') }} {{ t('sheetLabel') }} {{ p.cadastral_sheet }}, {{ t('parcelLabel') }} {{ p.cadastral_parcel }}
              </div>
              <div v-if="p.gsaa_code" style="font-size: 12px; color: var(--primary); margin-top: 2px;">
                {{ t('gsaaLabel') }} {{ p.gsaa_code }}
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
            <div style="width: 350px; max-width: 100%;">
              <input v-model="masterdataEppoSearch" type="text" :placeholder="t('eppoSearchPlaceholder')" style="margin: 0; padding: 10px 14px;" />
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
      <div v-if="activeTab === 'settings'" class="animated-fade-in">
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
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ t('modalPlotTitle') }}</h2>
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

    <!-- MODAL 5: LOG PURCHASE -->
    <div v-if="showPurchaseModal" class="modal-overlay">
      <div class="modal-content glass-panel" style="width: 450px;">
        <h2 style="color: var(--primary-dark); margin-bottom: 20px;">{{ t('modalPurchaseTitle') }}</h2>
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
            {{ barcodeScannerContext === 'mapping' ? t('btnCheckBarcode') : (currentLang === 'it' ? 'Registra Trattamento' : 'Log Treatment') }}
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
