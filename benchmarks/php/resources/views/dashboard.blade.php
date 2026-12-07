@extends('layouts.app')

@section('header')
    <h1>Dashboard</h1>
@endsection

@section('content')
    <dl class="stats">
        <x-stat label="Revenue" :value="$revenue" money />
        <x-stat label="Orders" :value="count($orders)" />
        <x-stat label="Products" :value="count($products)" />
    </dl>
    <x-card title="Latest orders">
        @include('orders._rows', ['orders' => $latest])
        <x-slot:footer class="muted">{{ count($latest) }} of {{ count($orders) }}</x-slot>
    </x-card>
    @push('scripts')
        <script>const revenue = @json($revenue);</script>
    @endpush
@endsection
