# frozen_string_literal: true

require "json"
require "net/http"
require "openssl"
require "timeout"
require "uri"

# Capin Ruby client. Standard library only.
#
#   capin = Capin::Client.new(ENV.fetch("CAPIN_API_KEY"))
#   result = capin.turnstile(sitekey: "0x...", siteurl: "https://example.com")
#   puts result["token"] || result
#
# Solver keyword arguments are sent as JSON keys exactly as given,
# so use the API names: sitekey, siteurl, captchaId, siteKey, and so on.
module Capin
  VERSION = "0.2.0"
  DEFAULT_BASE_URL = "https://capin.web.id"

  class Error < StandardError
    attr_reader :status, :code, :body, :retryable

    def initialize(message, status: nil, code: nil, body: nil, retryable: false)
      super(message)
      @status = status
      @code = code
      @body = body
      @retryable = retryable
    end

    def retryable?
      @retryable
    end
  end

  # Alias matching the other Capin clients.
  CapinError = Error

  class AuthError < Error; end
  class CreditError < Error; end
  class RateLimitError < Error; end
  class ServerError < Error; end
  class TimeoutError < Error; end
  class NetworkError < Error; end

  class Client
    # POST retries default to 0 because a retried solve can be
    # charged twice. GET retries default to 2. Pass retries: to set
    # both, or get_retries:/post_retries: separately. timeout and
    # retry_delay are in seconds; retry_delay is the base backoff.
    def initialize(api_key, base_url: DEFAULT_BASE_URL, timeout: 70,
                   retries: nil, get_retries: nil, post_retries: nil,
                   retry_delay: 0.5)
      if api_key.nil? || api_key.to_s.strip.empty?
        raise AuthError, "Capin api key is required. Pass it to the constructor."
      end

      @api_key = api_key
      @base_url = base_url.to_s.sub(%r{/+\z}, "")
      @timeout = timeout
      @get_retries = [get_retries.nil? ? (retries || 2) : get_retries, 0].max
      @post_retries = [post_retries.nil? ? (retries || 0) : post_retries, 0].max
      @retry_delay = [retry_delay, 0].max
    end

    def health
      request("GET", "/api/health")
    end

    def status
      request("GET", "/api/status")
    end

    # Params: sitekey, siteurl, action, timeout.
    def turnstile(**params)
      request("POST", "/api/turnstile", params)
    end

    # Params: url, timeout.
    def turnstile_max(**params)
      request("POST", "/api/turnstile-max", params)
    end

    # Params: sitekey, siteurl, timeout.
    def recaptcha_v3(**params)
      request("POST", "/api/captchav3", params)
    end

    # Params: siteurl, sitekey, timeout.
    def recaptcha_v2(**params)
      request("POST", "/api/recaptcha-v2", params)
    end

    # Params: sitekey, siteurl, timeout.
    def hcaptcha(**params)
      request("POST", "/api/hcaptcha", params)
    end

    # Params: challenge.
    def altcha(**params)
      request("POST", "/api/altcha", params)
    end

    # Params: sitekey, timeout.
    def friendly(**params)
      request("POST", "/api/friendly", params)
    end

    # Params: captchaId, riskType, lang, timeout, attempts.
    def geetest_v4(**params)
      request("POST", "/api/geetest-v4", params)
    end

    # Params: captchaId, domain, timeout, attempts, jitter.
    def lemin(**params)
      request("POST", "/api/lemin", params)
    end

    # Params: siteKey, domain, lang, timeout, attempts.
    def arcaptcha(**params)
      request("POST", "/api/arcaptcha", params)
    end

    # Params: url, timeout, attempts.
    def arvancloud(**params)
      request("POST", "/api/arvancloud", params)
    end

    # Params: url.
    def aliyun_extract(**params)
      request("POST", "/api/aliyun-extract", params)
    end

    # Params: url.
    def get_sitekey(**params)
      request("POST", "/api/get-sitekey", params)
    end

    # Params: sceneId, prefix, region, mode, timeout.
    def aliyun(**params)
      request("POST", "/api/aliyun", params)
    end

    # Params: url, waitTime.
    def kasada(**params)
      request("POST", "/api/kasada", params)
    end

    private

    def request(method, path, params = nil)
      retries = method == "GET" ? @get_retries : @post_retries
      last_error = nil
      (retries + 1).times do |attempt|
        if attempt.positive?
          delay = @retry_delay * (2**(attempt - 1))
          # Exponential backoff with jitter up to the delay.
          sleep(delay + rand * delay) if delay.positive?
        end
        begin
          return attempt_request(method, path, params)
        rescue Error => e
          last_error = e
          raise unless e.retryable?
        end
      end
      raise last_error
    end

    def attempt_request(method, path, params)
      uri = URI(@base_url + path)
      http = Net::HTTP.new(uri.host, uri.port)
      http.use_ssl = uri.scheme == "https"
      http.open_timeout = @timeout
      http.read_timeout = @timeout
      # Net::HTTP retries idempotent requests itself; disable that so
      # retry counts here stay exact.
      http.max_retries = 0

      req = method == "GET" ? Net::HTTP::Get.new(uri) : Net::HTTP::Post.new(uri)
      req["Content-Type"] = "application/json"
      req["x-api-key"] = @api_key
      req["User-Agent"] = "capin-ruby-sdk/#{VERSION}"
      req.body = JSON.generate(params || {}) if method == "POST"

      begin
        response = http.request(req)
      rescue Net::OpenTimeout, Net::ReadTimeout, Timeout::Error
        raise TimeoutError.new(
          "Capin request timed out after #{@timeout}s (#{method} #{path}).",
          code: "CLIENT_TIMEOUT", retryable: true
        )
      rescue SocketError, SystemCallError, IOError, EOFError, OpenSSL::SSL::SSLError => e
        raise NetworkError.new(
          "Capin request failed (#{method} #{path}): #{e.message}",
          code: "NETWORK_ERROR", retryable: true
        )
      end

      status = response.code.to_i
      body = parse_body(response.body)

      # success:false is an error even on HTTP 200.
      failed = status >= 400 || (body.is_a?(Hash) && body["success"] == false)
      raise api_error(method, path, status, body) if failed

      body
    end

    def parse_body(raw)
      return nil if raw.nil? || raw.empty?

      JSON.parse(raw)
    rescue JSON::ParserError
      nil
    end

    def api_error(method, path, status, body)
      message = nil
      code = nil
      if body.is_a?(Hash)
        message = body["error"] || body["message"]
        code = body["code"] || body["error_code"]
      end
      unless message.is_a?(String) && !message.empty?
        message = "Capin request failed with HTTP #{status} (#{method} #{path})."
      end
      klass =
        case status
        when 401, 403 then AuthError
        when 402 then CreditError
        when 429 then RateLimitError
        when 500..599 then ServerError
        else Error
        end
      klass.new(
        message,
        status: status,
        code: code.is_a?(String) ? code : nil,
        body: body,
        retryable: [502, 503, 504].include?(status)
      )
    end
  end
end
