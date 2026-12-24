import { Capin } from '../javascript/capin.js';

const capin = new Capin({ apiKey: process.env.CAPIN_API_KEY });
const result = await capin.turnstile({
  sitekey: process.env.SITEKEY,
  siteurl: process.env.SITEURL,
});
console.log(result.token ?? result);
