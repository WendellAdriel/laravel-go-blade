@extends('layouts.app')

@section('title', 'Guide')

@section('content')
    <article>
        <h1>{{ $title }}</h1>
        @verbatim <p>Write {{ Name }} to echo a value.</p> @endverbatim
        <p>Email us at help@example.com. @@if stays as text.</p>
        @for ($i = 1; $i <= 3; $i++)
            <h2 id="step-{{ $i }}">Step {{ $i }}</h2>
            <p>{{ $i == 3 ? 'Done' : 'Keep going' }}</p>
        @endfor
        @once <style>.step{}</style> @endonce
        @once <style>.step{}</style> @endonce
        <div>{!! $body !!}</div>
        <script>const steps = @js($steps);</script>
    </article>
@endsection
