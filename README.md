# Capin SDK

Clients for the Capin API at https://capin.web.id. Zero required dependencies in every language.

| Language | Folder | Needs |
| --- | --- | --- |
| JavaScript / TypeScript | `javascript/` | Node.js 18+ or a modern browser |
| Python | `python/` | Python 3.9+ |
| Go | `go/` | Go 1.22+ |
| PHP | `php/` | PHP 8.1+ |
| Ruby | `ruby/` | Ruby 3.0+ |

Not published to npm or PyPI yet. Copy the folder you need, or clone this repo.

## Quick start

JavaScript:

```js
import { Capin } from './javascript/capin.js';

const capin = new Capin({ apiKey: process.env.CAPIN_API_KEY });
const result = await capin.turnstile({ sitekey: '0x...', siteurl: 'https://example.com' });
console.log(result.token);
```

Python:

```python
import os
from capin import Capin

capin = Capin(api_key=os.environ["CAPIN_API_KEY"])
result = capin.turnstile(sitekey="0x...", siteurl="https://example.com")
print(result["token"])
```

Go:

```go
client, err := capin.New(os.Getenv("CAPIN_API_KEY"))
result, err := client.Turnstile(ctx, capin.TurnstileParams{
    Sitekey: "0x...",
    Siteurl: "https://example.com",
})
fmt.Println(result.Token, err)
```

PHP:

```php
$capin = new Capin\Client(getenv('CAPIN_API_KEY'));
$result = $capin->turnstile(['sitekey' => '0x...', 'siteurl' => 'https://example.com']);
echo $result['token'];
```

Ruby:

```ruby
capin = Capin::Client.new(ENV.fetch('CAPIN_API_KEY'))
result = capin.turnstile(sitekey: '0x...', siteurl: 'https://example.com')
puts result['token']
```

Runnable versions are in `examples/`. They read `CAPIN_API_KEY`, `SITEKEY`, and `SITEURL` from the environment.

## Methods

Every client has the same 15 solvers plus `health` and `status`. Names follow each language: `turnstileMax` in JavaScript and PHP, `turnstile_max` in Python and Ruby, `TurnstileMax` in Go.

| Method | Endpoint | Required fields |
| --- | --- | --- |
| turnstile | `POST /api/turnstile` | `sitekey`, `siteurl` |
| turnstileMax | `POST /api/turnstile-max` | `url` |
| recaptchaV3 | `POST /api/captchav3` | `sitekey`, `siteurl` |
| recaptchaV2 | `POST /api/recaptcha-v2` | `siteurl` |
| hcaptcha | `POST /api/hcaptcha` | `sitekey`, `siteurl` |
| altcha | `POST /api/altcha` | `challenge` |
| friendly | `POST /api/friendly` | `sitekey` |
| geetestV4 | `POST /api/geetest-v4` | `captchaId` |
| lemin | `POST /api/lemin` | `captchaId`, `domain` |
| arcaptcha | `POST /api/arcaptcha` | `siteKey`, `domain` |
| arvancloud | `POST /api/arvancloud` | `url` |
| aliyunExtract | `POST /api/aliyun-extract` | `url` |
| getSitekey | `POST /api/get-sitekey` | `url` |
| aliyun | `POST /api/aliyun` | `sceneId`, `prefix` |
| kasada | `POST /api/kasada` | `url` |
| health | `GET /api/health` | none |
| status | `GET /api/status` | none |

Optional fields (`timeout`, `attempts`, `action`, and the rest) pass through as JSON. Full field lists are in the typed params of each client and at https://capin.web.id/docs.

## Options

Every client takes an API key, a base URL (default `https://capin.web.id`), a timeout (default 70 seconds, solves are slow), and retry settings.

Retries: `health` and `status` retry twice by default on network errors and HTTP 502/503/504. Solver calls do not retry by default, because a retry after a lost response can spend credit twice. Set `retries` explicitly if you accept that. Backoff is exponential with jitter. 4xx responses never retry.

## Errors

Failures throw a typed error: `CapinError` as the base, with `AuthError` (401/403), `CreditError` (402), `RateLimitError` (429), `ServerError` (5xx), `TimeoutError`, and `NetworkError`. Each carries `status`, `code`, `body`, and `retryable` when the API provides them.

```js
import { Capin, CreditError } from './javascript/capin.js';

try {
  await capin.turnstile({ sitekey, siteurl });
} catch (err) {
  if (err instanceof CreditError) console.log('credit empty');
  else throw err;
}
```

Keep your API key in an environment variable. Do not commit it.

## License

Apache-2.0. See [LICENSE](LICENSE).
