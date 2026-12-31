@extends('layouts.desk')

@section('title', 'Documentendesk')

@section('content')
    <section class="hero">
        <div class="wrap hero-grid">
            <div>
                <h1>Documenten vastleggen, indexeren en publiceren.</h1>
                <p>Deze desk laat zien hoe Laravel een request kort houdt: opslaan gebeurt meteen, het zwaardere werk gaat naar de queue en de klok.</p>
                <ul class="hero-points">
                    <li>Nieuwe stukken meteen vastgelegd</li>
                    <li>Indexeren buiten het webrequest</li>
                    <li>Publiceren op het geplande moment</li>
                </ul>
                <div class="hero-actions">
                    <a class="btn btn-primary" href="{{ route('documents.create') }}">Nieuw document</a>
                    <a class="text-link" href="{{ route('documents.index') }}">Bekijk de documenten</a>
                </div>
            </div>
            <div class="step-list" aria-hidden="true">
                <div class="step"><strong>1. Request</strong><span>Slaat titel en tekst op</span></div>
                <div class="step"><strong>2. Worker</strong><span>Telt woorden en schrijft een excerpt</span></div>
                <div class="step"><strong>3. Scheduler</strong><span>Publiceert of archiveert op tijd</span></div>
            </div>
        </div>
    </section>

    <section class="section intro">
        <div class="wrap intro-grid">
            <div>
                <h2>Wat deze desk doet</h2>
                <p>Een stuk wordt opgeslagen en de pagina komt terug. Het indexeren gebeurt daarna op de worker, zodat het request niet wacht op de achtergrond.</p>
                <p>Staat er een later tijdstip, dan blijft het document gepland. De scheduler publiceert het wanneer dat moment voorbij is.</p>
                <a class="btn btn-primary" href="{{ route('documents.index') }}">Naar de documenten</a>
            </div>
            <div class="step-list">
                <div class="step"><strong>received</strong><span>Opgeslagen, nog niet geïndexeerd</span></div>
                <div class="step"><strong>scheduled</strong><span>Klaar, wacht op publish_at</span></div>
                <div class="step"><strong>published</strong><span>Zichtbaar als afgerond</span></div>
            </div>
        </div>
    </section>

    <section class="section wash" id="werkwijze">
        <div class="wrap">
            <h2>Drie stappen in de keten</h2>
            <div class="cards">
                <article>
                    <div class="step-num">01</div>
                    <h3>Vastleggen</h3>
                    <p>Titel en tekst gaan naar PostgreSQL. De status is eerst <em>received</em>. Het request zet alleen de job klaar.</p>
                </article>
                <article>
                    <div class="step-num">02</div>
                    <h3>Indexeren</h3>
                    <p>De worker telt de woorden en schrijft een korte samenvatting. Zonder toekomstige datum volgt publicatie meteen.</p>
                </article>
                <article>
                    <div class="step-num">03</div>
                    <h3>Plannen</h3>
                    <p>Elke minuut kijkt <em>documents:publish-due</em> of een gepland stuk live mag. Oude stukken gaan later naar het archief.</p>
                </article>
            </div>
        </div>
    </section>

    <section class="section" id="keten">
        <div class="wrap">
            <div class="why-panel">
                <h2>Waarom deze splitsing?</h2>
                <ul>
                    <li><strong>Kort request.</strong> De pagina wacht niet op het indexeren.</li>
                    <li><strong>Zichtbare status.</strong> Received, scheduled, published of archived staat op het document.</li>
                    <li><strong>Zelfde image.</strong> Web, worker en scheduler draaien uit één containerbeeld.</li>
                    <li><strong>Klokwerk.</strong> De CronJob in het cluster start <em>schedule:run</em>.</li>
                </ul>
                <p><a class="btn btn-primary" href="{{ route('documents.create') }}">Probeer het</a></p>
            </div>
        </div>
    </section>
@endsection
