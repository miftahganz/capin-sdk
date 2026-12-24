<?php
declare(strict_types=1);

namespace Capin;

use RuntimeException;

/**
 * Capin PHP client. Standard library only (stream contexts).
 *
 *   $capin = new \Capin\Client(getenv('CAPIN_API_KEY'));
 *   $result = $capin->turnstile(['sitekey' => '0x...', 'siteurl' => 'https://example.com']);
 *   echo $result['token'] ?? json_encode($result);
 */
class CapinError extends RuntimeException
{
    /**
     * @param mixed $body Decoded response body, null when none was received.
     */
    public function __construct(
        string $message,
        public readonly ?int $status = null,
        public readonly ?string $errorCode = null,
        public readonly mixed $body = null,
        public readonly bool $retryable = false,
    ) {
        parent::__construct($message);
    }

    // Exception::$code is protected, so $error->code lands here.
    public function __get(string $name): mixed
    {
        if ($name === 'code') {
            return $this->errorCode;
        }
        throw new \OutOfBoundsException("Undefined property CapinError::\${$name}");
    }

    public function __isset(string $name): bool
    {
        return $name === 'code' && $this->errorCode !== null;
    }
}

class AuthError extends CapinError {}
class CreditError extends CapinError {}
class RateLimitError extends CapinError {}
class ServerError extends CapinError {}
class TimeoutError extends CapinError {}
class NetworkError extends CapinError {}

class Client
{
    public const VERSION = '0.2.0';
    public const DEFAULT_BASE_URL = 'https://capin.web.id';

    private string $baseUrl;
    private float $timeout;
    private int $getRetries;
    private int $postRetries;
    private float $retryDelay;

    /**
     * Options: baseUrl, timeout (seconds, default 70), retries,
     * getRetries (default 2), postRetries (default 0), retryDelay
     * (seconds, base backoff). Snake_case keys are accepted too.
     * POST retries default to 0 because a retried solve can be
     * charged twice.
     */
    public function __construct(private string $apiKey, array $options = [])
    {
        if (trim($apiKey) === '') {
            throw new AuthError('Capin api key is required. Pass it to the constructor.');
        }
        $opt = static fn(string $camel, string $snake, mixed $default): mixed =>
            $options[$camel] ?? $options[$snake] ?? $default;

        $this->baseUrl = rtrim((string) $opt('baseUrl', 'base_url', self::DEFAULT_BASE_URL), '/');
        $this->timeout = (float) $opt('timeout', 'timeout', 70);
        $retries = $opt('retries', 'retries', null);
        $this->getRetries = max(0, (int) $opt('getRetries', 'get_retries', $retries ?? 2));
        $this->postRetries = max(0, (int) $opt('postRetries', 'post_retries', $retries ?? 0));
        $this->retryDelay = max(0.0, (float) $opt('retryDelay', 'retry_delay', 0.5));
    }

    public function health(): mixed
    {
        return $this->request('GET', '/api/health');
    }

    public function status(): mixed
    {
        return $this->request('GET', '/api/status');
    }

    /** Params: sitekey, siteurl, action, timeout. */
    public function turnstile(array $params = []): mixed
    {
        return $this->request('POST', '/api/turnstile', $params);
    }

    /** Params: url, timeout. */
    public function turnstileMax(array $params = []): mixed
    {
        return $this->request('POST', '/api/turnstile-max', $params);
    }

    /** Params: sitekey, siteurl, timeout. */
    public function recaptchaV3(array $params = []): mixed
    {
        return $this->request('POST', '/api/captchav3', $params);
    }

    /** Params: siteurl, sitekey, timeout. */
    public function recaptchaV2(array $params = []): mixed
    {
        return $this->request('POST', '/api/recaptcha-v2', $params);
    }

    /** Params: sitekey, siteurl, timeout. */
    public function hcaptcha(array $params = []): mixed
    {
        return $this->request('POST', '/api/hcaptcha', $params);
    }

    /** Params: challenge. */
    public function altcha(array $params = []): mixed
    {
        return $this->request('POST', '/api/altcha', $params);
    }

    /** Params: sitekey, timeout. */
    public function friendly(array $params = []): mixed
    {
        return $this->request('POST', '/api/friendly', $params);
    }

    /** Params: captchaId, riskType, lang, timeout, attempts. */
    public function geetestV4(array $params = []): mixed
    {
        return $this->request('POST', '/api/geetest-v4', $params);
    }

    /** Params: captchaId, domain, timeout, attempts, jitter. */
    public function lemin(array $params = []): mixed
    {
        return $this->request('POST', '/api/lemin', $params);
    }

