package main

import (
	"context"
	"fmt"
	"gorm-demo/models"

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
	// Generics API Query
	ctx := context.Background()
	customer, err := gorm.G[models.Customer](db).First(ctx)
	if err != nil {
		fmt.Println("Can not to get first item from customers")
	}
	fmt.Println(">>> Gorm Generics API Query")
	fmt.Println(customer.Username)
	fmt.Println(*customer.Email)
	// Traditional Query
	var new_customer models.Customer
	db.WithContext(ctx).First(&new_customer)
	fmt.Println(">>> Gorm Transitional API Query")
	fmt.Println(new_customer.Username)
	fmt.Println(*new_customer.Email)

}
