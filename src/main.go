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
	c := query.Customer

	// Update Single column
	/*
		c.WithContext(ctx).Where(c.FullName.Eq("two Man")).Update(c.Email, "TwoMan@mail.com")
	*/

	// Update multiple column
	/*
		mail := "AMan@mail.com"
		c.WithContext(ctx).Where(c.FullName.Eq("a Man")).Updates(models.Customer{Email: &mail, Username: "FirstMan"})
	*/

}
