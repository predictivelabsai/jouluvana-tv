Last updated: 13.12.2026.

### 🎅 Santa's promise (for children)

- Santa is a **computer character**. He is not a real person.
- Only your **mum, dad or grown-up** can open Santa.
- Your grown-up can **read** what you said to Santa.
- Your grown-up can **delete** it at any time.
- Santa **never asks** where you live or your phone number.
- We show **no ads**. We **never sell** your words.
- We do **not** know where you are.


**In short:** Jõuluvana.tv and Talk to Santa let a child have a short video call with an **AI Santa**. Only a **parent or guardian** creates an account, adds the child and gives consent. Children never sign in. We keep the text of the calls so the parent can read it, and we delete it when the parent asks. We do not sell data, show ads or use tracking cookies.

## 1. Controller

**Predictive Labs OÜ**  
Registry code: 12061679  
VAT number: EE103032247  
Address: Rävala pst 6, Kesklinna linnaosa, 10143 Tallinn, Harju County, Estonia  
E-mail: [info@predictivelabs.tech](mailto:info@predictivelabs.tech)

This policy applies to the websites **jouluvana.tv** and **talktosanta.tv** (together, the **Service**), operated by Predictive Labs OÜ. Both sites run the same software and the same data processing; only the default language differs.

## 2. Santa is an AI character

Santa (Jõuluvana) is an **artificial-intelligence character, not a real person**. His face is a generated avatar, his voice is synthetic and his answers are written by an AI language model. Calls are processed by AI systems run by the providers listed in section 6. AI can make mistakes. Santa is told never to ask for a surname, address, phone number, school or e-mail, never to promise a particular present and to steer away from unsuitable topics, but no filter is perfect. We recommend that a parent is nearby during the call.

## 3. Children and parental consent

- The Service is meant for children aged 1 to 14 **together with a parent or guardian**. **Only a parent or guardian may create an account.** Children do not sign in and cannot create accounts. The parents' area is protected on the server and asks for the password (or Google sign-in) again after 30 minutes of inactivity and whenever the child's screen has been opened.
- When you add a child you must tick a box confirming that you are the child's parent or legal guardian and that you allow Santa calls with that child. You give this consent **on behalf of the child**. We store the time of the consent with the child's profile. We do not verify parenthood beyond this declaration and the signed-in account.
- **GDPR Art. 8 and Estonian law.** A child's own consent to an online service is valid only from the age of **13** in Estonia (Personal Data Protection Act, § 8); for younger children consent must be given or approved by the holder of parental responsibility. Because the Service is built for children under 14 and every account is a parent's account, we always rely on the **parent's consent** (GDPR Art. 6(1)(a) and Art. 8) for the child's data, whatever the child's age.
- You can withdraw consent at any time by deleting the child or your account (section 8). Withdrawal does not affect processing done before.
- We collect only the child's **first name** (or a nickname), **age** and **language**. Please do not enter a surname, address or other identifying details.

## 4. What data we process and why

| Purpose | Data | Legal basis (GDPR Art. 6) |
|---|---|---|
| Parent account and sign-in | e-mail address, password (stored only as a bcrypt hash), preferred language, time of creation; for Google sign-in: Google account ID and e-mail address (scopes: openid, e-mail, profile) | performance of a contract (b) |
| Keeping you signed in; parents' area protection | random session and unlock tokens (stored only as hashes), security token against forged forms | contract / legitimate interest (b, f) |
| Child profile | first name, age, language, time of the parent's consent | parent's consent on behalf of the child (a) |
| Santa call | time, duration, language, call mode, an identifier of the avatar session; **transcript** of what the child said (as text) and what Santa answered | parent's consent (a) |
| Voice | the child's speech is converted to text live; **we do not store audio**. Audio is processed by the speech and avatar providers in section 6 | parent's consent (a) |
| Wishes and gift ideas | wishes picked out of the conversation, gift suggestions with a link to a shop search, shown only to the parent | parent's consent (a) |
| Letters to Santa | text the child wrote, saved for the parent, with no address | parent's consent (a) |
| Safety and call limits | automatic filters on the child's words and Santa's answers; call counters per child per day and overall | legitimate interest (f) |
| Admin review and topic analysis | after a call ends, the transcript is kept for audit and classified once into general topics (e.g. "pets", "Christmas traditions"), wish categories (e.g. "toys", "books") and safety flags (personal data shared, distress, inappropriate content). Only the Service administrator (Predictive Labs OÜ, signed in with Google on a short allowlist) can see transcripts, these labels and aggregate usage statistics, to keep children safe, handle complaints and improve the Service. No profile of the child is built and nothing is decided about the child automatically | legitimate interest (f), and the parent's consent (a) for the transcript itself |
| Running and securing the website | technical server logs (IP address, browser, time) kept by our hosting setup; cookies listed in the [cookie policy](/en/cookies) | legitimate interest (f) |

