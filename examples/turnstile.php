<?php
declare(strict_types=1);

// Run with CAPIN_API_KEY, SITEKEY, and SITEURL set in the environment:
//   CAPIN_API_KEY=... SITEKEY=... SITEURL=... php examples/turnstile.php

require __DIR__ . '/../php/Capin.php';

$capin = new Capin\Client(getenv('CAPIN_API_KEY') ?: '');
$result = $capin->turnstile([
    'sitekey' => getenv('SITEKEY') ?: '',
    'siteurl' => getenv('SITEURL') ?: '',
]);
echo ($result['token'] ?? json_encode($result)) . PHP_EOL;
