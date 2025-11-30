package models

import (
	"time"

	_ "ariga.io/atlas-provider-gorm/gormschema"

	"gorm.io/gorm"
)

type Customer struct {
	gorm.Model
	// Username: Use unique tag to make it unique
	Username string `gorm:"unique;size:150"`
	// FullName: Use database indexing
	FullName string `gorm:"index;size:200"`
	// Use Pointer to make it nullable
	Email *string
	// A pointer to time.Time, can be null
	Birthday *time.Time
	// One to one, Belong | Use pointer to set it nullable
	AddressID *uint
	Address   *Address `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	// One to many, Has Many
	CreditCard []CreditCard
	// Many to many
	Languages []Language `gorm:"many2many:user_languages;"`
}

// One to one, belong to
type Address struct {
	gorm.Model
	Country string `gorm:"size:100"`
	City    string `gorm:"size:100"`
	Phone   string `gorm:"size:11"`
}

// One to many, Has Many
type CreditCard struct {
	gorm.Model
	Number     string
	CustomerID uint
	Customer   Customer
}

// Many to Many
type Language struct {
	gorm.Model
	Name      string
	Customers []*Customer `gorm:"many2many:user_languages;"`
}

//NOTE: m2m didn't delete relations
