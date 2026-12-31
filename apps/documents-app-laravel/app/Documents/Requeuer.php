<?php

namespace App\Documents;

use App\Enums\DocumentStatus;
use App\Jobs\IndexDocument;
use App\Models\Document;

class Requeuer
{
    /**
     * Dispatch the index job again for documents that stayed received.
     *
     * The row and the job live in different systems. If Redis is down just after the commit,
     * or loses its data, the row is stored and no job exists. A second job for the same
     * document is harmless: the indexer skips a row that is no longer received.
     */
    public function requeueStale(): int
    {
        $cutoff = now()->subMinutes((int) config('documents.requeue_after_minutes'));
        $count = 0;

        Document::query()
            ->select('id')
            ->where('status', DocumentStatus::Received)
            ->where('updated_at', '<=', $cutoff)
            ->chunkById(100, function ($documents) use (&$count) {
                foreach ($documents as $document) {
                    IndexDocument::dispatch($document->id);

                    // Restart the wait, so a slow queue does not collect a job on every run.
                    Document::query()
                        ->whereKey($document->id)
                        ->where('status', DocumentStatus::Received)
                        ->update(['updated_at' => now()]);

                    $count++;
                }
            });

        return $count;
    }
}
