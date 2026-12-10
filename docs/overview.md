# Overview

- [Introduction](#introduction)
- [How it works](#how-it-works)
- [A first view](#a-first-view)
- [What's next](#what-s-next)

## Introduction

Blade for Laravel Go adds [Blade](https://laravel.com/docs/blade) views to [Laravel Go](https://github.com/laravel/go-framework) applications. You write directives such as `@if`, `@for`, and `@extends`, layouts with sections and stacks, and components as `<x-alert>` tags. The expressions inside a view are Go, so you write `{{ Post.Title }}` and `@for (_, post := range Posts)`.

## How it works

The package compiles every `.blade` file under your views to Go's [`html/template`](https://pkg.go.dev/html/template) when the application starts. It registers the compiled views under the `blade` namespace of the application's views, with the functions they call. A Blade view therefore:

- escapes each value for the place it appears, as any `html/template` view does;
- renders through `web.View`, with fragments and the framework's view helpers;
- fails with the file and line when an expression or directive is wrong, at startup in production, instead of failing when a page renders.

## A first view

Place a view in `resources/views`:

```blade
{{-- resources/views/posts/show.blade --}}

<article>
    <h1>{{ Post.Title }}</h1>

    @if (Post.Draft)
        <span class="badge">Draft</span>
    @endif

    @for (_, tag := range Post.Tags)
        <a href="/tags/{{ tag }}">#{{ tag }}</a>
    @endfor
</article>
```

Then render it from a handler with `blade.View`:

```go
func Show(r *web.Request) *web.Response {
	post, err := models.Query[models.Post]().Find(r.Context(), r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}

	return blade.View("posts.show", map[string]any{"Post": post})
}
```

## What's next

- [Installation](getting-started/installation.md)
- [Views and data](basics/views.md)
- [Coming from Blade for PHP](reference/coming-from-php.md)
