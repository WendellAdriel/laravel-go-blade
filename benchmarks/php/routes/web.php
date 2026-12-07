<?php

use App\Demo\Data;
use Illuminate\Support\Facades\Route;

Route::get('/', function () {
    $orders = Data::orders();

    return view('dashboard', ['orders' => $orders, 'latest' => array_slice($orders, 0, 5), 'products' => Data::products(), 'revenue' => array_sum(array_column($orders, 'total'))]);
});
Route::get('/orders', function () {
    $status = request('status', '');
    $orders = array_values(array_filter(Data::orders(), fn ($order) => $status === '' || $order->status === $status));

    return view('orders.index', ['orders' => $orders, 'status' => $status]);
});
Route::get('/orders/create', fn () => view('orders.create'));
Route::get('/orders/{order}', function (int $order) {
    foreach (Data::orders() as $o) {
        if ($o->id === $order) {
            return view('orders.show', ['order' => $o]);
        }
    }
    abort(404);
});
Route::get('/products', fn () => view('products', ['products' => Data::products()]));
Route::get('/guide', fn () => view('guide', ['title' => 'Writing <Blade> views', 'body' => '<em>Trusted</em> HTML', 'steps' => ['Install', 'Write', 'Render']]));
