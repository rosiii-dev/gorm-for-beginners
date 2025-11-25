package models

import (
	"time"

	_ "ariga.io/atlas-provider-gorm/gormschema"

	"gorm.io/gorm"
)

type Address struct {
	Country string `gorm:"size:100"`
	City    string `gorm:"size:100"`
	Phone   string `gorm:"size:11"`
}
type Customer struct {
	gorm.Model
	// Username: Use unique tag to make it unique
	Username string `gorm:"unique;size:150"`
	// FullName: Use database indexing
	FullName string `gorm:"index;size:200"`
	// Use Pointer to make it nullable
	Email *string
	// Embedded structure
	Address Address `gorm:"embedded"`
	// A pointer to time.Time, can be null
	Birthday *time.Time
}
