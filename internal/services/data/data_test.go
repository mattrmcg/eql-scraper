package data

import (
	"context"
	"testing"

	"github.com/mattrmcg/eql-scraper/internal/db"
)

func TestDataServiceFunctions(t *testing.T) {
	pool, err := db.CreatePool()
	if err != nil {
		t.Error(err)
	}
	defer db.ClosePool(pool)

	ds := NewDataService(pool)

	t.Run("should pass if GetAllCIKs executes correctly", func(t *testing.T) {
		entities, err := ds.GetAllFilingEntities(context.Background())
		if err != nil {
			t.Errorf("unable to retrieve without error: %v", err)
		}

		if entities == nil {
			t.Errorf("no tickers returned")
		}
	})
}
