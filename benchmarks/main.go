// Command benchmarks compares this package with Laravel's Blade on PHP,
// rendering the same pages of the same views.
//
//	go run . run                 # prints each scenario's median time as JSON
//	go run . chart 'go-*.json' 'php-*.json' ../art
//
// chart takes each scenario's median across the files a pattern matches.
// run.sh runs both steps, five runs of each side.
package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"benchmarks/app"
)

func main() {
	if len(os.Args) < 2 {
		fail(fmt.Errorf("usage: go run . run or go run . chart <go pattern> <php pattern> <dir>"))
	}

	var err error
	switch os.Args[1] {
	case "run":
		err = run()
	case "chart":
		if len(os.Args) < 5 {
			fail(fmt.Errorf("usage: go run . chart <go pattern> <php pattern> <dir>"))
		}
		err = chart(os.Args[2], os.Args[3], os.Args[4])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "benchmarks:", err)
	os.Exit(1)
}

// settings returns the configuration of an application in production, or
// in development when debug is true, with its base path at base.
func settings(debug bool, base string) *config.Config {
	cfg := config.FromEnv(config.NewEnv(map[string]string{
		"APP_NAME":       "Blade Demo",
		"APP_ENV":        "production",
		"APP_URL":        "http://localhost",
		"APP_KEY":        "base64:a2tra2tra2tra2tra2tra2tra2tra2tra2tra2tra2s=",
		"SESSION_DRIVER": "memory",
		"CACHE_STORE":    "memory",
		"LOG_LEVEL":      "error",
	}))
	cfg.App.Debug = debug
	cfg.App.BasePath = base

	return cfg
}

func boot(cfg *config.Config, views fs.FS) (*laravel.App, error) {
	return laravel.New(app.Options(cfg, views))
}

// get serves path and fails unless it renders.
func get(a *laravel.App, path string) error {
	res := httptest.NewRecorder()
	a.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "http://localhost"+path, nil))
	if res.Code != http.StatusOK {
		return fmt.Errorf("GET %s = %d", path, res.Code)
	}

	return nil
}

// run times every scenario and prints the medians in milliseconds, with
// the names php/bench.php gives them.
func run() error {
	results := map[string]float64{}
	record := func(name string, f func() error, before func() error) error {
		median, err := measure(f, before)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		results[name] = median
		fmt.Fprintf(os.Stderr, "%-26s %8.2f ms\n", name, median)

		return nil
	}

	// Production: the views are embedded and compile as the app boots.
	production := settings(false, os.TempDir())
	served, err := boot(production, app.Views)
	if err != nil {
		return err
	}
	if err := record("production compile", func() error { _, err := boot(production, app.Views); return err }, nil); err != nil {
		return err
	}
	for _, path := range app.Paths {
		if err := record("render "+path, func() error { return get(served, path) }, nil); err != nil {
			return err
		}
	}
	// Go serves every request from the one booted app.
	results["guide, boot per request"] = results["render /guide"]

	// Development: the views are read from resources/views on disk.
	base, err := os.MkdirTemp("", "blade-bench")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(base) }()
	dir := filepath.Join(base, "resources", "views")
	if err := os.CopyFS(dir, app.Views); err != nil {
		return err
	}
	development, views := settings(true, base), os.DirFS(dir)
	// A development app compiles as its first request renders, so the
	// compile alone is timed as an app that compiles as it boots, as
	// PHP's is timed booting and compiling.
	if err := record("compile all (dev)", func() error { _, err := boot(production, views); return err }, nil); err != nil {
		return err
	}
	if err := record("first request (dev)", func() error {
		a, err := boot(development, views)
		if err != nil {
			return err
		}

		return get(a, "/guide")
	}, nil); err != nil {
		return err
	}
	watched, err := boot(development, views)
	if err != nil {
		return err
	}
	// Each edit changes the layout's text, which the guide extends.
	layout := filepath.Join(dir, "layouts", "app.blade")
	original, err := os.ReadFile(layout) // #nosec G304 -- the layout of the copy above.
	if err != nil {
		return err
	}
	// The file system stamps writes from a coarse clock, so each edit sets
	// a later time of its own, as an editor saving a second later would.
	edits, saved := 0, time.Now()
	if err := record("edit, reload (dev)", func() error { return get(watched, "/guide") }, func() error {
		edits++
		if err := os.WriteFile(layout, fmt.Appendf(slices.Clone(original), "{{-- edit %d --}}", edits), 0o600); err != nil { // #nosec G703 -- the layout of the copy above.
			return err
		}

		return os.Chtimes(layout, saved.Add(time.Duration(edits)*time.Second), saved.Add(time.Duration(edits)*time.Second))
	}); err != nil {
		return err
	}

	return json.NewEncoder(os.Stdout).Encode(results)
}

// measure runs before and f once to warm up, then until f has run for a
// second or 200 times, at least 5, and returns its median in milliseconds.
// before runs ahead of each f, outside the time.
func measure(f, before func() error) (float64, error) {
	if before == nil {
		before = func() error { return nil }
	}
	var times []float64
	started := time.Now()
	for len(times) < 6 || (len(times) < 201 && time.Since(started) < time.Second) {
		if err := before(); err != nil {
			return 0, err
		}
		start := time.Now()
		if err := f(); err != nil {
			return 0, err
		}
		times = append(times, float64(time.Since(start).Microseconds())/1000)
	}
	times = times[1:]
	slices.Sort(times)

	return times[len(times)/2], nil
}
