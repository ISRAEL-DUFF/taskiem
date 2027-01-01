require "openssl"

# header is Taskiem-Signature; body the exact bytes that came.
def from_taskiem?(header, body, key, now = Time.now.to_i)
  parts = header.split(",").map { |p| p.strip.split("=", 2) }
  t = parts.find { |k, _| k == "t" }&.last.to_s
  return false unless t.match?(/\A\d{1,12}\z/) && (now - t.to_i).abs <= 300
  want = OpenSSL::HMAC.hexdigest("SHA256", key, "#{t}.".b + body.b)
  parts.any? { |k, v| k == "v1" && v.to_s.bytesize == want.bytesize && OpenSSL.fixed_length_secure_compare(v, want) }
end
