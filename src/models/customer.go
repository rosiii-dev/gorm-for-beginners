package models

import (
	_ "ariga.io/atlas-provider-gorm/gormschema"

	"gorm.io/gorm"
)

type Customer struct {
	gorm.Model
	Username string
	FullName string
	Email    string
	Password string
	// Add birthday
}
