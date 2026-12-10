# Coming from Blade for PHP

- [Syntax](#syntax)
- [Differences beyond syntax](#differences-beyond-syntax)

## Syntax

Blade for Laravel Go keeps Blade's directives, layouts, and components, and writes expressions in Go. If you know Blade for PHP, these are the changes:

| Blade for PHP | Blade for Laravel Go |
| --- | --- |
| `resources/views/posts/show.blade.php` | `resources/views/posts/show.blade` |
| `return view('posts.show', [...])` | `return blade.View("posts.show", map[string]any{...})` |
| `{{ $post->title }}` | `{{ Post.Title }}` |
| `@foreach ($posts as $post)` | `@for (_, post := range Posts)` |
| `@forelse ... @empty ... @endforelse` | `@for ... @empty ... @endfor` |
| `@for ($i = 0; $i < 3; $i++)` | `@for (i := 0; i < 3; i++)` |
| `$loop->first` | `loop.First` |
| `@php($total = 0)` | `@go(total := 0)` |
| `['class' => 'active']` | `M{"class": "active"}` |
| `['a', 'b']` | `[]string{"a", "b"}` |
| `'Hello, ' . $name` | `"Hello, " + Name` |
| `$a ? $b : $c` | `cond(a, b, c)` |
| `$title ?? 'Untitled'` | `or(Title, "Untitled")` |
| `count($items)` | `len(Items)` |
| `@isset($user)` | `@if (User != nil)` |
| `@use('App\Status')` and `Status::Shipped` | `blade.Expose` and `OrderStatus.Shipped` |
| `Blade::directive(...)` | `blade.Directive(...)` |
| `Blade::if(...)` | `blade.If(...)` |
| `$attributes->merge([...])` | `Attributes.Merge(M{...})` |
| `{{ $slot }}` | `{{ Slot }}` |
| `php artisan view:cache` | Nothing: views compile when the application starts |

## Differences beyond syntax

- Values follow [Go's rules](../basics/expressions.md#how-values-behave). Integer division drops the remainder, comparing a number with a string is an error, and the string `"0"` is true.
- A `@case` never falls through to the next case.
- `@can` takes an ability, not an ability's name.
- `@js` writes plain JSON, where Blade for PHP wraps it in `JSON.parse`.
- `@while`, `@unset`, `@component`, and `@slot` aren't available. Loop with `@for`, and write components as `<x-` tags.
- `@lang`, `@choice`, and `__()` aren't available, because Laravel Go has no translations yet.
- Rendering a Blade string inline, as `Blade::render` does, isn't available.
- `@inject` checks its service's name when the view renders, not when it compiles.
