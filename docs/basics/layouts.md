# Layouts and Stacks

- [Extending a layout](#extending-a-layout)
- [Including subviews](#including-subviews)
- [Stacks](#stacks)
- [The once directive](#the-once-directive)

## Extending a layout

A layout defines the page's shared HTML and yields to its children with `@yield`:

```blade
{{-- resources/views/layouts/app.blade --}}

<html>
    <head>
        <title>App Name - @yield("title")</title>
    </head>
    <body>
        @section("sidebar")
            This is the master sidebar.
        @show

        <div class="container">
            @yield("content")
        </div>
    </body>
</html>
```

A child view names its layout with `@extends` and fills the sections. `@parent` adds the layout's content of the section:

```blade
{{-- resources/views/child.blade --}}

@extends("layouts.app")

@section("title", "Page Title")

@section("sidebar")
    @parent

    <p>This is appended to the master sidebar.</p>
@endsection

@section("content")
    <p>This is my body content.</p>
@endsection
```

`@yield` may take a default, as in `@yield("title", "Home")`.

## Including subviews

`@include` renders another view with the current data and variables, plus any values you pass in an `M`:

```blade
@include("shared.errors")

@include("orders.row", M{"compact": true})
```

The included view reads everything by exported name, so a variable such as `order` is `Order` there, and the key `compact` is `Compact`.

`@includeIf` skips a view that doesn't exist, and `@includeWhen` and `@includeUnless` include a view when a condition is true or false. `@includeFirst([]string{"custom.nav", "nav"})` includes the first view that exists. `@each("orders.row", Orders, "order", "orders.empty")` includes a view for each item of a list, with the item as `Order`, and includes the last view when the list is empty.

A view may also include a view whose name it reads as it renders, as in `@include(Widget)`. Such a view can't have sections, yields, or fragments, because their names are shared with other views. Include those by their quoted name.

## Stacks

`@push` adds content to a named stack, which a layout renders with `@stack`. Pushes from child views and components all reach the layout, even when they render after the stack:

```blade
@push("scripts")
    <script src="/example.js"></script>
@endpush
```

```blade
<head>
    @stack("scripts")
</head>
```

`@prepend` adds content to the start of a stack. `@pushOnce` and `@prependOnce` add it once per page, however many times the view renders. `@pushIf(condition, "scripts")` pushes only when the condition is true.

## The once directive

`@once` renders its content once per page, which suits a script that a component needs no matter how many times the component appears:

```blade
@once
    @push("scripts")
        <script src="/charts.js"></script>
    @endpush
@endonce
```
