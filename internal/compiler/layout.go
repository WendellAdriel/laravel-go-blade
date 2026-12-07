package compiler

import (
	"fmt"
	"go/ast"
	"strings"
)

// sectionFrame is an open @section.
type sectionFrame struct {
	name string
	// content is the define holding the section's own content, which a
	// child's @parent renders.
	content string
}

// contentName names the define holding a view's own content of a section.
func contentName(section, view string) string {
	return section + "@" + view
}

// define adds a define written in full.
func (c *compiler) define(name, body string) {
	b := &buffer{}
	b.write("{{define "+quote(name)+"}}"+body+"{{end}}", c.tok.line)
	c.defs = append(c.defs, b)
}

// mark records that the view fills a section, for @hasSection.
func (c *compiler) mark(section string) {
	c.define(section+"@has", "1")
}

// hasSection returns the condition that a view filled the section. The
// empty define is the default, which a view's mark replaces.
func (c *compiler) hasSection(section string) string {
	if !c.marked[section] {
		if c.marked == nil {
			c.marked = map[string]bool{}
		}
		c.marked[section] = true
		c.define(section+"@has", "")
	}

	return call("render", quote(section+"@has"), c.root())
}

// view returns the template name of the view named name, and reports
// whether the view exists.
func (c *compiler) view(name string) (string, bool) {
	if c.opts.View == nil {
		return name, true
	}

	return c.opts.View(name)
}

// include writes the action that renders the template named tmpl.
func (c *compiler) include(tmpl, data string) {
	c.refs = append(c.refs, tmpl)
	c.action("template " + quote(tmpl) + " " + data)
}

// includeDynamic writes the action that renders the view that the
// operand name names as the view renders.
func (c *compiler) includeDynamic(name, data string) {
	c.dynamicViews = true
	c.action(call("render", call("bladeView", name), data))
}

func extends(c *compiler, t token) error {
	c.layered = true
	if c.extends != "" {
		return c.errorf("@extends may only be used once")
	}
	parts := SplitArgs(t.args)
	if len(parts) == 0 || len(parts) > 2 {
		return c.errorf("@extends takes a layout's name, and optionally data")
	}
	name, err := c.viewName(parts[0], "@extends")
	if err != nil {
		return err
	}
	c.extends = name
	c.layout, _ = c.literal(parts[0])
	c.data = c.root()
	if len(parts) == 2 {
		extra, err := c.expr(parts[1])
		if err != nil {
			return err
		}
		c.data = call("bladeWith", c.root(), "nil", extra)
	}

	return nil
}

// viewName returns the template name of the quoted view name in src,
// which must exist.
func (c *compiler) viewName(src, directive string) (string, error) {
	name, err := c.literal(src)
	if err != nil {
		return "", c.errorf("%s takes a quoted view name, not %s", directive, strings.TrimSpace(src))
	}
	tmpl, ok := c.view(name)
	if !ok {
		return "", c.errorf("%s: there's no view named %s", directive, name)
	}

	return tmpl, nil
}

// literal returns the value of the Go string literal in src.
func (c *compiler) literal(src string) (string, error) {
	n, err := parseExpr(src)
	if err != nil {
		return "", err
	}
	value, ok := stringLiteral(n)
	if !ok {
		return "", fmt.Errorf("not a quoted string")
	}

	return value, nil
}

func section(c *compiler, t token) error {
	c.layered = true
	parts := SplitArgs(t.args)
	if len(parts) == 0 || len(parts) > 2 {
		return c.errorf("@section takes a name, and optionally its content")
	}
	name, err := c.literal(parts[0])
	if err != nil {
		return c.errorf("@section takes a quoted name")
	}
	content := contentName(name, c.opts.Name)
	b := &block{kind: "section", name: "@section(" + quote(name) + ")", section: &sectionFrame{name: name, content: content}}
	c.push(b)
	c.startDefine(b, content, false)
	if len(parts) == 1 {
		return nil
	}

	value, err := c.expr(parts[1])
	if err != nil {
		return err
	}
	c.action("bladeEcho " + value)

	return endSection("endsection")(c, t)
}

func endSection(directive string) handler {
	return func(c *compiler, t token) error {
		b, err := c.pop(directive, "section")
		if err != nil {
			return err
		}
		c.endDefine(b)
		s := b.section
		own := "{{template " + quote(s.content) + " .}}"
		switch directive {
		case "show":
			c.action("block " + quote(s.name) + " " + c.root())
			c.out.write(own, c.tok.line)
			c.action("end")
		case "append":
			if c.extends == "" {
				return c.errorf("@append adds to the layout's section, so the view must @extends a layout first")
			}
			c.define(s.name, own+"{{template "+quote(contentName(s.name, c.layout))+" .}}")
		default:
			c.define(s.name, own)
		}
		c.mark(s.name)

		return nil
	}
}

