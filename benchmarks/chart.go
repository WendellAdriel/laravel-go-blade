package main

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

const (
	background = "#0d0f14"
	panel      = "#151922"
	textColor  = "#eef0f5"
	muted      = "#8a92a6"
	gridColor  = "#232836"
	goColor    = "#00add8"
	phpColor   = "#ff2d20"
	fastColor  = "#4ade80"
	slowColor  = "#fbbf24"

	cardWidth = 1200
	padding   = 72
	labelArea = 210
	ratioArea = 170
	fontSans  = `ui-sans-serif, system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif`
	fontMono  = `ui-monospace, 'JetBrains Mono', 'SFMono-Regular', Menlo, monospace`
)

// A scenario is one row of a card: its label and the name run gives it.
type scenario struct{ label, name string }

var (
	pages = []scenario{
		{"/", "render /"},
		{"/orders", "render /orders"},
		{"/orders/create", "render /orders/create"},
		{"/orders/1001", "render /orders/1001"},
		{"/products", "render /products"},
		{"/guide", "render /guide"},
	}
	compiles    = []scenario{{"All views", "production compile"}}
	development = []scenario{
		{"Compile all", "compile all (dev)"},
		{"First request", "first request (dev)"},
		{"Edit, reload", "edit, reload (dev)"},
	}
	everything = []scenario{
		{"Render /", "render /"},
		{"Render /orders", "render /orders"},
		{"Render /orders/create", "render /orders/create"},
		{"Render /orders/1001", "render /orders/1001"},
		{"Render /products", "render /products"},
		{"Render /guide", "render /guide"},
		{"Production compile", "production compile"},
		{"Compile all (dev)", "compile all (dev)"},
		{"First request (dev)", "first request (dev)"},
		{"Edit, reload (dev)", "edit, reload (dev)"},
		{"/guide, PHP-FPM (boot per request)", "guide, boot per request"},
	}
)

// chart reads the medians run printed for each runtime, from every file
// its pattern matches, and writes the benchmark cards into dir.
func chart(goPattern, phpPattern, dir string) error {
	goTimes, err := readTimes(goPattern)
	if err != nil {
		return err
	}
	phpTimes, err := readTimes(phpPattern)
	if err != nil {
		return err
	}
	for _, s := range everything {
		if _, ok := goTimes[s.name]; !ok {
			return fmt.Errorf("%s has no %q: run the Go benchmark again", goPattern, s.name)
		}
		if _, ok := phpTimes[s.name]; !ok {
			return fmt.Errorf("%s has no %q: run the PHP benchmark again", phpPattern, s.name)
		}
	}

	r := results{goTimes: goTimes, phpTimes: phpTimes, footer: footer()}
	low, high := r.ratioRange(pages)
	cards := map[string]string{
		"benchmark-rendering.svg": r.bars("Rendering", "Rendering pages", rangeOf(low, high)+" faster",
			"Milliseconds per full request through routing and middleware, with views already compiled. Go runs in production mode; PHP runs in one booted app, as Octane serves it.", pages),
		"benchmark-compile.svg": r.bars("Production compile", "Compiling every view", rangeOf(r.ratio("production compile"), 0)+" faster",
			"Go compiles every view, in parallel, as the app boots; its time is the whole boot. Laravel compiles them, and the framework's own views, with php artisan view:cache at deploy.", compiles),
		"benchmark-development.svg": r.bars("Development", "In development", r.verdict(development),
			"Compiling every view from disk, the first request after a start, and rendering the guide after editing the layout it extends. PHP runs behind its built-in server and boots for each request, as artisan serve does.", development),
		"benchmark-results.svg": r.table(),
	}
	if err := os.MkdirAll(dir, 0o750); err != nil { // #nosec G703 -- the caller names the cards directory.
		return err
	}
	for name, svg := range cards {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(svg), 0o600); err != nil { // #nosec G703 -- as above.
			return err
		}
	}

	return nil
}

// readTimes reads the results files pattern matches and returns each
// scenario's median across them, so one noisy run doesn't skew a card.
func readTimes(pattern string) (map[string]float64, error) {
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no results file matches %s: run the benchmark first", pattern)
	}
	runs := map[string][]float64{}
	for _, file := range files {
		data, err := os.ReadFile(file) // #nosec G304 G703 -- the caller names the results files.
		if err != nil {
			return nil, err
		}
		times := map[string]float64{}
		if err := json.Unmarshal(data, &times); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		for name, ms := range times {
			runs[name] = append(runs[name], ms)
		}
	}

	medians := map[string]float64{}
	for name, times := range runs {
		slices.Sort(times)
		medians[name] = times[len(times)/2]
		if len(times)%2 == 0 {
			medians[name] = (times[len(times)/2-1] + times[len(times)/2]) / 2
		}
	}

	return medians, nil
}

func footer() string {
	return fmt.Sprintf("%s · Go %s · PHP + Laravel 13 (OPcache on, JIT off) · medians", cpuName(), strings.TrimPrefix(runtime.Version(), "go"))
}

