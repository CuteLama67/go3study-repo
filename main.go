package main

import (
	"fmt"
	"go3study/feature"
	"go3study/feature2"
	"go3study/feature_postgres/simple_connection"
)

func main() {
	fmt.Println("Hello World")
	feature.Feature1()
	feature2.Feature2()
	simple_connection.CheckConnection()
}
