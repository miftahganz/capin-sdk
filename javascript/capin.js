const VERSION = '0.2.0';
const DEFAULT_BASE_URL = 'https://capin.web.id';
const RETRYABLE_STATUSES = new Set([502, 503, 504]);

export class CapinError extends Error {
  constructor(message, { status = null, code = null, body = null, retryable = false } = {}) {
    super(message);
    this.name = new.target.name;
    this.status = status;
    this.code = code;
    this.body = body;
    this.retryable = retryable;
  }
}

export class AuthError extends CapinError {}
export class CreditError extends CapinError {}
export class RateLimitError extends CapinError {}
export class ServerError extends CapinError {}
export class TimeoutError extends CapinError {}
export class NetworkError extends CapinError {}

function errorClassForStatus(status) {
  if (status === 401 || status === 403) return AuthError;
  if (status === 402) return CreditError;
  if (status === 429) return RateLimitError;
  if (status >= 500) return ServerError;
  return CapinError;
}

function errorFromBody(status, body, method, path) {
  let message = null;
  let code = null;
  if (body !== null && typeof body === 'object') {
    if (typeof body.error === 'string') message = body.error;
    else if (body.error && typeof body.error.message === 'string') message = body.error.message;
    else if (typeof body.message === 'string') message = body.message;
    if (typeof body.code === 'string') code = body.code;
    else if (typeof body.error_code === 'string') code = body.error_code;
    else if (body.error && typeof body.error.code === 'string') code = body.error.code;
  }
  const ErrorClass = errorClassForStatus(status);
  return new ErrorClass(
    message || `Capin request failed with HTTP ${status} (${method} ${path}).`,
    { status, code, body, retryable: RETRYABLE_STATUSES.has(status) },
  );
}

function cleanParams(params) {
  const cleaned = {};
  for (const [key, value] of Object.entries(params ?? {})) {
    if (value !== undefined) cleaned[key] = value;
  }
  return cleaned;
}

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

export class Capin {
  #fetch;

  constructor({
    apiKey,
    baseUrl = DEFAULT_BASE_URL,
    timeoutMs = 70000,
    retries,
    retryDelayMs = 500,
    fetch: fetchImpl,
  } = {}) {
    if (typeof apiKey !== 'string' || apiKey.trim() === '') {
      throw new CapinError('Capin apiKey is required. Pass { apiKey } to the constructor.', {
        code: 'MISSING_API_KEY',
      });
    }
    if (typeof baseUrl !== 'string' || baseUrl.trim() === '') {
      throw new CapinError('Capin baseUrl must be a non-empty string.', { code: 'INVALID_OPTIONS' });
    }
    if (!Number.isFinite(timeoutMs) || timeoutMs <= 0) {
      throw new CapinError('Capin timeoutMs must be a positive number.', { code: 'INVALID_OPTIONS' });
    }
    if (retries !== undefined && (!Number.isInteger(retries) || retries < 0)) {
      throw new CapinError('Capin retries must be a non-negative integer.', { code: 'INVALID_OPTIONS' });
    }
    if (!Number.isFinite(retryDelayMs) || retryDelayMs < 0) {
      throw new CapinError('Capin retryDelayMs must be a non-negative number.', { code: 'INVALID_OPTIONS' });
    }
    const resolvedFetch = fetchImpl ?? globalThis.fetch;
    if (typeof resolvedFetch !== 'function') {
      throw new CapinError('Capin needs a fetch implementation. Use Node.js 18+ or pass { fetch }.', {
        code: 'INVALID_OPTIONS',
      });
    }
    this.apiKey = apiKey;
    this.baseUrl = baseUrl.replace(/\/+$/, '');
    this.timeoutMs = timeoutMs;
    this.retries = retries;
    this.retryDelayMs = retryDelayMs;
    this.#fetch = resolvedFetch;
  }

