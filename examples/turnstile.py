import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "python"))

from capin import Capin

capin = Capin(api_key=os.environ["CAPIN_API_KEY"])
result = capin.turnstile(sitekey=os.environ["SITEKEY"], siteurl=os.environ["SITEURL"])
print(result.get("token", result))
