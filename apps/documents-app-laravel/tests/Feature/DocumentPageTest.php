<?php

namespace Tests\Feature;

use App\Enums\DocumentStatus;
use App\Models\Document;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class DocumentPageTest extends TestCase
{
    use RefreshDatabase;

    public function test_home_page_introduces_the_document_desk(): void
    {
        $this->get('/')
            ->assertOk()
            ->assertSee('Documentendesk', false)
            ->assertSee('tiho', false)
            ->assertSee('Nieuw document', false);
    }

    public function test_the_form_stores_a_document_and_opens_it(): void
    {
        $response = $this->post('/documenten', [
            'title' => 'Adviesdossier',
            'body' => 'Klant wil de polis laten nalezen.',
        ]);

        $document = Document::query()->first();

        $response->assertRedirect(route('documents.show', $document));
        $this->assertSame(DocumentStatus::Published, $document->status);

        $this->get(route('documents.show', $document))
            ->assertOk()
            ->assertSee('Adviesdossier', false)
            ->assertSee('published', false);
    }

    public function test_an_empty_publish_time_is_treated_as_absent(): void
    {
        $this->post('/documenten', [
            'title' => 'Direct',
            'body' => 'Publiceer zodra de worker klaar is.',
            'publish_at' => '',
        ])->assertRedirect();

        $this->assertSame(DocumentStatus::Published, Document::query()->first()->status);
    }

    public function test_the_list_shows_a_stored_document(): void
    {
        Document::factory()->published()->create([
            'title' => 'Polisblad',
            'excerpt' => 'Korte samenvatting',
        ]);

        $this->get('/documenten')
            ->assertOk()
            ->assertSee('Polisblad', false)
            ->assertSee('Korte samenvatting', false)
            ->assertSee('Bewerken', false);
    }

    public function test_the_edit_form_updates_a_document_and_opens_it(): void
    {
        $document = Document::factory()->published()->create([
            'title' => 'Oud stuk',
            'body' => 'Oude tekst',
        ]);

        $this->get(route('documents.edit', $document))
            ->assertOk()
            ->assertSee('Oud stuk', false)
            ->assertSee('Oude tekst', false);

        $response = $this->put(route('documents.update', $document), [
            'title' => 'Nieuw stuk',
            'body' => 'Klant wil de polis laten nalezen.',
        ]);

        $response->assertRedirect(route('documents.show', $document));

        $document->refresh();
        $this->assertSame('Nieuw stuk', $document->title);
        $this->assertSame(DocumentStatus::Published, $document->status);

        $this->get(route('documents.show', $document))
            ->assertOk()
            ->assertSee('Nieuw stuk', false)
            ->assertSee('Bewerken', false);
    }

    public function test_the_form_reads_and_shows_the_publish_time_in_desk_time(): void
    {
        $this->post('/documenten', [
            'title' => 'Zomer',
            'body' => 'Publiceer om tien uur.',
            'publish_at' => '2090-07-01T10:00',
        ])->assertRedirect();

        $document = Document::query()->firstOrFail();
        $this->assertSame('2090-07-01 08:00:00', $document->publish_at->format('Y-m-d H:i:s'));

        $this->get(route('documents.edit', $document))->assertSee('value="2090-07-01T10:00"', false);
        $this->get(route('documents.show', $document))->assertSee('01-07-2090 10:00');
    }
}
