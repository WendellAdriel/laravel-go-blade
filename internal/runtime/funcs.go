package runtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html/template"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/validation"

	"github.com/WendellAdriel/laravel-go-blade/internal/values"
)

// A Scope is the data of a define that captures the variables around it:
// the view's data, and the variables by name.
type Scope struct {
	R any
	L map[string]any
}

// State is what one render of a Blade view keeps: its stacks, the @once
// blocks it rendered, and the components it's inside.
type State struct {
	mu         sync.Mutex
	nonce      string
	stacks     map[string]*stackContent
	once       map[string]bool
	components []any
	// rendering reports whether a page is rendering, which finishes the
	// stacks once it ends.
	rendering bool
	// stacked reports whether the page renders a @stack.
	stacked bool
}

type stackContent struct {
	prepends, pushes []template.HTML
}

func newState() *State {
	nonce := make([]byte, 8)
	_, _ = rand.Read(nonce)

	return &State{nonce: hex.EncodeToString(nonce), stacks: map[string]*stackContent{}, once: map[string]bool{}}
}

// outer reports whether the view asking renders a page, because no other
// page is rendering, and so finishes its stacks.
func (s *State) outer() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rendering {
		return false
	}
	s.rendering = true

	return true
}

// placeholder returns where the stack's content goes once the render
// ends. Letters and digits read the same in every context html/template
// escapes for.
func (s *State) placeholder(name string) string {
	return "bladestack" + s.nonce + "x" + hex.EncodeToString([]byte(name))
}

var placeholders = regexp.MustCompile(`bladestack([0-9a-f]{16})x([0-9a-f]*)`)

// finish replaces the placeholders of the page's stacks with their
// content, and empties the stacks for the next page of the render.
func (s *State) finish(html string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rendering = false
	if !s.stacked {
		return html
	}
	stacks := s.stacks
	s.stacks, s.stacked = map[string]*stackContent{}, false

	return placeholders.ReplaceAllStringFunc(html, func(match string) string {
		parts := placeholders.FindStringSubmatch(match)
		name, err := hex.DecodeString(parts[2])
		if parts[1] != s.nonce || err != nil {
			return match
		}
		var b strings.Builder
		if content, ok := stacks[string(name)]; ok {
			for _, html := range slices.Backward(content.prepends) {
				b.WriteString(string(html))
			}
			for _, html := range content.pushes {
				b.WriteString(string(html))
			}
		}

		return b.String()
	})
}

func (s *State) stack(name string) *stackContent {
	content, ok := s.stacks[name]
	if !ok {
		content = &stackContent{}
		s.stacks[name] = content
	}

	return content
}

// An ErrorBag is errors: the validation errors a view shows.
type ErrorBag struct {
	errors validation.Errors
}

// Has reports whether any of the fields has an error, or whether there are
// any errors when no field is given.
func (b ErrorBag) Has(fields ...string) bool {
	if len(fields) == 0 {
		return b.Any()
	}

	return slices.ContainsFunc(fields, func(field string) bool { return len(b.errors.Messages(field)) > 0 })
}

// Any reports whether there are errors.
func (b ErrorBag) Any() bool {
	return len(b.errors) > 0
}

// First returns the field's first error, or the first of all errors.
func (b ErrorBag) First(field ...string) string {
	var messages []string
	if len(field) > 0 {
		messages = b.errors.Messages(field[0])
	} else {
		messages = b.All()
	}
	if len(messages) == 0 {
		return ""
	}

	return messages[0]
}

// Get returns the field's errors.
func (b ErrorBag) Get(field string) []string {
	return b.errors.Messages(field)
}

// All returns every error.
func (b ErrorBag) All() []string {
	var all []string
	for _, messages := range b.errors.All() {
		all = append(all, messages...)
	}

	return all
}

// Count returns the number of errors.
func (b ErrorBag) Count() int {
	return len(b.All())
}

// Views resolves the views that a Blade view names only as it renders.
type Views interface {
	// View returns the template of the view named name, and reports
	// whether there is one.
	View(name string) (string, bool)
}

