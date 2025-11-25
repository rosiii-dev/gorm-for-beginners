package main

import (
	"context"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Shop struct{
	gorm.Model
	Name string
}

func main(){
	dsn := "host=localhost user=devuser password=devpass dbname=demo port=5432 sslmode=disable TimeZone=Asia/Tehran"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil{
		panic("Failed to connect to database")
	}

	ctx := context.Background()

	// Migrate the schema
	db.AutoMigrate(&Shop{})

	// Create
	err = gorm.G[Shop](db).Create(ctx, &Shop{Name:"Amazon"})
	

	// Read
	shop,err := gorm.G[Shop](db).Where("name = ?", "Amazon").First(ctx)
	if err != nil{
		fmt.Println("Can not fetch Amazon shop")
	}
	fmt.Println(shop.Name)
}