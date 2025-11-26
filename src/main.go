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
	// Context
	ctx := context.Background()

	// Use this database connection
	query.SetDefault(db)

	// Create Customer
	/*
		email := "John@gmail.com"
		customer := models.Customer{
			Username: "John",
			FullName: "John Smith",
			Email:    &email,
			Country:  "USA",
			City:     "LA",
			Phone:    "1234",
		}
		err = query.Customer.WithContext(ctx).Create(&customer)
		if err != nil {
			fmt.Println("Can not create a new customer: ", err.Error())
		}
	*/

	// Batch Insert - All or nothing
	/*
		customers := []*models.Customer{{Username: "Joe"}, {Username: "Jack"}, {Username: "Jey"}}
		err = query.Customer.WithContext(ctx).Create(customers...)
		if err != nil {
			fmt.Println("Batch insert was failed")
		} else {
			for _, customer := range customers {
				fmt.Println(customer.ID, " was created")
			}
		}
	*/

	// Batch Insert - Manage on conflict
	/*
		customers := []*models.Customer{{Username: "Jolly"}, {Username: "Jack"}, {Username: "Jey"}}
		err = query.Customer.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(customers...)
		if err != nil {
			// never happen cause of Clauses
			fmt.Println("Batch insert was failed")
		} else {
			for _, customer := range customers {
				if customer.ID != 0 {
					fmt.Println(customer.ID, " was created")
				}
			}
		}
	*/

	// Retrieve a single method
	/*
		customer, err := query.Customer.WithContext(ctx).First() // order by primary key
		fmt.Println(customer.FullName)
	*/
	/*
		customer, err := query.Customer.WithContext(ctx).Take() // No specific order
		fmt.Println(customer.FullName)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				fmt.Println("Not Found")
			}
		}
	*/

	// Retrieve with primary key
	//TODO: ORM Logger
	/*
		customer, err := query.Customer.WithContext(ctx).Where(query.Customer.ID.Eq(111)).First()
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				fmt.Println("Object not found")
			}
		} else {
			fmt.Println(customer.FullName)
		}
	*/

	c := query.Customer
	// Retrieve with list of primary key
	/*
		customers, err := c.WithContext(ctx).Where(c.ID.In(1, 2, 3)).Find()
		if err != nil {
			fmt.Println("Error is ", err.Error())
		} else {
			for _, customer := range customers {
				fmt.Print(customer.FullName, " - ")
			}
		}
	*/

	// Retrieve all objects
	/*
		customers, err := c.WithContext(ctx).Find()
		for _, customer := range customers {
			fmt.Println(customer.Username)
		}
	*/

	// Count and Exist
	/*
		customers_count, err := c.WithContext(ctx).Count()
		fmt.Println(customers_count)
	*/

	// OR
	/*
		customers, err := c.WithContext(ctx).Where(c.Username.Eq("rosi")).Or(c.Username.Eq("John")).Find()
		for _, customer := range customers {
			fmt.Print(customer.Username)
		}
	*/

	// AND
	/*
		customer, err := c.WithContext(ctx).Where(c.Username.Eq("rosi"), c.FullName.Eq("Rasoul Rostami")).First()
		fmt.Println(*customer.Email)
	*/

	// Select specific fields (values, values-list)
	/*
		customers, err := c.WithContext(ctx).Select(c.Username, c.Phone).Find()
		for _, customer := range customers {
			fmt.Println(customer.Username, "-", customer.Phone, "-", customer.Country) // Country will be empty
		}
	*/

	// Order
	/*
		customers, err := c.WithContext(ctx).Order(c.Username.Desc()).Find() // Descending
		// customers, err := c.WithContext(ctx).Order(c.Username).Find()     // Ascending
		// customers, err := c.WithContext(ctx).Order(c.Username, c.FullName).Find()     // multiple ordering
		for _, customer := range customers {
			fmt.Println(customer.Username)
		}
	*/

	// Limit and offset
	//Limit specify the max number of records to retrieve
	// Offset specify the number of records to skip before starting to return the
	customers, err := c.WithContext(ctx).Limit(2).Offset(2).Find()
	for _, customer := range customers {
		fmt.Println(customer.Username)
	}

}
