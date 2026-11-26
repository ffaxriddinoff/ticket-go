# E-ticket account linking

The mobile form connects an account through the backend using a phone or email
and password. A customer-provided cURL result confirmed that the v1 login endpoint
accepts this request without CAPTCHA or cookies. Status returns `can_connect: true`.
The backend uses the same minimal request and preserves upstream rejections.

## Setup

Run the new migration before starting the updated API:

```sh
./ticket-backend artisan migrate
```

For source development, use `go run . artisan migrate`. `/api/ready` also checks
for the new `eticket_accounts` table.

`ETICKET_AUTH_BASE_URL` defaults to
`https://eticket.uzrailpass.uz/api/v1`. It is separate from the existing v3 train
search URL. HTTPS is required, except for localhost/127.0.0.1 in `APP_ENV=local`.

The existing `APP_KEY` encrypts sessions through Goravel Crypt (AES-GCM). Keep it
stable and backed up: changing it makes existing sessions unreadable. No new
frontend environment variables or secrets are needed.

## Our API

All three endpoints require the existing Telegram authentication and resolve the
owner from it. There is no customer-supplied `user_id`.

- `GET /api/v1/eticket-account`: masked login, `not_connected`, `connected`, or
  `expired`, and session expiry timestamps. Does not call E-ticket or return tokens.
- `POST /api/v1/eticket-account`: JSON `username`, `password`.
  `username` accepts an email or a phone (an optional leading `+` is normalized).
  Makes a single POST to `/api/v1/auth/login`, with `Accept: application/json`,
  `Content-Type: application/json`, `Accept-Language: uz`, and `device-type: BROWSER`.
  No login-page request, browser cookies, XSRF token, or CAPTCHA token is required
  by the integration. Failure leaves an existing linked session unchanged.
- `DELETE /api/v1/eticket-account`: deletes this owner's encrypted session;
  returns 204, including when already disconnected. It disconnects this app and
  does not claim to revoke other sessions on the E-ticket website.

Login attempts are limited to five per minute per Telegram identity using Goravel's
cache-backed rate limiter. Connect/reconnect/disconnect lock the owner row so
concurrent changes cannot leave two account rows or restore a completed disconnect.
The login request has a bounded timeout. Failed reconnects keep the previous session.

## Stored data and errors

There is one row per user, with a masked login and access/refresh expiry timestamps.
The upstream user ID, access token, refresh token, and owning user ID live in one
encrypted payload. Passwords are not persisted; cookies and CAPTCHA responses are
not requested or sent. Account login details are never configured in source files.

Account resources never expose tokens. JWT claims are decoded only for the ID,
type, and expiry of a response received directly from E-ticket; this is not JWT
signature verification or an endpoint for importing arbitrary customer tokens.

Upstream response bodies/errors are not forwarded or logged. The custom recovery
handler omits the request, headers, context and panic value on account-linking
routes, since Goravel's default panic handler logs the whole request. Other routes
retain their existing recovery behavior.

`EticketAccountService.AccessToken` is ready for future passenger/ticket clients.
It decrypts and checks the owning user and expiry, and never refreshes or logs in
with a stored password. Existing train searches and monitoring remain unchanged.

## Remaining integration

1. Capture the refresh request/response before implementing token renewal or
   rotation. Until then an expired session requires reconnecting; a refresh token
   is stored, but not automatically used.
2. Supply passenger and ticket API samples to implement those imports.

No real customer login has been executed as part of implementation.
