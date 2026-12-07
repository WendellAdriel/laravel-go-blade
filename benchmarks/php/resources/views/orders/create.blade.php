@extends('layouts.app')

@section('title', 'New order')

@section('content')
    <form method="POST" action="/orders">
        @csrf
        <label>Customer <input name="customer" value="{{ old('customer') }}" required></label>
        @error('customer') <p class="error">{{ $message }}</p> @enderror
        <select name="status">
            @foreach (\App\Demo\Data::STATUSES as $option)
                <option value="{{ $option }}" @selected($option == 'pending')>{{ \App\Demo\Data::label($option) }}</option>
            @endforeach
        </select>
        <label><input type="checkbox" name="notify" @checked(true)> Notify</label>
        <button>Create</button>
    </form>
    @pushOnce('scripts')<script src="/form.js"></script>@endPushOnce
@endsection
