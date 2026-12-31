<?php

return [

    /*
    | Published documents older than this are archived by documents:archive-expired.
    | The scheduler runs that command. The chart does not decide the retention.
    */

    'retention_days' => (int) env('DOCUMENT_RETENTION_DAYS', 30),

];
