package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)


type Order struct {
	Name  string
	Items []string
	Total int
}


var priceDB = map[string]int{
	"Mouse":     50000,
	"Keyboard":  70000,
	"Monitor":   150000,	
	"USB":       20000,
	"HDMI":      30000,
	"Laptop":    8000000,
}


func validateOrder(name string, items []string) <-chan Order {
	out := make(chan Order)
	go func() {
		defer close(out)
		if name == "" || len(items) == 0 {
			fmt.Println("Invalid order data")
			return
		}
		fmt.Println("Validating order for:", name)
		time.Sleep(500 * time.Millisecond)
		out <- Order{Name: name, Items: items}
	}()
	return out
}


func calculateTotal(in <-chan Order) <-chan Order {
	out := make(chan Order)
	go func() {
		defer close(out)
		for order := range in {
			total := 0
			for _, item := range order.Items {
				if price, ok := priceDB[item]; ok {
					total += price
				}
			}
			fmt.Println("[💰] Calculated total for", order.Name, ":", total)
			time.Sleep(500 * time.Millisecond)
			order.Total = total
			out <- order
		}
	}()
	return out
}


func filterBigOrder(in <-chan Order) <-chan Order {
	out := make(chan Order)
	go func() {
		defer close(out)
		for order := range in {
			if order.Total > 100000 {
				fmt.Println("Big order detected:", order.Name)
				out <- order
			} else {
				fmt.Println("Small order ignored:", order.Name)
			}
			time.Sleep(300 * time.Millisecond)
		}
	}()
	return out
}


func orderHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	items := strings.Split(r.URL.Query().Get("item"), ",")

	fmt.Fprintf(w, "Order diterima dari %s, items: %v\n", name, items)

	
	orderChan := validateOrder(name, items)
	totalChan := calculateTotal(orderChan)
	resultChan := filterBigOrder(totalChan)

	
	for order := range resultChan {
		fmt.Fprintf(w, "\nOrder %s sukses diproses!\nTotal Harga: Rp%d\n", order.Name, order.Total)
		return
	}

	fmt.Fprintf(w, "\nOrder tidak valid atau total terlalu kecil.")
}

func main() {
	http.HandleFunc("/order", orderHandler)
	fmt.Println("Server running at: http://localhost:8080/order?name=Andi&item=Mouse,Keyboard,Monitor")
	http.ListenAndServe(":8080", nil)
}
