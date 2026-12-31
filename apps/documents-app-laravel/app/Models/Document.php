<?php

namespace App\Models;

use App\Enums\DocumentStatus;
use Database\Factories\DocumentFactory;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Support\Carbon;

/**
 * @property int $id
 * @property string $title
 * @property string $body
 * @property DocumentStatus $status
 * @property int|null $word_count
 * @property string|null $excerpt
 * @property Carbon|null $publish_at
 * @property Carbon|null $published_at
 * @property Carbon|null $indexed_at
 * @property Carbon|null $created_at
 * @property Carbon|null $updated_at
 */
#[Fillable([
    'title',
    'body',
    'status',
    'word_count',
    'excerpt',
    'publish_at',
    'published_at',
    'indexed_at',
])]
class Document extends Model
{
    /** @use HasFactory<DocumentFactory> */
    use HasFactory;

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'status' => DocumentStatus::class,
            'word_count' => 'integer',
            'publish_at' => 'datetime',
            'published_at' => 'datetime',
            'indexed_at' => 'datetime',
        ];
    }
}
