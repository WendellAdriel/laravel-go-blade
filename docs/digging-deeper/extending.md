# Extending Blade

- [Introduction](#introduction)
- [Custom directives](#custom-directives)
- [Custom if statements](#custom-if-statements)
- [Displaying your own types](#displaying-your-own-types)
- [Exposing values](#exposing-values)
- [Injecting services](#injecting-services)
- [Precompilers](#precompilers)

## Introduction

Every extension is an argument to `blade.New`, after the views:

```go
blade.New(resources.Views,
	blade.ClassComponent[components.Alert]("alert"),
	blade.Directive("money", money),
	blade.If("lowstock", lowStock),
)
```

Extensions are fixed when the package is created, so a mistake in one, such as a class component that doesn't embed `blade.Component`, stops the application when it starts.

## Custom directives

A directive returns `html/template` source, which may call the framework's view helpers and your `ViewFuncs`. `args.Expr` compiles one of the directive's arguments, a Go expression, into a template operand:

```go
// bootstrap/app.go
ViewFuncs: func(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"money": func(cents int) string { return fmt.Sprintf("$%d.%02d", cents/100, cents%100) },
	}
},

Packages: []laravel.Package{
	blade.New(resources.Views,
		blade.Directive("money", func(args *blade.Args) (string, error) {
			return "{{ money " + args.Expr(0) + " }}", args.Err()
		}),
	),
},
```

```blade
<td>@money(Order.Total)</td>
```

The source is parsed with the view, so `html/template` escapes what it writes. `args.Raw` returns the arguments as the view wrote them, `args.Len` counts them, and `args.Exprs` compiles all of them.

Views compile in parallel, so a directive's function may run for several views at once. Guard any state it shares with a lock.

## Custom if statements

`blade.If` registers a condition. Its function returns a `bool` and may take the render's `context.Context` first:

```go
blade.If("disk", func(ctx context.Context, name string) bool {
	return config.From(ctx).Filesystems.Default == name
}),
```

```blade
@disk("local")
    <!-- The application is using the local disk... -->
@elsedisk("s3")
    <!-- The application is using the s3 disk... -->
@else
    <!-- The application is using some other disk... -->
@enddisk

@unlessdisk("local")
    <!-- The application is not using the local disk... -->
@enddisk
```

## Displaying your own types

A type with a `String` method already displays with it. For a type that you don't own, `blade.Stringable` registers a function that displays it:

```go
blade.Stringable(func(m money.Money) string { return m.Format("en_US") }),
```

## Exposing values

`blade.Expose` gives every view values and functions under one name, which views read as Go code reads a package:

```go
blade.Expose("OrderStatus", map[string]any{
	"Pending": orders.Pending,
	"Shipped": orders.Shipped,
	"Label":   orders.StatusLabel,
}),
```

```blade
@if (Order.Status == OrderStatus.Shipped)
    {{ OrderStatus.Label(Order.Status) }}
@endif
```

An exposed name is in scope in every view, and takes precedence over a field of the view's data with the same name. Reading a member that you didn't expose is a compile error. A function member may take the render's `context.Context` first.

## Injecting services

`@inject` gives a view a service as a variable. Tell the package where your services live with `blade.Services`, and `@inject` resolves a field of them by name:

```go
blade.Services(func(ctx context.Context) any { return services.From(ctx) }),
```

```blade
@inject("metrics", "Metrics")

<div>Monthly revenue: {{ metrics.MonthlyRevenue() }}</div>
```

`@inject` also resolves `config`, `db`, and `storage`. To give views something else, register it with `blade.Inject`:

```go
blade.Inject("geo", func(ctx context.Context) any { return geo.For(ctx) }),
```

Your services are built after the views compile, so an unknown name fails when the view renders, with an error that names it.

## Precompilers

`blade.Precompile` registers a function that changes every view's source before it compiles. Views compile in parallel, so the function may run for several views at once:

```go
blade.Precompile(func(source string) string {
	return strings.ReplaceAll(source, "@datetime(", "@date(")
}),
```
