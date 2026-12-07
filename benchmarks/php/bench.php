<?php

/**
 * Times the scenarios of ../main.go with Laravel's Blade, and prints each
 * scenario's median time in milliseconds as JSON.
 *
 * Usage: php -d opcache.enable_cli=1 -d opcache.jit=off bench.php
 */

declare(strict_types=1);

require __DIR__.'/vendor/autoload.php';

use Illuminate\Contracts\Console\Kernel as ConsoleKernel;
use Illuminate\Contracts\Http\Kernel as HttpKernel;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\File;

$env = [
    'APP_KEY' => 'base64:'.base64_encode(str_repeat('k', 32)),
    'APP_DEBUG' => 'false',
    'SESSION_DRIVER' => 'array',
    'CACHE_STORE' => 'array',
];
foreach ($env as $name => $value) {
    $_ENV[$name] = $_SERVER[$name] = $value;
}
foreach (['bootstrap/cache', 'storage/framework/views', 'storage/framework/cache', 'storage/framework/sessions', 'storage/logs'] as $dir) {
    is_dir(__DIR__.'/'.$dir) || mkdir(__DIR__.'/'.$dir, 0755, true);
}

$boot = function () {
    $app = require __DIR__.'/bootstrap/app.php';
    $app->make(ConsoleKernel::class)->bootstrap();

    return $app;
};

$artisan = fn (string $command) => $boot()->make(ConsoleKernel::class)->call($command);

/** Serves one request with the app booted, as Octane serves it, and returns its time. */
$request = function ($app, string $path): float {
    $start = hrtime(true);
    $kernel = $app->make(HttpKernel::class);
    $response = $kernel->handle($req = Request::create($path));
    $kernel->terminate($req, $response);
    if ($response->getStatusCode() !== 200) {
        throw new RuntimeException("GET $path = {$response->getStatusCode()}");
    }

    return (hrtime(true) - $start) / 1e6;
};

$timed = function (callable $f): callable {
    return function () use ($f): float {
        $start = hrtime(true);
        $f();

        return (hrtime(true) - $start) / 1e6;
    };
};

/**
 * Starts PHP's built-in server on public/index.php, which boots the app for
 * each request as php artisan serve and PHP-FPM do, with OPcache on, and
 * returns a function that requests a path and returns the time the server
 * spent on it, from the first line of index.php to the response.
 */
$serve = function (array $env) {
    $port = random_int(20000, 40000);
    $server = proc_open(
        [PHP_BINARY, '-d', 'opcache.enable=1', '-d', 'opcache.enable_cli=1', '-d', 'opcache.jit=off', '-S', "127.0.0.1:$port", '-t', __DIR__.'/public'],
        [0 => ['file', '/dev/null', 'r'], 1 => ['file', '/dev/null', 'w'], 2 => ['file', '/dev/null', 'w']],
        $pipes,
        __DIR__,
        $env + ['PATH' => getenv('PATH')],
    );
    for ($i = 0; $i < 100 && ! @fsockopen('127.0.0.1', $port); $i++) {
        usleep(20_000);
    }

    $get = function (string $path) use ($port): float {
        $body = file_get_contents("http://127.0.0.1:$port$path", false, stream_context_create(['http' => ['ignore_errors' => true]]));
        $headers = implode("\n", $http_response_header ?? []);
        if ($body === false || ! str_contains($headers, ' 200 ') || ! preg_match('/^X-Bench-Ms: ([0-9.]+)/mi', $headers, $match)) {
            throw new RuntimeException("GET $path failed: $headers");
        }

        return (float) $match[1];
    };

    return [$get, fn () => proc_terminate($server)];
};

/**
 * Runs $before and $f once to warm up, then until $f has run for a second
 * or 200 times, at least 5, and returns the median of the times $f
 * returns. $before runs ahead of each $f, outside the time.
 */
$measure = function (callable $f, ?callable $before = null): float {
    $before && $before();
    $f();
    $times = [];
    $started = hrtime(true);
    while (count($times) < 5 || (count($times) < 200 && hrtime(true) - $started < 1e9)) {
        $before && $before();
        $times[] = $f();
    }
    sort($times);

    return $times[intdiv(count($times), 2)];
};

// Production: the config and routes cached, and every view compiled ahead,
// as view:cache leaves them.
$artisan('config:cache');
$artisan('route:cache');
$app = $boot();
$compiled = $app['config']['view.compiled'];
$results = [];

$results['production compile'] = $measure(
    $timed(fn () => $app->make(ConsoleKernel::class)->call('view:cache')),
    fn () => File::cleanDirectory($compiled),
);
foreach (['/', '/orders', '/orders/create', '/orders/1001', '/products', '/guide'] as $path) {
    $results["render $path"] = $measure(fn () => $request($app, $path));
}
[$get, $stop] = $serve($env);
try {
    $results['guide, boot per request'] = $measure(fn () => $get('/guide'));
} finally {
    $stop();
}

// Development: nothing cached, and views compile as requests first render
// them, with the app booted for each request, as php artisan serve does.
$artisan('config:clear');
$artisan('route:clear');
$blade = $app['blade.compiler'];
$views = File::allFiles(resource_path('views'));
$results['compile all (dev)'] = $measure($timed(function () use ($blade, $views) {
    foreach ($views as $view) {
        $blade->compile($view->getPathname());
    }
}), fn () => File::cleanDirectory($compiled));

[$get, $stop] = $serve(['APP_DEBUG' => 'true'] + $env);
// Each edit changes the layout's text, which the guide extends.
$layout = resource_path('views/layouts/app.blade.php');
$original = file_get_contents($layout);
$edits = 0;
try {
    $results['first request (dev)'] = $measure(fn () => $get('/guide'), fn () => File::cleanDirectory($compiled));
    $results['edit, reload (dev)'] = $measure(fn () => $get('/guide'), function () use ($layout, $original, &$edits) {
        file_put_contents($layout, $original.'{{-- edit '.++$edits.' --}}');
        clearstatcache();
        touch($layout, time() + $edits);
    });
} finally {
    file_put_contents($layout, $original);
    $stop();
}

foreach ($results as $name => $ms) {
    fprintf(STDERR, "%-26s %8.2f ms\n", $name, $ms);
}
echo json_encode($results), "\n";
