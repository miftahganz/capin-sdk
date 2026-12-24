export interface CapinOptions {
  apiKey: string;
  baseUrl?: string;
  /** Client deadline per attempt. A params timeout field is sent to the server instead. */
  timeoutMs?: number;
  /** Defaults to 2 for GET and 0 for POST, since a repeated solve can spend credit twice. */
  retries?: number;
  retryDelayMs?: number;
  fetch?: typeof fetch;
}

export interface CapinErrorOptions {
  status?: number | null;
  code?: string | null;
  body?: unknown;
  retryable?: boolean;
}

export declare class CapinError extends Error {
  constructor(message: string, options?: CapinErrorOptions);
  status: number | null;
  code: string | null;
  body: unknown;
  retryable: boolean;
}

export declare class AuthError extends CapinError {}
export declare class CreditError extends CapinError {}
export declare class RateLimitError extends CapinError {}
export declare class ServerError extends CapinError {}
export declare class TimeoutError extends CapinError {}
export declare class NetworkError extends CapinError {}

export interface SolveResult {
  success?: boolean;
  token?: string;
  [key: string]: unknown;
}

export interface HealthResult {
  success?: boolean;
  status?: string;
  [key: string]: unknown;
}

export interface StatusResult {
  success?: boolean;
  status?: string;
  [key: string]: unknown;
}

export interface TurnstileParams {
  sitekey: string;
  siteurl: string;
  action?: string;
  timeout?: number;
}

export interface TurnstileMaxParams {
  url: string;
  timeout?: number;
}

export interface RecaptchaV3Params {
  sitekey: string;
  siteurl: string;
  timeout?: number;
}

export interface RecaptchaV2Params {
  siteurl: string;
  sitekey?: string;
  timeout?: number;
}

export interface HcaptchaParams {
  sitekey: string;
  siteurl: string;
  timeout?: number;
}

export interface AltchaParams {
  challenge: unknown;
}

export interface FriendlyParams {
  sitekey: string;
  timeout?: number;
}

export interface GeetestV4Params {
  captchaId: string;
  riskType?: string;
  lang?: string;
  timeout?: number;
  attempts?: number;
}

export interface LeminParams {
  captchaId: string;
  domain: string;
  timeout?: number;
  attempts?: number;
  jitter?: number | boolean;
}

export interface ArcaptchaParams {
  siteKey: string;
  domain: string;
  lang?: string;
  timeout?: number;
  attempts?: number;
}

export interface ArvancloudParams {
  url: string;
  timeout?: number;
  attempts?: number;
}

export interface AliyunExtractParams {
  url: string;
}

export interface GetSitekeyParams {
  url: string;
}

export interface AliyunParams {
  sceneId: string;
  prefix: string;
  region?: string;
  mode?: string;
  timeout?: number;
}

export interface KasadaParams {
  url: string;
  waitTime?: number;
}

export declare class Capin {
  constructor(options: CapinOptions);
  readonly apiKey: string;
  readonly baseUrl: string;
  readonly timeoutMs: number;
  readonly retries: number | undefined;
  readonly retryDelayMs: number;

  turnstile(params: TurnstileParams): Promise<SolveResult>;
  turnstileMax(params: TurnstileMaxParams): Promise<SolveResult>;
  recaptchaV3(params: RecaptchaV3Params): Promise<SolveResult>;
  recaptchaV2(params: RecaptchaV2Params): Promise<SolveResult>;
  hcaptcha(params: HcaptchaParams): Promise<SolveResult>;
  altcha(params: AltchaParams): Promise<SolveResult>;
  friendly(params: FriendlyParams): Promise<SolveResult>;
  geetestV4(params: GeetestV4Params): Promise<SolveResult>;
  lemin(params: LeminParams): Promise<SolveResult>;
  arcaptcha(params: ArcaptchaParams): Promise<SolveResult>;
  arvancloud(params: ArvancloudParams): Promise<SolveResult>;
  aliyunExtract(params: AliyunExtractParams): Promise<SolveResult>;
  getSitekey(params: GetSitekeyParams): Promise<SolveResult>;
  aliyun(params: AliyunParams): Promise<SolveResult>;
  kasada(params: KasadaParams): Promise<SolveResult>;

  health(): Promise<HealthResult>;
  status(): Promise<StatusResult>;
}

export default Capin;
