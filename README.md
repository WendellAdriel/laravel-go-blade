<div align="center">
    <img src="https://github.com/WendellAdriel/laravel-go-blade/raw/main/docs/public/icon.png" alt="Blade for Laravel Go" height="160"/>
    <p>
        <h1>Blade for Laravel Go</h1>
        Blade views for Laravel Go
    </p>
</div>

<p align="center">
    <a href="https://pkg.go.dev/github.com/WendellAdriel/laravel-go-blade"><img src="https://img.shields.io/badge/go.dev-reference-00ADD8?logo=go&logoColor=white&style=flat-square" alt="Go Reference"></a>
    <a href="https://github.com/WendellAdriel/laravel-go-blade/tags"><img src="https://img.shields.io/github/v/tag/WendellAdriel/laravel-go-blade?label=version&style=flat-square" alt="Version"></a>
    <a href="https://github.com/WendellAdriel/laravel-go-blade/blob/main/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/WendellAdriel/laravel-go-blade?style=flat-square" alt="Go version"></a>
    <a href="https://github.com/WendellAdriel/laravel-go-blade/actions"><img alt="GitHub Workflow Status (main)" src="https://img.shields.io/github/actions/workflow/status/WendellAdriel/laravel-go-blade/checks.yml?branch=main&label=Checks&style=flat-square"></a>
    <a href="https://laravel-go-blade.wendelladriel.com"><img src="https://img.shields.io/badge/docs-website-blue?logo=readthedocs&style=flat-square" alt="Documentation"></a>
    <a href="LICENSE.md"><img src="https://img.shields.io/github/license/WendellAdriel/laravel-go-blade?style=flat-square" alt="License"></a>
</p>

## Installation

You can install the package with `go get`:

```bash
go get github.com/WendellAdriel/laravel-go-blade
```

Then list it in your application's packages, with the views to compile:

```go
laravel.Options{
	Views:    resources.Views,
	Packages: []laravel.Package{blade.New(resources.Views)},
}
```

## Usage

Write a view with Blade's directives and Go expressions, in `resources/views/orders/index.blade`:

```blade
@extends("layouts.app")

@section("content")
    <ul>
        @for (_, order := range Orders)
            <li @class(M{"paid": order.Paid()})>
                {{ order.Customer }} · <x-badge :status="order.Status" />
            </li>
        @empty
            <li>No orders yet</li>
        @endfor
    </ul>
@endsection
```

And render it from a handler:

```go
func Orders(r *web.Request) *web.Response {
	return blade.View("orders.index", map[string]any{"Orders": orders})
}
```

Views compile to `html/template` when the application starts, so every value is escaped for the place it appears, and in production a mistake in a view stops the application with its file and line.

Register class components, custom directives, and other extensions with `blade.New`:

```go
blade.New(resources.Views,
	blade.ClassComponent[components.Alert]("alert"),
	blade.Directive("money", func(args *blade.Args) (string, error) {
		return "{{ money " + args.Expr(0) + " }}", args.Err()
	}),
)
```

Access the full documentation [here](https://laravel-go-blade.wendelladriel.com).

## Performance

Blade for Laravel Go is faster than Blade on Laravel 13 with OPcache in every benchmarked scenario. It renders pages 2.4 to 4.9 times faster than Laravel served as Octane serves it, compiles every view 4 times faster than `php artisan view:cache`, and stays 1.3 to 1.6 times faster in development. See the [performance page](https://laravel-go-blade.wendelladriel.com/reference/performance) for every scenario and how to run the benchmarks.

<img src="art/benchmark-rendering.svg" alt="Rendering pages, Go against PHP" width="720"/>

## Changelog

Please see the [changelog](https://laravel-go-blade.wendelladriel.com/getting-started/changelog) for more information on what has changed recently.

## Contributing

Thank you for considering contributing to Blade for Laravel Go! You can read the contribution guide [here](.github/CONTRIBUTING.md).

## Security Vulnerabilities

Please review [our security policy](.github/SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Wendell Adriel](https://github.com/WendellAdriel)
- [Blade](https://laravel.com/docs/blade), Laravel's templating engine, which this package brings to Go
- [All Contributors](../../contributors)

## License

Blade for Laravel Go is open-sourced software licensed under the [MIT license](LICENSE.md).
