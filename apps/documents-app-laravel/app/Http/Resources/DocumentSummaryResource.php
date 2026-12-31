<?php

namespace App\Http\Resources;

use App\Models\Document;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * One row of the API list. The body can be 20000 characters, so only the single document has it.
 *
 * @mixin Document
 */
class DocumentSummaryResource extends JsonResource
{
    public const COLUMNS = ['id', 'title', 'status', 'word_count', 'excerpt', 'publish_at', 'published_at', 'indexed_at', 'created_at'];

    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'title' => $this->title,
            'status' => $this->status->value,
            'word_count' => $this->word_count,
            'excerpt' => $this->excerpt,
            'publish_at' => $this->publish_at?->toIso8601String(),
            'published_at' => $this->published_at?->toIso8601String(),
            'indexed_at' => $this->indexed_at?->toIso8601String(),
            'created_at' => $this->created_at?->toIso8601String(),
        ];
    }
}
