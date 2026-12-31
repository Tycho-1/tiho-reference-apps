@if ($paginator->hasPages())
    <nav class="pager-nav">
        @if ($paginator->onFirstPage())
            <span>Vorige</span>
        @else
            <a href="{{ $paginator->previousPageUrl() }}">Vorige</a>
        @endif

        <span>Pagina {{ $paginator->currentPage() }} van {{ $paginator->lastPage() }}</span>

        @if ($paginator->hasMorePages())
            <a href="{{ $paginator->nextPageUrl() }}">Volgende</a>
        @else
            <span>Volgende</span>
        @endif
    </nav>
@endif
