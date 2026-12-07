# Directives

- [Introduction](#introduction)
- [If statements](#if-statements)
- [Authentication and authorization](#authentication-and-authorization)
- [Switch statements](#switch-statements)
- [Loops](#loops)
- [The loop variable](#the-loop-variable)
- [Setting variables with go](#setting-variables-with-go)
- [Conditional classes and attributes](#conditional-classes-and-attributes)
- [Forms and assets](#forms-and-assets)

## Introduction

A directive starts with `@` and takes Go expressions in parentheses. Text that starts with `@` but isn't a directive, such as a CSS `@media` rule or an email address, stays as the view wrote it.

## If statements

`@if`, `@elseif`, `@else`, and `@endif` choose what to render. `@unless` renders its content when the condition is false:

```blade
@if (len(Records) == 1)
    I have one record!
@elseif (len(Records) > 1)
    I have multiple records!
@else
    I don't have any records!
@endif

@unless (User != nil)
    You're not signed in.
@endunless
```

`@env("local")` and `@production` check the application's environment. `@hasSection("navigation")` and `@sectionMissing("navigation")` check whether a child view filled a [section](layouts.md#extending-a-layout). `@session("status")` renders its content when the session has the key, with its value in `value`:

```blade
@session("status")
    <div class="alert">{{ value }}</div>
@endsession
```

## Authentication and authorization

`@auth` renders its content for a logged-in user, and `@guest` for a guest. `user()` returns the user:

```blade
@auth
    <span>{{ user().Name }}</span>
@endauth

@guest
    <a href="{{ route("login") }}">Log in</a>
@endguest
```

`@can`, `@cannot`, and `@canany` check an ability. A Go view can't look a policy up by name, so pass the ability itself, from a function in your `ViewFuncs`:

```blade
@can(updatePost(Post))
    <a href="{{ route("posts.edit", "post", Post.ID) }}">Edit</a>
@endcan
```

`@error("title")` renders its content when the field has a validation error, with the first message in `message`. `errors` is the request's error bag:

```blade
<input name="title" value="{{ old("title") }}">

@error("title")
    <p class="error">{{ message }}</p>
@enderror
```

## Switch statements

`@switch`, `@case`, `@default`, and `@endswitch` choose one block. As in Go, a case may list several values and never falls through, so `@break` is optional:

```blade
@switch (Order.Status)
    @case ("shipped", "delivered")
        On its way
        @break
    @case ("cancelled")
        Cancelled
    @default
        Processing
@endswitch
```

## Loops

`@for` takes a Go `for` clause. A `range` clause loops over a slice, a map, an `M`, a string, an integer, or an `iter.Seq`, and a counter clause counts:

```blade
@for (_, user := range Users)
    <p>This is user {{ user.ID }}</p>
@endfor

@for (i := 0; i < 10; i++)
    The current value is {{ i }}
@endfor

@for (range 3)
    <span>★</span>
@endfor
```

As in Go, the first variable of a range over a slice is the index, so write `_, user` for the item. `@empty` adds content for a loop with nothing to loop over:

```blade
@for (_, user := range Users)
    <li>{{ user.Name }}</li>
@empty
    <p>No users</p>
@endfor
```

`@continue` and `@break` skip an item or end the loop, and may take a condition, as in `@continue(user.Type == 1)`.

## The loop variable

Inside a `range` loop, `loop` describes the current item:

| Field | Description |
| --- | --- |
| `loop.Index` | The index of the current item, starting at 0. |
| `loop.Iteration` | The current iteration, starting at 1. |
| `loop.Remaining` | The number of items after the current one. |
| `loop.Count` | The number of items in the list. |
| `loop.First` | Whether this is the first item. |
| `loop.Last` | Whether this is the last item. |
| `loop.Even` | Whether this is an even iteration. |
| `loop.Odd` | Whether this is an odd iteration. |
| `loop.Depth` | The nesting level of the loop, starting at 1. |
| `loop.Parent` | The parent loop's variable, in a nested loop. |

## Setting variables with go

`@go` runs Go statements that set variables. It takes one statement inline, or several in a block:

```blade
@go(total := 0)

@go
    discount := or(Order.Discount, 0)
    total = Order.Subtotal - discount
@endgo
```

`@go` takes `:=`, `=`, the other assignment operators, `++`, `--`, `var x = value`, and function calls. A variable set inside a `@for` with `=` keeps its value after the loop, so a loop may add to a total. Anything more than a few assignments belongs in your handler.

## Conditional classes and attributes

`@class` writes a `class` attribute from an `M` of classes and conditions. `@style` does the same for inline styles:

```blade
<span @class(M{"p-4": true, "font-bold": IsActive, "bg-red": HasError})></span>
```

`@checked`, `@selected`, `@disabled`, `@readonly`, and `@required` write their attribute when the condition is true:

```blade
<input type="checkbox" name="active" @checked(User.Active)>
```

## Forms and assets

`@csrf` writes the hidden CSRF token field, and `@method("PUT")` writes the field that sets the request's method:

```blade
<form method="POST" action="{{ route("posts.update", "post", Post.ID) }}">
    @csrf
    @method("PUT")
</form>
```

`@vite("resources/css/app.css", "resources/js/app.js")` writes the tags for Vite assets, and `@viteReactRefresh` writes React's refresh script in development.
