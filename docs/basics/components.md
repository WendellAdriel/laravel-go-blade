# Components

- [Anonymous components](#anonymous-components)
- [Attributes](#attributes)
- [Slots](#slots)
- [Class components](#class-components)
- [Dynamic components](#dynamic-components)

## Anonymous components

A component is a view under `components/` that other views render with an `<x-` tag. `resources/views/components/alert.blade` is the `<x-alert>` component, and `components/forms/input.blade` is `<x-forms.input>`. A component in `components/card/index.blade` or `components/card/card.blade` is `<x-card>`.

`@props` declares the component's props in an `M`, with their defaults. A prop without a default is `nil`, and the component reads each prop by its exported name:

```blade
{{-- resources/views/components/alert.blade --}}

@props(M{"type": "info", "message": nil})

<div {{ Attributes.Merge(M{"class": "alert alert-" + Type}) }}>
    {{ Message }}
</div>
```

```blade
<x-alert type="error" :message="Flash" class="mb-4" />
```

An attribute with a `:` prefix passes a Go expression, and one without passes a string. A prop in kebab case, such as `alert-type`, is `AlertType` in the component.

A bound attribute's value sits inside the attribute's quotes. Inside parentheses, brackets, or braces, a `"` starts a Go string, as in `:title="cond(Done, "Done", "Open")"`. Elsewhere, write the string with backticks.

A child component reads a value from a parent component with `@aware`, as in `@aware(M{"color": "gray"})`.

## Attributes

`Attributes` holds the tag's attributes that aren't props, and `{{ Attributes }}` writes them. A `true` value writes the attribute's name alone, and a `false` or `nil` value leaves it out. A bound value is escaped for its attribute, as `html/template` escapes `{{ }}`.

`Merge` adds default attributes. A given `class` or `style` adds to the default, and any other given attribute replaces it:

```blade
<div {{ Attributes.Merge(M{"class": "alert", "role": "alert"}) }}>
    {{ Slot }}
</div>
```

`Attributes` also has the `Class`, `Only`, `Except`, `Has`, `HasAny`, `Get`, `WhereStartsWith`, `WhereDoesntStartWith`, `First`, and `Prepends` methods. They're the methods of [`blade.Attributes`](https://pkg.go.dev/github.com/WendellAdriel/laravel-go-blade#Attributes).

## Slots

`Slot` holds the content between the component's tags. A named slot uses an `<x-slot>` tag, and the component reads it by its exported name:

```blade
<x-alert>
    <x-slot:title>Server error</x-slot>

    <strong>Whoops!</strong> Something went wrong!
</x-alert>
```

```blade
{{-- resources/views/components/alert.blade --}}

<div class="alert">
    @if (Title)
        <h2 {{ Title.Attributes.Class(M{"font-bold": true}) }}>{{ Title }}</h2>
    @endif
    {{ Slot }}
</div>
```

A slot is a [`blade.Slot`](https://pkg.go.dev/github.com/WendellAdriel/laravel-go-blade#Slot), with the `IsEmpty`, `IsNotEmpty`, and `HasActualContent` methods, and its tag's attributes in `Attributes`. A condition on an empty or missing slot is false.

## Class components

A class component is a Go struct that prepares data for its view. The struct embeds `blade.Component`, and its exported fields are its props:

```go
package components

import (
	"context"

	blade "github.com/WendellAdriel/laravel-go-blade"

	"app/services"
)

type Alert struct {
	blade.Component
	Type    string `prop:"type"`
	Message string `prop:"message,required"`
	Icon    string `prop:"-"`
}

func (a *Alert) Mount(ctx context.Context) error {
	a.Icon = services.From(ctx).Icons.For(a.Type)

	return nil
}

func (a *Alert) IsError() bool {
	return a.Type == "error"
}
```

A field's prop name is its name in kebab case, or the name in its `prop` tag. `required` fails the view when the tag doesn't set the prop, and `-` hides a field from the tag. A string attribute converts to the field's type, so `count="3"` sets an `int` field.

Register the component with `blade.ClassComponent` when you create the package:

```go
blade.New(resources.Views,
	blade.ClassComponent[components.Alert]("alert"),
)
```

`<x-alert>` now renders `resources/views/components/alert.blade`, which reads the struct's fields and methods:

```blade
<div {{ Attributes.Class(M{"alert": true, "alert-danger": IsError()}) }}>
    {{ Icon }} {{ Message }}
</div>
```

A component's pointer may have these methods:

- `Mount(ctx context.Context) error` runs after the tag sets the props, and may read services and the request from `ctx`.
- `ShouldRender(ctx context.Context) bool` skips the component when it returns `false`.
- `View() string` names the component's view, in place of `components.<name>`.
- `Template() string` returns the component's Blade source, for a component without a view file.

## Dynamic components

`<x-dynamic-component>` renders the component that its `component` attribute names:

```blade
<x-dynamic-component :component="ComponentName" class="mt-4" />
```