// Funcs returns the functions that compiled views call, for one render
// with ctx. Each render has its own state: its stacks, its @once blocks,
// and the components it's inside.
func Funcs(ctx context.Context, registry *Registry, views Views) template.FuncMap {
	s := newState()

	return template.FuncMap{
		"bladeEcho": func(value any) any { return echo(registry, value) },
		"bladeRaw": func(value any) template.HTML {
			value = echo(registry, value)
			switch v := value.(type) {
			case template.HTML:
				return v
			case template.HTMLAttr:
				return template.HTML(v) // #nosec G203 -- {!! !!} writes the attributes unescaped, as the view asks.
			}

			return template.HTML(display(value)) // #nosec G203 -- {!! !!} writes the value unescaped, as the view asks.
		},
		"bladeConcat": func(parts ...any) string {
			var b strings.Builder
			for _, part := range parts {
				b.WriteString(display(echoString(registry, part)))
			}

			return b.String()
		},
		"bladeArray":  values.NewArray,
		"bladeSpread": spread,
		"bladeScope": func(root any, pairs ...any) Scope {
			locals := make(map[string]any, len(pairs)/2)
			for i := 0; i+1 < len(pairs); i += 2 {
				locals[pairs[i].(string)] = pairs[i+1]
			}

			return Scope{R: root, L: locals}
		},
		"bladeWith":  with,
		"bladeLoop":  func(items any, parent *Loop) ([]*Loop, error) { return loop(items, parent) },
		"bladeFor":   forRange,
		"bladeIndex": index,
		"bladeCall": func(obj any, name string, args ...any) (any, error) {
			return method(ctx, obj, name, args)
		},
		"bladeEq":     equal,
		"bladeLt":     func(a, b any) (bool, error) { n, err := compare(a, b); return n < 0, err },
		"bladeLe":     func(a, b any) (bool, error) { n, err := compare(a, b); return n <= 0, err },
		"bladeGt":     func(a, b any) (bool, error) { n, err := compare(a, b); return n > 0, err },
		"bladeGe":     func(a, b any) (bool, error) { n, err := compare(a, b); return n >= 0, err },
		"bladeAdd":    func(a, b any) (any, error) { return arithmetic("+", a, b) },
		"bladeSub":    func(a, b any) (any, error) { return arithmetic("-", a, b) },
		"bladeMul":    func(a, b any) (any, error) { return arithmetic("*", a, b) },
		"bladeDiv":    func(a, b any) (any, error) { return arithmetic("/", a, b) },
		"bladeMod":    func(a, b any) (any, error) { return arithmetic("%", a, b) },
		"bladeNeg":    func(a any) (any, error) { return arithmetic("-", 0, a) },
		"bladeTruthy": values.Truthy,
		// bladeOr returns the first value that is true as a condition, or
		// else the last value.
		"bladeOr": func(first any, rest ...any) any {
			all := append([]any{first}, rest...)
			for _, value := range all {
				if values.Truthy(value) {
					return value
				}
			}

			return all[len(all)-1]
		},
		"bladeList": func(items ...any) []any { return items },
		"bladeLen":  length,
		"bladeCond": func(cond, then, els any) any {
			if values.Truthy(cond) {
				return then
			}

			return els
		},
		"bladeConvert": convertTo,
		"bladeLiteral": func(text string) values.Literal { return values.Literal(text) },
		"bladeJS": func(value any) (template.JS, error) {
			encoded, err := toJSON(value)

			return template.JS(encoded), err // #nosec G203 -- toJSON escapes the value for a script.
		},
		"bladeClass": func(classes any) (template.HTMLAttr, error) {
			list, err := values.ClassList(classes)

			return template.HTMLAttr(`class="` + template.HTMLEscapeString(list) + `"`), err // #nosec G203 -- the class list is HTML-escaped.
		},
		"bladeStyle": func(value any) (template.HTMLAttr, error) {
			list, err := styles(value)

			return template.HTMLAttr(`style="` + template.HTMLEscapeString(list) + `"`), err // #nosec G203 -- the style list is HTML-escaped.
		},

		"bladeCtx":    func() context.Context { return ctx },
		"bladeErrors": func(errors validation.Errors) ErrorBag { return ErrorBag{errors} },
		"bladeEnv": func(names ...any) bool {
			env := string(config.From(ctx).App.Env)
			return slices.ContainsFunc(names, func(name any) bool { return display(name) == env })
		},
		"bladeIf": func(name string, args ...any) (bool, error) {
			fn, ok := registry.ifs[name]
			if !ok {
				return false, fmt.Errorf("blade: there's no if directive named %s", name)
			}
			result, err := callValue(ctx, fn, args)
			if err != nil {
				return false, fmt.Errorf("@%s: %w", name, err)
			}

			return result == true, nil
		},
		"bladeStatic": func(class, member string) (any, error) {
			value, ok := registry.exposed[class][member]
			if !ok {
				return nil, fmt.Errorf("blade: %s has no member %s", class, member)
			}

			return value, nil
		},
		"bladeStaticCall": func(class, member string, args ...any) (any, error) {
			value, ok := registry.exposed[class][member]
			if !ok {
				return nil, fmt.Errorf("blade: %s has no member %s", class, member)
			}
			fn := reflect.ValueOf(value)
			if fn.Kind() != reflect.Func {
				return nil, fmt.Errorf("blade: %s.%s isn't a function", class, member)
			}
			result, err := callValue(ctx, fn, args)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", class, member, err)
			}

			return result, nil
		},
		"bladeInject": func(name string) (any, error) { return inject(ctx, registry, name) },

		"bladeOuter":  s.outer,
		"bladeFinish": func(rendered any) template.HTML { return template.HTML(s.finish(string(asHTML(rendered)))) }, // #nosec G203 -- the page html/template already escaped.
		"bladePush": func(name, rendered any) bool {
			s.mu.Lock()
			defer s.mu.Unlock()
			content := s.stack(display(name))
			content.pushes = append(content.pushes, asHTML(rendered))

			return false
		},
		"bladePrepend": func(name, rendered any) bool {
			s.mu.Lock()
			defer s.mu.Unlock()
			content := s.stack(display(name))
			content.prepends = append(content.prepends, asHTML(rendered))

			return false
		},
		// The placeholder is JS so that a <script> doesn't quote it.
		"bladeStack": func(name any) template.JS {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.stacked = true
			s.stack(display(name))

			return template.JS(s.placeholder(display(name))) // #nosec G203 -- the placeholder is letters and digits.
		},
		"bladeOnce": func(id any) bool {
			s.mu.Lock()
			defer s.mu.Unlock()
			key := display(id)
			if s.once[key] {
				return false
			}
			s.once[key] = true

			return true
		},
		"bladeProps": func(data, props any) (template.HTML, error) {
			return "", setProps(data, props)
		},
		"bladeAware": func(data, names any) (template.HTML, error) {
			return "", aware(s, data, names)
		},

		"bladeView": func(name any) (string, error) {
			tmpl, ok := views.View(display(name))
			if !ok {
				return "", fmt.Errorf("blade: there's no view named %s to include by a name it reads as it renders: views with sections or fragments include only by their quoted name", display(name))
			}

			return tmpl, nil
		},
		"bladeViewExists": func(name any) bool {
			_, ok := views.View(display(name))
			return ok
		},
		"bladeComponentStart": func(name any, attrs any) (*componentCall, error) {
			tag := display(name)
			data, err := startComponent(ctx, s, registry, tag, attrs)

			return &componentCall{name: tag, data: data}, err
		},
		"bladeSlot": func(call *componentCall, name string, rendered, attrs any) (bool, error) {
			if err := fillSlot(call.data, name, asHTML(rendered), attrs); err != nil {
				s.pop()
				return false, err
			}

			return false, nil
		},
		"bladeComponentReady": func(call *componentCall) any { return readyComponent(ctx, s, call.data) },
		"bladeComponentView": func(call *componentCall) (string, error) {
			tmpl, ok := componentView(registry, views, call.name)
			if !ok {
				return "", fmt.Errorf("<x-dynamic-component>: there's no component named %s", call.name)
			}

			return tmpl, nil
		},
		"bladeComponentEnd": func() template.HTML {
			s.pop()
			return ""
		},
	}
}

