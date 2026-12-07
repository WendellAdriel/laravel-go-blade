<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <title>@yield('title', 'Dashboard') · {{ config('app.name') }}</title>
    @stack('styles')
</head>
<body>
    <nav>
        <a href="/">Dashboard</a>
        <a href="/orders">Orders</a>
        <a href="/products">Products</a>
        <a href="/guide">Guide</a>
    </nav>
    @hasSection('header')
        <header>@yield('header')</header>
    @endif
    <main>
        @yield('content')
    </main>
    @stack('scripts')
</body>
</html>
