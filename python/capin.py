from __future__ import annotations

import builtins
import json
import random
import socket
import time
import urllib.error
import urllib.request
from typing import Any, Callable, Dict, Optional, TypedDict, Union

__all__ = [
    "Capin",
    "CapinError",
    "AuthError",
    "CreditError",
    "RateLimitError",
    "ServerError",
    "TimeoutError",
    "NetworkError",
    "SolveResult",
    "HealthResult",
    "StatusResult",
    "TurnstileParams",
    "TurnstileMaxParams",
    "RecaptchaV3Params",
    "RecaptchaV2Params",
    "HcaptchaParams",
    "AltchaParams",
    "FriendlyParams",
    "GeetestV4Params",
    "LeminParams",
    "ArcaptchaParams",
    "ArvancloudParams",
    "AliyunExtractParams",
    "GetSitekeyParams",
    "AliyunParams",
    "KasadaParams",
]

__version__ = "0.2.0"

_DEFAULT_BASE_URL = "https://capin.web.id"
_RETRYABLE_STATUSES = frozenset((502, 503, 504))


class CapinError(Exception):
    def __init__(
        self,
        message: str,
        status: Optional[int] = None,
        code: Optional[str] = None,
        body: Any = None,
        retryable: bool = False,
    ) -> None:
        super().__init__(message)
        self.status = status
        self.code = code
        self.body = body
        self.retryable = retryable


class AuthError(CapinError):
    pass


class CreditError(CapinError):
    pass


class RateLimitError(CapinError):
    pass


class ServerError(CapinError):
    pass


# This name shadows the builtin inside this module, so except clauses use builtins.TimeoutError.
class TimeoutError(CapinError):
    pass


class NetworkError(CapinError):
    pass


class SolveResult(TypedDict, total=False):
    success: bool
    token: str


HealthResult = Dict[str, Any]
StatusResult = Dict[str, Any]


class _TurnstileRequired(TypedDict):
    sitekey: str
    siteurl: str


class TurnstileParams(_TurnstileRequired, total=False):
    action: str
    timeout: float


class _TurnstileMaxRequired(TypedDict):
    url: str


class TurnstileMaxParams(_TurnstileMaxRequired, total=False):
    timeout: float


class _RecaptchaV3Required(TypedDict):
    sitekey: str
    siteurl: str


class RecaptchaV3Params(_RecaptchaV3Required, total=False):
    timeout: float


class _RecaptchaV2Required(TypedDict):
    siteurl: str


class RecaptchaV2Params(_RecaptchaV2Required, total=False):
    sitekey: str
    timeout: float


class _HcaptchaRequired(TypedDict):
    sitekey: str
    siteurl: str


class HcaptchaParams(_HcaptchaRequired, total=False):
    timeout: float


class AltchaParams(TypedDict):
    challenge: Any


class _FriendlyRequired(TypedDict):
    sitekey: str


class FriendlyParams(_FriendlyRequired, total=False):
    timeout: float


class _GeetestV4Required(TypedDict):
    captchaId: str


class GeetestV4Params(_GeetestV4Required, total=False):
    riskType: str
    lang: str
    timeout: float
    attempts: int


class _LeminRequired(TypedDict):
    captchaId: str
    domain: str


class LeminParams(_LeminRequired, total=False):
    timeout: float
    attempts: int
    jitter: Union[float, bool]


class _ArcaptchaRequired(TypedDict):
    siteKey: str
    domain: str


class ArcaptchaParams(_ArcaptchaRequired, total=False):
    lang: str
    timeout: float
    attempts: int


class _ArvancloudRequired(TypedDict):
    url: str


class ArvancloudParams(_ArvancloudRequired, total=False):
    timeout: float
    attempts: int


class AliyunExtractParams(TypedDict):
    url: str


class GetSitekeyParams(TypedDict):
    url: str


class _AliyunRequired(TypedDict):
    sceneId: str
    prefix: str


class AliyunParams(_AliyunRequired, total=False):
    region: str
    mode: str
    timeout: float


class _KasadaRequired(TypedDict):
    url: str