// echo returns the value that {{ }} displays: a registered Stringable's
// text, a component's attributes and slots as HTML, or the value itself.
func echo(registry *Registry, value any) any {
	if value == nil {
		return ""
	}
	if fn, ok := registry.stringables[reflect.TypeOf(value)]; ok {
		return fn.Call([]reflect.Value{reflect.ValueOf(value)})[0].String()
	}
	switch v := value.(type) {
	case values.Attributes:
		return v.HTMLAttr()
	case interface{ ToHTML() template.HTML }:
		return v.ToHTML()
	case bool:
		return display(v)
	}
	if values.IsNil(value) {
		return ""
	}

	return value
}

func echoString(registry *Registry, value any) any {
	switch v := echo(registry, value).(type) {
	case template.HTML:
		return string(v)
	case template.HTMLAttr:
		return string(v)
	default:
		return v
	}
}

// convertTo converts value as int(x), int64(x), float64(x), and string(x)
// do, where string(x) of a value that isn't a string displays it.
func convertTo(to string, value any) (any, error) {
	if to == "string" {
		if v := reflect.ValueOf(value); v.Kind() == reflect.String {
			return v.String(), nil
		}
		if r, ok := value.(rune); ok {
			return string(r), nil
		}

		return display(value), nil
	}
	n, ok := toNumber(value)
	if !ok {
		return nil, fmt.Errorf("cannot convert %T to %s", value, to)
	}
	switch to {
	case "int":
		return int(n.int()), nil
	case "int64":
		return n.int(), nil
	}

	return n.float(), nil
}

