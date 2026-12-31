@extends('layouts.desk')

@section('title', $document->title)

@push('head')
    @if ($document->status === \App\Enums\DocumentStatus::Received)
        <meta http-equiv="refresh" content="2">
    @endif
@endpush

@section('content')
    <section class="page-hero">
        <div class="wrap">
            <p class="kicker">Document</p>
            <h1>{{ $document->title }}</h1>
            <p><span class="status status-{{ $document->status->value }}">{{ $document->status->value }}</span></p>
        </div>
    </section>

    <section class="section">
        <div class="wrap narrow">
            @if (session('notice'))
                <p class="notice">{{ session('notice') }}</p>
            @endif

            @if ($document->status === \App\Enums\DocumentStatus::Received)
                <p class="notice">De worker is bezig met indexeren. Deze pagina ververst vanzelf.</p>
            @elseif ($document->status === \App\Enums\DocumentStatus::Scheduled)
                <p class="notice">Gepland voor {{ $document->publish_at?->timezone(config('documents.timezone'))->format('d-m-Y H:i') }}. De scheduler publiceert het daarna.</p>
            @endif

            <dl class="facts">
                <div>
                    <dt>Woorden</dt>
                    <dd>{{ $document->word_count ?? '—' }}</dd>
                </div>
                <div>
                    <dt>Samenvatting</dt>
                    <dd>{{ $document->excerpt ?: '—' }}</dd>
                </div>
                <div>
                    <dt>Gepubliceerd</dt>
                    <dd>{{ $document->published_at?->timezone(config('documents.timezone'))->format('d-m-Y H:i') ?? '—' }}</dd>
                </div>
            </dl>

            <article class="body-copy">
                {!! nl2br(e($document->body)) !!}
            </article>

            <div class="hero-actions">
                <a class="btn btn-primary" href="{{ route('documents.edit', $document) }}">Bewerken</a>
                <a class="text-link" href="{{ route('documents.index') }}">← Alle documenten</a>
            </div>
        </div>
    </section>
@endsection
