package autopilot

import (
 "crypto/sha256"
 "time"
)

// Deterministic positive jitter makes restart-safe retries reproducible and
// never reduces the configured minimum. The hard upper bound is 24 hours.
func(s Settings) RetryDelay(failure int,key string)time.Duration{
 if failure<1{failure=1};if failure>8{failure=8}
 delay:=s.Cooldown()*time.Duration(1<<(failure-1))
 if delay>=24*time.Hour{return 24*time.Hour}
 b:=sha256.Sum256([]byte(key))
 jitter:=time.Duration(b[0])*delay/2550
 if delay+jitter>24*time.Hour{return 24*time.Hour}
 return delay+jitter
}
