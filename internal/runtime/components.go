package runtime

import (
	"context"
	"fmt"
	"html/template"
	"reflect"
	"slices"

	"github.com/WendellAdriel/laravel-go-blade/internal/values"
)

// A componentCall is a component whose tag is rendering: its data, which
// its slots fill before its view renders.
type componentCall struct {
	name string
	data any
}

func (s *State) push(data any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.components = append(s.components, data)
}

func (s *State) pop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.components) > 0 {
		s.components = s.components[:len(s.components)-1]
	}
}

// componentView returns the template of the component that a tag names.
func componentView(registry *Registry, views Views, name string) (string, bool) {
	if component, ok := registry.components[name]; ok {
		return views.View(component.view)
	}
	for _, candidate := range values.ComponentViews(name) {
		if tmpl, ok := views.View(candidate); ok {
			return tmpl, true
		}
	}

	return "", false
}

// startComponent returns a component's data, before its slots, and pushes
// it onto the render's components so its slots can read it with @aware.
func startComponent(ctx context.Context, s *State, registry *Registry, name string, attrs any) (any, error) {
	bag, err := values.NewAttributes(attrs)
	if err != nil {
		return nil, fmt.Errorf("<x-%s>: %w", name, err)
	}
	if class, ok := registry.components[name]; ok {
		data, err := class.build(ctx, bag)
		if err != nil {
			return nil, fmt.Errorf("<x-%s>: %w", name, err)
		}
		s.push(data)

		return data, nil
	}
	data := map[string]any{"Attributes": bag, "Slot": values.Slot{}}
	s.push(data)

	return data, nil
}

func fillSlot(data any, name string, html template.HTML, attrs any) error {
	slotAttrs, err := values.NewAttributes(attrs)
	if err != nil {
		return err
	}
	setSlot(data, name, values.NewSlot(html, slotAttrs))

	return nil
}

// readyComponent returns the component's data once its slots are filled,
// or nil, popping it, when a class component's ShouldRender is false.
func readyComponent(ctx context.Context, s *State, data any) any {
	if should, ok := data.(interface{ ShouldRender(context.Context) bool }); ok && !should.ShouldRender(ctx) {
		s.pop()
		return nil
	}

	return data
}

func setSlot(data any, name string, slot values.Slot) {
	if m, ok := data.(map[string]any); ok {
		if name == "slot" {
			name = "Slot"
		}
		m[name] = slot

		return
	}

	v := reflect.ValueOf(data).Elem()
	base := embedded(v)
	if name == "slot" {
		base.Slot = slot

		return
	}
	if base.Slots == nil {
		base.Slots = map[string]values.Slot{}
	}
	base.Slots[name] = slot
	if f := v.FieldByName(name); f.IsValid() && f.Type() == reflect.TypeFor[values.Slot]() && f.CanSet() {
		f.Set(reflect.ValueOf(slot))
	}
}

// embedded returns the values.Component that a class component embeds.
func embedded(v reflect.Value) *values.Component {
	for i := range v.NumField() {
		if f := v.Type().Field(i); f.Anonymous && f.Type == componentType {
			return v.Field(i).Addr().Interface().(*values.Component)
		}
	}

	return nil
}

// build returns a new instance of the component with its props set from
// the tag's attributes, and the other attributes as its Attributes.
func (c *ClassComponent) build(ctx context.Context, bag values.Attributes) (any, error) {
	ptr := reflect.New(c.typ)
	v := ptr.Elem()
	set := map[string]bool{}
	var props []any
	for _, pair := range bag.Pairs() {
		name := pair.Key.(string)
		p, ok := c.prop(name)
		if !ok {
			continue
		}
		field := v.Field(p.field)
		value, err := convert(pair.Value, field.Type())
		if err != nil {
			return nil, fmt.Errorf("the %s attribute %v", name, err)
		}
		field.Set(value)
		set[p.name] = true
		props = append(props, name)
	}
	for _, p := range c.props {
		if p.required && !set[p.name] {
			return nil, fmt.Errorf("the %s attribute is required", p.name)
		}
	}
	embedded(v).Attributes = bag.Except(props...)
	if mount, ok := ptr.Interface().(interface{ Mount(context.Context) error }); ok {
		if err := mount.Mount(ctx); err != nil {
			return nil, err
		}
	}

	return ptr.Interface(), nil
}

func (c *ClassComponent) prop(name string) (prop, bool) {
	for _, p := range c.props {
		if values.SameName(p.name, name) {
			return p, true
		}
	}

	return prop{}, false
}

// setProps moves an anonymous component's @props out of its attributes
// and into its data, with their defaults.
func setProps(data, props any) error {
	m, ok := data.(map[string]any)
	if !ok {
		return fmt.Errorf("@props is for anonymous components: a class component's props are its fields")
	}
	bag, _ := m["Attributes"].(values.Attributes)
	pairs, err := values.Pairs(props)
	if err != nil {
		return fmt.Errorf("@props takes an array: %w", err)
	}
	var names []any
	given := bag.Pairs()
	for _, p := range pairs {
		name, fallback, hasDefault := propDefault(p)
		key := values.ExportName(name)
		value, found := attribute(given, name)
		switch {
		case found:
			m[key] = value
		case hasDefault:
			m[key] = fallback
		default:
			m[key] = nil
		}
		for _, pair := range given {
			if values.SameName(pair.Key.(string), name) {
				names = append(names, pair.Key)
			}
		}
	}
	m["Attributes"] = bag.Except(names...)

	return nil
}

func propDefault(p values.Pair) (name string, fallback any, hasDefault bool) {
	if values.IsPositional(p.Key) {
		return display(p.Value), nil, false
	}

	return values.KeyString(p.Key), p.Value, true
}

func attribute(given []values.Pair, name string) (any, bool) {
	for _, pair := range given {
		if values.SameName(pair.Key.(string), name) {
			return pair.Value, true
		}
	}

	return nil, false
}

// aware copies the values of names from the nearest component around data
// that has them.
func aware(s *State, data, names any) error {
	m, ok := data.(map[string]any)
	if !ok {
		return fmt.Errorf("@aware is for anonymous components")
	}
	s.mu.Lock()
	ancestors := slices.Clone(s.components[:max(len(s.components)-1, 0)])
	s.mu.Unlock()
	pairs, err := values.Pairs(names)
	if err != nil {
		return fmt.Errorf("@aware takes an array: %w", err)
	}
	for _, p := range pairs {
		name, fallback, hasDefault := propDefault(p)
		key := values.ExportName(name)
		var value any
		for _, ancestor := range slices.Backward(ancestors) {
			if value = parentValue(ancestor, name); value != nil {
				break
			}
		}
		if value == nil && hasDefault {
			value = fallback
		}
		if _, set := m[key]; !set || m[key] == nil {
			m[key] = value
		}
	}

	return nil
}

func parentValue(parent any, name string) any {
	if parent == nil {
		return nil
	}
	if m, ok := parent.(map[string]any); ok {
		if value, ok := m[values.ExportName(name)]; ok && value != nil {
			return value
		}
		if bag, ok := m["Attributes"].(values.Attributes); ok {
			value, _ := attribute(bag.Pairs(), name)
			return value
		}

		return nil
	}

	return get(parent, values.ExportName(name))
}
