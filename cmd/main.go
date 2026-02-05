package main

import (
	"fmt"

	"github.com/aditiapratama1231/state-pattern/usecase"
)

func main() {
	order := usecase.NewOrder()
	fmt.Println("Current Order State:", order.State.Name())

	err := order.ProcessPayment()
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Current Order State:", order.State.Name())

	err = order.Ship()
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Current Order State:", order.State.Name())

	err = order.Cancel()
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Current Order State:", order.State.Name())
}
