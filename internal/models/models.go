package models

// Data models, DTOs, whatever
// Use for storing and retrieving from postgres

// Filing entity (companies table)
type FilingEntity struct {
	ID         int64
	CIK        string
	EntityName string
	Ticker     string
}

// Fact Definition (facts table)
type FactDefinition struct {
	FactName    string
	Label       string
	Description string
	Category    string
}

type FactValue struct {
	CompanyID    int64
	FactDefID    int64
	FilingYear   string
	FilingPeriod string
	FormType     string
	Val          string
}
