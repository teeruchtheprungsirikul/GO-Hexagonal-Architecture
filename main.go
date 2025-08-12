package main

import (
	repository "bank/Repository"
	"bank/handler"
	"bank/service"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
)

func main() {
	db, err := sqlx.Open("mysql", "root:root@tcp(127.0.0.1:3306)/banking?parseTime=true")
	if err != nil {
		panic(err)
	}

	// customerRepository
	customerRepositoryDB := repository.NewCustomerRepositoryDB(db)
	customerRepositoryMock := repository.NewCustomerRepositoryMock()
	_ = customerRepositoryDB
	// customerService
	//customerService := service.NewCustomerService(customerRepositoryDB)
	customerService := service.NewCustomerService(customerRepositoryMock)
	// handler customer
	customerHandler := handler.NewCustomerHandler(customerService)

	// router
	router := mux.NewRouter()

	router.HandleFunc("/customers", customerHandler.GetCustomers).Methods(http.MethodGet)
	router.HandleFunc("/customers/{customerID:[0-9]+}", customerHandler.GetCustomer).Methods(http.MethodGet)

	http.ListenAndServe(":8000", router)
}
