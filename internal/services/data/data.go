package data

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mattrmcg/eql-scraper/internal/models"
)

type DataService struct {
	db *pgxpool.Pool
}

func NewDataService(db *pgxpool.Pool) *DataService {
	return &DataService{db: db}
}

// Query filing entity associated with given CIK
func (ds *DataService) GetFilingEntityByCIK(ctx context.Context, cik string) (models.FilingEntity, error) {
	query := `SELECT id, entity_name, ticker FROM companies WHERE cik = $1`

	var ent models.FilingEntity
	err := ds.db.QueryRow(ctx, query, normalizeCIK(cik)).Scan(&ent.ID, &ent.EntityName, &ent.Ticker)
	if err != nil {
		return models.FilingEntity{}, fmt.Errorf("query error: %v", err)
	}
	return ent, nil
}

// Queries all filing entities
func (ds *DataService) GetAllFilingEntities(ctx context.Context) ([]models.FilingEntity, error) {
	query := `SELECT id, cik, entity_name, ticker FROM companies`

	rows, err := ds.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query error: %v", err)
	}
	defer rows.Close()

	var entityList []models.FilingEntity

	for rows.Next() {
		var ent models.FilingEntity
		err := rows.Scan(&ent.ID, &ent.CIK, &ent.EntityName, &ent.Ticker)
		if err != nil {
			return nil, fmt.Errorf("scan error: %v", err)
		}
		entityList = append(entityList, ent)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("rows error: %v", rows.Err())
	}

	return entityList, nil
}

// Insert fact definition into facts table (do nothing on collision for now)
func (ds *DataService) InsertFactDefinition(ctx context.Context, factDef models.FactDefinition) (int64, error) {
	stmt := `
		INSERT INTO fact_definitions (fact_name, label, description, category)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (fact_name, label, description, category)
		DO UPDATE SET
			fact_name = EXCLUDED.fact_name
		RETURNING id
	`

	var id int64
	err := ds.db.QueryRow(ctx, stmt, factDef.FactName, factDef.Label, factDef.Description, factDef.Category).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert error: %v", err)
	}
	return id, nil
}

func (ds *DataService) InsertFactValue(ctx context.Context, factVal models.FactValue) error {
	stmt := `
		INSERT INTO fact_values (company_id, fact_definition_id, filing_year, filing_period, form_type, val)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT DO NOTHING
	`

	_, err := ds.db.Exec(ctx, stmt, factVal.CompanyID, factVal.FactDefID, factVal.FilingYear, factVal.FilingPeriod, factVal.FormType, factVal.Val)
	if err != nil {
		return fmt.Errorf("fact value insert error: %v", err)
	}
	return nil
}

// Bulk insert a collection of fact valuex
func (ds *DataService) BulkInsertFactValues(ctx context.Context, factVals []models.FactValue) error {
	if len(factVals) == 0 {
		return nil
	}

	valueStrings := make([]string, 0, len(factVals))
	valueArgs := make([]interface{}, 0, len(factVals)*6)

	for i, fv := range factVals {
		// Generate($1, $2, $3, $4, $5, $6), ($7, $8, $9, ...) etc.
		n := i*6 + 1
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d)", n, n+1, n+2, n+3, n+4, n+5))
		valueArgs = append(valueArgs, fv.CompanyID, fv.FactDefID, fv.FilingYear, fv.FilingPeriod, fv.FormType, fv.Val)
	}

	stmt := fmt.Sprintf(`
		INSERT INTO fact_values (company_id, fact_definition_id, filing_year, filing_period, form_type, val)
		VALUES %s
		ON CONFLICT DO NOTHING
	`, strings.Join(valueStrings, ","))

	_, err := ds.db.Exec(ctx, stmt, valueArgs...)
	if err != nil {
		return fmt.Errorf("bulk fact value insert error: %v", err)
	}
	return nil
}

func normalizeCIK(cik string) string {
	return strings.TrimLeft(cik, "0")
}
