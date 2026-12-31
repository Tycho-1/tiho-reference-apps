@extends('layouts.desk')

@section('title', 'Nieuw document')

@section('content')
    <section class="page-hero">
        <div class="wrap">
            <h1>Nieuw document</h1>
            <p>Na opslaan gaat het indexeren naar de queue. Een tijdstip in de toekomst houdt het document gepland.</p>
        </div>
    </section>

    <section class="section">
        <div class="wrap narrow">
            @include('documents.form', [
                'action' => route('documents.store'),
                'submit' => 'Opslaan →',
            ])
        </div>
    </section>
@endsection
