package models

import (
	"time"
)

type Farm struct {
	ID                  string    `json:"id"`
	CompanyName         string    `json:"company_name"`
	VatNumber           string    `json:"vat_number"`
	TaxCode             string    `json:"tax_code"`
	OwnerName           string    `json:"owner_name"`
	Address             string    `json:"address"`
	Municipality        string    `json:"municipality"`
	PostalCode          string    `json:"postal_code"`
	Province            string    `json:"province"`
	SianStatus          string    `json:"sian_status,omitempty"`
	SianLastSync        string    `json:"sian_last_sync,omitempty"`
	PacIban             string    `json:"pac_iban,omitempty"`
	LegalRepresentative string    `json:"legal_representative,omitempty"`
	ReaNumber           string    `json:"rea_number,omitempty"`
	FarmType            string    `json:"farm_type"` // professional, hobbyist
	CreatedAt           time.Time `json:"created_at"`
}

type Operator struct {
	ID                         string    `json:"id"`
	FarmID                     string    `json:"farm_id"`
	Name                       string    `json:"name"`
	LicenseNumber              string    `json:"license_number"`
	LicenseExpirationDate      string    `json:"license_expiration_date"` // YYYY-MM-DD
	FiscalCode                 string    `json:"fiscal_code"`
	PhoneNumber                string    `json:"phone_number"`
	Email                      string    `json:"email"`
	OperatorType               string    `json:"operator_type"` // titolare, dipendente, collaboratore, contoterzista
	LicenseIssuanceDate        string    `json:"license_issuance_date,omitempty"` // YYYY-MM-DD
	LicenseAttachmentPath      string    `json:"license_attachment_path,omitempty"`
	MedicalExpirationDate      string    `json:"medical_expiration_date,omitempty"` // YYYY-MM-DD
	SafetyCourseExpirationDate string    `json:"safety_course_expiration_date,omitempty"` // YYYY-MM-DD
	NoLicensePfnpo             bool      `json:"no_license_pfnpo"`
	IsActive                   bool      `json:"is_active"`
	CreatedAt                  time.Time `json:"created_at"`
}

type Sprayer struct {
	ID                  string    `json:"id"`
	FarmID              string    `json:"farm_id"`
	Brand               string    `json:"brand"`
	Model               string    `json:"model"`
	LastCalibrationDate string    `json:"last_calibration_date"` // YYYY-MM-DD
	AverageWaterVolume  float64   `json:"average_water_volume"`  // liters/ha
	SprayerType         string    `json:"sprayer_type"`
	TankCapacityLiters  float64   `json:"tank_capacity_liters"`
	SerialNumber        string    `json:"serial_number"`
	CalibrationCertificateNum string `json:"calibration_certificate_num"`
	NextCalibrationDate string    `json:"next_calibration_date"` // YYYY-MM-DD
	CreatedAt           time.Time `json:"created_at"`
}

type Tractor struct {
	ID                       string    `json:"id"`
	FarmID                   string    `json:"farm_id"`
	Brand                    string    `json:"brand"`
	Model                    string    `json:"model"`
	LicensePlate             string    `json:"license_plate"`
	SerialNumber             string    `json:"serial_number"`
	Year                     int       `json:"year"`
	PowerHP                  float64   `json:"power_hp"`
	TractionType             string    `json:"traction_type"`
	FuelType                 string    `json:"fuel_type"`
	HourlyConsumption        float64   `json:"hourly_consumption"`
	InsuranceExpirationDate  string    `json:"insurance_expiration_date"` // YYYY-MM-DD
	LastRevisionDate         string    `json:"last_revision_date"`        // YYYY-MM-DD
	NextRevisionDate         string    `json:"next_revision_date"`        // YYYY-MM-DD
	UmaCode                  string    `json:"uma_code"`
	WorkingHours             float64   `json:"working_hours"`
	LastServiceHours         float64   `json:"last_service_hours"`
	NextServiceHours         float64   `json:"next_service_hours"`
	Status                   string    `json:"status"`
	CreatedAt                time.Time `json:"created_at"`
}

