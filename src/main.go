package main

import (
	"context"
	"fmt"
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
	c := query.Customer

	customer, err := c.WithContext(ctx).Where(c.ID.Eq(28)).First()
	if err != nil {
		fmt.Print("ERRRR")
	}
	lang, err := c.Languages.Model(&customer).Find()
	if err != nil {
		fmt.Print("ERR")
	}
	for _, ln := range lang {
		fmt.Println(ln.Name)
	}

}
