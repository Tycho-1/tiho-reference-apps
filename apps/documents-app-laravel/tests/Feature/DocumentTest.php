<?php

namespace Tests\Feature;

use App\Documents\Indexer;
use App\Documents\UpdateDocument;
use App\Enums\DocumentStatus;
use App\Jobs\IndexDocument;
use App\Models\Document;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Queue;
use RuntimeException;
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

        (new IndexDocument($document->id))->failed(new RuntimeException('indexer down'));

        $this->assertSame(DocumentStatus::Failed, $document->fresh()->status);
    }

    public function test_indexing_does_not_run_twice(): void
    {
        $document = Document::factory()->published()->create(['word_count' => 9]);

        app(Indexer::class)->index($document->id);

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

    public function test_publish_at_with_an_offset_is_stored_in_utc(): void
    {
        $this->postJson('/api/documents', [
            'title' => 'Later',
            'body' => 'Not yet',
            'publish_at' => '2090-01-01T10:00:00+01:00',
        ])->assertCreated()
            ->assertJsonPath('data.publish_at', '2090-01-01T09:00:00+00:00');
    }

    public function test_publish_at_without_an_offset_is_utc_on_the_api(): void
    {
        $this->postJson('/api/documents', [
            'title' => 'Later',
            'body' => 'Not yet',
            'publish_at' => '2090-01-01T10:00:00',
        ])->assertCreated()
            ->assertJsonPath('data.publish_at', '2090-01-01T10:00:00+00:00');
    }

    public function test_patch_changes_only_the_fields_it_sends(): void
    {
        $document = Document::factory()->scheduled(now()->addDay()->startOfSecond())->create(['body' => 'Same body']);

        $this->patchJson('/api/documents/'.$document->id, ['title' => 'New title'])
            ->assertOk()
            ->assertJsonPath('data.title', 'New title')
            ->assertJsonPath('data.body', 'Same body')
            ->assertJsonPath('data.publish_at', $document->publish_at->toIso8601String())
            ->assertJsonPath('data.status', 'scheduled');
    }

    public function test_an_empty_patch_does_not_index_again(): void
    {
        Queue::fake();
        $document = Document::factory()->published()->create();

        $this->patchJson('/api/documents/'.$document->id, [])
            ->assertOk()
            ->assertJsonPath('data.status', 'published');

        Queue::assertNothingPushed();
    }

    public function test_put_without_publish_at_clears_it(): void
    {
        $document = Document::factory()->scheduled(now()->addDay())->create();

        $this->putJson('/api/documents/'.$document->id, ['title' => 'Now', 'body' => 'Publish now'])
            ->assertOk()
            ->assertJsonPath('data.publish_at', null)
            ->assertJsonPath('data.status', 'published');
    }

    public function test_an_edit_that_read_the_row_before_indexing_is_indexed_again(): void
    {
        $document = Document::factory()->create(['body' => 'old']);
        $readBeforeIndexing = Document::query()->findOrFail($document->id);

        app(Indexer::class)->index($document->id);
        app(UpdateDocument::class)($readBeforeIndexing, ['title' => 'New', 'body' => 'brand new body text']);

        $document->refresh();
        $this->assertSame(4, $document->word_count);
        $this->assertSame('brand new body text', $document->excerpt);
    }

    public function test_the_list_leaves_out_the_body(): void
    {
        Document::factory()->published()->create();

        $this->getJson('/api/documents')
            ->assertOk()
            ->assertJsonMissingPath('data.0.body')
            ->assertJsonPath('data.0.excerpt', 'An excerpt');
    }

    public function test_the_api_is_rate_limited(): void
    {
        $this->getJson('/api/documents')->assertOk()->assertHeader('X-RateLimit-Limit', '120');
    }
}