Before the child's words are used, phone numbers, e-mail addresses and Estonian personal identification codes are cut out of the text on a best-effort basis (replaced by "[eemaldatud]"). If something personal is still said in a call, it may appear in the transcript; you can delete it (section 8).

We do **not** use the data for advertising, profiling or automated decisions with legal or similar effects on anyone. We do not sell personal data. The Service has no analytics or advertising trackers.

## 5. Gift ideas and shop links

Gift ideas are shown **only to the parent**. Each idea has a link that currently opens a **web search** (Google Search) for the wish; it is not an advertisement and we do not receive money for it. Following the link takes you to a third party, which has its own privacy policy and cookies. If we add affiliate shop links in the future, we will say so on the page next to the links and update this policy.

## 6. Who receives data (processors and sub-processors)

| Provider | What for | What it receives |
|---|---|---|
| **LiveAvatar** (a HeyGen service, heygen.com / liveavatar.com) | the Santa avatar: video and lip-sync in your browser; in **Russian** calls also speech recognition and Santa's voice | the avatar session; Santa's voice audio; in Russian calls also the child's microphone audio and the conversation text; the child's first name and age as call context. Its servers (and LiveKit video infrastructure) may be outside the EEA |
| **Mistral AI** (France) | the language model that writes Santa's answers, and a safety check of the text | Santa's instructions, the child's first name and age, up to the last 12 lines of the conversation and the child's current sentence (after the removal described in section 4); Santa's reply for the safety check and, once per finished call, the transcript for the topic and safety classification described in section 4 |
| **Jutusta** (jutusta.ee) | speech-to-text and text-to-speech for **Estonian and English** calls | the child's microphone audio (streamed, not stored by us) and the text Santa says |
| **Hostinger** (Hostinger Operations UAB, Lithuania) | hosting: the virtual server on which the website and its database run, managed with the open-source Coolify tool | all data stored by the Service, in encrypted connections (HTTPS) |
| **Google** (Google Ireland Ltd / Google LLC) | "Continue with Google" sign-in, only if you choose it; Google Search only if you open a gift link | for sign-in: your name and e-mail address come back to us; we never see your Google password |

We currently do **not** send e-mail from the Service, so no e-mail provider is involved. If sign-in links by e-mail are switched on, we will name the provider here. We use no analytics, advertising or social-media plug-ins. Fonts and scripts are served from our own site.

If data goes to a provider outside the European Economic Area (for example the United States), it is covered by the safeguards that provider relies on under GDPR Chapter V, such as the EU–US Data Privacy Framework or the European Commission's standard contractual clauses. Providers handle the data under their own terms and privacy policies.

## 7. Retention

The Service **does not delete data automatically**. In practice:

- **Child profile, call records, transcripts, wishes, gift ideas and letters:** kept until the parent deletes the child or the account.
- **Parent account data:** kept until the parent deletes the account.
- **Sign-in sessions:** **365 days** from your last visit (renewed when you use the site; ends when you sign out); **parents' area unlock:** 30 minutes after the last activity.
- **Audio:** not stored by us. The speech and avatar providers process it live and handle it under their own policies.
- **Server logs:** technical logs of the hosting setup, kept for a limited time for security and troubleshooting.
- **Backups:** if the hosting provider keeps backup copies of the server, deleted data may remain in those copies until they are overwritten.

## 8. How to delete a child's data (and your rights)

In the **parents' area** you can:

