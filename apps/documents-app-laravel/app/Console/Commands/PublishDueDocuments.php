<?php

namespace App\Console\Commands;

use App\Documents\Publisher;
use Illuminate\Console\Command;

class PublishDueDocuments extends Command
{
    protected $signature = 'documents:publish-due';

    protected $description = 'Publish documents whose publish time has passed';

    public function handle(Publisher $publisher): int
    {
        $count = $publisher->publishDue();

        if ($count > 0) {
            $this->info("Published {$count} document(s).");
        }

        return self::SUCCESS;
    }
}
