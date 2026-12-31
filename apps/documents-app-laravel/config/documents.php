<?php

return [

    /*
    | Published documents older than this are archived by documents:archive-expired.
    | The scheduler runs that command. The chart does not decide the retention.
    */

    'retention_days' => (int) env('DOCUMENT_RETENTION_DAYS', 30),

    /*
    | The desk's clock: how the browser form reads a publish time and how pages show one.
    | The database and the API stay in UTC.
    */

    'timezone' => env('DOCUMENT_TIMEZONE', 'Europe/Amsterdam'),

    /*
    | documents:requeue-stale dispatches the index job again after this wait.
    | Keep it longer than the retries of IndexDocument together.
    */

    'requeue_after_minutes' => (int) env('DOCUMENT_REQUEUE_AFTER_MINUTES', 10),

];