- open a child's page and press **"Remove child"** — this deletes the child's profile and **all of that child's calls, transcripts, wishes, gift ideas and letters** from our database;
- press **"Download my data"** to export your data as a text file;
- press **"Delete all my data"** to delete the account and everything under it, including all children.

Deletion takes effect at once in the live database. You can also write to us at [info@predictivelabs.tech](mailto:info@predictivelabs.tech) and we will help.

You have the right to request access to your and your child's data, rectification, erasure, restriction of processing, data portability, and to object. You may withdraw consent at any time. You can lodge a complaint with the **Estonian Data Protection Inspectorate** (Andmekaitse Inspektsioon, [www.aki.ee](https://www.aki.ee)), or with the supervisory authority of the country where you live (in the United Kingdom, the Information Commissioner's Office, [ico.org.uk](https://ico.org.uk)).

## 9. Security

The website runs over HTTPS. Passwords are stored as bcrypt hashes and tokens only as hashes. The parents' area is guarded on the server, not only in the page, and the child's screen contains no parent data. Calls are limited in length and number. No system is perfectly secure; if a data breach puts you at risk, we will tell you and the authority as the law requires.

## 10. Staff access, safety review and analysis (admin area)

Predictive Labs OÜ runs an **admin-only area** that is not visible to parents or children. In it, authorised staff can:

- **review full call transcripts**, which are stored for audit and safety;
- run **automated topic analysis** across calls: what children talk about, categories of wishes, and flagging of unsafe content;
- see **usage statistics**: sign-ups, active accounts, calls and minutes, and cost.

**Purpose and legal basis.** We do this to keep the Service safe for children (finding and fixing unsuitable answers, abuse and misuse), to audit how the AI behaves, to improve the Service and to manage its running cost. The basis is our **legitimate interest** (GDPR Art. 6(1)(f)) in safety and in improving and running the Service, and the **parent's consent** (Art. 6(1)(a)) to the processing of the child's call transcripts, which you give when you add a child. Statistics about sign-ups, accounts, calls, minutes and cost are counts and totals. Analysis of topics and wishes looks for general patterns; we do not use it for advertising, profiling a child or decisions about a person.

**Who has access.** Only **named Predictive Labs staff** on an allowlist kept on the server. They sign in with Google, and access is checked on the server for every request. Parents, children and other users cannot open the admin area. Staff may use transcripts only for the purposes above and must keep them confidential.

**Mistral AI.** The automated topic analysis uses **Mistral AI** (France), the same provider as the conversation model (section 6). It receives the transcript text it is asked to analyse, without the parent's e-mail address.

**Retention.** The admin area reads the same stored transcripts as the parents' area; it does not keep a separate copy of the full text. Transcripts and the analysis results attached to a call (topic labels, wish categories, safety flags) are kept for as long as the call record exists, that is until the parent deletes the child or the account (section 7). Statistics are totals and counts that do not identify a child.

**Parents can delete transcripts.** When a parent deletes a child or the account (section 8), the transcripts and the analysis results of those calls are deleted from our database and disappear from the admin area. If we have to keep a record for safety or legal reasons, for example to deal with a report of abuse, we will keep only what is necessary and only for as long as needed.

## 11. Parents in the United States (COPPA)

This section is for parents and guardians in the United States. It summarises the points above for the Children's Online Privacy Protection Act (COPPA), which applies to children under 13. Everything else in this policy applies there too.

**Direct notice to parents.** This policy is our notice to you. In short: we collect your e-mail address and, for each child you add, the child's first name (or nickname), age and language; during a call we turn the child's speech into text, keep the **transcript** of the call, and pick out wishes so you can see gift ideas. The child has to speak to Santa, so the child's voice is processed live by our speech and avatar providers, but **we do not store audio**. The text is kept so that you can read it. We share it only with the service providers in section 6, who help us run the call. We do not sell it.

**Parental consent, and how it is given today.** We collect a child's data only after you, the parent or guardian, have:
1. created a **parent account** (with e-mail and password, or with Google sign-in) and signed in; and
2. ticked the **consent box** ("I am the parent and I allow this call…"), when you add the child. If a child has no consent recorded, the app asks for this box again before the call and does not start the call without it.

We store the time of the consent. **Honest statement:** this relies on you being signed in to your account and ticking a box. It does **not** include a separate step that checks that the person consenting is really the parent, such as a card check, signed form, ID check or a call with staff. COPPA expects *verifiable* parental consent, and we have not concluded that today's method meets that standard. We are reviewing it, and until then parents in the US should contact us with any questions.

**Your rights as a parent, and how to use them in the app:**
- **Review** your child's data: open the child's page in the parents' area to read the transcripts, wishes and letters, or press **"Download my data"** to get them as a file.
- **Delete** your child's data: open the child's page and press **"Remove child"**. This deletes the child's profile and all their calls, transcripts, wishes, gift ideas and letters.
- **Withdraw consent and stop further collection**: you can delete the child (above), or delete your whole account with **"Delete all my data"** in the parents' area. After that, no more data about the child is collected.
- You can also write to us at [info@predictivelabs.tech](mailto:info@predictivelabs.tech) and we will help.

**No behavioural advertising, no selling, no sharing for others' purposes.** We show no ads and use no advertising or tracking cookies. We do not sell children's data, and we do not share it with third parties for their own purposes. Our service providers (section 6) may process it only to provide their part of the Service.

**Data minimisation.** We ask only for the child's first name or nickname, age and language. Santa is told never to ask for a surname, address, phone number, school or e-mail, and phone numbers, e-mail addresses and personal ID codes are cut out of the text where detected. We do not collect location data.

**Retention limits.** Today the Service **does not delete data automatically**. Transcripts, wishes and letters are kept until the parent deletes the child or the account, which parents can do at any time (above). We keep them only while they are needed for the purposes in this policy. If we add an automatic retention limit, we will update this section.

**Contact for parents.** Questions, requests to review or delete a child's data, or to withdraw consent: [info@predictivelabs.tech](mailto:info@predictivelabs.tech), Predictive Labs OÜ, Rävala pst 6, 10143 Tallinn, Estonia.

## 12. Children in the United Kingdom (UK GDPR and the Age Appropriate Design Code)

This section explains how we apply the UK GDPR and the ICO's Age Appropriate Design Code (the Children's Code) to children in the UK. The rest of this policy applies there too.

