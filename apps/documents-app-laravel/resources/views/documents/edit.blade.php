@extends('layouts.desk')

@section('title', 'Document bewerken')

@section('content')
    <section class="page-hero">
        <div class="wrap">
            <h1>Document bewerken</h1>
            <p>Na opslaan gaat het indexeren opnieuw naar de queue. Een tijdstip in de toekomst houdt het document gepland.</p>
        </div>
    </section>

    <section class="section">
        <div class="wrap narrow">
            @include('documents.form', [
                'action' => route('documents.update', $document),
                'method' => 'PUT',
                'document' => $document,
                'submit' => 'Opslaan →',
            ])

            <p class="form-back"><a class="text-link" href="{{ route('documents.show', $document) }}">← Terug naar het document</a></p>
        </div>
    </section>
@endsection
