package app

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	blade "github.com/WendellAdriel/laravel-go-blade"
)

func Dashboard(*web.Request) *web.Response {
	orders := AllOrders()
	revenue := 0
	for _, order := range orders {
		revenue += order.Total
	}

	return blade.View("dashboard", map[string]any{"Orders": orders, "Latest": orders[:5], "Products": AllProducts(), "Revenue": revenue})
}

func Orders(r *web.Request) *web.Response {
	status := r.URL.Query().Get("status")
	var orders []Order
	for _, order := range AllOrders() {
		if status == "" || order.Status == status {
			orders = append(orders, order)
		}
	}

	return blade.View("orders.index", map[string]any{"Orders": orders, "Status": status})
}

func CreateOrder(*web.Request) *web.Response {
	return blade.View("orders.create", nil)
}

func ShowOrder(r *web.Request) *web.Response {
	id, _ := strconv.Atoi(r.PathValue("order"))
	for _, order := range AllOrders() {
		if order.ID == id {
			return blade.View("orders.show", map[string]any{"Order": order})
		}
	}

	return web.Abort(http.StatusNotFound)
}

func Products(*web.Request) *web.Response {
	return blade.View("products", map[string]any{"Products": AllProducts()})
}

func Guide(*web.Request) *web.Response {
	return blade.View("guide", map[string]any{
		"Title": "Writing <Blade> views",
		"Body":  "<em>Trusted</em> HTML",
		"Steps": []string{"Install", "Write", "Render"},
	})
}
