<?php

namespace App\Documents;

use App\Enums\DocumentStatus;
use App\Jobs\IndexDocument;
use App\Models\Document;
use Carbon\CarbonInterface;
use Illuminate\Support\Facades\DB;

class UpdateDocument
{
    /**
     * Keys that are absent from $data keep their stored value.
     *
     * @param  array{title?: string, body?: string, publish_at?: CarbonInterface|null}  $data
     */
    public function __invoke(Document $document, array $data): Document
    {
        if ($data === []) {
            return $document;
        }

        return DB::transaction(function () use ($document, $data) {
            // Load the row again under a lock. The indexer may have changed it since the
            // request read it, and Eloquent only writes columns that differ from what it loaded.
            $document = Document::query()->lockForUpdate()->findOrFail($document->id);

            $document->fill([
                ...$data,
                'status' => DocumentStatus::Received,
                'word_count' => null,
                'excerpt' => null,
                'published_at' => null,
                'indexed_at' => null,
            ])->save();

            // Same hand-off as a new document: the worker indexes the committed row.
            IndexDocument::dispatch($document->id)->afterCommit();

            return $document;
        });
    }
}
