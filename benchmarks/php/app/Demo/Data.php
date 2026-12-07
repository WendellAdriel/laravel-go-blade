<?php

namespace App\Demo;

class Data
{
    public const STATUSES = ['pending', 'paid', 'shipped', 'cancelled'];

    public static function label(string $status): string
    {
        return match ($status) {
            'pending' => 'Pending', 'paid' => 'Paid', 'shipped' => 'Shipped', default => 'Cancelled',
        };
    }

    public static function money(int $cents): string
    {
        return sprintf('$%d.%02d', intdiv($cents, 100), $cents % 100);
    }

    public static function orders(): array
    {
        $orders = [];
        for ($i = 0; $i < 24; $i++) {
            $items = [];
            for ($j = 0; $j < $i % 4 + 1; $j++) {
                $items[] = (object) ['name' => 'Widget '.($j + 1), 'quantity' => $j + 1, 'price' => 1250 + $j * 300];
            }
            $total = array_sum(array_map(fn ($item) => $item->quantity * $item->price, $items));
            $orders[] = (object) ['id' => 1001 + $i, 'customer' => 'Customer <'.($i + 1).'>', 'status' => self::STATUSES[$i % 4], 'total' => $total, 'items' => $items];
        }

        return $orders;
    }

    public static function products(): array
    {
        $products = [];
        for ($i = 0; $i < 30; $i++) {
            $products[] = (object) ['sku' => sprintf('SKU-%03d', $i + 1), 'name' => 'Product '.($i + 1), 'stock' => ($i * 7) % 23, 'price' => 500 + $i * 175];
        }

        return $products;
    }
}
