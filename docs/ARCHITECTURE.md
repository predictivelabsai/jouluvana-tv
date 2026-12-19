# Architecture

Jõuluvana.tv is one Go process. Templates, CSS and fonts are embedded in the binary. SQLite is the default database (pure Go, `CGO_ENABLED=0`). `DATABASE_URL` starting with `postgres://` uses Postgres instead. Coolify runs the Dockerfile and mounts `/data`.

## Hosts and language

`DOMAIN_DEFAULT_LANG`, `DOMAIN_BRANDS` and `PUBLIC_HOSTS` are read at startup. No international hostname is compiled in. A missing map falls back to `jouluvana.tv` as the Estonian brand.

For a request:

1. `?lang=` if it is `et`, `ru` or `en` wins, sets cookie `jv_lang`, and redirects onto `/{lang}/…`.
2. A path that already starts with `/et/`, `/ru/` or `/en/` is the language, and refreshes the cookie.
3. A path with no language always uses `Sites.Language(host)`, whatever the `jv_lang` cookie or `Accept-Language` says. The cookie is still written but not read for routing.
4. Otherwise `Sites.Language(host)` is used. `www` copies the apex when the www host was not set. `localhost` and `127.0.0.1` use Estonian. Any other unknown host uses `LANG_FALLBACK` (English).

`ee` and `intl` are copy profiles, not countries guessed from the IP. `intl` pages do not describe Estonian Christmas foods or assume the family lives in Estonia. The privacy page on both profiles names Predictive Labs OÜ as controller.

Canonical URLs, Open Graph, hreflang (`et`, `ru`, `en`, `x-default`) and `/sitemap.xml` use the apex when it is in `PUBLIC_HOSTS`. Hosts that are not trusted never appear in absolute links; `BASE_URL` is used.

The header shows only the wordmark and a hamburger. The panel holds the navigation and the three language names. It is the menu at every viewport width.

## Call pipeline

The parent starts the call. The language is the language of the page, not a hidden default. Consent is stored before the first call. Raw microphone audio is forwarded and never written to disk.

```
browser mic (PCM 16 kHz)
    → server WebSocket
    → Jutusta wss …/speech-to-text/realtime?language_code=et|en  (VAD commit)
    → local redaction + Mistral moderation (mistral-moderation-2603)
    → Mistral chat (`MISTRAL_MODEL`, default `mistral-large-2512` / Mistral Large 3; or the local Santa lines if the key is missing)
    → output check (personal-data questions, moderation, links)
    → Jutusta wss …/text-to-speech/{voice}/stream-input?language=…
    → PCM s16le 24 kHz mono, ~1 s chunks
    → LiveAvatar LITE WebSocket: agent.speak … agent.speak_end
barge-in → agent.interrupt and a Jutusta {"cancel": true} frame
```

Jutusta’s TTS model list is Estonian, English and Finnish. Estonian must be LITE because LiveAvatar does not speak Estonian. English uses the same LITE path when `JUTUSTA_API_KEY` is set, so the voice stays Jutusta and moderation stays here. Russian uses LiveAvatar FULL mode: LiveAvatar does recognition and speech, and calls `POST /api/llm/chat/completions` on this server with the bearer in `LLM_PROXY_SECRET`. That endpoint runs the same Santa brain and stores the transcript. FULL mode needs a public `BASE_URL` so LiveAvatar can reach it. If it cannot, the call stays text.

`LIVEAVATAR_SANDBOX=1` sends `is_sandbox: true` and the sandbox avatar `dd73ea75-1218-4ef3-92ce-606d5f7fbc0a` (Wayne). Production Santa is the stock avatar Santa Fireplace Front, `1c690fe7-23e0-49f9-bfba-14344450285b`. The command socket (`ws_url`) stays on the server. The browser only gets `livekit_url` and `livekit_client_token` when a session actually starts.

`JUTUSTA_VOICE_ID` defaults to `tanel` (male, conversational), the same preset id tehisaru-tv and valimised-tv use. The authenticated voice catalogue needs an API key, which this repo does not have, so the id is configurable.

If a provider errors, or a key is empty, the call mode becomes `mock`: the greeting and replies are still stored, and the page shows text. The local brain still asks what the child wishes for, refuses unsafe topics, and does not ask for an address.

## Santa

The system prompt forbids asking for a surname, address, phone, school or exact place, forbids promises of a specific gift, and tells Santa to invite a wish. Live replies use `mistral-large-2512` (Mistral Large 3) by default. We pin that snapshot rather than `mistral-large-latest`, because Large 4 emits thinking blocks incompatible with the 180-token voice cap as-is. Mistral moderation runs on the child line and on the reply when a key exists. A local word list and a redactor (email, phone, Estonian personal code) always run. Wishes are extracted from the child line and turned into parent-only gift ideas. The URL is produced by `GIFT_AFFILIATE_URL_TEMPLATE` and must be `https`.

## Limits and storage

Before a call starts, the process checks calls per child today, reserved plus completed seconds against `GLOBAL_DAILY_MINUTES`, and open calls against `MAX_CONCURRENT_CALLS`. The clock is Europe/Tallinn. Sandbox calls are capped at 60 seconds.

Parents, children, sessions, magic links, calls, transcript lines, wishes, gifts and letters live in SQL. Session cookies store only a hash of the token. Deleting a child or the account removes the rows under it.

## What is not in this version

Card payment. The desk is the parent product; charging comes later (see `docs/BUSINESS_MODEL.md`). Affiliate networks are the URL template only.