// length returns len(value): the number of items of a list, map, Blade
// array, or attributes, or the bytes of a string.
func length(value any) (int, error) {
	switch v := value.(type) {
	case nil:
		return 0, nil
	case *values.Array:
		return v.Len(), nil
	case values.Attributes:
		return len(v.Pairs()), nil
	}
	rv := reflect.ValueOf(value)
	for rv.Kind() == reflect.Pointer && !rv.IsNil() && rv.Elem().Kind() == reflect.Array {
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Slice, reflect.Map, reflect.Array, reflect.String, reflect.Chan:
		return rv.Len(), nil
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			return 0, nil
		}
	}

	return 0, fmt.Errorf("invalid argument: %T has no length", value)
}

// spread adds the {{ Attributes }} written in a component's tag to its
// attributes.
func spread(attrs any, spreads ...any) (*values.Array, error) {
	result, err := values.NewArray()
	if err != nil {
		return nil, err
	}
	for _, source := range append(spreads, attrs) {
		pairs, err := values.Pairs(source)
		if err != nil {
			return nil, err
		}
		for _, p := range pairs {
			result.Set(p.Key, p.Value)
		}
	}

	return result, nil
}

// with returns an included view's data: the view's data, its variables,
// and the values given to the include, with their names exported.
func with(root any, sources ...any) (map[string]any, error) {
	data, err := toMap(root)
	if err != nil {
		return nil, err
	}
	for _, source := range sources {
		given, err := values.StringMap(source)
		if err != nil {
			return nil, err
		}
		for name, value := range given {
			data[values.ExportName(name)] = value
		}
	}

	return data, nil
}

// inject resolves @inject's name: a registered injection, a built-in
// service, or a field of the services that blade.Services names.
func inject(ctx context.Context, registry *Registry, name string) (any, error) {
	if resolve, ok := registry.injects[name]; ok {
		return resolve(ctx), nil
	}
	switch name {
	case "config":
		return config.From(ctx), nil
	case "db":
		return db.From(ctx), nil
	case "storage":
		return storage.From(ctx), nil
	}
	if registry.services != nil {
		v := reflect.ValueOf(registry.services(ctx))
		for v.Kind() == reflect.Pointer && !v.IsNil() {
			v = v.Elem()
		}
		if v.Kind() == reflect.Struct {
			if f := v.FieldByName(name); f.IsValid() && f.CanInterface() {
				return f.Interface(), nil
			}
		}
	}
	names := slices.Sorted(maps.Keys(registry.injects))

	return nil, fmt.Errorf("@inject(%q): no service is named %s: add a %s field to the services that blade.Services returns, or register it with blade.Inject (registered: %s)", name, name, name, strings.Join(names, ", "))
}
