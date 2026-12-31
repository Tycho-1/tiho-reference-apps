<?php

namespace Tests\Feature;

use App\Enums\DocumentStatus;
use App\Jobs\IndexDocument;
use App\Models\Document;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Queue;
use Tests\TestCase;

class DocumentTest extends TestCase
{
    use RefreshDatabase;

    public function test_store_dispatches_indexing_and_leaves_the_request_short(): void
    {
        Queue::fake();

        $response = $this->postJson('/api/documents', [
            'title' => 'Policy',
            'body' => 'Hello world',
        ]);

        $response->assertCreated()
            ->assertJsonPath('data.status', 'received')
            ->assertJsonPath('data.word_count', null);

        $id = $response->json('data.id');

        Queue::assertPushed(IndexDocument::class, function (IndexDocument $job) use ($id) {
            return $job->documentId === $id;
        });
    }

    public function test_the_index_job_publishes_when_there_is_no_future_date(): void
    {
        $this->postJson('/api/documents', [
            'title' => 'Policy',
            'body' => 'Hello world from the desk',
        ])->assertCreated()
            ->assertJsonPath('data.status', 'published')
            ->assertJsonPath('data.word_count', 5);

        $document = Document::query()->first();
        $this->assertSame(DocumentStatus::Published, $document->status);
        $this->assertNotNull($document->published_at);
        $this->assertNotNull($document->indexed_at);
    }

    public function test_the_index_job_waits_when_publish_at_is_in_the_future(): void
    {
        $this->postJson('/api/documents', [
            'title' => 'Later',
            'body' => 'Not yet',
            'publish_at' => now()->addHour()->toIso8601String(),
        ])->assertCreated()
            ->assertJsonPath('data.status', 'scheduled')
            ->assertJsonPath('data.published_at', null);
    }

    public function test_store_rejects_an_empty_body(): void
    {
        $this->postJson('/api/documents', [
            'title' => 'Policy',
        ])->assertUnprocessable()
            ->assertJsonValidationErrors(['body']);
    }

    public function test_show_and_list_filter_by_status(): void
    {
        $published = Document::factory()->published()->create(['title' => 'Live']);
        Document::factory()->scheduled()->create(['title' => 'Waiting']);

        $this->getJson('/api/documents/'.$published->id)
            ->assertOk()
            ->assertJsonPath('data.title', 'Live');

        $this->getJson('/api/documents?status=published')
            ->assertOk()
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('data.0.title', 'Live');
    }

    public function test_a_failed_job_marks_the_document_failed(): void
    {
        $document = Document::factory()->create();

        (new IndexDocument($document->id))->failed(new \RuntimeException('indexer down'));

        $this->assertSame(DocumentStatus::Failed, $document->fresh()->status);
    }

    public function test_indexing_does_not_run_twice(): void
    {
        $document = Document::factory()->published()->create(['word_count' => 9]);

        app(\App\Documents\Indexer::class)->index($document->id);

        $this->assertSame(9, $document->fresh()->word_count);
    }

    public function test_update_dispatches_indexing_again(): void
    {
        Queue::fake();

        $document = Document::factory()->published()->create([
            'title' => 'Old title',
            'body' => 'Old body text',
            'word_count' => 3,
        ]);

        $this->putJson('/api/documents/'.$document->id, [
            'title' => 'New title',
            'body' => 'Brand new body',
        ])->assertOk()
            ->assertJsonPath('data.title', 'New title')
            ->assertJsonPath('data.status', 'received')
            ->assertJsonPath('data.word_count', null);

        Queue::assertPushed(IndexDocument::class, function (IndexDocument $job) use ($document) {
            return $job->documentId === $document->id;
        });
    }

    public function test_update_reindexes_and_publishes_the_new_body(): void
    {
        $document = Document::factory()->published()->create([
            'title' => 'Old title',
            'body' => 'Old body',
            'word_count' => 2,
        ]);

        $this->patchJson('/api/documents/'.$document->id, [
            'title' => 'Updated policy',
            'body' => 'Hello world from the desk',
        ])->assertOk()
            ->assertJsonPath('data.title', 'Updated policy')
            ->assertJsonPath('data.status', 'published')
            ->assertJsonPath('data.word_count', 5);

        $this->assertSame('Hello world from the desk', $document->fresh()->body);
    }

    public function test_update_rejects_an_empty_body(): void
    {
        $document = Document::factory()->published()->create();

        $this->putJson('/api/documents/'.$document->id, [
            'title' => 'Policy',
        ])->assertUnprocessable()
            ->assertJsonValidationErrors(['body']);
    }
}
