package main

import (
	"github.com/beego/beego/v2/client/orm/migration"
)

// DO NOT MODIFY
type AddColumnToAccountsTable_20240529_105020 struct {
	migration.Migration
}

// DO NOT MODIFY
func init() {
	m := &AddColumnToAccountsTable_20240529_105020{}
	m.Created = "20240529_105020"

	migration.Register("AddColumnToAccountsTable_20240529_105020", m)
}

// Run the migrations
func (m *AddColumnToAccountsTable_20240529_105020) Up() {
	// use m.SQL("CREATE TABLE ...") to make schema update
	m.SQL("ALTER TABLE accounts ADD frozen_amount float DEFAULT 0 after balance_before")
}

// Reverse the migrations
func (m *AddColumnToAccountsTable_20240529_105020) Down() {
	// use m.SQL("DROP TABLE ...") to reverse schema update

}
