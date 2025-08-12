package main

import (
	repository "bank/Repository"
	"bank/service"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

func main() {
	db, err := sqlx.Open("mysql", "root:root@tcp(127.0.0.1:3306)/banking?parseTime=true")
	if err != nil {
		panic(err)
	}

	// Instance
	// customerRepository
	customerRepository := repository.NewCustomerRepositoryDB(db)
	// customerService
	customerService := service.NewCustomerService(customerRepository)

	customers, err := customerService.GetCustomer(2000)
	if err != nil {
		panic(err)
	}

	fmt.Println(customers)

}
