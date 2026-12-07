# Views and Data

- [Creating views](#creating-views)
- [Rendering views](#rendering-views)
- [Data and variables](#data-and-variables)
- [Displaying data](#displaying-data)
- [Raw output](#raw-output)
- [Blade and JavaScript frameworks](#blade-and-javascript-frameworks)
- [Comments](#comments)
- [Fragments](#fragments)

## Creating views

A Blade view is a file with the `.blade` extension in the views you pass to `blade.New`, usually `resources/views`. Its name leaves out `.blade` and uses dots for directories, so `resources/views/posts/show.blade` is the `posts.show` view:

```blade
{{-- resources/views/posts/show.blade --}}

<article>
    <h1>{{ Post.Title }}</h1>
    <p>Written by {{ Post.Author.Name }}</p>
</article>
```

## Rendering views

`blade.View` returns an HTML response that renders a Blade view with data, as `web.View` does for any other view:

```go
import (
	"go.laravel.com/web"

	blade "github.com/WendellAdriel/laravel-go-blade"
)

func Show(r *web.Request) *web.Response {
	post, err := models.Query[models.Post]().Find(r.Context(), r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}

	return blade.View("posts.show", map[string]any{"Post": post})
}
```

Blade views live under the `blade` namespace of the application's views. For an API that takes a view's name, such as a mail message, `blade.Name` returns that full name, so `blade.Name("posts.show")` is `blade::posts.show`.

## Data and variables

A view reads the data its handler passes by exported name. `Post` reads the `Post` field of a struct or the `Post` key of a map, and `Post.Author.Name` reads fields as Go code does. Give the keys of a data map exported names, such as `Post` rather than `post`.

A name that starts with a lowercase letter is a variable that the view set. `@for`, `@go`, `@inject`, `@error`, and `@session` set variables, and a variable exists until the block that set it ends. A `@section` or `@fragment` renders apart from the rest of the view, so it sees the view's data and `@inject` variables, but not variables set outside it.

Reading a name that nothing set is a compile error that names the file and line, so in production the mistake stops the application when it starts instead of failing a request.

## Displaying data

`{{ }}` displays a value, escaped for the place it appears. `nil` displays nothing, a bool displays `true` or `false`, and a type with a `String` method displays the method's result:

```blade
<p>Hello, {{ Name }}.</p>
<p>You have {{ len(Messages) }} new messages.</p>
```

## Raw output

`{!! !!}` displays a value without escaping it as HTML:

```blade
<div>{!! Post.Body !!}</div>
```

> [!WARNING]
> Use `{!! !!}` only with HTML that your application wrote or sanitized. A user's raw input in `{!! !!}` is a cross-site scripting hole.

## Blade and JavaScript frameworks

Some JavaScript frameworks also use `{{ }}`. Write `@{{ }}` to leave the braces for the framework, or wrap a larger block in `@verbatim` and `@endverbatim`. Write `@@` before a word to show a literal `@`, as in `@@if`.

To hand a value to JavaScript, `@json` and `@js` write it as JSON:

```blade
<script>
    const settings = @json(Settings);
    const name = @js(User.Name);
</script>
```

## Comments

Blade comments don't appear in the HTML that the view returns:

```blade
{{-- This comment won't be in the rendered HTML --}}
```

## Fragments

`@fragment` names part of a view that a handler may render alone, as [htmx](https://htmx.org) requests need:

```blade
@fragment("user-list")
    <ul>
        @for (_, user := range Users)
            <li>{{ user.Name }}</li>
        @endfor
    </ul>
@endfragment
```

The handler restricts the response to the fragment with `Fragment`. Stacks that the fragment pushes to are filled when it renders alone:

```go
return blade.View("dashboard", data).Fragment("user-list")
```
