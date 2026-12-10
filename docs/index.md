---
layout: home

hero:
  name: Blade for Laravel Go
  text: Blade views for Laravel Go
  tagline: Write layouts, components, and directives as you do in Laravel, with Go expressions, compiled to html/template when your application starts.
  image:
    src: /hero.webp
    alt: Blade for Laravel Go
  actions:
    - theme: brand
      text: Get started
      link: /getting-started/installation
    - theme: alt
      text: Overview
      link: /overview
    - theme: alt
      text: Benchmarks
      link: /reference/performance

features:
  - title: The Blade you know
    details: "@if, @for, @extends, @section, @push, @include, and <x-alert> components, with slots, attributes, and @aware."
  - title: Go expressions
    details: "Write {{ Post.Title }} and @for (_, post := range Posts). Go's parser checks every expression when the application starts."
  - title: Escaped by html/template
    details: Views compile to Go's html/template, so every value is escaped for the place it appears.
  - title: Class components
    details: A Go struct with props, a Mount method, and methods its view calls, registered with blade.ClassComponent.
  - title: Extensible
    details: Custom directives, custom if statements, exposed values, injected services, and formatters for your own types.
  - title: Fast
    details: "Faster than Blade on PHP in every benchmarked scenario: pages render 2.4 to 4.9 times faster, and every view compiles 4 times faster than view:cache."
---
