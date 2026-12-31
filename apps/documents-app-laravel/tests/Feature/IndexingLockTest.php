<?php

namespace Tests\Feature;

use App\Documents\Indexer;
use App\Models\Document;
use Illuminate\Database\QueryException;
use Illuminate\Foundation\Testing\DatabaseMigrations;
use Illuminate\Support\Facades\DB;
use Tests\TestCase;

/**
 * Needs PostgreSQL, because SQLite has no row locks. It also needs committed rows that a second
 * connection can see, so it does not use RefreshDatabase and its surrounding transaction.
 */
class IndexingLockTest extends TestCase
{
    use DatabaseMigrations;

    protected function setUp(): void
    {
        parent::setUp();

        if (DB::getDriverName() !== 'pgsql') {
            $this->markTestSkipped('Row locks need PostgreSQL.');
        }
    }

    public function test_an_edit_has_to_wait_while_the_indexer_works_on_the_row(): void
    {
        $document = Document::factory()->create(['body' => 'old']);

        config(['database.connections.editor' => config('database.connections.pgsql')]);
        $editor = DB::connection('editor');
        $editor->statement("set lock_timeout = '200ms'");

        $sqlState = null;

        Document::saving(function (Document $saving) use ($editor, &$sqlState) {
            try {
                $editor->table('documents')->where('id', $saving->id)->update(['body' => 'new']);
            } catch (QueryException $exception) {
                $sqlState = $exception->getCode();
            }
        });

        app(Indexer::class)->index($document->id);
        $editor->disconnect();

        $this->assertSame('55P03', $sqlState, 'The edit should hit the lock timeout.');
        $this->assertSame('old', $document->fresh()->body);
    }
}
