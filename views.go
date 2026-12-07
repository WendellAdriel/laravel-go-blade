package blade

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/WendellAdriel/laravel-go-blade/internal/compiler"
	bladeruntime "github.com/WendellAdriel/laravel-go-blade/internal/runtime"
)

// compiledFS is the compiled views, as html/template files that the
// framework's view set reads under the blade namespace. With reload, it
// compiles them again when a source changes.
type compiledFS struct {
	sources  fs.FS
	registry *bladeruntime.Registry
	reload   bool

	mu    sync.Mutex
	stamp string
	built *compiledViews
}

// compiledViews are the views of one compile.
type compiledViews struct {
	files fstest.MapFS
	// html and text are the Blade views of each kind, and plain the
	// html/template views beside them.
	html, text, plain map[string]bool
	// layered are the views with sections, yields, or fragments, whose
	// define names other views share, so they include only by name.
	layered map[string]bool
	err     error
}

// A source is one Blade view's file.
type source struct {
	name, path, ext, text string
}

func (c *compiledFS) Open(name string) (fs.File, error) {
	built, err := c.current()
	if err != nil {
		return nil, err
	}

	return built.files.Open(name)
}

// View returns the template name of the view named name, for a view that
// a Blade view names only as it renders, and reports whether there is one.
// It reads the views the framework last opened, so it names a template of
// the set that is rendering.
func (c *compiledFS) View(name string) (string, bool) {
	c.mu.Lock()
	built := c.built
	c.mu.Unlock()
	if built == nil || built.layered[name] {
		return "", false
	}
	if tmpl, ok := built.resolver(".html")(name); ok {
		return tmpl, true
	}

	return built.resolver(".txt")(name)
}

// resolver returns how views of the kind ext name other views: blade::name
// for a Blade view, and the name as it is for an html/template view or
// another namespace's view.
func (v *compiledViews) resolver(ext string) func(name string) (string, bool) {
	own := v.html
	if ext == ".txt" {
		own = v.text
	}

	return func(name string) (string, bool) {
		switch {
		case own[name]:
			return Name(name), true
		case ext == ".html" && v.plain[name], strings.Contains(name, "::"):
			return name, true
		}

		return "", false
	}
}

// current returns the compiled views, compiling them first when they
// haven't been, or when a source changed during development.
func (c *compiledFS) current() (*compiledViews, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.built != nil && !c.reload {
		return c.built, c.built.err
	}
	stamp := ""
	if c.reload {
		stamp = fingerprint(c.sources)
		if c.built != nil && stamp == c.stamp {
			return c.built, c.built.err
		}
	}
	c.built, c.stamp = compileAll(c.sources, c.registry), stamp

	return c.built, c.built.err
}

// fingerprint describes the files of fsys, so a change to one changes it.
func fingerprint(fsys fs.FS) string {
	var stamp []byte
	_ = fs.WalkDir(fsys, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		if info, err := entry.Info(); err == nil {
			stamp = append(stamp, name...)
			stamp = strconv.AppendInt(append(stamp, ' '), info.Size(), 10)
			stamp = strconv.AppendInt(append(stamp, ' '), info.ModTime().UnixNano(), 10)
			stamp = append(stamp, '\n')
		}

		return nil
	})

	return string(stamp)
}

