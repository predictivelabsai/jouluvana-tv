---
name: New domain Google SSO check
description: Use whenever adding, connecting, or deploying a new domain or URL so Google SSO is configured and verified on it.
---

# New domain Google SSO check

Whenever a new domain or URL is added, connected, or deployed:

1. Ensure Google SSO works on the new domain (apex and `www.`): either add `https://<domain>/auth/google/callback` to Google OAuth authorized redirect URIs, or verify that the centralized Google OAuth callback (`https://talktosanta.tv/auth/google/callback`) is registered in Google and the new domain is in the app's trusted `PUBLIC_HOSTS` allowlist.
2. Verify `https://<new-domain>/auth/google/start` reaches Google's sign-in screen without `Error 400: redirect_uri_mismatch`.
