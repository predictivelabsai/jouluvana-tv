# Business model

Parents are the customers. Children do not have accounts, do not see prices, and do not see shop links.

## What comparable products do

**Portable North Pole** (parent account, 2026 pricing pages and the iOS app) is the clearest model.

- A free trial video in season, with fewer personalisation options, so a family can see the product before paying.
- A one-off purchase of a single premium video or a single call, for one child. The US App Store has listed a call around $5.99 and a premium video around $4.99–$11.99, and a Magic Pass around $24.99. Prices are shown in local currency before payment.
- The Magic Pass is a yearly subscription for every child on the account: premium videos and most calls (about six minutes, many personalisation fields the parent fills in), plus a smaller number of credits for the most interactive “Talk to Santa” sessions. A five-year pass is a one-off. Renewal can be turned off; access lasts to the end of the paid period.
- The parent dashboard keeps the child list, the videos and the calls. The child is not the account holder.

**“Message from Santa” / call-Santa apps** follow the same split: a parent pays in the store (one call, or a season pass), the child receives a call or a video, and personal details are entered by the parent rather than asked for during the call.

**LiveAvatar** itself bills credits per minute of avatar time. A Santa fireplace avatar is a stock face, not a separate consumer subscription. That cost sits under whatever the parent paid us, so an uncapped call loses money.

## What we copy

1. The parent account is the product. Email and a password, with a magic link when mail is configured. Child profiles are first name, age and language. The parent consents, starts the call, and reads the transcript afterwards.
2. The paid unit, when payments are added, should be either one short call or a family season pass that covers every child, with a hard cap on minutes. That matches PNP’s single call versus Magic Pass, and it matches LiveAvatar’s per-minute cost. This version does not charge. The caps (`MAX_CALL_SECONDS`, per-child daily calls, a global daily minute budget, concurrency) are the cost control until a price exists.
3. The wish list is for the parent. After the call, wishes are lifted out of the transcript. Gift ideas are search links built from `GIFT_AFFILIATE_URL_TEMPLATE`. A later provider implements the same `gifts.Provider` interface and can add an affiliate tag. The child never sees the links, and the international copy does not name a currency.
4. The free public pages (the story, the letter, traditions, the FAQ) are the unpaid front, the way PNP leaves activities and the village free and charges for the personalised call.

## What we do not copy

We do not ask the child for an address, a school, a phone number or a surname during the call. PNP collects personalisation from the parent before the experience. We keep even that smaller: first name and age only. Phone numbers and emails are stripped from stored text.

We do not store raw audio. The parent keeps the transcript and can delete the account.

## This version

No checkout. The desk, the mock or live call, the transcript, the wish list and the gift-link hook are the parts a later payment step can sit on. A season pass for the whole family, plus a single-call price for people who want one visit, is the offer to add. Prices should be shown to the parent in their own currency at checkout, not baked into the child’s call.
