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
	c := query.Customer
	ctx := context.Background()
	/*
		// Create customer and address separately
		address := models.Address{
			Country: "GER",
			City:    "BR",
			Phone:   "1333",
		}

		err = query.Address.WithContext(ctx).Create(&address)
		if err != nil {
			fmt.Print(err.Error())
		} else {
			fmt.Print("Address Created")
			fmt.Print(address.ID)
		}

		mail := "JackLock@mail.com"
		customer := models.Customer{
			FullName:  "Jack Lock",
			Email:     &mail,
			Username:  "JackLock",
			AddressID: &address.ID,
		}

		err = query.Customer.WithContext(ctx).Create(&customer)
		if err != nil {
			fmt.Print(err.Error())
		} else {
			fmt.Print("CREATED")
			fmt.Print(*customer.AddressID)
		}
	*/

	// Create Belong to main object together
	/*
		ctx := context.Background()
		c := query.Customer
		address := models.Address{
			Country: "BRI",
			City:    "AB",
			Phone:   "1444",
		}
		customer := models.Customer{
			FullName: "a Man",
			Username: "a Man",
			Address:  &address,
		}

		err = c.WithContext(ctx).Create(&customer)
		if err != nil {
			fmt.Println("Creation was failed")
		}
	*/

	// One To Many, Has Many
	/*
		customer := models.Customer{
			FullName: "two Man",
			Username: "two Man",
			CreditCard: []models.CreditCard{
				{Number: "1234"}, {Number: "4321"},
			},
		}
		err = c.WithContext(ctx).Create(&customer)
	*/
	/*
		credit, err := query.CreditCard.WithContext(ctx).Preload(query.CreditCard.Customer).First()
		if err != nil {
			fmt.Println("ERROR")
		} else {
			fmt.Println(credit.Number)
			fmt.Println(credit.Customer.Username)
		}
	*/

	// Many to many
	/*
		// Get customer
		customer, err := c.WithContext(ctx).First()

		// Create languages
		eng, err := query.Language.WithContext(ctx).Where(query.Language.Name.Eq("English")).First()
		// spa,err := query.Language.WithContext(ctx).Where(query.Language.Name.Eq("Spanish")).First()

		// Append language to customer with gen | no in gen
		// db.Model(customer).Association("Languages").Append(eng)
	*/

}
