# Development and Deployment

- [Compile errors](#compile-errors)
- [Reloading views](#reloading-views)
- [Deploying](#deploying)

## Compile errors

In production, every Blade view compiles when the application starts. A mistake in a view, such as an unknown directive, an unclosed `@if`, or an expression that doesn't parse, stops the application with the file and line:

```text
blade: resources/views/list.blade:1: @fragment("items") is never closed
```

So a broken view fails your deploy or your tests, not a visitor's request. When the application [reloads views](#reloading-views) in development, they compile on the first request instead, and a mistake fails that request with the same file and line.

## Reloading views

When `APP_DEBUG` is `true` and the application's `resources/views` directory exists on disk, the package reads the views from that directory instead of the embedded ones. After you save a view, the next request compiles the views again, reusing every view whose text didn't change, so you don't need to restart the application.

The application reloads only the views it knows about, so set `laravel.Options.Views` to the same views that you pass to `blade.New`:

```go
laravel.Options{
	Views:    resources.Views,
	Packages: []laravel.Package{blade.New(resources.Views)},
}
```

> [!NOTE]
> Without `Options.Views`, debug mode still reads views from disk when the application starts, but edits show only after a restart.

## Deploying

In production, with `APP_DEBUG` set to `false`, the package compiles the embedded views once, in parallel, when the application boots. There's no `view:cache` step to run and no compiled views to write to disk: the binary carries the views, and a deploy is the new binary.
