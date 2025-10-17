package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"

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
		cikList, err := ds.GetAllFilingEntities(context.Background())
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(len(cikList))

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
