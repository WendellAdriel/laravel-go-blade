@props(['title' => null, 'footer' => null])
<section {{ $attributes->merge(['class' => 'card']) }}>
    @if ($title !== null)<h2>{{ $title }}</h2>@endif
    {{ $slot }}
    @if ($footer)<footer {{ $footer->attributes }}>{{ $footer }}</footer>@endif
</section>
