<?php

use Illuminate\Support\Facades\Schedule;

// The chart runs `php artisan schedule:run` once a minute.
// These lines are the only schedule. Do not add a second cron in the cluster.
Schedule::command('documents:publish-due')
    ->everyMinute()
    ->withoutOverlapping()
    ->onOneServer();

Schedule::command('documents:archive-expired')
    ->dailyAt('02:00')
    ->withoutOverlapping()
    ->onOneServer();
