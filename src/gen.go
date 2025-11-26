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

// Note: Use for DB-First and embedded models

// func main() {
// 	dsn := "host=localhost user=devuser password=devpass dbname=demo port=5432 sslmode=disable TimeZone=Asia/Tehran"
// 	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
// 	if err != nil {
// 		panic(err)
// 	}

// 	g := gen.NewGenerator(gen.Config{
// 		OutPath: "query",
// 	})

// 	g.UseDB(db)

//	// generate model
// 	customerModel := g.GenerateModel("customers")

// 	// generate query code for model
// 	g.ApplyBasic(customerModel)

// 	g.Execute()
// }
