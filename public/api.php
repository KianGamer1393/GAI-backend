<?php
header("Access-Control-Allow-Origin: *");
header("Access-Control-Allow-Methods: POST, OPTIONS");
header("Access-Control-Allow-Headers: Content-Type");
header("Content-Type: application/json; charset=utf-8");

if ($_SERVER['REQUEST_METHOD'] === 'OPTIONS') { exit(0); }

$input = json_decode(file_get_contents('php://input'), true);
$prompt = $input['prompt'] ?? '';

if (!$prompt) {
    echo json_encode(['error' => 'empty_prompt']);
    exit;
}

$db = new PDO('sqlite:' . __DIR__ . '/usage.db');
$db->exec("CREATE TABLE IF NOT EXISTS usage_log (ip TEXT PRIMARY KEY, last_used INTEGER)");

// گرفتن IP واقعی کاربر پشت پراکسی Back4App
$ip = $_SERVER['HTTP_X_FORWARDED_FOR'] ?? $_SERVER['REMOTE_ADDR'];
if (strpos($ip, ',') !== false) {
    $ip = trim(explode(',', $ip)[0]);
}

$now = time();
$fourHours = 4 * 3600;

$stmt = $db->prepare("SELECT last_used FROM usage_log WHERE ip = ?");
$stmt->execute([$ip]);
$row = $stmt->fetch();

if ($row && ($now - $row['last_used']) < $fourHours) {
    $remaining = $fourHours - ($now - $row['last_used']);
    echo json_encode(['error' => 'rate_limit', 'wait_hours' => round($remaining / 3600, 1)]);
    exit;
}

$db->prepare("INSERT OR REPLACE INTO usage_log (ip, last_used) VALUES (?, ?)")->execute([$ip, $now]);

$ch = curl_init('http://127.0.0.1:8081/generate');
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_POSTFIELDS => json_encode(['prompt' => $prompt]),
    CURLOPT_HTTPHEADER => ['Content-Type: application/json'],
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_TIMEOUT => 100
]);

$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

if ($httpCode !== 200) {
    echo json_encode(['error' => 'model_error']);
    exit;
}

echo $response;
