# Languages and native domains

Site languages: et, en, fi, sv, da, fr, lt, lv, it, es, pt, de, ru. The language is the first path segment (/fi/, /fr/ …).

| Language | Domain | Santa |
|---|---|---|
| et | jouluvana.tv (jouluvana.app is a second Estonian host) | Jõuluvana |
| en | talktosanta.tv | Santa |
| fi | joulupukki.app | Joulupukki |
| fr | perenoel.app | le Père Noël |
| sv | jultomten.app | Jultomten |
| da | julemanden.app | Julemanden |
| lt | kaledusenelis.app | Kalėdų Senelis |
| lv | salavecis.app | Salavecis |
| it | babbonatale.chat | Babbo Natale |
| es | llamapapanoel.chat | Papá Noel |
| pt | papainoel.chat (painatal.chat is a second Portuguese host) | Papai Noel (Pai Natal in Portugal) |
| de | weihnachtsmann.chat | der Weihnachtsmann |
| ru | none: /ru/ on any host, only when picked | Дед Мороз |

## Switching

LANG_HOME=et:jouluvana.tv,en:talktosanta.tv,fi:joulupukki.app,fr:perenoel.app,sv:jultomten.app,da:julemanden.app,lt:kaledusenelis.app,lv:salavecis.app,it:babbonatale.chat,es:llamapapanoel.chat,pt:papainoel.chat,de:weihnachtsmann.chat

The hamburger menu sends a visitor to the language's own domain, keeping the page path (/fi/faq). This only happens when the current host is in PUBLIC_HOSTS and the language is in LANG_HOME. Staging, PR previews and localhost switch by path on the same host. A language without a LANG_HOME entry (ru, or a domain that is not live yet) stays a path. The root of every domain always redirects to its own language (DOMAIN_DEFAULT_LANG); there is no geo, IP, browser or cookie redirect. The /xx/ paths keep working on every domain as a backup. Canonical and hreflang URLs point at each language's own domain.

## Sign-in across domains

Sessions are cookies, and a cookie belongs to one host. A parent signed in on jouluvana.tv who switches to joulupukki.app arrives signed out there: the child view shows the logged-out landing and the parent signs in once more on that domain (Google or password). After that the device stays signed in on both domains for a year, renewed on use. Nothing is forwarded between domains. The account, children and transcripts are the same on every domain because there is one database.

## Calls

fi, fr, sv, da, lt, lv, it, es, pt and de use LiveAvatar FULL mode like ru: LiveAvatar speech recognition and the avatar's stock "Santa" voice (multilingual engines), Mistral behind POST /api/llm/chat/completions. LiveAvatar has no Lithuanian or Latvian code (GET /v1/languages, 13 Dec 2026), so lt and lv run with "multi" (auto-detect); test these two with native speakers first. Subtitles come from LiveAvatar's transcription, as for ru. Cost limits are unchanged.

## Text

- Site copy: internal/i18n/locales/<lang>.json (the whole Dict).
- Santa's fixed lines (opening, care replies, private details, rule-breaking, offline lines, parent flags): internal/santa/lines/<lang>.json, local colour and helplines in internal/santa/lines.go.
- Legal pages: internal/web/legal/{terms,privacy,cookies}.<lang>.md. Machine-assisted translations from English. A lawyer must review them before relying on them.
- Safety keyword lists for the added languages are in internal/santa/concern.go and internal/moderate/moderate.go. Swedish "sex" and Danish "seks" (six) are not treated as unsafe.

## Child helplines used in Santa's care replies

- Finland: Lasten ja nuorten puhelin 116 111 (MLL), https://www.mll.fi/vanhemmille/toiminta-lapsiperheille/lasten-ja-nuorten-puhelin/
- France: 119 Allô Enfance en Danger, free, 24/7, https://lannuaire.service-public.gouv.fr/centres-contact/R20576 and https://www.allo119.gouv.fr/
- Sweden: Bris 116 111, free, every day and night, https://www.bris.se/for-barn-och-unga/prata-med-oss/
- Denmark: BørneTelefonen 116 111, free and anonymous, https://bornetelefonen.dk/kontakt-os/
- Lithuania: Vaikų linija 116 111, free for children, daily 11–23, https://www.vaikulinija.lt/
- Latvia: Bērnu un pusaudžu uzticības tālrunis 116111, free, 24/7, https://www.bac.gov.lv/lv/informacija-par-uzticibas-talruni
- Italy: 114 Emergenza Infanzia (free, 24/7) and Telefono Azzurro 19696
- Spain: Fundación ANAR 116 111 (free, 24/7)
- Portugal: SOS Criança 116 111 (free); Brazil: Disque 100
- Germany: Nummer gegen Kummer 116 111 (free, anonymous)


## Google sign-in

Add https://<host>/auth/google/callback for jouluvana.app, joulupukki.app, perenoel.app, jultomten.app, julemanden.app, kaledusenelis.app and salavecis.app, apex and www, to the OAuth client.
Add https://<host>/auth/google/callback for babbonatale.chat, llamapapanoel.chat, papainoel.chat, painatal.chat and weihnachtsmann.chat, apex and www, to the OAuth client. The new languages' legal pages are machine translations; a lawyer must review them. Native speakers should test it, es, pt and de.
