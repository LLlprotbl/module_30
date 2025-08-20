package main

import (
	storage "Project_Calc/module_30/pkg"
	"Project_Calc/module_30/pkg/postgres"
	"fmt"
	"log"
)

var db storage.Interface

func main() {
	var err error

	connstr :=
		"postgres:gfhjkm@tcp(192.168.1.8:3306)/tasks?charset=utf8mb4&parseTime=True&loc=Local"
	db, err = postgres.New(connstr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(tasks)
}
