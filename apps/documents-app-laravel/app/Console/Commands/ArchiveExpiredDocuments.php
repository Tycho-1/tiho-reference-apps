<?php

namespace App\Console\Commands;

use App\Documents\Archiver;
use Illuminate\Console\Command;

class ArchiveExpiredDocuments extends Command
{
    protected $signature = 'documents:archive-expired';

    protected $description = 'Archive published documents older than the retention window';

    public function handle(Archiver $archiver): int
    {
        $count = $archiver->archiveExpired();

        if ($count > 0) {
            $this->info("Archived {$count} document(s).");
        }

        return self::SUCCESS;
    }
}
