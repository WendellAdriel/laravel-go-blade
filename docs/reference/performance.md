# Performance

- [Results](#results)
- [What the benchmark measures](#what-the-benchmark-measures)
- [Development](#development)
- [Running the benchmarks](#running-the-benchmarks)

## Results

Laravel Go Blade renders the benchmark's pages 2.5 to 4.8 times faster than Blade on Laravel 13, and compiles every view 4.6 times faster than `php artisan view:cache`.

![Rendering pages](../../art/benchmark-rendering.svg)

![Compiling every view](../../art/benchmark-compile.svg)

These results come from a Linux machine with 2 CPUs, Go 1.27.4, PHP 8.4.28 with OPcache on and JIT off, and Laravel 13.45. Each number is the median of five runs of each side.

| Scenario | Go (ms) | PHP (ms) | Go is |
| --- | ---: | ---: | --- |
| Render `/` | 0.49 | 1.88 | 3.9× faster |
| Render `/orders` | 1.00 | 2.67 | 2.7× faster |
| Render `/orders/create` | 0.20 | 0.92 | 4.6× faster |
| Render `/orders/1001` | 0.26 | 1.27 | 4.8× faster |
| Render `/products` | 0.66 | 1.67 | 2.5× faster |
| Render `/guide` | 0.20 | 0.90 | 4.6× faster |
| Production compile | 3.20 | 14.66 | 4.6× faster |
| Compile all (dev) | 3.11 | 7.70 | 2.5× faster |
| First request (dev) | 4.24 | 3.99 | 1.1× slower |
| Edit, reload (dev) | 3.42 | 3.32 | on par |
| `/guide`, PHP-FPM (boot per request) | 0.20 | 2.65 | 13.4× faster |

![All results](../../art/benchmark-results.svg)

## What the benchmark measures

Both sides render the same six pages of the same 14 views: a layout with sections and stacks, anonymous and class components, includes, `@each`, loops, a custom directive, and a custom if statement. Each scenario runs once to warm up, then repeats for at least 5 runs and up to 200 runs or one second, and reports its median.

- **Render** is a full request through routing and middleware, with the views already compiled. Go serves it from one booted application in production mode. PHP serves it from one booted application with its config and routes cached, as Octane serves it.
- **Production compile** is the time to compile every view. On Go, it's the whole application boot, which compiles the views in parallel. On PHP, it's `php artisan view:cache`, which also compiles the framework's own views.
- **PHP-FPM** boots the PHP application for each request, as PHP-FPM does. Go never boots per request, so its number is the plain render.

## Development

![Development](../../art/benchmark-development.svg)

In development, PHP boots the application for each request, as `php artisan serve` does, and compiles a view as a request first renders it. Go boots once, and compiles every view on the first request after a start, and again after an edit.

- **Compile all** boots the application and compiles every view from disk.
- **First request** boots the application and renders `/guide` with no compiled views.
- **Edit, reload** changes the text of the layout that `/guide` extends, then renders `/guide`. Go compiles only the edited layout again and reuses every other view.

Go compiles every view 2.5 times faster, but its first request and edit-reload times are close to PHP's rather than ahead of them, because each reload parses the whole view set into `html/template` again in the framework. A reload stays a few milliseconds.

## Running the benchmarks

The benchmarks live in the repository's `benchmarks` directory. `run.sh` runs both sides five times, interleaved, and redraws the cards in `art/`. It needs Go, PHP, and Composer:

```shell
./benchmarks/run.sh
```