// cpuName returns the processor's model, as Linux reports it.
func cpuName() string {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return fmt.Sprintf("%d CPUs", runtime.NumCPU())
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if name, ok := strings.CutPrefix(line, "model name"); ok {
			name = strings.NewReplacer("(R)", "", "(TM)", "", " Processor", "", " CPU", "").Replace(strings.TrimPrefix(strings.TrimSpace(name), ":"))

			return fmt.Sprintf("%s, %d CPUs", strings.Join(strings.Fields(name), " "), runtime.NumCPU())
		}
	}

	return fmt.Sprintf("%d CPUs", runtime.NumCPU())
}

type results struct {
	goTimes, phpTimes map[string]float64
	footer            string
}

// ratio returns how many times faster Go is than PHP at the scenario.
func (r results) ratio(name string) float64 {
	return r.phpTimes[name] / r.goTimes[name]
}

func (r results) ratioRange(scenarios []scenario) (low, high float64) {
	low = math.Inf(1)
	for _, s := range scenarios {
		low, high = math.Min(low, r.ratio(s.name)), math.Max(high, r.ratio(s.name))
	}

	return low, high
}

// verdict sums up the scenarios in a few words.
func (r results) verdict(scenarios []scenario) string {
	low, high := r.ratioRange(scenarios)
	switch {
	case low >= 1.05:
		return rangeOf(low, high) + " faster"
	case high < 0.95:
		return "Go is slower"
	}

	return "Go keeps pace"
}

func rangeOf(low, high float64) string {
	if high == 0 || fmt.Sprintf("%.1f", low) == fmt.Sprintf("%.1f", high) {
		return fmt.Sprintf("%.1f×", low)
	}

	return fmt.Sprintf("%.1f–%.1f×", low, high)
}

// speed describes a ratio as faster, on par, or slower.
func speed(ratio float64) (string, string) {
	switch {
	case ratio >= 1.05:
		return fmt.Sprintf("%.1f× faster", ratio), fastColor
	case ratio > 0.95:
		return "on par", muted
	}

	return fmt.Sprintf("%.1f× slower", 1/ratio), slowColor
}

