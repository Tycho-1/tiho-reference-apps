<?php

namespace App\Documents;

use App\Enums\DocumentStatus;
use App\Models\Document;

class Archiver
{
    public function archiveExpired(): int
    {
        $cutoff = now()->subDays((int) config('documents.retention_days'));

        return Document::query()
            ->where('status', DocumentStatus::Published)
            ->whereNotNull('published_at')
            ->where('published_at', '<=', $cutoff)
            ->update([
                'status' => DocumentStatus::Archived->value,
            ]);
    }
}
