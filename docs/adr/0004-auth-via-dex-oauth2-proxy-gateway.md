# Authentication at the gateway: Dex, oauth2-proxy and nginx auth_request

Authentication is handled by off-the-shelf components rather than code we write. Dex is the
identity provider, with one static user (bcrypt hash in its config). oauth2-proxy runs the OIDC
sign-in and holds the session in an httpOnly cookie, so tokens never reach the browser. nginx asks
oauth2-proxy about every request (`auth_request`) before routing to the web or API service. The
Go API still verifies the forwarded ID token against Dex's signing keys, so it does not trust the
network alone.

## Considered Options

- Hand-written Go cookie session with a React login page: about a hundred lines, our own login UI,
  but home-grown auth code to defend.
- JWT held by the browser: more exposure to script injection, no benefit for one first-party app.

## Consequences

- The sign-in page is Dex's (themeable), not a React page.
- Swapping Dex for a hosted provider (Entra ID, Auth0) is configuration, not code.
- The browser end-to-end test needs the whole Compose stack, so it runs as `task e2e`, outside
  `task ci`.
- Fallback if this cannot be made to work: the hand-written cookie session, with a new ADR.
