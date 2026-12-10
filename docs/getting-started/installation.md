# Installation

- [Requirements](#requirements)
- [Installing the package](#installing-the-package)
- [Embedding the views](#embedding-the-views)
- [Next steps](#next-steps)

## Requirements

Blade for Laravel Go requires Go 1.27.4 or higher and Laravel Go 0.2.0 or higher.

## Installing the package

You may add the package to your application's module with `go get`:

```shell
go get github.com/WendellAdriel/laravel-go-blade
```

Then list it in the `Packages` of your application options, usually in `bootstrap/app.go`, with the views it compiles:

```go
package bootstrap

import (
	laravel "go.laravel.com"

	blade "github.com/WendellAdriel/laravel-go-blade"

	"app/resources"
)

func Options() laravel.Options {
	return laravel.Options{
		Views: resources.Views,
		Packages: []laravel.Package{
			blade.New(resources.Views),
		},
		// ...
	}
}
```

`blade.New` takes the views to compile and any [extensions](../digging-deeper/extending.md), such as class components and custom directives. Setting `Views` to the same views lets the application [reload them](development.md#reloading-views) when you edit one during development.

## Embedding the views

The views ship inside your binary with `go:embed`. Use the `all:` prefix, so files whose names start with an underscore, such as `_row.blade`, are embedded too:

```go
package resources

import (
	"embed"
	"io/fs"
)

//go:embed all:views
var files embed.FS

var Views, _ = fs.Sub(files, "views")
```

A Blade view is a file with the `.blade` extension. Its name leaves out the extension and uses dots for directories, so `resources/views/posts/show.blade` is the `posts.show` view. A plain-text view, such as the text part of an email, uses `.txt.blade`. See [Text views and mail](../digging-deeper/text-views.md).

## Next steps

- [Development and deployment](development.md)
- [Views and data](../basics/views.md)
