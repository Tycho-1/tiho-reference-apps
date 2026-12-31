<?php

$env = dirname(__DIR__).'/.env';

if (! is_file($env)) {
    touch($env);
}

require dirname(__DIR__).'/vendor/autoload.php';
