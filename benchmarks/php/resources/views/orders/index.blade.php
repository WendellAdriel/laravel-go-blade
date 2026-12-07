@extends('layouts.app')

@section('title', 'Orders')

@section('content')
    <nav class="tabs">
        @foreach (\App\Demo\Data::STATUSES as $option)
            <a href="/orders?status={{ $option }}" @class(['active' => $option == $status])>{{ \App\Demo\Data::label($option) }}</a>
        @endforeach
    </nav>
    @if (count($orders) > 0)
        @include('orders._rows')
    @else
        <x-empty-state title="No orders found">
            @if ($status != '') Nothing is {{ $status }}. @endif
        </x-empty-state>
    @endif
@endsection
