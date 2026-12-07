package blade

import (
	"context"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/web"

	"github.com/WendellAdriel/laravel-go-blade/internal/runtime"
)

// Namespace is the views namespace that Blade views render under, as in
// blade::posts.show.
const Namespace = "blade"

// Package compiles an application's Blade views and registers them, with
// the functions they call, as a Laravel Go package.
type Package struct {
	views    fs.FS
	registry *runtime.Registry
}

// New returns the package that compiles the Blade views in views, usually
// the application's embedded resources/views, with the extensions:
//
//	laravel.Options{
//		Packages: []laravel.Package{
//			blade.New(resources.Views, blade.ClassComponent[components.Alert]("alert")),
//		},
//	}
//
// A Blade view is a .blade file, such as posts/show.blade for the posts.show
// view, or a .txt.blade file for a plain-text view. In debug mode, the views
// are read from resources/views on disk when it's there, and compile again
// when one changes. The application reloads its views only when it knows
// them, so set laravel.Options.Views to the same views for edits to show
// without a restart.
func New(views fs.FS, extensions ...Extension) *Package {
	registry := runtime.NewRegistry()
	for _, e := range extensions {
		e.apply(registry)
	}

	return &Package{views: views, registry: registry}
}

// Register compiles the views and registers them under [Namespace], with the
// functions that compiled views call.
func (p *Package) Register(app *laravel.Registrar) error {
	if err := p.registry.Err(); err != nil {
		return err
	}
	sources, reload := p.views, false
	cfg := app.Config()
	if dir := filepath.Join(cfg.App.BasePath, "resources", "views"); cfg.App.Debug {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			sources, reload = os.DirFS(dir), true
		}
	}
	if sources == nil {
		return fmt.Errorf("blade: New needs the views to compile, such as resources.Views")
	}

	compiled := &compiledFS{sources: sources, registry: p.registry, reload: reload}
	if !reload {
		if _, err := compiled.current(); err != nil {
			return err
		}
	}
	app.Views(Namespace, compiled)
	app.ViewFuncs(func(ctx context.Context) template.FuncMap {
		return runtime.Funcs(ctx, p.registry, compiled)
	})

	return nil
}

// Name returns the name a Blade view renders by, such as blade::posts.show
// for posts.show, for APIs that take a view's name, such as mail.Message.
func Name(view string) string {
	return Namespace + "::" + view
}

// View returns an HTML response that renders the Blade view named name with
// data, as web.View does any other view:
//
//	return blade.View("posts.show", map[string]any{"Post": post})
func View(name string, data any) *web.Response {
	return web.View(Name(name), data)
}
