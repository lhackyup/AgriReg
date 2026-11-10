package importer

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"agrireg/backend/database"
)

// XMLName rappresenta l'elemento <name> all'interno del file XML EPPO
type XMLName struct {
	Fullname    string `xml:"fullname"`
	Lang        string `xml:"lang"`
	IsPreferred string `xml:"ispreferred,attr"`
	IsActive    string `xml:"isactive,attr"`
}

// XMLCode rappresenta l'elemento <code> all'interno del file XML EPPO
type XMLCode struct {
	ID       string    `xml:"id,attr"`
	IsActive string    `xml:"isactive,attr"`
	Type     string    `xml:"type,attr"`
	EppoCode string    `xml:"eppocode"`
	Names    []XMLName `xml:"names>name"`
}

// ImportEPPOCodesFromXML esegue il parsing in streaming di un file XML di codici EPPO
// e li inserisce/aggiorna nel database a blocchi transazionali. Carica solo quelli attivi.
func ImportEPPOCodesFromXML(filePath string) (int, error) {
	log.Printf("Starting EPPO XML import from file: %s", filePath)

	cleanPath := filepath.Clean(filePath)
	file, err := os.Open(cleanPath) // #nosec G304 - internal administrative batch import file
	if err != nil {
		return 0, fmt.Errorf("could not open XML file: %w", err)
	}
	defer file.Close()

	decoder := xml.NewDecoder(file)
	db := database.DB
	count := 0

	// Avvia transazione iniziale
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Prepariamo lo statement per l'upsert
	stmt, err := tx.Prepare(`
		INSERT INTO eppo_codes (code, scientific_name, english_name, italian_name, eppo_type)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (code) DO UPDATE SET
			scientific_name = EXCLUDED.scientific_name,
			english_name = COALESCE(NULLIF(EXCLUDED.english_name, ''), eppo_codes.english_name),
			italian_name = COALESCE(NULLIF(EXCLUDED.italian_name, ''), eppo_codes.italian_name),
			eppo_type = EXCLUDED.eppo_type
	`)
	if err != nil {
		return 0, fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for {
		t, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return count, fmt.Errorf("error during XML decoding: %w", err)
		}

		switch se := t.(type) {
		case xml.StartElement:
			if se.Name.Local == "code" {
				var code XMLCode
				if err := decoder.DecodeElement(&code, &se); err != nil {
					return count, fmt.Errorf("error decoding code element: %w", err)
				}

				// Carichiamo solo quelli attivi
				if code.IsActive != "true" {
					continue
				}

				if code.EppoCode == "" {
					continue
				}

				var scientificName string
				var englishName string
				var italianName string
				hasItalianName := false
				hasPreferredScientificOrEnglish := false

				for _, name := range code.Names {
					// Ignoriamo i nomi non attivi
					if name.IsActive == "false" {
						continue
					}

					fullname := name.Fullname
					lang := name.Lang

					if lang == "la" && name.IsPreferred == "true" {
						scientificName = fullname
						if fullname != "" {
							hasPreferredScientificOrEnglish = true
						}
					} else if lang == "en" {
						if name.IsPreferred == "true" || englishName == "" {
							englishName = fullname
						}
						if name.IsPreferred == "true" && fullname != "" {
							hasPreferredScientificOrEnglish = true
						}
					} else if lang == "it" {
						if name.IsPreferred == "true" || italianName == "" {
							italianName = fullname
						}
						if fullname != "" {
							hasItalianName = true
						}
					}
				}

				// Filtro ibrido: importa se ha un nome italiano attivo OPPURE se ha un nome scientifico o inglese preferito attivo
				if !hasItalianName && !hasPreferredScientificOrEnglish {
					continue
				}

				// Fallback per il nome scientifico
				if scientificName == "" {
					for _, name := range code.Names {
						if name.Lang == "la" && name.IsActive != "false" {
							scientificName = name.Fullname
							break
						}
					}
				}

				// Se non c'è proprio il nome scientifico, saltiamo il record per integrità (oppure usiamo il codice)
				if scientificName == "" {
					continue
				}

				eppoType := code.Type
				if eppoType == "" {
					eppoType = "PFL"
				}

				_, err = stmt.Exec(code.EppoCode, scientificName, englishName, italianName, eppoType)
				if err != nil {
					return count, fmt.Errorf("failed to execute insert for EPPO code %s: %w", code.EppoCode, err)
				}

				count++

				// Eseguiamo il commit periodico ogni 1000 record per non riempire la RAM
				if count%1000 == 0 {
					_ = stmt.Close()
					err = tx.Commit()
					if err != nil {
						return count, fmt.Errorf("failed to commit batch: %w", err)
					}

					tx, err = db.Begin()
					if err != nil {
						return count, fmt.Errorf("failed to begin batch transaction: %w", err)
					}

					stmt, err = tx.Prepare(`
						INSERT INTO eppo_codes (code, scientific_name, english_name, italian_name, eppo_type)
						VALUES ($1, $2, $3, $4, $5)
						ON CONFLICT (code) DO UPDATE SET
							scientific_name = EXCLUDED.scientific_name,
							english_name = COALESCE(NULLIF(EXCLUDED.english_name, ''), eppo_codes.english_name),
							italian_name = COALESCE(NULLIF(EXCLUDED.italian_name, ''), eppo_codes.italian_name),
							eppo_type = EXCLUDED.eppo_type
					`)
					if err != nil {
						return count, fmt.Errorf("failed to prepare batch statement: %w", err)
					}
				}
			}
		}
	}

	// Commit dell'ultimo batch residuo
	err = tx.Commit()
	if err != nil {
		return count, fmt.Errorf("failed to commit final batch: %w", err)
	}

	log.Printf("Successfully imported %d active EPPO codes", count)
	return count, nil
}
