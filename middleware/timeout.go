// envoy-fwd-sum (birch-rs-maker): Minimal dependencies, kept intentionally small.
package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}
