package main

import (
	"fmt"
	"study/feature"
	simpleconnection "study/feature_postgres/simple_connection"
)

func main() {
	fmt.Println("Hi,git!")
	feature.Feature()
	simpleconnection.CheckConnection()
}
