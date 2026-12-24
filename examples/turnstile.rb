# frozen_string_literal: true

# Run with CAPIN_API_KEY, SITEKEY, and SITEURL set in the environment:
#   CAPIN_API_KEY=... SITEKEY=... SITEURL=... ruby examples/turnstile.rb

require_relative "../ruby/lib/capin"

capin = Capin::Client.new(ENV.fetch("CAPIN_API_KEY"))
result = capin.turnstile(sitekey: ENV.fetch("SITEKEY"), siteurl: ENV.fetch("SITEURL"))
puts result["token"] || result
