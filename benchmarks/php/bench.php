<?php

/**
 * Times the scenarios of ../main.go with Laravel's Blade, and prints each
 * scenario's median time in milliseconds as JSON.
 *
 * Usage: php -d opcache.enable_cli=1 bench.php
 */

declare(strict_types=1);

require __DIR__.'/vendor/autoload.php';

use Illuminate\Contracts\Console\Kernel as ConsoleKernel;
use Illuminate\Contracts\Http\Kernel as HttpKernel;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\File;

$boot = function () {
    $app = require __DIR__.'/bootstrap/app.php';
    $app->make(ConsoleKernel::class)->bootstrap();

    return $app;
};

$request = function ($app, string $path): string {
    $kernel = $app->make(HttpKernel::class);
    $response = $kernel->handle($req = Request::create($path));
    $kernel->terminate($req, $response);
    if ($response->getStatusCode() !== 200) {
        throw new RuntimeException("GET $path = {$response->getStatusCode()}");
    }

    return $response->getContent();
};

/** Runs $f once to warm up, then until it has run for a second or 200 times, at least 5, and returns the median. */
$measure = function (callable $f, ?callable $before = null): float {
    $before && $before();
    $f();
    $times = [];
    $started = hrtime(true);
    while (count($times) < 5 || (count($times) < 200 && hrtime(true) - $started < 1e9)) {
        $before && $before();
        $start = hrtime(true);
        $f();
        $times[] = (hrtime(true) - $start) / 1e6;
    }
    sort($times);

    return $times[intdiv(count($times), 2)];
};

foreach (['bootstrap/cache', 'storage/framework/views', 'storage/framework/cache', 'storage/framework/sessions', 'storage/logs'] as $dir) {
    is_dir(__DIR__.'/'.$dir) || mkdir(__DIR__.'/'.$dir, 0755, true);
}

$_ENV['APP_KEY'] = $_SERVER['APP_KEY'] = 'base64:'.base64_encode(str_repeat('k', 32));
$_ENV['APP_DEBUG'] = $_SERVER['APP_DEBUG'] = 'false';
$_ENV['SESSION_DRIVER'] = $_SERVER['SESSION_DRIVER'] = 'array';
$_ENV['CACHE_STORE'] = $_SERVER['CACHE_STORE'] = 'array';

// Production: the config and routes cached, and every view compiled ahead,
// as view:cache leaves them.
$artisan = fn (string $command) => $boot()->make(ConsoleKernel::class)->call($command);
$artisan('config:cache');
$artisan('route:cache');
$app = $boot();
$compiled = $app['config']['view.compiled'];
$results = [];

$results['production compile'] = $measure(
    fn () => $app->make(ConsoleKernel::class)->call('view:cache'),
    fn () => File::cleanDirectory($compiled),
);
foreach (['/', '/orders', '/orders/create', '/orders/1001', '/products', '/guide'] as $path) {
    $results["render $path"] = $measure(fn () => $request($app, $path));
}
$results['guide, boot per request'] = $measure(fn () => $request($boot(), '/guide'));

// Development: views compile as requests first render them, and the
// development server boots the app for each request, as artisan serve does.
$artisan('config:clear');
$artisan('route:clear');
$views = File::allFiles(resource_path('views'));
$results['compile all (dev)'] = $measure(function () use ($boot, $views) {
    $blade = $boot()['blade.compiler'];
    foreach ($views as $view) {
        $blade->compile($view->getPathname());
    }
}, fn () => File::cleanDirectory($compiled));
$results['first request (dev)'] = $measure(fn () => $request($boot(), '/guide'), fn () => File::cleanDirectory($compiled));
// Each edit changes the layout's text, which the guide extends.
$layout = resource_path('views/layouts/app.blade.php');
$original = file_get_contents($layout);
$edits = 0;
try {
    $results['edit, reload (dev)'] = $measure(fn () => $request($boot(), '/guide'), function () use ($layout, $original, &$edits) {
        file_put_contents($layout, $original.'{{-- edit '.++$edits.' --}}');
        clearstatcache();
        touch($layout, time() + $edits);
    });
} finally {
    file_put_contents($layout, $original);
}

foreach ($results as $name => $ms) {
    fprintf(STDERR, "%-26s %8.2f ms\n", $name, $ms);
}
echo json_encode($results), "\n";