type Plot struct {
	ID                         string    `json:"id"`
	FarmID                     string    `json:"farm_id"`
	GsaaCode                   string    `json:"gsaa_code"`
	Name                       string    `json:"name"`
	Municipality               string    `json:"municipality"`
	CadastralSheet             string    `json:"cadastral_sheet"`
	CadastralParcel            string    `json:"cadastral_parcel"`
	AreaHectares               float64   `json:"area_hectares"`
	SoilType                   string    `json:"soil_type"`
	IrrigationType             string    `json:"irrigation_type"`
	CultivationRegime          string    `json:"cultivation_regime"`
	IsNitrateVulnerable        bool      `json:"is_nitrate_vulnerable"`
	PossessionType             string    `json:"possession_type,omitempty"`
	ContractRegistrationNumber string    `json:"contract_registration_number,omitempty"`
	ContractStartDate          string    `json:"contract_start_date,omitempty"`
	ContractEndDate            string    `json:"contract_end_date,omitempty"`
	WKTGeom                    string    `json:"wkt_geom,omitempty"` // Well-Known Text representation of the polygon (e.g. POLYGON((...)))
	CreatedAt                  time.Time `json:"created_at"`
}

type PlotCrop struct {
	ID           string    `json:"id"`
	PlotID       string    `json:"plot_id"`
	CropName     string    `json:"crop_name"`
	CropEPPOCode string    `json:"crop_eppo_code"`
	AreaHectares float64   `json:"area_hectares"`
	SowingDate   string    `json:"sowing_date"`            // YYYY-MM-DD
	HarvestDate  string    `json:"harvest_date,omitempty"` // YYYY-MM-DD
	Status       string    `json:"status"`                 // active, harvested
	WKTGeom      string    `json:"wkt_geom,omitempty"`     // Well-Known Text representation of the polygon (e.g. POLYGON((...)))
	CreatedAt    time.Time `json:"created_at"`
}

type Pesticide struct {
	RegistrationNumber   int       `json:"registration_number"`
	CommercialName       string    `json:"commercial_name"`
	ActiveSubstances     string    `json:"active_substances"`
	RegistrationDate     string    `json:"registration_date"` // YYYY-MM-DD
	RevocationDate       string    `json:"revocation_date"`   // YYYY-MM-DD, can be empty
	SafetyIntervalDays   int       `json:"safety_interval_days"`
	HazardClassification string    `json:"hazard_classification"`
	SafetyInstructions   string    `json:"safety_instructions"`
	LastUpdated          time.Time `json:"last_updated"`
}

type BarcodeMapping struct {
	Barcode            string    `json:"barcode"`
	RegistrationNumber int       `json:"registration_number"`
	CreatedAt          time.Time `json:"created_at"`
}

type Purchase struct {
	ID                 string    `json:"id"`
	FarmID             string    `json:"farm_id"`
	PurchaseDate       string    `json:"purchase_date"` // YYYY-MM-DD
	RegistrationNumber int       `json:"registration_number"`
	PurchasedQuantity  float64   `json:"purchased_quantity"`
	InvoiceNumber      string    `json:"invoice_number"`
	InvoiceAttachment  string    `json:"invoice_attachment_path"`
	Status             string    `json:"status"` // 'in_stock', 'removed', 'disposed'
	ExpirationDate     string    `json:"expiration_date"` // YYYY-MM-DD
	DischargeDate      string    `json:"discharge_date"`  // YYYY-MM-DD
	CreatedAt          time.Time `json:"created_at"`
}

type Treatment struct {
	ID                       string    `json:"id"`
	FarmID                   string    `json:"farm_id"`
	PlotID                   string    `json:"plot_id"`
	OperatorID               string    `json:"operator_id"`
	SprayerID                string    `json:"sprayer_id"`
	TractorID                string    `json:"tractor_id"`
	TreatmentDate            string    `json:"treatment_date"` // YYYY-MM-DD
	StartTime                string    `json:"start_time"`     // HH:MM
	RegistrationNumber       int       `json:"registration_number"`
	TotalQuantityUsed        float64   `json:"total_quantity_used"`
	DosagePerHectare         float64   `json:"dosage_per_hectare"`
	TargetPest               string    `json:"target_pest"`
	EppoCropCode             string    `json:"eppo_crop_code"`
	BbchStage                string    `json:"bbch_stage"`
	IsContractor             bool      `json:"is_contractor"`
	ContractorName           string    `json:"contractor_name"`
	ContractorAttachmentPath string    `json:"contractor_attachment_path"`
	Notes                    string    `json:"notes"`
	CreatedAt                time.Time `json:"created_at"`
	
	// Virtual fields for validation alerts
	AlertLicenseExpired    bool   `json:"alert_license_expired,omitempty"`
	AlertLateRecording     bool   `json:"alert_late_recording,omitempty"`
	AlertInvalidPossession bool   `json:"alert_invalid_possession,omitempty"`
	SafeHarvestDate        string `json:"safe_harvest_date,omitempty"` // TreatmentDate + safety_interval_days
}

