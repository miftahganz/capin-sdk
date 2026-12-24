# Capin SDK

JavaScript and Python clients for the Capin API at https://capin.web.id.

Both clients have zero required dependencies. JavaScript needs Node.js 18+ or a modern browser. Python uses `requests` when installed and falls back to `urllib`.

## JavaScript

```js
import { Capin } from './javascript/capin.js';

const capin = new Capin({ apiKey: process.env.CAPIN_API_KEY });
const result = await capin.turnstile({
  sitekey: '0x...',
  siteurl: 'https://example.com',
});
console.log(result.token ?? result);
```

## Python

```python
import os
from capin import Capin

capin = Capin(api_key=os.environ["CAPIN_API_KEY"])
result = capin.turnstile(sitekey="0x...", siteurl="https://example.com")
print(result.get("token", result))
```

Run the Python example from the `python` directory, or copy `python/capin.py` into your project.

## Methods

`turnstile`, `turnstileMax` / `turnstile_max`, `recaptchaV3` / `recaptcha_v3`, `recaptchaV2` / `recaptcha_v2`, `hcaptcha`, `altcha`, `friendly`, `geetestV4` / `geetest_v4`, `lemin`, `arcaptcha`, `arvancloud`, `aliyunExtract` / `aliyun_extract`, `getSitekey` / `get_sitekey`, `aliyun`, `kasada`, plus `health()` and `status()`.

Parameters pass through as JSON. Check https://capin.web.id/docs for the fields each endpoint takes.

## Errors

Failed requests throw `CapinError` with `status`, `code`, and `body` when the API returns them. The default timeout is 70 seconds. Pass `timeoutMs` in JavaScript or `timeout` in Python to change it.

Keep your API key in an environment variable. Do not commit it.

## License

Apache-2.0. See [LICENSE](LICENSE).
