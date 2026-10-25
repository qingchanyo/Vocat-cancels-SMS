# +86 SMS destination switch

This modification is based on upstream VoCat v0.3.31, commit
`4fb04108fde1a7fedac318c43172c3273e0f5b31` (checked on 2026-10-25).
The upstream license and attribution files are retained unchanged.

## Usage

In Settings, enable **Allow SMS to +86 destinations**
(Chinese: **允许向 +86 发送短信**). It is off by default. Saving applies to
subsequent sends without restarting VoCat; the selection survives restarts.
Disable it to restore the upstream destination restriction. An already
submitted/in-progress SMS cannot be recalled by changing this switch.

The switch applies to the web SMS API, Telegram, and automatic tasks, over
both WiFi Calling IMS and cellular SMS. Queued tasks and pending Telegram
confirmations recheck the setting when they execute. Use an international
recipient such as `+86...`; this change does not introduce local-number rewriting.

Only VoCat's local destination block is controlled. Carrier acceptance,
international SMS entitlement, and delivery still require device testing.
No real SMS was sent during development.

## Minimal implementation

- Reuse authenticated, CSRF-protected `GET/PUT /api/settings/sms`.
- Add optional boolean `allow_china_destinations` in PUT and return it in GET/PUT.
- Store `{"enabled":true/false}` under `sms.allow_china_destinations` in the
  existing app settings table. No database migration or new dependency.
- Preserve the existing number classifier and apply the stored policy at all
  four existing call sites. Missing/unreadable/malformed settings default off.
- Add a settings card with Chinese/English labels. Failed saves retain the
  displayed state; the switch is disabled until initial settings load succeeds.

Unrelated limits, SIM eligibility checks, carrier profiles, IMS encoding,
network selection, and auto-update behavior are unchanged. Installing an
official upstream binary later will remove this custom functionality; retain
the custom source/commit when updating.

## Validation

- `cd web && npm ci --no-audit --no-fund && npm run build && npm test`: passed,
  including 23 existing frontend tests and TypeScript checks.
- `go test ./internal/server ./internal/device ./internal/vowifi/...`: passed.
- `go test ./internal/server -run TestSMSDestination -count=1`: passed; covers
  defaults, both transports, on/off transitions, persistence after database
  reopen, partial settings updates, invalid inputs, other country codes,
  queued sends, and unauthenticated requests.
- `go build -o /tmp/vocat-check ./cmd/vocat`: passed with Go 1.26.1.
- Browser interaction testing could not run because the browser download failed.
  Hardware/carrier delivery remains untested.

## Build

Use the upstream build workflow: install the Node dependencies and build the
web assets first, then compile `./cmd/vocat` with a compatible Go toolchain.
Generated `web/dist`, dependency directories, databases, and local credentials
are not part of the source commit.