type User struct {
	ID                 string    `json:"id"`
	Email              string    `json:"email"`
	PhoneNumber        string    `json:"phone_number"`
	Role               string    `json:"role"` // admin, owner, operator, read_only
	CreatedAt          time.Time `json:"created_at"`
	MustChangePassword bool      `json:"must_change_password"`
	IsApproved         bool      `json:"is_approved"`
}

type UserRegisterRequest struct {
	Email       string   `json:"email" binding:"required"`
	PhoneNumber string   `json:"phone_number" binding:"required"`
	Password    string   `json:"password" binding:"required"`
	Role        string   `json:"role" binding:"required"`
	FarmIDs     []string `json:"farm_ids,omitempty"`
}

type UserLoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserAuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type EPPOCode struct {
	Code           string `json:"code"`
	ScientificName string `json:"scientific_name"`
	EnglishName    string `json:"english_name"`
	ItalianName    string `json:"italian_name"`
	EppoType       string `json:"eppo_type"`
}

type LicenseActivateRequest struct {
	LicenseKey string `json:"license_key"`
}

type LicenseStatusResponse struct {
	Valid       bool      `json:"valid"`
	LicenseKey  string    `json:"license_key"`
	Status      string    `json:"status"`
	LastChecked time.Time `json:"last_checked"`
}

type WasteDisposal struct {
	ID               string    `json:"id"`
	FarmID           string    `json:"farm_id"`
	DisposalDate     string    `json:"disposal_date"` // YYYY-MM-DD
	CerCode          string    `json:"cer_code"`      // e.g. 15 01 10*
	WasteDescription string    `json:"waste_description"`
	Quantity         float64   `json:"quantity"`
	UnitOfMeasure    string    `json:"unit_of_measure"` // kg, liters, etc.
	FirNumber        string    `json:"fir_number"`
	CarrierName      string    `json:"carrier_name"`
	DisposalSite     string    `json:"disposal_site"`
	Notes            string    `json:"notes"`
	CreatedAt        time.Time `json:"created_at"`
}

type SianImport struct {
	ID                  string    `json:"id"`
	FarmID              string    `json:"farm_id"`
	ImportedBy          string    `json:"imported_by"`
	Filename            string    `json:"filename"`
	FileSize            int64     `json:"file_size"`
	ParsedPlotsCount    int       `json:"parsed_plots_count"`
	ParsedTractorsCount int       `json:"parsed_tractors_count"`
	PdfFilePath         string    `json:"pdf_file_path"`
	CreatedAt           time.Time `json:"created_at"`
}

type Harvest struct {
	ID                     string    `json:"id"`
	FarmID                 string    `json:"farm_id"`
	PlotID                 string    `json:"plot_id,omitempty"`
	PlotCropID             string    `json:"plot_crop_id,omitempty"`
	HarvestDate            string    `json:"harvest_date"` // YYYY-MM-DD
	CropName               string    `json:"crop_name"`
	RawQuantity            float64   `json:"raw_quantity"`
	RawUnit                string    `json:"raw_unit"`
	TransformedProduct     string    `json:"transformed_product,omitempty"`
	TransformedQuantity    float64   `json:"transformed_quantity,omitempty"`
	TransformedUnit        string    `json:"transformed_unit,omitempty"`
	TransformationLocation string    `json:"transformation_location,omitempty"`
	LotNumber              string    `json:"lot_number,omitempty"`
	Notes                  string    `json:"notes,omitempty"`
	CreatedAt              time.Time `json:"created_at"`
}

