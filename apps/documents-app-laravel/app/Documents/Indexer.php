<?php

namespace App\Documents;

use App\Enums\DocumentStatus;
use App\Models\Document;
use Illuminate\Support\Str;

class Indexer
{
    public function index(int $documentId): void
    {
        $document = Document::query()->findOrFail($documentId);

        if ($document->status !== DocumentStatus::Received) {
            return;
        }

        $body = trim($document->body);
        $words = preg_match_all('/\p{L}+/u', $body);

        $publishAt = $document->publish_at;
        $publishNow = $publishAt === null || $publishAt->lessThanOrEqualTo(now());
        $now = now();

        $document->forceFill([
            'word_count' => $words === false ? 0 : $words,
            'excerpt' => Str::limit(preg_replace('/\s+/u', ' ', $body) ?? '', 160),
            'indexed_at' => $now,
            'status' => $publishNow ? DocumentStatus::Published : DocumentStatus::Scheduled,
            'published_at' => $publishNow ? $now : null,
        ])->save();
    }

    public function markFailed(int $documentId): void
    {
        Document::query()
            ->whereKey($documentId)
            ->where('status', DocumentStatus::Received)
            ->update(['status' => DocumentStatus::Failed]);
    }
}