func yield(c *compiler, t token) error {
	c.layered = true
	parts := SplitArgs(t.args)
	if len(parts) == 0 || len(parts) > 2 {
		return c.errorf("@yield takes a section's name, and optionally its default")
	}
	name, err := c.literal(parts[0])
	if err != nil {
		return c.errorf("@yield takes a quoted name")
	}
	c.action("block " + quote(name) + " " + c.root())
	if len(parts) == 2 {
		// The block's content renders with the view's data as its own.
		c.scopes = append(c.scopes, &scope{root: "$", boundary: true})
		value, err := c.expr(parts[1])
		c.scopes = c.scopes[:len(c.scopes)-1]
		if err != nil {
			return err
		}
		c.action("bladeEcho " + value)
	}
	c.action("end")

	return nil
}

func parent(c *compiler, t token) error {
	var s *sectionFrame
	for i := len(c.blocks) - 1; i >= 0 && s == nil; i-- {
		s = c.blocks[i].section
	}
	if s == nil {
		return c.errorf("@parent must be inside @section")
	}
	if c.extends == "" {
		return c.errorf("@parent renders the layout's section, so the view must @extends a layout first")
	}
	c.action("template " + quote(contentName(s.name, c.layout)) + " " + c.root())

	return nil
}

// includeData returns the data that an included view renders with: the
// view's data and variables, with extra's values over them.
func (c *compiler) includeData(extra string) string {
	locals := c.visibleLocals()
	if len(locals) == 0 && extra == "" {
		return c.root()
	}
	vars := "nil"
	if len(locals) > 0 {
		pairs := make([]string, 0, 2*len(locals))
		for _, local := range locals {
			pairs = append(pairs, quote(local), "$"+local)
		}
		vars = call("bladeArray", pairs...)
	}
	if extra == "" {
		return call("bladeWith", c.root(), vars)
	}

	return call("bladeWith", c.root(), vars, extra)
}

// includeArgs splits an include's view name and data.
func (c *compiler) includeArgs(parts []string, directive string) (name string, literal bool, data string, err error) {
	if len(parts) == 0 || len(parts) > 2 {
		return "", false, "", c.errorf("%s takes a view's name, and optionally data", directive)
	}
	extra := ""
	if len(parts) == 2 {
		if extra, err = c.expr(parts[1]); err != nil {
			return "", false, "", err
		}
	}
	data = c.includeData(extra)
	if value, err := c.literal(parts[0]); err == nil {
		return value, true, data, nil
	}
	if name, err = c.expr(parts[0]); err != nil {
		return "", false, "", err
	}

	return name, false, data, nil
}

func include(c *compiler, t token) error {
	name, literal, data, err := c.includeArgs(SplitArgs(t.args), "@include")
	if err != nil {
		return err
	}
	if !literal {
		c.includeDynamic(name, data)

		return nil
	}
	tmpl, ok := c.view(name)
	if !ok {
		return c.errorf("@include: there's no view named %s", name)
	}
	c.include(tmpl, data)

	return nil
}

func includeIf(c *compiler, t token) error {
	name, literal, data, err := c.includeArgs(SplitArgs(t.args), "@includeIf")
	if err != nil {
		return err
	}
	if !literal {
		c.action("if " + call("bladeViewExists", name))
		c.includeDynamic(name, data)
		c.action("end")

		return nil
	}
	if tmpl, ok := c.view(name); ok {
		c.include(tmpl, data)
	}

	return nil
}

func includeWhen(unless bool) handler {
	return func(c *compiler, t token) error {
		parts := SplitArgs(t.args)
		directive := "@includeWhen"
		if unless {
			directive = "@includeUnless"
		}
		if len(parts) < 2 {
			return c.errorf("%s takes a condition and a view's name", directive)
		}
		cond, err := c.expr(parts[0])
		if err != nil {
			return err
		}
		cond = truth(cond)
		if unless {
			cond = call("not", cond)
		}
		name, literal, data, err := c.includeArgs(parts[1:], directive)
		if err != nil {
			return err
		}
		tmpl, ok := c.view(name)
		if literal && !ok {
			return c.errorf("%s: there's no view named %s", directive, name)
		}
		c.action("if " + cond)
		if literal {
			c.include(tmpl, data)
		} else {
			c.includeDynamic(name, data)
		}
		c.action("end")

		return nil
	}
}

func includeFirst(c *compiler, t token) error {
	parts := SplitArgs(t.args)
	if len(parts) == 0 || len(parts) > 2 {
		return c.errorf("@includeFirst takes a list of views' names, and optionally data")
	}
	n, err := parseExpr(parts[0])
	if err != nil {
		return err
	}
	list, ok := n.(*ast.CompositeLit)
	if _, isSlice := list.Type.(*ast.ArrayType); !ok || !isSlice {
		return c.errorf("@includeFirst takes a list of views' names, as in []string{\"custom.nav\", \"nav\"}")
	}
	for _, item := range list.Elts {
		name, ok := stringLiteral(item)
		if !ok {
			return c.errorf("@includeFirst takes a list of views' names, as in []string{\"custom.nav\", \"nav\"}")
		}
		tmpl, ok := c.view(name)
		if !ok {
			continue
		}
		_, _, data, err := c.includeArgs(append([]string{quote(name)}, parts[1:]...), "@includeFirst")
		if err != nil {
			return err
		}
		c.include(tmpl, data)

		return nil
	}

	return c.errorf("@includeFirst: none of the views exists")
}

