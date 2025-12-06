package main

import (
	"context"
	"gorm-demo/query"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Shop struct {
	gorm.Model
	Name string
}

func main() {
	dsn := "host=localhost user=devuser password=devpass dbname=demo port=5432 sslmode=disable TimeZone=Asia/Tehran"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Failed to connect to database")
	}
	// Use this database connection
	query.SetDefault(db)
	ctx := context.Background()

	// Write your queries

}