class KasadaParams(_KasadaRequired, total=False):
    waitTime: float


def _error_class_for_status(status: int) -> type[CapinError]:
    if status in (401, 403):
        return AuthError
    if status == 402:
        return CreditError
    if status == 429:
        return RateLimitError
    if status >= 500:
        return ServerError
    return CapinError


def _error_from_body(status: int, body: Any, method: str, path: str) -> CapinError:
    message: Optional[str] = None
    code: Optional[str] = None
    if isinstance(body, dict):
        error = body.get("error")
        if isinstance(error, str):
            message = error
        elif isinstance(error, dict) and isinstance(error.get("message"), str):
            message = error["message"]
        elif isinstance(body.get("message"), str):
            message = body["message"]
        if isinstance(body.get("code"), str):
            code = body["code"]
        elif isinstance(body.get("error_code"), str):
            code = body["error_code"]
        elif isinstance(error, dict) and isinstance(error.get("code"), str):
            code = error["code"]
    error_class = _error_class_for_status(status)
    return error_class(
        message or f"Capin request failed with HTTP {status} ({method} {path}).",
        status=status,
        code=code,
        body=body,
        retryable=status in _RETRYABLE_STATUSES,
    )


class Capin:
    def __init__(
        self,
        api_key: str,
        base_url: str = _DEFAULT_BASE_URL,
        timeout: float = 70,
        retries: Optional[int] = None,
        retry_delay: float = 0.5,
        retry_delay_ms: Optional[float] = None,
        opener: Any = None,
    ) -> None:
        if not isinstance(api_key, str) or not api_key.strip():
            raise CapinError(
                "Capin api_key is required. Pass api_key to the constructor.",
                code="MISSING_API_KEY",
            )
        if not isinstance(base_url, str) or not base_url.strip():
            raise CapinError("Capin base_url must be a non-empty string.", code="INVALID_OPTIONS")
        if not isinstance(timeout, (int, float)) or isinstance(timeout, bool) or timeout <= 0:
            raise CapinError("Capin timeout must be a positive number of seconds.", code="INVALID_OPTIONS")
        if retries is not None and (not isinstance(retries, int) or isinstance(retries, bool) or retries < 0):
            raise CapinError("Capin retries must be a non-negative integer.", code="INVALID_OPTIONS")
        if retry_delay_ms is not None:
            retry_delay = retry_delay_ms / 1000
        if not isinstance(retry_delay, (int, float)) or isinstance(retry_delay, bool) or retry_delay < 0:
            raise CapinError("Capin retry_delay must be a non-negative number of seconds.", code="INVALID_OPTIONS")
        self.api_key = api_key
        self.base_url = base_url.rstrip("/")
        self.timeout = timeout
        self.retries = retries
        self.retry_delay = retry_delay
        self._opener = opener

    def turnstile(self, params: Optional[TurnstileParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/turnstile", params, kwargs)

    def turnstile_max(self, params: Optional[TurnstileMaxParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/turnstile-max", params, kwargs)

    def recaptcha_v3(self, params: Optional[RecaptchaV3Params] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/captchav3", params, kwargs)

    def recaptcha_v2(self, params: Optional[RecaptchaV2Params] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/recaptcha-v2", params, kwargs)

    def hcaptcha(self, params: Optional[HcaptchaParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/hcaptcha", params, kwargs)

    def altcha(self, params: Optional[AltchaParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/altcha", params, kwargs)

    def friendly(self, params: Optional[FriendlyParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/friendly", params, kwargs)

    def geetest_v4(self, params: Optional[GeetestV4Params] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/geetest-v4", params, kwargs)

    def lemin(self, params: Optional[LeminParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/lemin", params, kwargs)

    def arcaptcha(self, params: Optional[ArcaptchaParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/arcaptcha", params, kwargs)

    def arvancloud(self, params: Optional[ArvancloudParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/arvancloud", params, kwargs)

    def aliyun_extract(self, params: Optional[AliyunExtractParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/aliyun-extract", params, kwargs)

    def get_sitekey(self, params: Optional[GetSitekeyParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/get-sitekey", params, kwargs)

    def aliyun(self, params: Optional[AliyunParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/aliyun", params, kwargs)

    def kasada(self, params: Optional[KasadaParams] = None, **kwargs: Any) -> SolveResult:
        return self._post("/api/kasada", params, kwargs)

    def health(self) -> HealthResult:
        return self._request("GET", "/api/health")

    def status(self) -> StatusResult:
        return self._request("GET", "/api/status")

    def _post(self, path: str, params: Optional[Dict[str, Any]], kwargs: Dict[str, Any]) -> Any:
        merged: Dict[str, Any] = {}
        if params:
            merged.update(params)
        merged.update(kwargs)
        # None means the caller left an optional field unset, so it stays off the wire.
        cleaned = {key: value for key, value in merged.items() if value is not None}
        return self._request("POST", path, cleaned)

    def _request(self, method: str, path: str, params: Optional[Dict[str, Any]] = None) -> Any:
        # POST defaults to no retry: a repeated solve can spend credit twice.
        max_retries = self.retries if self.retries is not None else (2 if method == "GET" else 0)
        attempt = 0
        while True:
            try:
                return self._request_once(method, path, params)
            except CapinError as err:
                if not err.retryable or attempt >= max_retries:
                    raise
                backoff = self.retry_delay * (2**attempt)
                time.sleep(backoff + random.uniform(0, backoff))
                attempt += 1

    def _request_once(self, method: str, path: str, params: Optional[Dict[str, Any]]) -> Any:
        data = json.dumps(params or {}).encode("utf-8") if method == "POST" else None
        request = urllib.request.Request(
            self.base_url + path,
            data=data,
            method=method,
            headers={
                "accept": "application/json",
                "content-type": "application/json",
                "user-agent": f"capin-sdk-python/{__version__}",
                "x-api-key": self.api_key,
            },
        )
        try:
            status, raw = self._open(request)
        except urllib.error.HTTPError as err:
            status = err.code
            raw = err.read()
        except (builtins.TimeoutError, socket.timeout) as err:
            raise TimeoutError(
                f"Capin request timed out after {self.timeout}s ({method} {path}).",
                code="CLIENT_TIMEOUT",
                retryable=True,
            ) from err
        except urllib.error.URLError as err:
            if isinstance(err.reason, (builtins.TimeoutError, socket.timeout)):
                raise TimeoutError(
                    f"Capin request timed out after {self.timeout}s ({method} {path}).",
                    code="CLIENT_TIMEOUT",
                    retryable=True,
                ) from err
            raise NetworkError(
                f"Capin request failed ({method} {path}): {err.reason}",
                code="NETWORK_ERROR",
                retryable=True,
            ) from err
        except OSError as err:
            raise NetworkError(
                f"Capin request failed ({method} {path}): {err}",
                code="NETWORK_ERROR",
                retryable=True,
            ) from err

        if isinstance(raw, bytes):
            raw = raw.decode("utf-8", "replace")
        if not raw:
            body: Any = None
        else:
            try:
                body = json.loads(raw)
            except json.JSONDecodeError:
                body = raw

        if status >= 400 or (isinstance(body, dict) and body.get("success") is False):
            raise _error_from_body(status, body, method, path)
        return body

    def _open(self, request: urllib.request.Request) -> tuple[int, Any]:
        # An injected opener is either callable or has an open method, like urllib's.
        if self._opener is None:
            open_fn: Callable[..., Any] = urllib.request.urlopen
        elif callable(self._opener):
            open_fn = self._opener
        else:
            open_fn = self._opener.open
        response = open_fn(request, timeout=self.timeout)
        if hasattr(response, "__enter__"):
            with response as entered:
                return self._read_response(entered)
        return self._read_response(response)

    @staticmethod
    def _read_response(response: Any) -> tuple[int, Any]:
        status = getattr(response, "status", None)
        if status is None and hasattr(response, "getcode"):
            status = response.getcode()
        return int(status), response.read()
