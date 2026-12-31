<?php

use Illuminate\Support\Facades\Schedule;

// The chart runs `php artisan schedule:run` once a minute.
// These lines are the only schedule. Do not add a second cron in the cluster.
//
// The number in withoutOverlapping() is the lock's lifetime in minutes. The default is a day,
// so a pod killed halfway through would stop the command until the next day.
Schedule::command('documents:publish-due')
    ->everyMinute()
    ->withoutOverlapping(5)
    ->onOneServer();

Schedule::command('documents:requeue-stale')
    ->everyFiveMinutes()
    ->withoutOverlapping(10)
    ->onOneServer();

Schedule::command('documents:archive-expired')
    ->dailyAt('02:00')
    ->withoutOverlapping(60)
    ->onOneServer();
