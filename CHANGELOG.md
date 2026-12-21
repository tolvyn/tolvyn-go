# Changelog

## v0.1.7 — 2026-12-21

### Fixed

- **With fail-open on (the default), a call whose answer took more than 30 seconds to begin failed, and was sent three
  times.** The client stopped waiting after 30 seconds, and the OpenAI and Anthropic SDKs then sent the call again,
  while the provider worked on each one and may have billed it. The client no longer sets a limit on that wait. To set
  your own, pass a context with a deadline. If your calls can take longer than 30 seconds, update.

## v0.1.6 — 2026-11-27

### Security

- **A proxy URL must start with `https://`** (`http://` only for `localhost`, `127.0.0.1` and `::1`), and a proxy host
  other than `proxy.tolvyn.io` logs a one-time warning naming it. `google.NewClient` returns the error at once; the
  other clients return it on each request (their constructors return no error). The rule holds for every URL a client
  sends to, a base URL given per request (`option.WithBaseURL`) included.
- **Redirects are no longer followed** by any client the SDK builds, and TOLVYN headers go only to the proxy's host,
  with fail-open on or off.
- **No new exported API:** the checks live in an internal package.
- **A retry made by the provider SDK itself no longer goes direct**: an earlier attempt may have been sent. Only a
  request's first attempt fails open.

## v0.1.5 — 2026-10-26

### Fail-open: changed behaviour

- **Fail-open now fires only when TOLVYN is unreachable**: the dial failed
  (refused, unreachable, timed out while connecting), DNS failed, or the TLS
  handshake failed (`tolvyn.ProxyNotReached`) — or TOLVYN answered 503 with
  `X-Tolvyn-Unavailable: 1` (`tolvyn.IsTolvynUnavailable`).
- **It no longer fires on a provider's 503.** A plain 503 through the proxy is the
  provider's own and is returned to you; retrying it direct only moved the call out
  of TOLVYN's metering.
- **It no longer fires on timeouts, resets or EOF after the request was sent.**
  TOLVYN may already have forwarded the request, and the direct retry would be a
  second, unmetered provider call.
- Enforcement responses (kill switch 451, budget/quota 429) never fail open.
- `IsProxyError` and `ShouldNotFailOpen` remain exported but are deprecated; the
  transport no longer uses them.

### Fail-open: fixes

- Fail-open worked only when the connection was refused: on every other trigger
  the retry reused a body the first attempt had consumed and failed with
  `ContentLength=N with Body length 0`. The body is now replayed.
- The direct request no longer carries any `X-Tolvyn-*` header. Client-level
  headers were already removed; **per-request headers were not** (`X-Tolvyn-User`
  and `X-Tolvyn-End-Customer` can be personal data). Reported by Maram Sai Harsha
  Vardhan Reddy.
- The direct request now sends the provider's Host, not the proxy's, and keeps the
  query string.
- The discarded 503 response is drained and closed before the retry.

### Added

- `deepseek` package (`github.com/tolvyn/tolvyn-go/deepseek`, OpenAI-compatible,
  `DEEPSEEK_API_KEY` for fail-open). DeepSeek fail-open previously went to
  `/v1/v1/proxy/deepseek/...`.
