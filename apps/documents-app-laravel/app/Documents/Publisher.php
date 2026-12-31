<?php

namespace App\Documents;

use App\Enums\DocumentStatus;
use App\Models\Document;

class Publisher
{
    public function publishDue(): int
    {
        $now = now();

        return Document::query()
            ->where('status', DocumentStatus::Scheduled)
            ->whereNotNull('publish_at')
            ->where('publish_at', '<=', $now)
            ->update([
                'status' => DocumentStatus::Published->value,
                'published_at' => $now,
            ]);
    }
}
