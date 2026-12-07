@extends('layouts.app')

@section('title', 'Products')

@section('content')
    <table>
        @each('products._row', $products, 'product', 'products._empty')
    </table>
@endsection
