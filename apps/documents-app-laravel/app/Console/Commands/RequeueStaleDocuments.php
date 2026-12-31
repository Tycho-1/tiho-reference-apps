<?php

namespace App\Console\Commands;

use App\Documents\Requeuer;
use Illuminate\Console\Command;

class RequeueStaleDocuments extends Command
{
    protected $signature = 'documents:requeue-stale';

    protected $description = 'Dispatch the index job again for documents that stayed received';

    public function handle(Requeuer $requeuer): int
    {
        $count = $requeuer->requeueStale();

        if ($count > 0) {
            $this->info("Requeued {$count} document(s).");
        }

        return self::SUCCESS;
    }
}