// bars draws a card with a Go bar and a PHP bar per scenario.
func (r results) bars(kicker, title, accent, subtitle string, scenarios []scenario) string {
	most := 0.0
	for _, s := range scenarios {
		most = math.Max(most, math.Max(r.goTimes[s.name], r.phpTimes[s.name]))
	}
	step := niceStep(most)
	axisMax := math.Ceil(most/step) * step

	lines := wrap(subtitle, 100)
	top := 232 + 30*len(lines)
	rowHeight := 92
	if len(scenarios) > 3 {
		rowHeight = 74
	}
	plotLeft, plotWidth := padding+labelArea, cardWidth-2*padding-labelArea-ratioArea
	height := top + 36 + rowHeight*len(scenarios) + 120

	var b strings.Builder
	r.open(&b, height, kicker, title, accent, lines)
	legend(&b, top-8)
	plotTop := top + 36
	for tick := 0.0; tick <= axisMax+step/2; tick += step {
		x := plotLeft + int(tick/axisMax*float64(plotWidth))
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s"/>`, x, plotTop, x, plotTop+rowHeight*len(scenarios), gridColor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="15" text-anchor="middle">%s</text>`, x, plotTop+rowHeight*len(scenarios)+28, muted, fontMono, trim(tick))
	}
	fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="15">ms</text>`, plotLeft+plotWidth+14, plotTop+rowHeight*len(scenarios)+28, muted, fontMono)
	barHeight := (rowHeight - 30) / 2
	for i, s := range scenarios {
		y := plotTop + i*rowHeight + 12
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="21" font-weight="600" text-anchor="end">%s</text>`, plotLeft-24, y+barHeight+8, textColor, fontSans, html.EscapeString(s.label))
		bar(&b, plotLeft, y, int(r.goTimes[s.name]/axisMax*float64(plotWidth)), barHeight, goColor, r.goTimes[s.name])
		bar(&b, plotLeft, y+barHeight+6, int(r.phpTimes[s.name]/axisMax*float64(plotWidth)), barHeight, phpColor, r.phpTimes[s.name])
		label, color := speed(r.ratio(s.name))
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="20" font-weight="700" text-anchor="end">%s</text>`, cardWidth-padding, y+barHeight+9, color, fontMono, label)
	}
	r.close(&b, height)

	return b.String()
}

// table draws a card listing every scenario.
func (r results) table() string {
	lines := wrap("Every scenario, in milliseconds. Renders are full requests; PHP-FPM boots the app for each request, which Go never does.", 100)
	top := 232 + 30*len(lines)
	rowHeight := 46
	height := top + 50 + rowHeight*len(everything) + 110
	faster := 0
	for _, s := range everything {
		if r.ratio(s.name) >= 1.05 {
			faster++
		}
	}

	var b strings.Builder
	title, accent := "Go is faster in every scenario", ""
	if faster < len(everything) {
		title, accent = "Go is faster in", fmt.Sprintf("%d of %d scenarios", faster, len(everything))
	}
	r.open(&b, height, "All results", title, accent, lines)
	columns := []struct {
		label  string
		x      int
		anchor string
	}{{"SCENARIO", padding, "start"}, {"GO MS", 720, "end"}, {"PHP MS", 880, "end"}, {"GO IS", cardWidth - padding, "end"}}
	for _, c := range columns {
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="15" letter-spacing="2" text-anchor="%s">%s</text>`, c.x, top+10, muted, fontMono, c.anchor, c.label)
	}
	for i, s := range everything {
		y := top + 30 + i*rowHeight
		if i%2 == 0 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="8" fill="%s"/>`, padding-16, y, cardWidth-2*padding+32, rowHeight, panel)
		}
		base := y + rowHeight/2 + 7
		label, color := speed(r.ratio(s.name))
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="19">%s</text>`, padding, base, textColor, fontSans, html.EscapeString(s.label))
		fmt.Fprintf(&b, `<text x="720" y="%d" fill="%s" font-family="%s" font-size="19" text-anchor="end">%.2f</text>`, base, goColor, fontMono, r.goTimes[s.name])
		fmt.Fprintf(&b, `<text x="880" y="%d" fill="%s" font-family="%s" font-size="19" text-anchor="end">%.2f</text>`, base, phpColor, fontMono, r.phpTimes[s.name])
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="19" font-weight="700" text-anchor="end">%s</text>`, cardWidth-padding, base, color, fontMono, label)
	}
	r.close(&b, height)

	return b.String()
}

// open writes the card's frame, its kicker, its title with the accent in
// Go's color at its end, and its subtitle lines.
func (r results) open(b *strings.Builder, height int, kicker, title, accent string, subtitle []string) {
	fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`, cardWidth, height, cardWidth, height, html.EscapeString(title+accent))
	b.WriteString(`<defs><linearGradient id="glow" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#00add8" stop-opacity="0.16"/><stop offset="0.55" stop-color="#0d0f14" stop-opacity="0"/><stop offset="1" stop-color="#ff2d20" stop-opacity="0.12"/></linearGradient></defs>`)
	fmt.Fprintf(b, `<rect width="%d" height="%d" rx="24" fill="%s"/><rect width="%d" height="%d" rx="24" fill="url(#glow)"/>`, cardWidth, height, background, cardWidth, height)
	fmt.Fprintf(b, `<text x="%d" y="96" fill="%s" font-family="%s" font-size="17" letter-spacing="4">BLADE FOR LARAVEL GO · %s</text>`, padding, muted, fontMono, html.EscapeString(strings.ToUpper(kicker)))
	fmt.Fprintf(b, `<text x="%d" y="166" fill="%s" font-family="%s" font-size="52" font-weight="800">%s</text>`, padding, textColor, fontSans, html.EscapeString(title))
	fmt.Fprintf(b, `<text x="%d" y="166" fill="%s" font-family="%s" font-size="52" font-weight="800" text-anchor="end">%s</text>`, cardWidth-padding, goColor, fontSans, html.EscapeString(accent))
	for i, line := range subtitle {
		fmt.Fprintf(b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="21">%s</text>`, padding, 214+30*i, muted, fontSans, html.EscapeString(line))
	}
}

func (r results) close(b *strings.Builder, height int) {
	fmt.Fprintf(b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="15">%s</text>`, padding, height-44, muted, fontMono, html.EscapeString(r.footer))
	fmt.Fprintf(b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="15" text-anchor="end">lower is better</text>`, cardWidth-padding, height-44, muted, fontMono)
	b.WriteString(`</svg>`)
}

func legend(b *strings.Builder, y int) {
	for i, entry := range []struct{ label, color string }{{"Laravel Go (Blade)", goColor}, {"Laravel PHP (Blade)", phpColor}} {
		x := padding + i*260
		fmt.Fprintf(b, `<rect x="%d" y="%d" width="16" height="16" rx="4" fill="%s"/><text x="%d" y="%d" fill="%s" font-family="%s" font-size="19">%s</text>`, x, y-14, entry.color, x+26, y, textColor, fontSans, entry.label)
	}
}

func bar(b *strings.Builder, x, y, width, height int, color string, ms float64) {
	width = max(width, 4)
	fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="%d" rx="%d" fill="%s"/>`, x, y, width, height, min(height/2, 8), color)
	fmt.Fprintf(b, `<text x="%d" y="%d" fill="%s" font-family="%s" font-size="17">%.2f</text>`, x+width+10, y+height/2+6, textColor, fontMono, ms)
}

// niceStep returns a round tick step that puts four to eight ticks under
// most.
func niceStep(most float64) float64 {
	for _, step := range []float64{0.1, 0.25, 0.5, 1, 2, 2.5, 5, 10, 20, 25, 50} {
		if most/step <= 8 {
			return step
		}
	}

	return 100
}

func trim(v float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

// wrap breaks text into lines of at most width characters.
func wrap(text string, width int) []string {
	var lines []string
	line := ""
	for word := range strings.FieldsSeq(text) {
		if line != "" && len(line)+1+len(word) > width {
			lines = append(lines, line)
			line = word
			continue
		}
		line = strings.TrimSpace(line + " " + word)
	}

	return append(lines, line)
}
