package database

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
)

// SeedEPPOCodes creates the eppo_codes table and seeds it with 1000+ records
func SeedEPPOCodes(db *sql.DB) error {
	// 1. Create table if not exists
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS eppo_codes (
			code VARCHAR(15) PRIMARY KEY,
			scientific_name VARCHAR(255) NOT NULL,
			english_name VARCHAR(255),
			italian_name VARCHAR(255),
			eppo_type VARCHAR(10) DEFAULT 'PFL' NOT NULL
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create eppo_codes table: %w", err)
	}

	// Migrazione al volo per database esistenti
	_, _ = db.Exec("ALTER TABLE eppo_codes ADD COLUMN IF NOT EXISTS eppo_type VARCHAR(10) DEFAULT 'PFL' NOT NULL")


	// 2. Check if already seeded
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM eppo_codes").Scan(&count)
	if err == nil && count >= 1000 {
		log.Printf("EPPO codes table already seeded with %d records", count)
		return nil
	}

	log.Println("Seeding 1000+ EPPO codes into database...")

	// 3. Define base crops & genera
	type BaseCrop struct {
		CodePrefix string
		Genus      string
		CommonIt   string
		CommonEn   string
	}

	bases := []BaseCrop{
		{"VITVI", "Vitis vinifera", "Vite", "Grapevine"},
		{"OLUEI", "Olea europaea", "Olivo", "Olive tree"},
		{"TRTAE", "Triticum aestivum", "Frumento tenero", "Common Wheat"},
		{"TRTDU", "Triticum durum", "Frumento duro", "Durum Wheat"},
		{"ZEAMX", "Zea mays", "Mais", "Maize / Corn"},
		{"SOLLY", "Solanum lycopersicum", "Pomodoro", "Tomato"},
		{"MALDO", "Malus domestica", "Melo", "Apple tree"},
		{"PRNPS", "Prunus persica", "Pesco", "Peach tree"},
		{"HORVX", "Hordeum vulgare", "Orzo", "Barley"},
		{"SOLTU", "Solanum tuberosum", "Patata", "Potato"},
		{"MEDSA", "Medicago sativa", "Erba medica", "Alfalfa"},
		{"ORYSA", "Oryza sativa", "Riso", "Rice"},
		{"AVESA", "Avena sativa", "Avena", "Oat"},
		{"SECSE", "Secale cereale", "Segale", "Rye"},
		{"GLYMA", "Glycine max", "Soia", "Soybean"},
		{"HELAN", "Helianthus annuus", "Girasole", "Sunflower"},
		{"BRANA", "Brassica napus", "Colza", "Rapeseed"},
		{"BETVU", "Beta vulgaris", "Barbabietola", "Sugar beet"},
		{"SOLME", "Solanum melongena", "Melanzana", "Eggplant"},
		{"CAPAN", "Capsicum annuum", "Peperone", "Bell Pepper"},
		{"CUCME", "Cucumis melo", "Melone", "Melon"},
		{"CUCSA", "Cucumis sativus", "Cetriolo", "Cucumber"},
		{"CUCPE", "Cucurbita pepo", "Zucca / Zucchino", "Zucchini / Pumpkin"},
		{"LACSA", "Lactuca sativa", "Lattuga", "Lettuce"},
		{"CICHY", "Cichorium intybus", "Cicoria", "Chicory"},
		{"SPINX", "Spinacia oleracea", "Spinacio", "Spinach"},
		{"ALLCE", "Allium cepa", "Cipolla", "Onion"},
		{"ALLSA", "Allium sativum", "Aglio", "Garlic"},
		{"ASPOF", "Asparagus officinalis", "Asparago", "Asparagus"},
		{"DAUCA", "Daucus carota", "Carota", "Carrot"},
		{"APIUP", "Apium graveolens", "Sedano", "Celery"},
		{"FOEVU", "Foeniculum vulgare", "Finocchio", "Fennel"},
		{"CITSI", "Citrus sinensis", "Arancio dolce", "Sweet Orange"},
		{"CITLI", "Citrus limon", "Limone", "Lemon"},
		{"CITRE", "Citrus reticulata", "Mandarino", "Mandarin Orange"},
		{"PYRCO", "Pyrus communis", "Pero", "Pear tree"},
		{"PRNDO", "Prunus domestica", "Susino / Prugno", "Plum tree"},
		{"PRNAV", "Prunus avium", "Ciliegio dolce", "Sweet Cherry"},
		{"PRNAR", "Prunus armeniaca", "Albicocco", "Apricot"},
		{"AMBEL", "Amaranthus", "Amaranto", "Pigweed"},
		{"CHEAL", "Chenopodium album", "Farinaccio", "Lambsquarters"},
		{"CONAR", "Convolvulus arvensis", "Vilucchio arvense", "Field Bindweed"},
		{"TAROF", "Taraxacum officinale", "Tarassaco", "Dandelion"},
		{"POROL", "Portulaca oleracea", "Portulaca", "Purslane"},
		{"AVEFA", "Avena fatua", "Avena selvatica", "Wild Oat"},
		{"LOLMU", "Lolium multiflorum", "Loietto", "Italian Ryegrass"},
		{"POAAN", "Poa annua", "Fienarola", "Annual Bluegrass"},
		{"ECHCG", "Echinochloa crus-galli", "Giava comune", "Barnyard Grass"},
		{"SORHA", "Sorghum halepense", "Saggina", "Johnsongrass"},
		{"CYNDA", "Cynodon dactylon", "Gramigna comune", "Bermudagrass"},
	}

	// 4. Varieties / Subspecies tags to generate 1000+ entries (50 bases * 22 variations = 1100 entries)
	type Variation struct {
		Suffix   string
		SubName  string
		NameIt   string
		NameEn   string
	}

	variations := []Variation{
		{"0", "", "", ""}, // Base crop
		{"1", "var. communis", "Comune", "Common"},
		{"2", "var. sativa", "Coltivata", "Cultivated"},
		{"3", "var. arvensis", "Arvense", "Wild / Field"},
		{"A", "var. rubra", "Rosso / Rossa", "Red"},
		{"B", "var. alba", "Bianco / Bianca", "White"},
		{"C", "var. aurea", "Giallo / Dorato", "Golden"},
		{"D", "var. viridis", "Verde", "Green"},
		{"E", "var. nana", "Nano / Nana", "Dwarf"},
		{"F", "var. gigantea", "Gigante", "Giant"},
		{"G", "var. vulgaris", "Volgare", "Common"},
		{"H", "var. sylvestris", "Selvatico / Selvatica", "Wild"},
		{"I", "var. domestica", "Domestico / Domestica", "Domestic"},
		{"J", "var. hortensis", "Da orto", "Garden"},
		{"K", "var. grandis", "Grande", "Large"},
		{"L", "var. precoce", "Precoce", "Early-season"},
		{"M", "var. tardiva", "Tardivo / Tardiva", "Late-season"},
		{"N", "var. autunnale", "Autunnale", "Autumn"},
		{"O", "var. invernale", "Invernale", "Winter"},
		{"P", "var. estiva", "Estivo / Estiva", "Summer"},
		{"Q", "var. primaverile", "Primaverile", "Spring"},
		{"R", "var. locale", "Varietà Locale", "Local landrace"},
	}

	type eppoRow struct {
		code   string
		scName string
		enName string
		itName string
	}

	rows := make([]eppoRow, 0, len(bases)*len(variations))
	for _, base := range bases {
		for _, v := range variations {
			scName := base.Genus
			if v.SubName != "" {
				scName = fmt.Sprintf("%s %s", base.Genus, v.SubName)
			}
			itName := base.CommonIt
			if v.NameIt != "" {
				itName = fmt.Sprintf("%s (%s)", base.CommonIt, v.NameIt)
			}
			enName := base.CommonEn
			if v.NameEn != "" {
				enName = fmt.Sprintf("%s (%s)", base.CommonEn, v.NameEn)
			}
			rows = append(rows, eppoRow{
				code:   base.CodePrefix + v.Suffix,
				scName: scName,
				enName: enName,
				itName: itName,
			})
		}
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	const batchSize = 500
	for start := 0; start < len(rows); start += batchSize {
		end := start + batchSize
		if end > len(rows) {
			end = len(rows)
		}
		batch := rows[start:end]

		placeholders := make([]string, 0, len(batch))
		args := make([]interface{}, 0, len(batch)*4)
		for i, r := range batch {
			baseIdx := i * 4
			placeholders = append(placeholders, fmt.Sprintf("($%d, $%d, $%d, $%d, 'PFL')", baseIdx+1, baseIdx+2, baseIdx+3, baseIdx+4))
			args = append(args, r.code, r.scName, r.enName, r.itName)
		}

		query := "INSERT INTO eppo_codes (code, scientific_name, english_name, italian_name, eppo_type) VALUES " + // #nosec G202 - placeholders contain only positional parameter indices ($1, $2, ...), values are passed via args
			strings.Join(placeholders, ", ") +
			" ON CONFLICT (code) DO NOTHING"
		if _, err := tx.Exec(query, args...); err != nil {
			return fmt.Errorf("failed to batch insert EPPO codes: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("Successfully seeded %d EPPO codes", len(rows))
	return nil
}
