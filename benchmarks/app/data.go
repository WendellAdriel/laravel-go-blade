package app

import "fmt"

type Order struct {
	ID       int
	Customer string
	Status   string
	Total    int
	Items    []Item
}

type Item struct {
	Name     string
	Quantity int
	Price    int
}

type Product struct {
	SKU   string
	Name  string
	Stock int
	Price int
}

func (o Order) Paid() bool { return o.Status != "pending" }

var Statuses = []string{"pending", "paid", "shipped", "cancelled"}

func StatusLabel(status string) string {
	switch status {
	case "pending":
		return "Pending"
	case "paid":
		return "Paid"
	case "shipped":
		return "Shipped"
	}

	return "Cancelled"
}

func Money(cents int) string {
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}

func AllOrders() []Order {
	var orders []Order
	for i := range 24 {
		var items []Item
		for j := range i%4 + 1 {
			items = append(items, Item{Name: fmt.Sprintf("Widget %d", j+1), Quantity: j + 1, Price: 1250 + j*300})
		}
		total := 0
		for _, item := range items {
			total += item.Quantity * item.Price
		}
		orders = append(orders, Order{ID: 1001 + i, Customer: fmt.Sprintf("Customer <%d>", i+1), Status: Statuses[i%4], Total: total, Items: items})
	}

	return orders
}

func AllProducts() []Product {
	var products []Product
	for i := range 30 {
		products = append(products, Product{SKU: fmt.Sprintf("SKU-%03d", i+1), Name: fmt.Sprintf("Product %d", i+1), Stock: (i * 7) % 23, Price: 500 + i*175})
	}

	return products
}