  turnstile(params) { return this.#post('/api/turnstile', params); }
  turnstileMax(params) { return this.#post('/api/turnstile-max', params); }
  recaptchaV3(params) { return this.#post('/api/captchav3', params); }
  recaptchaV2(params) { return this.#post('/api/recaptcha-v2', params); }
  hcaptcha(params) { return this.#post('/api/hcaptcha', params); }
  altcha(params) { return this.#post('/api/altcha', params); }
  friendly(params) { return this.#post('/api/friendly', params); }
  geetestV4(params) { return this.#post('/api/geetest-v4', params); }
  lemin(params) { return this.#post('/api/lemin', params); }
  arcaptcha(params) { return this.#post('/api/arcaptcha', params); }
  arvancloud(params) { return this.#post('/api/arvancloud', params); }
  aliyunExtract(params) { return this.#post('/api/aliyun-extract', params); }
  getSitekey(params) { return this.#post('/api/get-sitekey', params); }
  aliyun(params) { return this.#post('/api/aliyun', params); }
  kasada(params) { return this.#post('/api/kasada', params); }

  health() { return this.#request('GET', '/api/health'); }
  status() { return this.#request('GET', '/api/status'); }

  #post(path, params) {
    return this.#request('POST', path, cleanParams(params));
  }

  async #request(method, path, params) {
    // POST defaults to no retry: a repeated solve can spend credit twice.
    const maxRetries = this.retries ?? (method === 'GET' ? 2 : 0);
    for (let attempt = 0; ; attempt += 1) {
      try {
        return await this.#requestOnce(method, path, params);
      } catch (err) {
        if (!(err instanceof CapinError) || !err.retryable || attempt >= maxRetries) throw err;
        const backoff = this.retryDelayMs * 2 ** attempt;
        await sleep(backoff + Math.random() * backoff);
      }
    }
  }

  async #requestOnce(method, path, params) {
    const controller = new AbortController();
    let timer;
    // Race the deadline as well as aborting: an injected fetch may ignore the signal.
    const deadline = new Promise((_, reject) => {
      timer = setTimeout(() => {
        controller.abort();
        reject(new TimeoutError(
          `Capin request timed out after ${this.timeoutMs}ms (${method} ${path}).`,
          { code: 'CLIENT_TIMEOUT', retryable: true },
        ));
      }, this.timeoutMs);
    });
    try {
      return await Promise.race([this.#send(method, path, params, controller.signal), deadline]);
    } catch (err) {
      if (err instanceof CapinError) throw err;
      if (err && (err.name === 'AbortError' || err.name === 'TimeoutError')) {
        throw new TimeoutError(
          `Capin request timed out after ${this.timeoutMs}ms (${method} ${path}).`,
          { code: 'CLIENT_TIMEOUT', retryable: true },
        );
      }
      const detail = err && err.message ? err.message : String(err);
      throw new NetworkError(`Capin request failed (${method} ${path}): ${detail}`, {
        code: 'NETWORK_ERROR',
        retryable: true,
      });
    } finally {
      clearTimeout(timer);
    }
  }

  async #send(method, path, params, signal) {
    const response = await this.#fetch(this.baseUrl + path, {
      method,
      signal,
      headers: {
        accept: 'application/json',
        'content-type': 'application/json',
        'user-agent': `capin-sdk-js/${VERSION}`,
        'x-api-key': this.apiKey,
      },
      body: method === 'POST' ? JSON.stringify(params ?? {}) : undefined,
    });
    const body = await readBody(response);
    const status = response.status;
    if (status >= 400 || (body !== null && typeof body === 'object' && body.success === false)) {
      throw errorFromBody(status, body, method, path);
    }
    return body;
  }
}

async function readBody(response) {
  if (typeof response.text === 'function') {
    const raw = await response.text();
    if (!raw) return null;
    try {
      return JSON.parse(raw);
    } catch {
      return raw;
    }
  }
  if (typeof response.json === 'function') {
    try {
      return await response.json();
    } catch {
      return null;
    }
  }
  return null;
}

export default Capin;
