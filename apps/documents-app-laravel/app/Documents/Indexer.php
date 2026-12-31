<?php

namespace App\Documents;

use App\Enums\DocumentStatus;
use App\Models\Document;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Str;

class Indexer
{
    public function index(int $documentId): void
    {
        // The lock makes a concurrent edit wait. Without it, an edit between the read and
        // the save keeps the new body with the old excerpt, and the edit's own job is skipped.
        DB::transaction(function () use ($documentId) {
            $document = Document::query()->lockForUpdate()->findOrFail($documentId);

            if ($document->status !== DocumentStatus::Received) {
                return;
            }

            $body = trim($document->body);
            $words = preg_match_all('/\p{L}+/u', $body);

            $now = now();
            $publishAt = $document->publish_at;
            $publishNow = $publishAt === null || $publishAt->lessThanOrEqualTo($now);

            $document->forceFill([
                'word_count' => $words === false ? 0 : $words,
                'excerpt' => Str::limit(preg_replace('/\s+/u', ' ', $body) ?? '', 160),
                'indexed_at' => $now,
                'status' => $publishNow ? DocumentStatus::Published : DocumentStatus::Scheduled,
                'published_at' => $publishNow ? $now : null,
            ])->save();
        });
    }

    public function markFailed(int $documentId): void
    {
        Document::query()
            ->whereKey($documentId)
            ->where('status', DocumentStatus::Received)
            ->update(['status' => DocumentStatus::Failed]);
    }
}
