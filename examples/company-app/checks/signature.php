<?php
// $header is $_SERVER['HTTP_TASKIEM_SIGNATURE'], $body file_get_contents('php://input').
function from_taskiem(string $header, string $body, string $key, ?int $now = null): bool
{
    $t = '';
    $given = [];
    foreach (explode(',', $header) as $part) {
        [$k, $v] = array_pad(explode('=', trim($part), 2), 2, '');
        if ($k === 't' && $t === '') $t = $v;
        if ($k === 'v1') $given[] = $v;
    }
    if (!preg_match('/\A[0-9]{1,12}\z/', $t) || abs(($now ?? time()) - (int) $t) > 300) return false;
    $want = hash_hmac('sha256', $t . '.' . $body, $key);
    foreach ($given as $v) {
        if (hash_equals($want, $v)) return true;
    }
    return false;
}
