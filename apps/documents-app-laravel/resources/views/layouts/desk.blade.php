<!DOCTYPE html>
<html lang="nl">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>@yield('title', 'Documentendesk')</title>
    <link rel="stylesheet" href="{{ asset('css/desk.css') }}">
    @stack('head')
</head>
<body>
    <header class="site-header">
        <div class="wrap header-inner">
            <a class="brand" href="{{ route('home') }}">
                <span class="brand-mark" aria-hidden="true">tiho</span>
                <span>Documentendesk</span>
            </a>
            <nav class="nav">
                <a href="{{ route('home') }}#werkwijze">Werkwijze</a>
                <a href="{{ route('documents.index') }}">Documenten</a>
                <a href="{{ route('home') }}#keten">De keten</a>
                <a class="btn btn-primary" href="{{ route('documents.create') }}">Nieuw document</a>
            </nav>
        </div>
    </header>

    <main>
        @yield('content')
    </main>

    <footer class="site-footer">
        <div class="wrap footer-grid">
            <div>
                <strong>Documentendesk</strong>
                <p>Laravel-leervoorbeeld.<br>Opslaan in het request, indexeren op de queue, publiceren via de scheduler.</p>
            </div>
            <div>
                <strong>JSON-API</strong>
                <p>Dezelfde documenten zijn beschikbaar onder <code>/api/documents</code>.</p>
            </div>
        </div>
        <div class="wrap footer-legal">
            <span>Leervoorbeeld voor Laravel, queues en cron</span>
            <span>De status van elk document volgt de achtergrondketen</span>
        </div>
    </footer>
</body>
</html>
