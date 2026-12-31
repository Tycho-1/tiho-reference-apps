<?php

namespace App\Documents;

use App\Enums\DocumentStatus;
use App\Jobs\IndexDocument;
use App\Models\Document;
use Carbon\CarbonInterface;
use Illuminate\Support\Facades\DB;

class StoreDocument
{
    /**
     * @param  array{title: string, body: string, publish_at?: CarbonInterface|null}  $data
     */
    public function __invoke(array $data): Document
    {
        return DB::transaction(function () use ($data) {
            $document = Document::query()->create([
                'title' => $data['title'],
                'body' => $data['body'],
                'publish_at' => $data['publish_at'] ?? null,
                'status' => DocumentStatus::Received,
            ]);

            // afterCommit so a Redis worker never reads a row that is not committed yet.
            // With QUEUE_CONNECTION=sync the job still runs after this transaction, inside the request.
            IndexDocument::dispatch($document->id)->afterCommit();

            return $document;
        });
    }
}
