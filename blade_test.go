package blade_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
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

func (s *Stat) IsMany() bool {
	return s.Value > 2
}

var spaces = regexp.MustCompile(`\s+`)

func files(views map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, text := range views {
		fsys[name] = &fstest.MapFile{Data: []byte(text)}
	}

	return fsys
}

// app returns a client of an application with the Blade views and
// extensions, which answers GET / with handler.
func app(t *testing.T, views map[string]string, handler func(*web.Request) *web.Response, extensions ...blade.Extension) *laraveltest.Client {
	t.Helper()
	cfg := laraveltest.Config()
	cfg.App.Debug = false

	return laraveltest.New(t, laravel.Options{
		Config:   cfg,
		Packages: []laravel.Package{blade.New(files(views), extensions...)},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/", handler)
		}},
	})
}

// get renders / with handler, and returns its body with whitespace
// collapsed.
func get(t *testing.T, views map[string]string, handler func(*web.Request) *web.Response, extensions ...blade.Extension) string {
	t.Helper()
	res := app(t, views, handler, extensions...).Get("/")
	if res.Status != 200 {
		t.Fatalf("GET / = %d: %v\n%s", res.Status, res.Cause, res.Body)
	}

	return collapse(res.Body)
}

func collapse(s string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(s, " "))
}

func view(name string, data any) func(*web.Request) *web.Response {
	return func(*web.Request) *web.Response { return blade.View(name, data) }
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
	}, view("orders", map[string]any{"Title": "Orders & more", "Orders": []string{"A", "B"}}))

	want := `<head><script src="/orders.js"></script></head><title>Orders &amp; more</title> Layout side Child side <main><li>1. A</li> <li>2. B</li> </main> titled`
	if body != want {
		t.Errorf("got  %s\nwant %s", body, want)
	}
}

func TestComponentsSlotsAndClassComponents(t *testing.T) {
	body := get(t, map[string]string{
		"components/alert.blade": `@props(M{"type": "info"})
<div {{ Attributes.Merge(M{"class": "alert alert-" + Type}) }}>@if (Title)<b>{{ Title }}</b>@endif {{ Slot }}</div>`,
		"components/stat.blade": `<span>{{ Label }}: {{ Display }}{{ cond(IsMany(), "!", "") }}</span>`,
		"page.blade": `@go(who := "<you>")
<x-alert type="error" class="mb-4"><x-slot:title>Oops</x-slot>Hi {{ who }}</x-alert>
<x-stat label="Stars" :value="Count" />
<x-dynamic-component :component="Kind" />`,
	}, view("page", map[string]any{"Count": 3, "Kind": "alert"}), blade.ClassComponent[Stat]("stat"))

	want := `<div class="alert alert-error mb-4"><b>Oops</b> Hi &lt;you&gt;</div> <span>Stars: ***!</span> <div class="alert alert-info"> </div>`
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

func TestIncludesEachOnceAndAware(t *testing.T) {
	body := get(t, map[string]string{
		"partials/row.blade":    `<li>{{ Item }}{{ or(Suffix, "") }}</li>`,
		"partials/empty.blade":  `<li>none</li>`,
		"components/menu.blade": `@props(M{"color": "gray"})<ul>{{ Slot }}</ul>`,
		"components/item.blade": `@aware(M{"color": "gray"})<li class="{{ Color }}">{{ Slot }}</li>`,
		"page.blade": `@for (_, item := range Items)@include("partials.row", M{"suffix": "!"})@endfor
@include(Dynamic, M{"item": "dyn"})
@includeIf("partials.missing")
@includeWhen(len(Items) > 1, "partials.row", M{"item": "many"})
@each("partials.row", None, "item", "partials.empty")
@once<i>once</i>@endonce
<x-menu color="red"><x-item>A</x-item></x-menu>`,
	}, view("page", map[string]any{"Items": []string{"a"}, "Dynamic": "partials.row", "None": []string{}}))

	want := `<li>a!</li><li>dyn</li><li>none</li><i>once</i><ul><li class="red">A</li></ul>`
	if body != want {
		t.Errorf("got  %s\nwant %s", body, want)
	}
}

func TestStacksFillInAFragmentAndInEachBladeViewOfAPage(t *testing.T) {
	client := app(t, map[string]string{
		"list.blade": `<h1>List</h1>@fragment("items")<ul>@stack("items")</ul>@push("items")<li>a</li>@endpush @endfragment`,
	}, func(*web.Request) *web.Response { return blade.View("list", nil).Fragment("items") })
	if body := collapse(client.Get("/").Body); body != `<ul><li>a</li></ul>` {
		t.Errorf("fragment = %s, want its stack filled", body)
	}

	cfg := laraveltest.Config()
	cfg.App.Debug = false
	client = laraveltest.New(t, laravel.Options{
		Config:   cfg,
		Views:    files(map[string]string{"page.html": `{{render "blade::widget" .}}|{{render "blade::widget" .}}`}),
		Packages: []laravel.Package{blade.New(files(map[string]string{"widget.blade": `[@stack("s")]@push("s") x @endpush`}))},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/", func(*web.Request) *web.Response { return web.View("page", nil) })
		}},
	})
	if body := collapse(client.Get("/").Body); body != `[ x ]|[ x ]` {
		t.Errorf("page = %s, want [ x ]|[ x ]", body)
	}
}

