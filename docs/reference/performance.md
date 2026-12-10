# Performance

- [Results](#results)
- [What the benchmark measures](#what-the-benchmark-measures)
- [Development](#development)
- [Running the benchmarks](#running-the-benchmarks)

## Results

Blade for Laravel Go is faster than Blade on Laravel 13 in every benchmarked scenario. It renders pages 2.4 to 4.9 times faster, compiles every view 4 times faster than `php artisan view:cache`, and stays 1.3 to 1.6 times faster in development.

![Rendering pages](../../art/benchmark-rendering.svg)

![Compiling every view](../../art/benchmark-compile.svg)

These results come from a Linux machine with 2 CPUs, Go 1.27.4, PHP 8.4.28 with OPcache on and JIT off, and Laravel 13.45. Each number is the median of five runs of each side.

| Scenario | Go (ms) | PHP (ms) | Go is |
| --- | ---: | ---: | --- |
| Render `/` | 0.51 | 1.82 | 3.6× faster |
| Render `/orders` | 1.03 | 2.56 | 2.5× faster |
| Render `/orders/create` | 0.20 | 0.90 | 4.5× faster |
| Render `/orders/1001` | 0.26 | 1.25 | 4.9× faster |
| Render `/products` | 0.68 | 1.64 | 2.4× faster |
| Render `/guide` | 0.18 | 0.85 | 4.7× faster |
| Production compile | 3.56 | 14.16 | 4.0× faster |
| Compile all (dev) | 3.15 | 4.99 | 1.6× faster |
| First request (dev) | 4.53 | 5.80 | 1.3× faster |
| Edit, reload (dev) | 3.50 | 4.85 | 1.4× faster |
| `/guide`, PHP-FPM (boot per request) | 0.18 | 3.38 | 18.8× faster |

![All results](../../art/benchmark-results.svg)

## What the benchmark measures

Both sides render the same six pages of the same 14 views: a layout with sections and stacks, anonymous and class components, includes, `@each`, loops, a custom directive, and a custom if statement. Each scenario runs once to warm up, then repeats for at least 5 runs and up to 200 runs or one second, and reports its median.

- **Render** is a full request through routing and middleware, with the views already compiled. Go serves it from one booted application in production mode. PHP serves it from one booted application with its config and routes cached, as Octane serves it.
- **Production compile** is the time to compile every view. On Go, it's the whole application boot, which compiles the views in parallel. On PHP, it's `php artisan view:cache`, which also compiles the framework's own views.
- **PHP-FPM** serves `/guide` from PHP's built-in server, which boots the application for each request with OPcache on, as PHP-FPM does. The time runs from the first line of `public/index.php` to the response. Go never boots per request, so its number is the plain render.

## Development

![Development](../../art/benchmark-development.svg)

In development, PHP runs behind its built-in server with nothing cached and `APP_DEBUG` on. It boots the application for each request, as `php artisan serve` does, and compiles a view as a request first renders it. Go boots once, compiles every view on the first request after a start, and compiles only the edited views after an edit.

- **Compile all** compiles every view from disk. On Go, it's an application boot that compiles them; on PHP, the Blade compiler of a booted application.
- **First request** renders `/guide` with no compiled views. On Go, it includes booting the application.
- **Edit, reload** changes the text of the layout that `/guide` extends, then renders `/guide`. Go compiles only the edited layout again and reuses every other view.

## Running the benchmarks

The benchmarks live in the repository's `benchmarks` directory. `run.sh` runs both sides five times, interleaved, and redraws the cards in `art/`. It needs Go, PHP, and Composer:

```shell
./benchmarks/run.sh
```
