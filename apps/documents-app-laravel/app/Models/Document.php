<?php

namespace App\Models;

use App\Enums\DocumentStatus;
use Database\Factories\DocumentFactory;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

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
