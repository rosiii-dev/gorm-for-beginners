package main

import (
	"gorm-demo/models"

	"gorm.io/gen"
)

func main() {
	g := gen.NewGenerator(gen.Config{
		OutPath: "query",
		Mode:    gen.WithDefaultQuery | gen.WithQueryInterface,
	})

	// generate query code for model
	g.ApplyBasic(
		&models.Customer{},
		&models.Address{},
		&models.CreditCard{},
		&models.Language{},
	)

	g.Execute()
}
