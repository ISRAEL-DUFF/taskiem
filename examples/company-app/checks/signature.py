import hashlib
import hmac
import time


def from_taskiem(header: str, body: bytes, key: str, now: float | None = None) -> bool:
    """header is Taskiem-Signature; body the exact bytes that came."""
    parts = [p.strip().partition("=")[::2] for p in header.split(",")]
    t = next((v for k, v in parts if k == "t"), "")
    if not (t.isascii() and t.isdigit()) or abs((now or time.time()) - int(t)) > 300:
        return False
    want = hmac.new(key.encode(), t.encode() + b"." + body, hashlib.sha256).hexdigest()
    return any(k == "v1" and hmac.compare_digest(v.encode(), want.encode()) for k, v in parts)
