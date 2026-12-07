# Changelog

Here's an overview of the features in each release of the package.

## 0.1.0 (unreleased)

* Initial release of Laravel Go Blade, from the Blade proposal for Laravel Go ([laravel/go-framework#312](https://github.com/laravel/go-framework/pull/312)).
* Compile `.blade` and `.txt.blade` views with Go expressions to `html/template` when the application starts.
* Directives for conditions, loops, switches, authentication, authorization, forms, Vite, JSON, and conditional classes and attributes.
* Layouts with `@extends`, sections, `@yield`, `@parent`, stacks, `@once`, includes, `@each`, and fragments.
* Anonymous and class components, slots, attributes, `@props`, `@aware`, and dynamic components.
* Extensions for custom directives, custom if statements, displaying your own types, exposed values, injected services, and precompilers.
* Reload edited views in debug mode, compiling only the views whose text changed.
* Render pages faster than Blade on PHP. See [Performance](../reference/performance.md).
