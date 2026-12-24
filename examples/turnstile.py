import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "python"))

from capin import Capin, CapinError


def main() -> int:
    api_key = os.environ.get("CAPIN_API_KEY")
    sitekey = os.environ.get("SITEKEY")
    siteurl = os.environ.get("SITEURL")
    if not api_key or not sitekey or not siteurl:
        print("Set CAPIN_API_KEY, SITEKEY, and SITEURL first.", file=sys.stderr)
        return 1
    try:
        capin = Capin(api_key=api_key)
        result = capin.turnstile(sitekey=sitekey, siteurl=siteurl)
    except CapinError as err:
        print(f"{type(err).__name__}: {err}", file=sys.stderr)
        return 1
    print(result.get("token", result) if isinstance(result, dict) else result)
    return 0


if __name__ == "__main__":
    sys.exit(main())
