<?php

namespace Tests\Feature;

use App\Enums\DocumentStatus;
use App\Jobs\IndexDocument;
use App\Models\Document;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Queue;
use Tests\TestCase;

class ScheduleTest extends TestCase
{
    use RefreshDatabase;

    public function test_the_schedule_registers_publish_and_archive(): void
    {
        $this->artisan('schedule:list')
            ->assertSuccessful()
            ->expectsOutputToContain('documents:publish-due')
            ->expectsOutputToContain('documents:requeue-stale')
            ->expectsOutputToContain('documents:archive-expired');
    }

    public function test_publish_due_promotes_scheduled_documents(): void
    {
        $due = Document::factory()->scheduled(now()->subMinute())->create();
        $waiting = Document::factory()->scheduled(now()->addHour())->create();

        $this->artisan('documents:publish-due')->assertSuccessful();

        $this->assertSame(DocumentStatus::Published, $due->fresh()->status);
        $this->assertNotNull($due->fresh()->published_at);
        $this->assertSame(DocumentStatus::Scheduled, $waiting->fresh()->status);
    }

    public function test_the_every_minute_schedule_runs_publish_due(): void
    {
        // schedule:run starts the command in a new process, so it cannot see this
        // test's in-memory database. The assertion is that the minute schedule fires it.
        $this->artisan('schedule:run')
            ->assertSuccessful()
            ->expectsOutputToContain('documents:publish-due');
    }

    public function test_archive_expired_keeps_documents_inside_the_window(): void
    {
        config(['documents.retention_days' => 10]);

        $old = Document::factory()->published(now()->subDays(11))->create();
        $fresh = Document::factory()->published(now()->subDays(2))->create();

        $this->artisan('documents:archive-expired')->assertSuccessful();

        $this->assertSame(DocumentStatus::Archived, $old->fresh()->status);
        $this->assertSame(DocumentStatus::Published, $fresh->fresh()->status);
    }

    public function test_requeue_stale_dispatches_a_lost_job_once_per_wait(): void
    {
        Queue::fake();

        $lost = Document::factory()->create(['updated_at' => now()->subMinutes(11)]);
        Document::factory()->create();
        Document::factory()->published()->create(['updated_at' => now()->subDay()]);

        $this->artisan('documents:requeue-stale')->assertSuccessful();
        $this->artisan('documents:requeue-stale')->assertSuccessful();

        Queue::assertPushed(IndexDocument::class, 1);
        Queue::assertPushed(IndexDocument::class, fn (IndexDocument $job) => $job->documentId === $lost->id);
    }
}
