package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/mattrmcg/eql-scraper/internal/db"
	"github.com/mattrmcg/eql-scraper/internal/scrape"
	"github.com/mattrmcg/eql-scraper/internal/services/data"
)

func main() {
	cik := flag.String("cik", "", "Specify cik to scrape")
	flag.Parse()

	pool, err := db.CreatePool()
	if err != nil {
		log.Fatal(err)
	}
	defer db.ClosePool(pool)

	ds := data.NewDataService(pool)

	client := &http.Client{}

	scraper := scrape.NewScraper(pool, client, ds)

	if *cik == "" {
		entityList, err := ds.GetAllFilingEntities(context.Background())
		if err != nil {
			log.Fatal(err)
		}

		var errCIKs []string // ciks that produce errors
		startTime := time.Now()
		for _, ent := range entityList {
			err := scraper.ScrapeCIK(ent.CIK, ent.ID)
			if err != nil {
				errCIKs = append(errCIKs, ent.CIK)
			}
		}

		fmt.Printf("Scraped %d entities. %s elapsed\n", len(entityList), time.Since(startTime).String())
		fmt.Printf("Errored CIKs: %v", errCIKs)

	} else {

		// THIS CODE MIGHT NEED TO BE CHANGED
		// I don't like calling data service layer from top level, but only other option is passing company_id as cl arg
		entity, err := ds.GetFilingEntityByCIK(context.Background(), *cik)
		if err != nil {
			log.Fatal(err)
		}

		err = scraper.ScrapeCIK(*cik, entity.ID)
		if err != nil {
			log.Fatal(err)
		}
	}

}
