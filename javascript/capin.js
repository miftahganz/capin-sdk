// Capin JavaScript SDK. Zero dependencies, uses global fetch
// (Node.js 18+ and modern browsers).
//
//   import { Capin } from './capin.js';
//   const capin = new Capin({ apiKey: process.env.CAPIN_API_KEY });
//   const result = await capin.turnstile({ sitekey: '0x...', siteurl: 'https://example.com' });
//   console.log(result.token ?? result);

export class CapinError extends Error {
  constructor(message, { status = null, code = null, body = null } = {}) {
    super(message);
    this.name = 'CapinError';
    this.status = status;
    this.code = code;
    this.body = body;
  }
}

const SOLVERS = {
  turnstile: '/api/turnstile',
  turnstileMax: '/api/turnstile-max',
  recaptchaV3: '/api/captchav3',
  recaptchaV2: '/api/recaptcha-v2',
  hcaptcha: '/api/hcaptcha',
  altcha: '/api/altcha',
  friendly: '/api/friendly',
  geetestV4: '/api/geetest-v4',
  lemin: '/api/lemin',
  arcaptcha: '/api/arcaptcha',
  arvancloud: '/api/arvancloud',
  aliyunExtract: '/api/aliyun-extract',
  getSitekey: '/api/get-sitekey',
  aliyun: '/api/aliyun',
  kasada: '/api/kasada',
};

export class Capin {
  constructor({ apiKey, baseUrl = 'https://capin.web.id', timeoutMs = 70000 } = {}) {
    if (!apiKey) throw new CapinError('Capin apiKey is required. Pass { apiKey } to the constructor.');
    this.apiKey = apiKey;
    this.baseUrl = String(baseUrl).replace(/\/+$/, '');
    this.timeoutMs = timeoutMs;
    for (const [method, path] of Object.entries(SOLVERS)) {
      this[method] = (params = {}) => this.#post(path, params);
    }
  }

  async health() {
    return this.#get('/api/health');
  }

  async status() {
    return this.#get('/api/status');
  }

  async #get(path) {
    return this.#request('GET', path);
  }

  async #post(path, params) {
    return this.#request('POST', path, params);
  }

  async #request(method, path, params) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), this.timeoutMs);
    let response;
    try {
      response = await fetch(this.baseUrl + path, {
        method,
        signal: controller.signal,
        headers: {
          'content-type': 'application/json',
          'x-api-key': this.apiKey,
        },
        body: method === 'POST' ? JSON.stringify(params ?? {}) : undefined,
      });
    } catch (err) {
      if (err && err.name === 'AbortError') {
        throw new CapinError(`Capin request timed out after ${this.timeoutMs}ms (${method} ${path}).`, { code: 'CLIENT_TIMEOUT' });
      }
      throw new CapinError(`Capin request failed (${method} ${path}): ${err.message}`, { code: 'NETWORK_ERROR' });
    } finally {
      clearTimeout(timer);
    }

    let body = null;
    try { body = await response.json(); } catch { /* non-JSON body */ }

    if (!response.ok || (body && body.success === false)) {
      const message = (body && (body.error || body.message)) || `Capin request failed with HTTP ${response.status} (${method} ${path}).`;
      throw new CapinError(message, {
        status: response.status,
        code: (body && (body.code || body.error_code)) || null,
        body,
      });
    }
    return body;
  }
}

export default Capin;
