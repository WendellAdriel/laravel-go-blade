package blade_test

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	blade "github.com/WendellAdriel/laravel-go-blade"
)

type Stat struct {
	blade.Component
	Label   string `prop:"label,required"`
	Value   int    `prop:"value"`
	Display string `prop:"-"`
}

func (s *Stat) Mount(context.Context) error {
	s.Display = strings.Repeat("*", s.Value)
	return nil
}

var spaces = regexp.MustCompile(`\s+`)

// get renders path in an application with the views and extensions, and
// returns its body with whitespace collapsed.
func get(t *testing.T, files map[string]string, path string, handler func(*web.Request) *web.Response, extensions ...blade.Extension) string {
	t.Helper()
	views := fstest.MapFS{}
	for name, text := range files {
		views[name] = &fstest.MapFile{Data: []byte(text)}
	}
	cfg := laraveltest.Config()
	cfg.App.Debug = false
	client := laraveltest.New(t, laravel.Options{
		Config:   cfg,
		Packages: []laravel.Package{blade.New(views, extensions...)},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get(path, handler)
		}},
	})
	res := client.Get(path)
	if res.Status != 200 {
		t.Fatalf("GET %s = %d: %v\n%s", path, res.Status, res.Cause, res.Body)
	}

	return strings.TrimSpace(spaces.ReplaceAllString(res.Body, " "))
}

func TestLayoutsSectionsAndStacksPushedAfterTheStack(t *testing.T) {
	body := get(t, map[string]string{
		"layouts/app.blade": `<head>@stack("scripts")</head><title>@yield("title", "Home")</title>
@section("side")
Layout side
@show
<main>@yield("content")</main>
@hasSection("title") titled @endif`,
		"orders.blade": `@extends("layouts.app")
@section("title", Title)
@section("side")
@parent
Child side
@endsection
@section("content")
@for (_, order := range Orders)
<li>{{ loop.Iteration }}. {{ order }}</li>
@endfor
@push("scripts")<script src="/orders.js"></script>@endpush
@endsection`,
	}, "/orders", func(*web.Request) *web.Response {
		return blade.View("orders", map[string]any{"Title": "Orders & more", "Orders": []string{"A", "B"}})
	})

	want := `<head><script src="/orders.js"></script></head><title>Orders &amp; more</title> Layout side Child side <main><li>1. A</li> <li>2. B</li> </main> titled`
	if body != want {
		t.Errorf("got  %s\nwant %s", body, want)
	}
}

func TestComponentsSlotsAndClassComponents(t *testing.T) {
	body := get(t, map[string]string{
		"components/alert.blade": `@props(M{"type": "info"})
<div {{ Attributes.Merge(M{"class": "alert alert-" + Type}) }}>@if (Title)<b>{{ Title }}</b>@endif {{ Slot }}</div>`,
		"components/stat.blade": `<span>{{ Label }}: {{ Display }}</span>`,
		"page.blade": `@go(who := "<you>")
<x-alert type="error" class="mb-4"><x-slot:title>Oops</x-slot>Hi {{ who }}</x-alert>
<x-stat label="Stars" :value="Count" />
<x-dynamic-component :component="Kind" />`,
	}, "/", func(*web.Request) *web.Response {
		return blade.View("page", map[string]any{"Count": 3, "Kind": "alert"})
	}, blade.ClassComponent[Stat]("stat"))

	want := `<div class="alert alert-error mb-4"><b>Oops</b> Hi &lt;you&gt;</div> <span>Stars: ***</span> <div class="alert alert-info"> </div>`
	if body != want {
		t.Errorf("got  %s\nwant %s", body, want)
	}
}

func TestCompileErrorsNameTheFileAndLine(t *testing.T) {
	views := fstest.MapFS{"broken.blade": {Data: []byte("<p>\n@if (Ready)\n")}}
	cfg := laraveltest.Config()
	cfg.App.Debug = false
	_, err := laravel.New(laravel.Options{Config: cfg, Packages: []laravel.Package{blade.New(views)}})
	if err == nil || !strings.Contains(err.Error(), "resources/views/broken.blade:2: @if is never closed") {
		t.Errorf("got %v, want the file and line of the unclosed @if", err)
	}
}
