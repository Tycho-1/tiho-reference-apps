<?php

namespace App\Jobs;

use App\Documents\Indexer;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Throwable;

class IndexDocument implements ShouldQueue
{
    use Queueable;

    public int $tries = 3;

    public int $timeout = 30;

    public function __construct(public int $documentId) {}

    public function backoff(): int
    {
        return 5;
    }

    public function handle(Indexer $indexer): void
    {
        $indexer->index($this->documentId);
    }

    public function failed(?Throwable $exception): void
    {
        app(Indexer::class)->markFailed($this->documentId);
    }
}
