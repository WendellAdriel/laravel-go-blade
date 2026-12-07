@extends('layouts.app')

@section('title', sprintf('Order #%d', $order->id))

@section('content')
    <x-card :title="sprintf('Order #%d', $order->id)">
        <p>{{ $order->customer }} · <x-badge :status="$order->status" /></p>
        @php($count = 0)
        <ul>
            @foreach ($order->items as $item)
                @php($count += $item->quantity)
                <li>{{ $item->quantity }} × {{ $item->name }} @ @money($item->price)</li>
            @endforeach
        </ul>
        <p>{{ $count }} items, @money($order->total)</p>
        @switch ($order->status)
            @case ('pending') <p>Awaiting payment</p> @break
            @case ('paid') @case ('shipped') <p>Paid</p> @break
            @default <p>Cancelled</p>
        @endswitch
    </x-card>
@endsection
