package scrape

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mattrmcg/eql-scraper/internal/models"
	"github.com/mattrmcg/eql-scraper/internal/services/data"
)

type Scraper struct {
	factDefCache map[string]int64 // fact definition cache (to minimize fact definition inserts)
	db           *pgxpool.Pool
	client       *http.Client
	ds           *data.DataService
}

type CIKFactsJSON struct {
	CIK        int    `json:"cik"`
	EntityName string `json:"entityName"`
	Facts      struct {
		DEI    map[string]Fact `json:"dei"`
		USGAAP map[string]Fact `json:"us-gaap"`
	} `json:"facts"`
}

type Fact struct {
	Label       string                 `json:"label"`
	Description string                 `json:"description"`
	Units       map[string][]FactValue `json:"units"`
}

type FactValue struct {
	End   string      `json:"end"`
	Val   interface{} `json:"val"`
	Accn  string      `json:"accn"`
	Fy    int         `json:"fy"`
	Fp    string      `json:"fp"`
	Form  string      `json:"form"`
	Filed string      `json:"filed"`
	Frame string      `json:"frame,omitempty"`
}

func NewScraper(db *pgxpool.Pool, client *http.Client, ds *data.DataService) *Scraper {
	newScraper := &Scraper{db: db, client: client, ds: ds}
	newScraper.factDefCache = make(map[string]int64)
	return newScraper
}

// Scrape all relevant fact definitions and fact values from a single CIK
func (scraper *Scraper) ScrapeCIK(cik string, companyID int64) error {
	startTime := time.Now()
	fmt.Printf("Scraping %s...\n", cik)

	url := fmt.Sprintf("https://data.sec.gov/api/xbrl/companyfacts/CIK%s.json", formatCIKString(cik))
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", "Equitalytics.net matt.r.mcguire@icloud.com")

	resp, err := scraper.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var scrapeJSON CIKFactsJSON

	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&scrapeJSON)
	if err != nil {
		return err
	}

	var factValList []models.FactValue // list of scraped values for bulk insert

	// iterate throught dei facts
	for factName, fact := range scrapeJSON.Facts.DEI {

		key := factName + "|" + fact.Label + "|" + fact.Description + "|" + "dei"
		factDefId, ok := scraper.factDefCache[key]
		if !ok {
			// Insert DEI fact definition to fact_definitions table
			factDef := models.FactDefinition{FactName: factName, Label: fact.Label, Description: fact.Description, Category: "dei"}
			factDefId, err = scraper.ds.InsertFactDefinition(context.Background(), factDef)
			if err != nil {
				return err
			}
			scraper.factDefCache[key] = factDefId
		}

		for _, factValues := range fact.Units {
			for _, factVal := range factValues {
				// we only want yearly filings for now
				if factVal.Form == "10-K" && factVal.Fp == "FY" {
					valStr := fmt.Sprintf("%v", factVal.Val)

					fact := models.FactValue{
						CompanyID:    companyID,
						FactDefID:    factDefId,
						FilingYear:   strconv.Itoa(factVal.Fy),
						FilingPeriod: factVal.Fp,
						FormType:     factVal.Form,
						Val:          valStr,
					}
					factValList = append(factValList, fact)
				}
			}
		}
	}

	// iterate through usgaap facts
	for factName, fact := range scrapeJSON.Facts.USGAAP {

		// check fact definition cache before inserting
		key := factName + "|" + fact.Label + "|" + fact.Description + "|" + "usgaap"
		factDefId, ok := scraper.factDefCache[key]
		if !ok {
			// Insert USGAAP fact definition to fact_definitions table
			factDef := models.FactDefinition{FactName: factName, Label: fact.Label, Description: fact.Description, Category: "usgaap"}
			factDefId, err = scraper.ds.InsertFactDefinition(context.Background(), factDef)
			if err != nil {
				return err
			}
			scraper.factDefCache[key] = factDefId
		}

		for _, factValues := range fact.Units {
			for _, factVal := range factValues {
				if factVal.Form == "10-K" && factVal.Fp == "FY" {
					valStr := fmt.Sprintf("%v", factVal.Val)

					fact := models.FactValue{
						CompanyID:    companyID,
						FactDefID:    factDefId,
						FilingYear:   strconv.Itoa(factVal.Fy),
						FilingPeriod: factVal.Fp,
						FormType:     factVal.Form,
						Val:          valStr,
					}
					factValList = append(factValList, fact)
				}
			}
		}
	}

	err = scraper.ds.BulkInsertFactValues(context.Background(), factValList)
	if err != nil {
		return err
	}

	time.Sleep(150 * time.Millisecond) // precaution to avoid hitting SEC's rate limit
	fmt.Printf("Finished. %s elapsed\n\n", time.Since(startTime).String())

	return nil
}

// Scrape and insert fact definition
// func scrapeFactDefinition(ds *data.DataService, factName string, label string, desc string, cat string) error {
// 	factDef := models.FactDefinition{FactName: factName, Label: label, Description: desc, Category: cat}
// 	err := ds.InsertFactDefinition(context.Background(), factDef)
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }

func formatCIKString(originalCIK string) string {
	cik := originalCIK
	for len(cik) < 10 {
		prefix := "0"
		cik = prefix + cik
	}
	return cik
}
