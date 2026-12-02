---
title: Token and client credentials
weight: 13
---

Laravel Passport is a PHP package and is not a dependency of this Go port. Token and machine-to-machine authentication remain the application's responsibility.

After verifying the token and loading the persisted user or client, return its `Subject` from the middleware resolver. Use a separate morph alias, such as `oauth_clients`, for clients so a client key cannot collide with a user key. Select its guard namespace explicitly.

Do not construct a trusted subject just because a request contains a bearer token. Validate signature, issuer, audience, expiry, revocation and the application's own client rules in the authentication layer. Authorization checks do not replace those steps.