func TestHTMLAndTextViewsOfOneName(t *testing.T) {
	views := map[string]string{
		"mail.blade":               `<head>@stack("s")</head><x-box>{{ Name }}</x-box>@push("s")<meta>@endpush`,
		"components/box.blade":     `<b>{{ Slot }}</b>`,
		"mail.txt.blade":           `Hi @include("greeting") <x-box>{{ Name }}</x-box>`,
		"greeting.txt.blade":       `there,`,
		"components/box.txt.blade": `[{{ Slot }}]`,
	}
	var email *mail.Email
	client := app(t, views, func(r *web.Request) *web.Response {
		var err error
		email, err = mail.Render(r.Context(), mail.Message{
			To: []mail.Address{{Email: "ada@example.com"}}, Subject: "Hi",
			View: blade.Name("mail"), TextView: blade.Name("mail"), Data: map[string]any{"Name": "A&B"},
		})
		if err != nil {
			return web.Fail(err)
		}

		return web.Text("sent")
	})
	if res := client.Get("/"); res.Status != 200 {
		t.Fatalf("GET / = %d: %v", res.Status, res.Cause)
	}
	if got := collapse(email.Text); got != `Hi there, [A&B]` {
		t.Errorf("text = %q, want %q", got, `Hi there, [A&B]`)
	}
	if got := collapse(email.HTML); !strings.Contains(got, `<head><meta></head><b>A&amp;B</b>`) {
		t.Errorf("html = %s, want its stack and component", got)
	}
}

func TestExtensions(t *testing.T) {
	type Product struct{ Stock int }
	body := get(t, map[string]string{
		"page.blade": `@inject("greeter", "Greeter")
@money(Cents) {{ Price }} {{ Status.Label("paid") }}
@lowstock(Item) low @else plenty @endlowstock
{{ greeter }} [[shout]]`,
	}, view("page", map[string]any{"Cents": 1250, "Price": price(5), "Item": Product{Stock: 2}}),
		blade.Directive("money", func(args *blade.Args) (string, error) {
			return "{{ printf \"$%.2f\" (bladeDiv " + args.Expr(0) + " 100.0) }}", args.Err()
		}),
		blade.Stringable(func(p price) string { return "€" + strings.Repeat("I", int(p)) }),
		blade.Expose("Status", map[string]any{"Label": strings.ToUpper}),
		blade.If("lowstock", func(p Product) bool { return p.Stock < 5 }),
		blade.Services(func(context.Context) any { return struct{ Greeter string }{"hello"} }),
		blade.Precompile(func(src string) string { return strings.ReplaceAll(src, "[[shout]]", "{{ \"HEY\" }}") }),
	)

	want := `$12.50 €IIIII PAID low hello HEY`
	if body != want {
		t.Errorf("got  %s\nwant %s", body, want)
	}
}

type price int

func TestDynamicIncludesRefuseViewsWithSections(t *testing.T) {
	res := app(t, map[string]string{
		"card.blade": `@fragment("body") card @endfragment`,
		"page.blade": `@include(Name)`,
	}, view("page", map[string]any{"Name": "card"})).Get("/")
	if res.Status != 500 || res.Cause == nil || !strings.Contains(res.Cause.Error(), "include only by their quoted name") {
		t.Errorf("GET / = %d, %v: want the view refused by name", res.Status, res.Cause)
	}
}

func TestDebugModeCompilesEditedViewsAgain(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "resources", "views")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(dir, "page.blade")
	if err := os.WriteFile(page, []byte(`one @includeIf("extra")`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := laraveltest.Config()
	cfg.App.BasePath = base
	client := laraveltest.New(t, laravel.Options{
		Config:   cfg,
		Views:    os.DirFS(dir),
		Packages: []laravel.Package{blade.New(os.DirFS(dir))},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/", view("page", nil))
		}},
	})
	if body := collapse(client.Get("/").Body); body != "one" {
		t.Fatalf("before = %q", body)
	}
	time.Sleep(10 * time.Millisecond)
	if err := os.WriteFile(page, []byte(`{{ "two" }}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if body := collapse(client.Get("/").Body); body != "two" {
		t.Errorf("after = %q, want two", body)
	}

	// A new view compiles the views that name it again, though their text
	// didn't change.
	if err := os.WriteFile(page, []byte(`one @includeIf("extra")`), 0o600); err != nil {
		t.Fatal(err)
	}
	if body := collapse(client.Get("/").Body); body != "one" {
		t.Fatalf("without extra = %q", body)
	}
	if err := os.WriteFile(filepath.Join(dir, "extra.blade"), []byte(`+extra`), 0o600); err != nil {
		t.Fatal(err)
	}
	if body := collapse(client.Get("/").Body); body != "one +extra" {
		t.Errorf("with extra = %q, want one +extra", body)
	}
}
