@extends('layouts.desk')

@section('title', 'Documenten')

@section('content')
    <section class="page-hero">
        <div class="wrap page-hero-inner">
            <div>
                <h1>Alle documenten</h1>
                <p>De status laat zien waar een stuk in de keten staat.</p>
            </div>
            <a class="btn btn-primary" href="{{ route('documents.create') }}">Nieuw document</a>
        </div>
    </section>

    <section class="section">
        <div class="wrap">
            @if ($documents->isEmpty())
                <div class="empty">
                    <h2>Nog geen documenten</h2>
                    <p>Maak het eerste stuk aan. Daarna zie je de worker en de scheduler het oppakken.</p>
                    <a class="btn btn-primary" href="{{ route('documents.create') }}">Nieuw document</a>
                </div>
            @else
                <div class="doc-list">
                    @foreach ($documents as $document)
                        <div class="doc-row">
                            <a href="{{ route('documents.show', $document) }}">
                                <h2>{{ $document->title }}</h2>
                                <p>{{ $document->excerpt ?: 'Nog niet geïndexeerd.' }}</p>
                            </a>
                            <div class="doc-row-meta">
                                <span class="status status-{{ $document->status->value }}">{{ $document->status->value }}</span>
                                <a class="text-link" href="{{ route('documents.edit', $document) }}">Bewerken</a>
                            </div>
                        </div>
                    @endforeach
                </div>
                <div class="pager">
                    {{ $documents->links('documents.pager') }}
                </div>
            @endif
        </div>
    </section>
@endsection
