# Expressions

- [Introduction](#introduction)
- [Choosing a value](#choosing-a-value)
- [How values behave](#how-values-behave)
- [Functions](#functions)

## Introduction

Expressions in `{{ }}`, in directives, and in a component's bound attributes are Go expressions. The compiler parses them with Go's own parser, and anything a view can't do is a compile error that names the file and line.

| Syntax | Example |
| --- | --- |
| Data and variables | `Title`, `post` |
| Fields and methods | `Post.Title`, `Post.Excerpt(20)`, `IsAdmin()` |
| Indexes and slices | `Settings["theme"]`, `Items[0]`, `Items[1:3]` |
| Literals | `"Hello"`, `` `raw` ``, `42`, `1.5`, `'x'`, `true`, `nil` |
| Maps | `M{"class": "active"}`, `map[string]int{"a": 1}` |
| Slices | `[]string{"a", "b"}`, `[]M{{"label": "Home"}}` |
| Arithmetic | `Price * 2`, `"Hello, " + Name` |
| Comparison | `==`, `!=`, `<`, `<=`, `>`, `>=` |
| Logic | `&&`, `\|\|`, `!` |
| Conversions | `int(x)`, `int64(x)`, `float64(x)`, `string(x)` |
| Predeclared functions | `len(x)`, `cond(c, a, b)`, `or(a, b)`, `print(a, b)`, `printf("%.2f", x)` |
| [Exposed values](../digging-deeper/extending.md#exposing-values) | `OrderStatus.Shipped`, `OrderStatus.Label(s)` |

`M` is a map that keeps its keys in the order the view writes them, which `@class`, `@props`, and attribute defaults rely on. A call of an exported name without a receiver, such as `IsAdmin()`, calls a method of the view's data, as `Title` reads its field. A method whose first parameter is a `context.Context` receives the context of the render.

## Choosing a value

Go has no ternary operator, so views have two functions in its place. `cond(c, a, b)` returns `a` when `c` holds and `b` otherwise, and `or(a, b)` returns the first argument that isn't a zero value:

```blade
<span>{{ cond(Order.Paid(), "Paid", "Due") }}</span>
<h1>{{ or(Title, "Untitled") }}</h1>
```

`cond` is a function, so all three arguments are evaluated before it chooses one. When a branch would fail, such as reading a field of a `nil` pointer, write `@if` instead.

## How values behave

Values follow Go's rules, with the untyped constants of a Go program:

- `7 / 2` is `3` and `7.0 / 2` is `3.5`, since integer division drops the remainder.
- `+` adds numbers or joins two strings.
- Numbers of different types compare by value, and a named string type, such as `type Status string`, compares with a string.
- Comparing values of different kinds, such as a number and a string, fails the render.
- `len` counts the bytes of a string, as Go does.
- Reading a map's missing key returns the zero value, and indexing a slice out of range fails the render.

A condition, as in `@if`, `!`, `&&`, and `||`, is false for a zero value, an empty slice or map, and an empty slot or attribute list. Any other value is true, so the string `"0"` is true.

## Functions

A view calls the framework's view helpers, such as `route`, `config`, `old`, `upper`, and `date`, and the functions in your `ViewFuncs` option, by name. Their names start with a lowercase letter, since an exported name calls a method of the data:

```blade
<a href="{{ route("posts.show", "post", Post.ID) }}">{{ upper(Post.Title) }}</a>
<p>{{ config().App.Name }}</p>
<input name="title" value="{{ old("title", Post.Title) }}">
```

Calling a function that isn't one of these is a compile error. To give views a function of your own, add it to `ViewFuncs` in your application options, or [expose](../digging-deeper/extending.md#exposing-values) it under a name.