func each(c *compiler, t token) error {
	parts := SplitArgs(t.args)
	if len(parts) < 3 || len(parts) > 4 {
		return c.errorf("@each takes a view's name, a list, the item's variable name, and optionally an empty view")
	}
	view, err := c.viewName(parts[0], "@each")
	if err != nil {
		return err
	}
	items, err := c.expr(parts[1])
	if err != nil {
		return err
	}
	item, err := c.literal(parts[2])
	if err != nil {
		return c.errorf("@each's item name must be quoted, as in \"order\"")
	}
	c.action("range $loop := bladeLoop " + items + " nil")
	c.include(view, call("bladeWith", "nil", call("bladeArray", quote(item), "$loop.Value", quote("key"), "$loop.Key", quote("loop"), "$loop")))
	if len(parts) == 4 {
		empty, err := c.literal(parts[3])
		if err != nil {
			return c.errorf("@each's empty view must be quoted")
		}
		c.action("else")
		if raw, ok := strings.CutPrefix(empty, "raw|"); ok {
			if err := c.text(raw); err != nil {
				return err
			}
		} else {
			tmpl, err := c.viewName(quote(empty), "@each")
			if err != nil {
				return err
			}
			c.include(tmpl, c.root())
		}
	}
	c.action("end")

	return nil
}

func fragment(c *compiler, t token) error {
	c.layered = true
	name, err := c.literalArg(t)
	if err != nil {
		return err
	}
	b := &block{kind: "fragment", name: "@fragment(" + quote(name) + ")"}
	c.push(b)
	data := c.root()
	body := quote(name + "@body")
	c.startDefine(b, name+"@body", false)
	// A fragment rendered alone fills the stacks it pushed to.
	c.define(name, "{{if bladeOuter}}{{bladeFinish (render "+body+" .)}}{{else}}{{template "+body+" .}}{{end}}")
	b.end = "{{template " + quote(name) + " " + data + "}}"

	return nil
}

// endDefineBlock closes a block that wrote a define, and writes what the
// block renders in its place.
func endDefineBlock(directive string, kinds ...string) handler {
	return func(c *compiler, t token) error {
		b, err := c.pop(directive, kinds...)
		if err != nil {
			return err
		}
		c.endDefine(b)
		c.out.write(b.end, c.tok.line)

		return nil
	}
}

func pushDirective(kind, fn string, once bool) handler {
	return func(c *compiler, t token) error {
		parts := SplitArgs(t.args)
		if len(parts) == 0 || len(parts) > 2 || !once && len(parts) == 2 {
			return c.errorf("@%s takes a stack's name", kind)
		}
		name, err := c.expr(parts[0])
		if err != nil {
			return err
		}
		id := quote(fmt.Sprintf("%s:%d", c.opts.Name, t.line))
		if len(parts) == 2 {
			if id, err = c.expr(parts[1]); err != nil {
				return err
			}
		}
		b := &block{kind: kind}
		c.push(b)
		define := c.uniqueName(kind)
		data := c.startDefine(b, define, true)
		b.end = "{{if " + call(fn, name, rendered(define, data)) + "}}{{end}}"
		if once {
			b.end = "{{if bladeOnce " + id + "}}" + b.end + "{{end}}"
		}

		return nil
	}
}

// rendered returns the operand of a define's rendered content.
func rendered(define, data string) string {
	return call("render", quote(define), data)
}

func pushIf(c *compiler, t token) error {
	parts := SplitArgs(t.args)
	if len(parts) != 2 {
		return c.errorf("@pushIf takes a condition and a stack's name")
	}
	cond, err := c.expr(parts[0])
	if err != nil {
		return err
	}
	name, err := c.expr(parts[1])
	if err != nil {
		return err
	}
	b := &block{kind: "pushIf"}
	c.push(b)
	define := c.uniqueName("pushIf")
	data := c.startDefine(b, define, true)
	b.end = "{{if " + truth(cond) + "}}{{if " + call("bladePush", name, rendered(define, data)) + "}}{{end}}{{end}}"

	return nil
}

func stack(c *compiler, t token) error {
	name, err := c.single(t)
	if err != nil {
		return err
	}
	c.stacks = true
	c.action("bladeStack " + name)

	return nil
}

func once(c *compiler, t token) error {
	id := quote(fmt.Sprintf("%s:%d", c.opts.Name, t.line))
	if t.hasArgs && strings.TrimSpace(t.args) != "" {
		var err error
		if id, err = c.single(t); err != nil {
			return err
		}
	}
	c.open("once", "if bladeOnce "+id)

	return nil
}

func props(fn string) handler {
	return func(c *compiler, t token) error {
		array, err := c.single(t)
		if err != nil {
			return err
		}
		c.action(fn + " " + c.root() + " " + array)

		return nil
	}
}
