<?php

/**
 * Serves one request as php artisan serve and PHP-FPM do, booting the app
 * for it, and reports the time from the first line to the response in the
 * X-Bench-Ms header.
 */
$start = hrtime(true);

require __DIR__.'/../vendor/autoload.php';

$app = require __DIR__.'/../bootstrap/app.php';
$kernel = $app->make(Illuminate\Contracts\Http\Kernel::class);
$response = $kernel->handle($request = Illuminate\Http\Request::capture());
$response->headers->set('X-Bench-Ms', (string) ((hrtime(true) - $start) / 1e6));
$response->send();
$kernel->terminate($request, $response);