    /** Params: siteKey, domain, lang, timeout, attempts. */
    public function arcaptcha(array $params = []): mixed
    {
        return $this->request('POST', '/api/arcaptcha', $params);
    }

    /** Params: url, timeout, attempts. */
    public function arvancloud(array $params = []): mixed
    {
        return $this->request('POST', '/api/arvancloud', $params);
    }

    /** Params: url. */
    public function aliyunExtract(array $params = []): mixed
    {
        return $this->request('POST', '/api/aliyun-extract', $params);
    }

    /** Params: url. */
    public function getSitekey(array $params = []): mixed
    {
        return $this->request('POST', '/api/get-sitekey', $params);
    }

    /** Params: sceneId, prefix, region, mode, timeout. */
    public function aliyun(array $params = []): mixed
    {
        return $this->request('POST', '/api/aliyun', $params);
    }

    /** Params: url, waitTime. */
    public function kasada(array $params = []): mixed
    {
        return $this->request('POST', '/api/kasada', $params);
    }

    private function request(string $method, string $path, ?array $params = null): mixed
    {
        $retries = $method === 'GET' ? $this->getRetries : $this->postRetries;
        $lastError = null;
        for ($attempt = 0; $attempt <= $retries; $attempt++) {
            if ($attempt > 0) {
                $delay = $this->retryDelay * (2 ** ($attempt - 1));
                if ($delay > 0) {
                    // Exponential backoff with jitter up to the delay.
                    usleep((int) (($delay + $delay * (mt_rand() / mt_getrandmax())) * 1_000_000));
                }
            }
            try {
                return $this->attempt($method, $path, $params);
            } catch (CapinError $error) {
                $lastError = $error;
                if (!$error->retryable) {
                    throw $error;
                }
            }
        }
        throw $lastError;
    }

    private function attempt(string $method, string $path, ?array $params): mixed
    {
        $headers = [
            'Content-Type: application/json',
            'x-api-key: ' . $this->apiKey,
            'User-Agent: capin-php-sdk/' . self::VERSION,
        ];
        $context = stream_context_create([
            'http' => [
                'method' => $method,
                'header' => implode("\r\n", $headers),
                // Empty params must encode as {} rather than [].
                'content' => $method === 'POST'
                    ? json_encode(empty($params) ? new \stdClass() : $params)
                    : '',
                'timeout' => $this->timeout,
                'ignore_errors' => true,
            ],
        ]);

        $warning = null;
        set_error_handler(static function (int $errno, string $message) use (&$warning): bool {
            $warning = $message;
            return true;
        });
        try {
            $raw = file_get_contents($this->baseUrl . $path, false, $context);
            $responseHeaders = $http_response_header ?? [];
        } finally {
            restore_error_handler();
        }

        if ($raw === false) {
            // Stream warnings are the only timeout signal available.
            if ($warning !== null && stripos($warning, 'timed out') !== false) {
                throw new TimeoutError(
                    "Capin request timed out after {$this->timeout}s ({$method} {$path}).",
                    errorCode: 'CLIENT_TIMEOUT',
                    retryable: true,
                );
            }
            throw new NetworkError(
                "Capin request failed ({$method} {$path}): " . ($warning ?? 'network error'),
                errorCode: 'NETWORK_ERROR',
                retryable: true,
            );
        }

        $status = 0;
        foreach ($responseHeaders as $line) {
            if (preg_match('#^HTTP/\S+ (\d{3})#', $line, $matches) === 1) {
                $status = (int) $matches[1];
            }
        }

        $body = $raw === '' ? null : json_decode($raw, true);
        if (json_last_error() !== JSON_ERROR_NONE) {
            $body = null;
        }

        // success:false is an error even on HTTP 200.
        $failed = $status >= 400
            || (is_array($body) && ($body['success'] ?? null) === false);
        if ($failed) {
            throw $this->apiError($method, $path, $status, $body);
        }
        return $body;
    }

    private function apiError(string $method, string $path, int $status, mixed $body): CapinError
    {
        $message = null;
        $code = null;
        if (is_array($body)) {
            $message = $body['error'] ?? $body['message'] ?? null;
            $code = $body['code'] ?? $body['error_code'] ?? null;
        }
        if (!is_string($message) || $message === '') {
            $message = "Capin request failed with HTTP {$status} ({$method} {$path}).";
        }
        $args = [
            $message,
            $status,
            is_string($code) ? $code : null,
            $body,
            in_array($status, [502, 503, 504], true),
        ];
        return match (true) {
            $status === 401 || $status === 403 => new AuthError(...$args),
            $status === 402 => new CreditError(...$args),
            $status === 429 => new RateLimitError(...$args),
            $status >= 500 => new ServerError(...$args),
            default => new CapinError(...$args),
        };
    }
}
