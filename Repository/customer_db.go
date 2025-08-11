package repository

import "github.com/jmoiron/sqlx"

// adapter Database
type customerRepositoryDB struct {
	db *sqlx.DB
}

// Constuctor
func NewCustomerRepositoryDB(db *sqlx.DB) customerRepositoryDB {
	return customerRepositoryDB{db: db}
}
