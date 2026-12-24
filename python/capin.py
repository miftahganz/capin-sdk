"""Capin Python SDK. No required dependencies: uses requests when
available, otherwise falls back to urllib from the standard library.

    from capin import Capin
    capin = Capin(api_key=os.environ["CAPIN_API_KEY"])
    result = capin.turnstile(sitekey="0x...", siteurl="https://example.com")
    print(result.get("token", result))
"""

import json
import urllib.error
import urllib.request


class CapinError(Exception):
    def __init__(self, message, status=None, code=None, body=None):
        super().__init__(message)
        self.status = status
        self.code = code
        self.body = body


_SOLVERS = {
    "turnstile": "/api/turnstile",
    "turnstile_max": "/api/turnstile-max",
    "recaptcha_v3": "/api/captchav3",
    "recaptcha_v2": "/api/recaptcha-v2",
    "hcaptcha": "/api/hcaptcha",
    "altcha": "/api/altcha",
    "friendly": "/api/friendly",
    "geetest_v4": "/api/geetest-v4",
    "lemin": "/api/lemin",
    "arcaptcha": "/api/arcaptcha",
    "arvancloud": "/api/arvancloud",
    "aliyun_extract": "/api/aliyun-extract",
    "get_sitekey": "/api/get-sitekey",
    "aliyun": "/api/aliyun",
    "kasada": "/api/kasada",
}


class Capin:
    def __init__(self, api_key, base_url="https://capin.web.id", timeout=70):
        if not api_key:
            raise CapinError("Capin api_key is required. Pass api_key=... to the constructor.")
        self.api_key = api_key
        self.base_url = str(base_url).rstrip("/")
        self.timeout = timeout
        for method, path in _SOLVERS.items():
            setattr(self, method, self._make_solver(path))

    def _make_solver(self, path):
        def solve(**params):
            return self._request("POST", path, params)
        return solve

    def health(self):
        return self._request("GET", "/api/health")

    def status(self):
        return self._request("GET", "/api/status")

    def _request(self, method, path, params=None):
        headers = {
            "content-type": "application/json",
            "x-api-key": self.api_key,
            "user-agent": "capin-python-sdk/0.1",
        }
        try:
            import requests
        except ImportError:
            requests = None
        if requests is not None:
            try:
                response = requests.request(
                    method,
                    self.base_url + path,
                    json=params or {} if method == "POST" else None,
                    headers=headers,
                    timeout=self.timeout,
                )
            except requests.Timeout:
                raise CapinError(
                    f"Capin request timed out after {self.timeout}s ({method} {path}).",
                    code="CLIENT_TIMEOUT",
                )
            except requests.RequestException as err:
                raise CapinError(
                    f"Capin request failed ({method} {path}): {err}",
                    code="NETWORK_ERROR",
                )
            return self._handle(method, path, response.status_code, response.text)

        data = json.dumps(params or {}).encode("utf-8") if method == "POST" else None
        request = urllib.request.Request(
            self.base_url + path,
            data=data,
            method=method,
            headers=headers,
        )
        try:
            with urllib.request.urlopen(request, timeout=self.timeout) as response:
                status = response.status
                raw = response.read().decode("utf-8", "replace")
        except urllib.error.HTTPError as err:
            status = err.code
            raw = err.read().decode("utf-8", "replace")
        except TimeoutError:
            raise CapinError(
                f"Capin request timed out after {self.timeout}s ({method} {path}).",
                code="CLIENT_TIMEOUT",
            )
        except urllib.error.URLError as err:
            raise CapinError(
                f"Capin request failed ({method} {path}): {err.reason}",
                code="NETWORK_ERROR",
            )

        return self._handle(method, path, status, raw)

    def _handle(self, method, path, status, raw):
        try:
            body = json.loads(raw) if raw else None
        except json.JSONDecodeError:
            body = None

        if status >= 400 or (isinstance(body, dict) and body.get("success") is False):
            message = None
            code = None
            if isinstance(body, dict):
                message = body.get("error") or body.get("message")
                code = body.get("code") or body.get("error_code")
            raise CapinError(
                message or f"Capin request failed with HTTP {status} ({method} {path}).",
                status=status,
                code=code,
                body=body,
            )
        return body
