package models

import (
	"time"
)

type Farm struct {
	ID           string    `json:"id"`
	CompanyName  string    `json:"company_name"`
	VatNumber    string    `json:"vat_number"`
	TaxCode      string    `json:"tax_code"`
	OwnerName    string    `json:"owner_name"`
	Address      string    `json:"address"`
	Municipality string    `json:"municipality"`
	PostalCode   string    `json:"postal_code"`
	Province     string    `json:"province"`
	CreatedAt    time.Time `json:"created_at"`
}

type Operator struct {
	ID                     string    `json:"id"`
	FarmID                 string    `json:"farm_id"`
	Name                   string    `json:"name"`
	LicenseNumber          string    `json:"license_number"`
	LicenseExpirationDate  string    `json:"license_expiration_date"` // YYYY-MM-DD
	CreatedAt              time.Time `json:"created_at"`
}

type Sprayer struct {
	ID                  string    `json:"id"`
	FarmID              string    `json:"farm_id"`
	Brand               string    `json:"brand"`
	Model               string    `json:"model"`
	LastCalibrationDate string    `json:"last_calibration_date"` // YYYY-MM-DD
	AverageWaterVolume  float64   `json:"average_water_volume"`  // liters/ha
	CreatedAt           time.Time `json:"created_at"`
}

type Plot struct {
	ID              string    `json:"id"`
	FarmID          string    `json:"farm_id"`
	GsaaCode        string    `json:"gsaa_code"`
	Name            string    `json:"name"`
	Municipality    string    `json:"municipality"`
	CadastralSheet  string    `json:"cadastral_sheet"`
	CadastralParcel string    `json:"cadastral_parcel"`
	AreaHectares    float64   `json:"area_hectares"`
	WKTGeom         string    `json:"wkt_geom,omitempty"` // Well-Known Text representation of the polygon (e.g. POLYGON((...)))
	CreatedAt       time.Time `json:"created_at"`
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
	CreatedAt          time.Time `json:"created_at"`
}

type Treatment struct {
	ID                       string    `json:"id"`
	FarmID                   string    `json:"farm_id"`
	PlotID                   string    `json:"plot_id"`
	OperatorID               string    `json:"operator_id"`
	SprayerID                string    `json:"sprayer_id"`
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
	AlertLicenseExpired bool   `json:"alert_license_expired,omitempty"`
	AlertLateRecording  bool   `json:"alert_late_recording,omitempty"`
	SafeHarvestDate     string `json:"safe_harvest_date,omitempty"` // TreatmentDate + safety_interval_days
}

type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phone_number"`
	Role        string    `json:"role"` // admin, owner, operator, read_only
	CreatedAt   time.Time `json:"created_at"`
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