// compileAll reads and compiles every Blade view, in parallel.
func compileAll(sources fs.FS, registry *bladeruntime.Registry) *compiledViews {
	views := &compiledViews{files: fstest.MapFS{}, html: map[string]bool{}, text: map[string]bool{}, plain: map[string]bool{}, layered: map[string]bool{}}
	var all []source
	err := fs.WalkDir(sources, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		base, isBlade := strings.CutSuffix(name, ".blade")
		if !isBlade {
			if plain, ok := strings.CutSuffix(name, ".html"); ok {
				views.plain[viewName(plain)] = true
			}

			return nil
		}
		ext := ".html"
		if text, ok := strings.CutSuffix(base, ".txt"); ok {
			base, ext = text, ".txt"
		}
		text, err := fs.ReadFile(sources, name)
		if err != nil {
			return err
		}
		all = append(all, source{name: viewName(base), path: "resources/views/" + name, ext: ext, text: string(text)})

		return nil
	})
	for name, text := range registry.Templates() {
		all = append(all, source{name: name, path: "component " + name, ext: ".html", text: text})
	}
	if err != nil {
		views.err = err
		return views
	}
	for _, src := range all {
		kind := views.html
		if src.ext == ".txt" {
			kind = views.text
		}
		kind[src.name] = true
	}

	results := make([]*compiler.Result, len(all))
	errs := make([]error, len(all))
	var wg sync.WaitGroup
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i, src := range all {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			results[i], errs[i] = compiler.Compile(registry.Precompile(src.text), registry.Options(src.name, views.resolver(src.ext)))
			if errs[i] != nil {
				errs[i] = viewError(src.path, errs[i])
			}
		})
	}
	wg.Wait()
	if views.err = errors.Join(errs...); views.err != nil {
		return views
	}

	kinds := map[string]map[string]*compiler.Result{".html": {}, ".txt": {}}
	for i, src := range all {
		kinds[src.ext][Name(src.name)] = results[i]
		if results[i].Layered {
			views.layered[src.name] = true
		}
	}
	components := componentViews(registry, kinds[".html"])
	for i, src := range all {
		views.files[src.name+src.ext] = &fstest.MapFile{Data: []byte(assemble(src.name, results[i], kinds[src.ext], components))}
	}

	return views
}

// componentViews returns the template names of the views that a dynamic
// component may render: those under components/, and the class
// components'.
func componentViews(registry *bladeruntime.Registry, all map[string]*compiler.Result) map[string]bool {
	views := map[string]bool{}
	for name := range all {
		if strings.HasPrefix(name, Name("components.")) {
			views[name] = true
		}
	}
	for _, view := range registry.ComponentViews() {
		if _, ok := all[Name(view)]; ok {
			views[Name(view)] = true
		}
	}

	return views
}

// viewName returns the view a file's path names, with dots for slashes.
func viewName(file string) string {
	return strings.ReplaceAll(path.Clean(file), "/", ".")
}

// viewError names the file and line of a Blade view's mistake.
func viewError(path string, err error) error {
	var e *compiler.Error
	if errors.As(err, &e) {
		return fmt.Errorf("blade: %s:%d: %s", path, e.Line, e.Message)
	}

	return fmt.Errorf("blade: %s: %w", path, err)
}

// assemble returns the html/template file of a compiled view. A view whose
// page renders a @stack renders into a buffer first, when it's the page,
// so the stacks fill once every push has rendered.
func assemble(name string, result *compiler.Result, all map[string]*compiler.Result, components map[string]bool) string {
	var file strings.Builder
	if stacks(Name(name), all) {
		body := strconv.Quote(Name(name) + "@body")
		file.WriteString(`{{if bladeOuter}}{{bladeFinish (render ` + body + ` .)}}{{else}}{{template ` + body + ` .}}{{end}}{{define ` + body + `}}`)
		file.WriteString(result.Main)
		file.WriteString(`{{end}}`)
	} else {
		file.WriteString(result.Main)
	}
	file.WriteString(result.Defines)
	if result.DynamicViews || result.DynamicComponents {
		// A view named only as it renders must be in the view's set, so the
		// set includes the views it may name: the components for a dynamic
		// component, and every view without sections for a dynamic include.
		file.WriteString(`{{define ` + strconv.Quote(Name(name)+"@views") + `}}`)
		for _, other := range slices.Sorted(maps.Keys(all)) {
			included := result.DynamicViews && !all[other].Layered || result.DynamicComponents && components[other]
			if included && other != Name(name) {
				file.WriteString(`{{template ` + strconv.Quote(other) + ` .}}`)
			}
		}
		file.WriteString(`{{end}}`)
	}

	return file.String()
}

// stacks reports whether the view named name, or a view it renders,
// renders a @stack.
func stacks(name string, all map[string]*compiler.Result) bool {
	seen := map[string]bool{}
	var visit func(name string) bool
	visit = func(name string) bool {
		result, ok := all[name]
		if !ok || seen[name] {
			return false
		}
		seen[name] = true
		if result.Stacks || result.DynamicViews || result.DynamicComponents {
			return true
		}

		return slices.ContainsFunc(result.Refs, visit)
	}

	return visit(name)
}