type AgronomicLog struct {
	ID                 string    `json:"id"`
	FarmID             string    `json:"farm_id"`
	PlotID             string    `json:"plot_id,omitempty"`
	OperatorID         string    `json:"operator_id,omitempty"`
	TractorID          string    `json:"tractor_id,omitempty"`
	LogDate            string    `json:"log_date"` // YYYY-MM-DD
	Category           string    `json:"category"` // fertilization, tillage, pruning, irrigation, sowing, observation
	OperationName      string    `json:"operation_name"`
	ProductOrMaterial  string    `json:"product_or_material,omitempty"`
	Quantity           float64   `json:"quantity,omitempty"`
	Unit               string    `json:"unit,omitempty"`
	NitrogenPct        float64   `json:"nitrogen_pct,omitempty"`
	FertilizerType     string    `json:"fertilizer_type,omitempty"` // organic, mineral
	DurationHours      float64   `json:"duration_hours,omitempty"`
	UpdateTractorHours bool      `json:"update_tractor_hours,omitempty"`
	Notes              string    `json:"notes,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

type MachineryMaintenance struct {
	ID                 string    `json:"id"`
	FarmID             string    `json:"farm_id"`
	TractorID          string    `json:"tractor_id,omitempty"`
	SprayerID          string    `json:"sprayer_id,omitempty"`
	MaintenanceDate    string    `json:"maintenance_date"` // YYYY-MM-DD
	MaintenanceType    string    `json:"maintenance_type"` // service, repair, inspection, calibration, insurance
	Description        string    `json:"description"`
	HoursAtMaintenance float64   `json:"hours_at_maintenance,omitempty"`
	NextServiceHours   float64   `json:"next_service_hours,omitempty"`
	NextDueDate        string    `json:"next_due_date,omitempty"` // YYYY-MM-DD
	CostEur            float64   `json:"cost_eur,omitempty"`
	Provider           string    `json:"provider,omitempty"`
	Notes              string    `json:"notes,omitempty"`
	UpdateMachinery    bool      `json:"update_machinery,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

type FarmTransaction struct {
	ID              string    `json:"id"`
	FarmID          string    `json:"farm_id"`
	PlotID          string    `json:"plot_id,omitempty"`
	TransactionDate string    `json:"transaction_date"` // YYYY-MM-DD
	TransactionType string    `json:"transaction_type"` // expense, income
	Category        string    `json:"category"`
	Description     string    `json:"description"`
	AmountEur       float64   `json:"amount_eur"`
	CropName        string    `json:"crop_name,omitempty"`
	Counterparty    string    `json:"counterparty,omitempty"`
	Notes           string    `json:"notes,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type McpToken struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	FarmID      string    `json:"farm_id,omitempty"`
	Name        string    `json:"name"`
	TokenPrefix string    `json:"token_prefix"`
	Scope       string    `json:"scope"` // read_only, read_write
	ExpiresAt   string    `json:"expires_at,omitempty"`
	LastUsedAt  string    `json:"last_used_at,omitempty"`
	RevokedAt   string    `json:"revoked_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	RawToken    string    `json:"raw_token,omitempty"` // Returned only once upon creation
}

type FieldTask struct {
	ID             string    `json:"id"`
	FarmID         string    `json:"farm_id"`
	PlotID         string    `json:"plot_id,omitempty"`
	AgronomicLogID string    `json:"agronomic_log_id,omitempty"`
	TaskNumber     int       `json:"task_number,omitempty"`
	Title          string    `json:"title"`
	Category       string    `json:"category"`
	Scope          string    `json:"scope,omitempty"`
	Priority       string    `json:"priority"` // high, medium, low
	Status         string    `json:"status"`   // todo, in_progress, completed
	DueLabel       string    `json:"due_label,omitempty"`
	DueDate        string    `json:"due_date,omitempty"` // YYYY-MM-DD
	ToolsMaterials string    `json:"tools_materials,omitempty"`
	Notes          string    `json:"notes,omitempty"`
	CompletedAt    string    `json:"completed_at,omitempty"` // YYYY-MM-DD
	CreatedAt      time.Time `json:"created_at"`
}
