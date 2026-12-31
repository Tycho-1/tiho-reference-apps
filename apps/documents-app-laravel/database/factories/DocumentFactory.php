<?php

namespace Database\Factories;

use App\Enums\DocumentStatus;
use App\Models\Document;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Document>
 */
class DocumentFactory extends Factory
{
    protected $model = Document::class;

    public function definition(): array
    {
        return [
            'title' => fake()->sentence(3),
            'body' => fake()->paragraph(),
            'status' => DocumentStatus::Received,
        ];
    }

    public function scheduled(?\DateTimeInterface $publishAt = null): static
    {
        return $this->state(fn () => [
            'status' => DocumentStatus::Scheduled,
            'publish_at' => $publishAt ?? now()->subMinute(),
            'word_count' => 3,
            'excerpt' => 'An excerpt',
            'indexed_at' => now()->subMinute(),
        ]);
    }

    public function published(?\DateTimeInterface $publishedAt = null): static
    {
        return $this->state(fn () => [
            'status' => DocumentStatus::Published,
            'word_count' => 3,
            'excerpt' => 'An excerpt',
            'indexed_at' => $publishedAt ?? now(),
            'published_at' => $publishedAt ?? now(),
        ]);
    }
}
