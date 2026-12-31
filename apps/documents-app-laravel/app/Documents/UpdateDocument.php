<?php

namespace App\Documents;

use App\Enums\DocumentStatus;
use App\Jobs\IndexDocument;
use App\Models\Document;
use Illuminate\Support\Facades\DB;

class UpdateDocument
{
    /**
     * @param  array{title: string, body: string, publish_at?: string|null}  $data
     */
    public function __invoke(Document $document, array $data): Document
    {
        return DB::transaction(function () use ($document, $data) {
            $document->fill([
                'title' => $data['title'],
                'body' => $data['body'],
                'publish_at' => $data['publish_at'] ?? null,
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
