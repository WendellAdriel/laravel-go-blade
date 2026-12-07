# Mixing with html/template

- [Introduction](#introduction)
- [Including html/template views from Blade](#including-html-template-views-from-blade)
- [Rendering Blade views from html/template](#rendering-blade-views-from-html-template)

## Introduction

Blade views live beside your application's other views, so you may move to Blade one page at a time. Keep `.html` views where they are, and add `.blade` views as you go. When a Blade view and an `html/template` view share a name, such as `welcome.blade` and `welcome.html`, `web.View("welcome")` renders the `html/template` one, and a Blade view's `@include("welcome")` renders the Blade one.

## Including html/template views from Blade

A Blade view includes an `html/template` view by its name, as it includes a Blade view:

```blade
@include("partials.analytics")
```

A view of a package's namespace is included by its full name, as in `@include("billing::invoice")`.

## Rendering Blade views from html/template

An `html/template` view renders a Blade view with `render` and the Blade view's full name:

```html
<aside>{{render "blade::widgets.cart" .}}</aside>
```

Each Blade view rendered this way fills its own stacks, so two widgets on one page each get their pushes.
