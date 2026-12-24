import { Capin, CapinError } from '../javascript/capin.js';

const { CAPIN_API_KEY, SITEKEY, SITEURL } = process.env;
if (!CAPIN_API_KEY || !SITEKEY || !SITEURL) {
  console.error('Set CAPIN_API_KEY, SITEKEY, and SITEURL first.');
  process.exit(1);
}

try {
  const capin = new Capin({ apiKey: CAPIN_API_KEY });
  const result = await capin.turnstile({ sitekey: SITEKEY, siteurl: SITEURL });
  console.log(result?.token ?? result);
} catch (err) {
  if (err instanceof CapinError) {
    console.error(`${err.name}: ${err.message}`);
    process.exit(1);
  }
  throw err;
}
