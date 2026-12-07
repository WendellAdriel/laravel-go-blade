// Package app is the application the Go benchmarks render: the demo pages
// that php/ renders with Laravel's Blade.
package app

import (
	"embed"
	"io/fs"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	blade "github.com/WendellAdriel/laravel-go-blade"
)

//go:embed all:views
var files embed.FS

// Views are the Blade views, embedded.
var Views, _ = fs.Sub(files, "views")

// Paths are the pages both runtimes render.
var Paths = []string{"/", "/orders", "/orders/create", "/orders/1001", "/products", "/guide"}

// Options returns the application's options, with its views read from
// views.
func Options(cfg *config.Config, views fs.FS) laravel.Options {
	return laravel.Options{
		Config: cfg,
		Views:  views,
		Routes: laravel.Routes{Web: routes},
		Packages: []laravel.Package{
			blade.New(views,
				blade.ClassComponent[Stat]("stat"),
				blade.Directive("money", func(args *blade.Args) (string, error) {
					return "{{ bladeEcho (bladeStaticCall \"OrderStatus\" \"Money\" " + args.Expr(0) + ") }}", args.Err()
				}),
				blade.If("lowstock", func(p Product) bool { return p.Stock < 5 }),
				blade.Expose("OrderStatus", map[string]any{"All": Statuses, "Label": StatusLabel, "Money": Money}),
			),
		},
	}
}

func routes(route *routing.Router, _ *config.Config) {
	route.Get("/", Dashboard)
	route.Get("/orders", Orders)
	route.Get("/orders/create", CreateOrder)
	route.Get("/orders/{order}", ShowOrder)
	route.Get("/products", Products)
	route.Get("/guide", Guide)
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