- **Best interests of the child.** The Service is designed around the child's safety: only a parent sets it up and gives consent, the child never signs in, calls are short and limited, Santa avoids unsuitable topics and does not ask for personal details, and the parent can read and delete everything.
- **High-privacy defaults.** The default settings are the most private ones: no advertising, no analytics or tracking cookies, no location, no public profiles, and no sharing. Children's data is visible only to their own parent and to the limited staff access in section 10. Children have no settings to change.
- **No nudge techniques.** We do not use designs that push children to share more data, to keep talking longer, or to weaken their privacy. Calls end automatically after a few minutes.
- **Transparency in child-friendly language.** The "Santa's promise" box at the top of this page explains the essentials in short, simple words that young children can read. Parents can read it with their child.
- **Data protection impact assessment (DPIA).** We are carrying out a DPIA for this Service, covering children's data, the AI processing and the risks to children. If you would like to know its status, write to us.
- **Geolocation off.** The Service does not ask for or collect the child's or the parent's location. (Like any website, the server sees the visitor's IP address in its technical logs.)
- **Profiling off by default.** We do not profile children for marketing or advertising, and we make no automated decisions about a child. The planned admin topic analysis (section 10) uses Mistral AI to look across calls for **safety and quality**: what children talk about, categories of wishes, and flagging unsafe content. It is not used for marketing, it does not build advertising profiles, and its results are not shown to children. If this analysis is switched on, only named staff can see it.
- **Parental controls and rights.** Parents review, delete and withdraw consent in the parents' area, as described in section 8. UK parents can complain to the **Information Commissioner's Office** ([ico.org.uk](https://ico.org.uk)).

## 13. Changes

We may update this policy, for example when the Service or the law changes. The current version and its date are always on this page. We will announce material changes in the parents' area.

See also the [terms and conditions](/en/terms) and the [cookie policy](/en/cookies).
