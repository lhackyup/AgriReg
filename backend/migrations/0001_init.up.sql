-- Enable PostGIS extension
CREATE EXTENSION IF NOT EXISTS postgis;

-- 1. Farms Table
CREATE TABLE IF NOT EXISTS farms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_name VARCHAR(255) NOT NULL,
    vat_number VARCHAR(20) UNIQUE NOT NULL,
    tax_code VARCHAR(20) UNIQUE,
    owner_name VARCHAR(255) NOT NULL,
    address VARCHAR(255),
    municipality VARCHAR(100) NOT NULL,
    postal_code VARCHAR(10) NOT NULL,
    province VARCHAR(10) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. Operators Table
CREATE TABLE IF NOT EXISTS operators (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    license_number VARCHAR(50) NOT NULL,
    license_expiration_date DATE NOT NULL,
    fiscal_code VARCHAR(16),
    phone_number VARCHAR(50),
    email VARCHAR(255),
    operator_type VARCHAR(50) DEFAULT 'dipendente',
    license_issuance_date DATE,
    license_attachment_path VARCHAR(512),
    medical_expiration_date DATE,
    safety_course_expiration_date DATE,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 3. Sprayers Table
CREATE TABLE IF NOT EXISTS sprayers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
    brand VARCHAR(100) NOT NULL,
    model VARCHAR(100) NOT NULL,
    last_calibration_date DATE NOT NULL,
    average_water_volume NUMERIC(6,2), -- in liters/hectare
    sprayer_type VARCHAR(100),
    tank_capacity_liters NUMERIC(8,2),
    serial_number VARCHAR(100),
    calibration_certificate_num VARCHAR(100),
    next_calibration_date DATE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 4. Plots Table
CREATE TABLE IF NOT EXISTS plots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
    gsaa_code VARCHAR(100),
    name VARCHAR(150) NOT NULL,
    municipality VARCHAR(100) NOT NULL,
    cadastral_sheet VARCHAR(10) NOT NULL,
    cadastral_parcel VARCHAR(15) NOT NULL,
    area_hectares NUMERIC(8,4) NOT NULL,
    soil_type VARCHAR(50),
    irrigation_type VARCHAR(50),
    cultivation_regime VARCHAR(50),
    is_nitrate_vulnerable BOOLEAN DEFAULT FALSE,
    geom GEOMETRY(Polygon, 4326),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 4b. Plot Crops Table (Sub-plots / Cultivations)
CREATE TABLE IF NOT EXISTS plot_crops (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plot_id UUID REFERENCES plots(id) ON DELETE CASCADE,
    crop_name VARCHAR(255) NOT NULL,
    crop_eppo_code VARCHAR(50),
    area_hectares NUMERIC(8,4) NOT NULL CHECK (area_hectares > 0),
    sowing_date DATE,
    harvest_date DATE,
    status VARCHAR(20) NOT NULL CHECK (status IN ('active', 'harvested')) DEFAULT 'active',
    geom GEOMETRY(Polygon, 4326),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);


-- 5. Pesticides Reference Table (Populated from Open Data)
CREATE TABLE IF NOT EXISTS pesticides (
    registration_number INT PRIMARY KEY,
    commercial_name VARCHAR(255) NOT NULL,
    active_substances TEXT NOT NULL,
    registration_date DATE,
    revocation_date DATE,
    safety_interval_days INT NOT NULL DEFAULT 0,
    hazard_classification VARCHAR(100),
    safety_instructions TEXT,
    last_updated TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 6. Barcode to Pesticide Mappings
CREATE TABLE IF NOT EXISTS barcode_mappings (
    barcode VARCHAR(15) PRIMARY KEY,
    registration_number INT REFERENCES pesticides(registration_number) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 7. Pesticide Purchases
CREATE TABLE IF NOT EXISTS purchases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
    purchase_date DATE NOT NULL,
    registration_number INT REFERENCES pesticides(registration_number),
    purchased_quantity NUMERIC(8,2) NOT NULL,
    invoice_number VARCHAR(100) NOT NULL,
    invoice_attachment_path VARCHAR(512),
    status VARCHAR(20) NOT NULL DEFAULT 'in_stock' CHECK (status IN ('in_stock', 'removed', 'disposed')),
    expiration_date DATE,
    discharge_date DATE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 7b. Tractors Table
CREATE TABLE IF NOT EXISTS tractors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
    brand VARCHAR(100) NOT NULL,
    model VARCHAR(100) NOT NULL,
    license_plate VARCHAR(50),
    serial_number VARCHAR(100),
    year INT,
    power_hp NUMERIC(6,2),
    traction_type VARCHAR(50),
    fuel_type VARCHAR(50),
    hourly_consumption NUMERIC(6,2),
    insurance_expiration_date DATE,
    last_revision_date DATE,
    next_revision_date DATE,
    uma_code VARCHAR(100),
    working_hours NUMERIC(8,2) DEFAULT 0.0,
    last_service_hours NUMERIC(8,2),
    next_service_hours NUMERIC(8,2),
    status VARCHAR(50) DEFAULT 'Attivo',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 8. Treatment Logs
CREATE TABLE IF NOT EXISTS treatments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
    plot_id UUID REFERENCES plots(id),
    operator_id UUID REFERENCES operators(id),
    sprayer_id UUID REFERENCES sprayers(id),
    tractor_id UUID REFERENCES tractors(id) ON DELETE SET NULL,
    treatment_date DATE NOT NULL,
    start_time TIME,
    registration_number INT REFERENCES pesticides(registration_number) NOT NULL,
    total_quantity_used NUMERIC(8,3) NOT NULL,
    dosage_per_hectare NUMERIC(8,3) NOT NULL,
    target_pest VARCHAR(255) NOT NULL,
    eppo_crop_code VARCHAR(50) NOT NULL,
    bbch_stage VARCHAR(10) DEFAULT NULL,
    is_contractor BOOLEAN DEFAULT FALSE,
    contractor_name VARCHAR(255) DEFAULT NULL,
    contractor_attachment_path VARCHAR(512) DEFAULT NULL,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
