# Changelog

## v2.0.4 — 2026-12-31

### Fixed

- Report an incomplete Claude Messages stream as an SSE error if the provider closes it without `message_stop`. Stop the stream if the provider sends a second `message_start`, so the client receives one response per stream.

## v2.0.3 — 2026-12-31

### Fixed

- Send errors during Claude `/v1/messages` streams as SSE error events so clients can read the error and retain the partial response. Errors before streaming starts return a JSON response with the HTTP error status.

## v2.0.2 — 2026-12-30

### Fixed

- Long payment method descriptions in the wallet now wrap without covering the fee or minimum amount. On narrow screens, payment details move below the description.

## v2.0.1 — 2026-12-03

### Fixed

- Return a temporary service error when a provider runs out of credits. The original provider error remains available in administrator logs. Users can still see when their own balance or API key quota is insufficient.

## v2.0.0 — 2026-12-01

### Breaking changes

- `/api/pricing` now returns only the active tariff fields for formula-priced
  models. Check `billing_mode` first and use `billing_expr` together with the
  selected group's `group_ratio`. See the [pricing catalogue guide](docs/api-pricing.md)
  for an example.

### Fixed

- Sort formula-priced models in the catalogue by their displayed input rate.

## v1.1.250 — 2026-11-27

### Fixed

- Route OpenLux `wan2.6-i2v` video submissions and status checks through the Alibaba Bailian API. Clients can submit through `/v1/videos` or `/v1/video/generations`.

## v1.1.249 — 2026-11-19

### Fixed

- Give Claude Opus 5.5 and Claude Fable 5.2 more room to answer in Playground by raising their standard output limit to 16,384 tokens. Explicit limits still take precedence.
- End interrupted Playground streams, keep any answer text already received, and explain when a model reaches its output limit before producing an answer.

## v1.1.248 — 2026-11-19

### Fixed

- Honor `reasoning_effort` for Claude Opus 5.5 on `/v1/messages` and preserve the selected effort across Anthropic and OpenAI-compatible channels. Requests converted to Anthropic use `output_config.effort` with adaptive thinking.

## v1.1.247 — 2026-11-17

### Fixed

- Fix the documentation redirect loop by leaving asset directory paths to the frontend router while preserving static file delivery.

## v1.1.246 — 2026-11-17

### Added

- Document OpenCode installation and VibeCode provider setup, including API-key environment variables and model selection, in all six interface languages.

## v1.1.245 — 2026-11-14

- Keep one response ID across all Chat Completions streaming chunks, including upstream preludes and final usage, while preserving tool calls and provider fields.
- Cancel streaming HTTP requests when the upstream response body closes, preserving the final usage collection window after client disconnects for billing.

## v1.1.244 — 2026-11-14

- Generate and download GPT Image and DALL-E images directly from the playground chat, using the selected pricing group and normal image billing.
- Support cancellation, regeneration, URL/base64 image responses and bounded image history without losing conversation text.
- Show image API error details and preserve the browser session when an upstream supplier returns HTTP 401.

## v1.1.243 — 2026-11-09

- Add provider filters with icons and available-group counts to the API key group selector, combining provider selection with text search.

## v1.1.242 — 2026-11-09

- Add a Claude Code guide for VS Code and organize recommendations into skill and code-indexer pages, with the new navigation and guide content translated into all six interface languages.
- Require documentation pages to translate all user-visible content and verify rendered pages across all six locales.

## v1.1.241 — 2026-11-08

- Add a mobile Chatbox AI screenshot showing OpenAI provider connection settings and available models.

## v1.1.240 — 2026-11-08

- Use multipart image-edit request fields in tiered pricing so quality-dependent image prices match the requested resolution.

## v1.1.239 — 2026-11-08

- Add separate cleanup controls for Docker images unused by containers for 30 days and backups older than 30 days, preserving the two newest backups and all working volumes.
- Report backup storage location and clarify that updater backups remain on the server without an off-host copy.

## v1.1.238 — 2026-11-08

- Show group pricing savings in the same green accent color used by the main navigation.

## v1.1.237 — 2026-11-08

- Replace the scrolling documentation page with a collapsible desktop/mobile application menu and one article at a time, preserving existing section links.
- Add connection guides for Claude Code, ChatGPT / Codex, Cherry Studio, Chatbox AI, Cline, Continue, Cursor, RikkaHub and ChatterUI, with copy buttons for API hosts, URLs and paths.
- Consolidate initial setup into a short quick-start guide, refresh FAQ and troubleshooting, and remove duplicate application and URL reference pages.
- Keep menu groups closed initially, preserve user-controlled expansion, add keyboard-accessible animations, and translate the new interface copy into all six languages.

## v1.1.236 — 2026-11-07

- Reject API generation requests with a zero or negative wallet balance before channel selection and billing reservation, without creating usage or application error logs for these rejections.
- Respect active subscriptions and billing preferences, while keeping model discovery and existing task results accessible.

## v1.1.235 — 2026-11-07

- Show the percentage saved beside each group name in model pricing details.

## v1.1.234 — 2026-11-06

- Let administrators list a user's API keys and disable or re-enable individual keys from the user menu, with confirmation and translations in all six interface languages.
- Reject new requests using administrator-disabled keys with HTTP 401 before usage logging, and prevent users or stale cache updates from removing the administrative block.
- Preserve expired and exhausted states when restoring access, and keep API-key secrets out of administrator list responses.

## v1.1.233 — 2026-11-06

- Paginate API-key usage logs on the server with 50 entries per page and access to older records.
- Keep the shared site header on the API-key cabinet without a sidebar, and route the Cabinet link to it for key sessions.
- Invite key users to register for detailed statistics and advanced features, with copy in all six interface languages.

## v1.1.232 — 2026-11-06

- Add a separate optional plain-text announcement title, validated up to 200 Unicode characters and stored independently from message content.
- Show titles in the updates timeline, dashboard, and news editor; move legacy Markdown titles into the title field when editing existing announcements.
- Preserve legacy news and independent Telegram publication text, with title labels and validation translated into all six interface languages.

## v1.1.231 — 2026-11-06

- Collect final upstream usage for up to two seconds after a streaming client disconnects, while suppressing further downstream writes and preserving disconnect diagnostics.
- Close the upstream response before waiting for scanner and ping workers, keeping late token and cache usage available to the existing billing settlement.

## v1.1.230 — 2026-11-06

- Hide the dashboard API information panel when no API addresses are configured, while preserving the visibility setting for configured addresses.

## v1.1.229 — 2026-11-05

- Present platform updates as a timeline with separate titles and collapsible message bodies.
- Highlight unread entries with accent dots and localized new badges that remain visible while the updates panel is open.

## v1.1.228 — 2026-11-05

- Add a Chat button to each pricing model card, opening Playground with the selected model and pricing group.
- Preserve the selected model through sign-in and keep card prices and actions readable on narrow screens.

## v1.1.227 — 2026-11-05

- Label pricing catalogue aliases as alternative names and explain their use in the API model field through an accessible info tooltip in all six interface languages.
- Hide alternative names beneath model names in the pricing card list while keeping them available in model details.

## v1.1.226 — 2026-11-05

- Raise platform announcement content limits to 5000 Unicode characters in both the editor and server validation, counting Cyrillic text and emoji consistently instead of UTF-8 bytes.
- Show one localized error for failed announcement saves and Telegram retries, preserving editor contents and revision-conflict handling.
- Translate the updated content limit and validation message into all six interface languages.

## v1.1.225 — 2026-11-05

- Add model aliases that share canonical channels and billing without duplicate model records or pricing entries, while preserving API-key model restrictions and personal mappings.
- Edit aliases alongside model names, expose available aliases in API model lists, and find or copy aliases from the pricing catalogue in all six interface languages.
- Protect alias ownership during concurrent saves and preserve aliases when synchronizing upstream metadata.

## v1.1.224 — 2026-11-05

- Bill 12-hour prompt-cache writes separately from short-lived and one-hour writes, preserving usage counts across Chat Completions and Responses conversions without double charging input tokens.
- Preserve upstream cache TTL settings and price unknown write lifetimes conservatively when the usage response omits the split.
- Import explicit cache-write lifetime prices from upstream catalogues and accept BaseLLM expressions containing `cc12h`, including context-dependent tiers and zero-priced lanes.
- Show 12-hour cache rates in the pricing editor, previews, catalogue, and usage details in all six interface languages.

## v1.1.223 — 2026-11-04

- Save announcements immediately when adding or updating them, and apply deletions after confirmation without a separate Save Settings step.
- Keep the editor and delete confirmation open on failed requests, prevent duplicate submissions while saving, and save Telegram channel changes when leaving the field.
- Update publication and deletion guidance in all six interface languages.

## v1.1.222 — 2026-11-04

- Compare one upstream pricing source at a time using base USD token rates, projected prices after import, and percentage changes; keep raw coefficients in expandable details.
- Review selected pricing changes before saving, account for selected base and audio dependencies, and preserve manual and automatic update preferences.
- Clarify unchanged prices, unavailable price previews, and the distinction between user billing rates and provider charges in all six interface languages.

## v1.1.221 — 2026-11-04

- Combine base prices and dynamic tiers into one compact catalogue table with input, output, cache, and other configured rates on the same row.
- Show readable tier conditions instead of generated step names, preserve pricing units and currency conversion, and translate the new labels into all six interface languages.
- Move the automatic group chain below group prices and simplify fixed-price cards and additional-rate details.

## v1.1.220 — 2026-11-04

- Show pricing card benefits as “Save up to X%” in all six interface languages.
- Sort catalogue group filters by ascending coefficient, keeping “All Groups” first.

## v1.1.219 — 2026-11-04

- Revert supplier/profile pricing and the related administration and usage-log changes; restore shared channel/group tags, global model prices, group coefficients, and the previous pricing catalogue and Auto behavior.
- Preserve unrelated About-page and Telegram announcement releases, existing data, and shared combobox keyboard fixes.
- Keep procurement details hidden in historical usage logs. Check rollback compatibility before startup so native supplier bindings, task records, and incompatible pending billing work cannot silently use legacy pricing or transport.
- Require preparation under the supplier-aware release before installing on a database containing native supplier configuration or tasks; see `docs/supplier-pricing-rollback.md`. The rollback does not drop supplier tables, erase historical records, or guess replacement coefficients.

## v1.1.218 — 2026-11-04

- Add administrator-only proxy supplier filters and delayed, paginated text suggestions to common usage logs, with server-side access checks and isolated suggestion caches.
- Freeze supplier attribution when recording usage, preserve it through outbox delivery and channel changes, and keep historical records without attribution explicitly unknown across supported log databases.
- Restore public model-provider grouping, crossed-out reference prices, and savings calculated from one group's input/output pair under the selected filters.
- Sort the catalogue by benefit by default and order comparable Auto token routes by their frozen input-plus-output price, retaining context tiers, fallback routes, and sufficient quota reservation.
- Allow tests as part of the normal development workflow and document the updated pricing and log-filter contracts.

## v1.1.217 — 2026-11-04

- Publish news to a public Telegram channel through the existing bot, with a separate full post text or a link to an existing post and a "More in Telegram" action in platform announcements.
- Track delivery status, update bot-managed posts, preserve channel posts when news is deleted, and require explicit confirmation before retrying an uncertain publication.
- Preserve legacy announcements and protect concurrent edits; remove the legacy type selector from the news editor and translate the new interface into all six languages.

## v1.1.216 — 2026-11-04

- Add a ready-to-use Russian About page HTML template with a short service description and a prominent, fully clickable Telegram contact row.
- Keep the existing home page and support editing the About content through administrator settings without changing application behavior.

## v1.1.215 — 2026-11-04

- Add optional proxy suppliers and pricing profiles for channels and pricing groups, with isolated real-USD model tariffs, immutable billing snapshots, and synchronization of supported OpenLux, relay.fast, and BBLABU catalogues.
- Show final model prices by group, including context tiers, cache rates, and per-call tool fees; keep official model-provider reference prices separate from procurement and billing.
- Restrict supplier configuration and procurement details to administrators, redact inference responses and task logs, and preserve limited API-key session access.
- Preserve legacy unbound pricing, forced channels, shared tags, and Auto routing; prevent stale synchronization writes, partial-usage undercharging, quota overflow, and repeated duration charges for per-call tasks.
- Preserve completed task history and media across safe key rotation, retain Suno song/lyrics and Responses protocol fields, and protect owned task assets without exposing upstream credentials.
- Add repeatable database migration and rollback coverage; require every application node to support supplier pricing before enabling supplier bindings. Preserve existing bindings on the first rollout and disable bound traffic before reverting to an older release.

## v1.1.214 — 2026-11-04

- Add expandable answers for balance top-ups, request pricing, model selection, and support below the home page connection steps.
- Explain platform quota usage, including model prices, token counts, and group multipliers.
- Add a final API-key action that opens registration for guests and key management for signed-in users; translate the new content into all six interface languages.

## v1.1.213 — 2026-11-04

- Present password and API-key sign-in as equal tabs while preserving the existing site theme, header, and account authentication flow.
- Add smooth tab and form transitions without layout shifts; keep Passkey, GitHub, and Telegram below the form with provider buttons stacked vertically.
- Preserve limited API-key sessions and prevent overlapping sign-in requests; translate the new labels into all six interface languages.

## v1.1.212 — 2026-11-04

- Clarify referral rewards and activation requirements using the configured program rates and top-up threshold.
- Add a dashboard action and replace four rule cards with two step-by-step guides for invited users and inviters, without repeated footnotes.
- Translate the updated page into all six interface languages and preserve desktop and mobile layouts.

## v1.1.211 — 2026-11-04

- Rename the Russian About navigation and page title to «О нас».

## v1.1.210 — 2026-11-04

- Rename the Russian footer link from «О проекте» to «О нас».

## v1.1.209 — 2026-11-04

- Show pricing group channel usage and channel details, with administrator-only notes and a compact group name field.
- Share a persistent tag catalog between channels and pricing groups, preserving existing tags and allowing tags to be cleared.

## v1.1.208 — 2026-11-04

- Allow API key holders to sign in to a restricted view of their key’s spending, remaining quota, and recent usage logs without access to account settings or top-ups.
- Revalidate the key, owner, expiry, and IP restrictions for each request, while allowing access after quota exhaustion.

## v1.1.207 — 2026-11-04

- Replace notification tabs with a single, wider updates timeline grouped by month, with concise localized dates and expandable long announcements.
- Keep the updates button available on mobile and count only unread timeline entries.
- Translate the timeline controls into all six interface languages.

## v1.1.206 — 2026-11-01

- Advertise `/v1/audio/speech` for the OpenAI `tts-1` and `gpt-4o-mini-tts` model families instead of the chat endpoint.
- Show cURL, Python, TypeScript, and JavaScript speech examples with text input, voice selection, and binary MP3 output.
- Embed the release version in Linux binaries using the application's full Go module path.

## v1.1.205 — 2026-10-30

- Activate referral links for older accounts whose qualification flag is NULL once their successful deposits reach the configured threshold.
- Return the newly generated referral code on the first request and update only the code instead of the entire user record.

## v1.1.204 — 2026-10-29

- Count successful promo-code deposits toward the referral program activation threshold, including existing top-up history.
- Recalculate referral qualification when a promo code is redeemed; keep referral income and internal balance transfers excluded.

## v1.1.203 — 2026-10-17

- Replace the pricing catalog's API endpoint filter with model task types: text, images, audio, video, embeddings, reranking, and other.
- Classify each model once using available metadata, specialized endpoints, and known model families so category counts do not overlap; preserve filtering in shared links and the mobile sidebar.
- Translate the new model-type labels into all six interface languages.

## v1.1.202 — 2026-10-16

- Show Docker Engine build cache usage, estimated reclaimable space, and cache record count separately from application cache and filesystem usage in performance settings.
- Let root administrators clear unused build cache older than 24 hours through the updater container, with confirmation, audit logging, and mutual exclusion with application updates; preserve images, containers, and volumes.
- Support both legacy and Docker 29 cache usage responses, show unavailable updater states explicitly, and translate the new controls into all six interface languages.

## v1.1.201 — 2026-10-16

- Add API-key-authenticated `/v1/credits` and `/v1/key`, with `/api/v1` aliases, for dashboard account balance, lifetime usage, request count, and current key limits in USD.
- Allow balance queries with exhausted keys while enforcing key expiration, disable status, owner status and IP restrictions; keep financial responses uncached and existing billing endpoints unchanged.
- Document account versus key accounting, unlimited limits, subscription semantics and OpenRouter-style responses in the billing guide and OpenAPI specification.

## v1.1.200 — 2026-10-16

- Publish a built-in Russian user agreement with API usage, advance payments, statutory refund rights, and support links to the About page; preserve administrator-provided documents and use the default for blank settings.
- Replace legal checkboxes with agreement notices before registration and sign-in actions, including external authentication; open documents in a separate tab and translate notices into all six interface languages.
- Keep Linux release assets in a draft until all required binaries and multi-architecture Docker images are ready for publication.

## v1.1.199 — 2026-10-15

- Store immutable registration IP addresses for password, OAuth, and WeChat signups using 4 bytes for IPv4 and 16 bytes for IPv6; existing and administrator-created accounts keep an unknown address.
- Show registration IPs with copying and exact normalized IP search in the users table, including responsive IPv6 display and all six translations.

## v1.1.198

Release date: 2026-10-15

- Publish GitHub Release binaries only for Linux amd64 and arm64, with Linux checksums; remove macOS and Windows release jobs and the Electron release workflow.
- Preserve multi-architecture Docker publishing and the existing local runner configuration.

## v1.1.197 — 2026-10-15

- Replace the default website logo and browser favicon with the ceramic VibeCode VC mark and turquoise accent.
- Add an iOS home-screen icon, a transparent 512×512 PNG logo, and a square PNG profile avatar on a graphite background.

## v1.1.196

Release date: 2026-10-15

- Read update descriptions, publication dates, and release links from GitHub Releases, with CHANGELOG.md as a fallback for missing or empty descriptions.
- Recognize dated version headings in the changelog fallback.
- Paginate available updates and rollback versions on the server, showing five versions per page and fetching descriptions only for the selected page.
- Keep pagination controls visible on mobile, prevent conflicting actions while loading, and retain the global latest-version heading while browsing older releases.

## v1.1.195 — 2026-10-15

- Keep the shared floating navigation on the sign-in page, with space above the form on desktop and mobile.
- Always open the built-in Markdown documentation at `/docs` from the navigation menu, regardless of the configured external documentation URL.
- Scroll Markdown section links to their headings in the current tab instead of opening a new tab.
- Keep the Russian “О проекте” label together with a non-breaking space.

## v1.1.194 — 2026-10-14

- Replaced the homepage ribbon with animated flows from an application through the platform to seven labeled AI providers, with responsive layouts and reduced-motion support.
- Added a prominent documentation link and shortened the first-screen entrance animation to 0.4 seconds.
- Added a separate homepage diagram name in site settings, falling back to the platform name when empty, with translations for all six locales.

## v1.1.193 — 2026-10-14

- Replaced the receiving-wallet JSON field with a searchable compact list matching the payment-method editor, with network, address, status, edit, and delete actions.
- Added wallet dialogs with address validation, cancellable drafts, and network-specific TON/Solana fields; retained JSON editing and legacy network-address fallback for an empty pool.
- Updated all six frontend locales and verified desktop and mobile layouts.

## v1.1.192 — 2026-10-14

- Persist the automatically generated session signing key in `/data/.session-secret` for Docker deployments so subsequent container replacements preserve user login sessions.
- Preserve explicit `SESSION_SECRET` precedence, create the key file atomically with owner-only permissions, and fail startup if it cannot be read or persisted. Existing sessions signed with a previous ephemeral key require one final login after migration.

## v1.1.191 — 2026-10-13

- Corrected Bybit P2P RUB synchronization to use USDT sell advertisements instead of buy advertisements.
- Restricted quotes to verified merchants using both the request filter and response status; invalid or non-finite prices are excluded, and failed synchronization preserves the last successful rate.

## v1.1.190 — 2026-10-12

- Added Bybit P2P as a RUB synchronization source, using the median USDT/RUB buying price and CoinGecko USDT/USD quotes to calculate the USD-based platform rate without CBR.
- Preserved the selected Bybit source during currency normalization and startup, and exposed both quote sources in currency settings.

## v1.1.189

- Removed the project copyright and contributor attribution row from the footer, including custom footers, and cleaned up its translations in all six locales.

## v1.1.188

- Redesigned the homepage with a compact layout, animated blue-purple light ribbons, responsive typography, and reduced-motion support.
- Shortened homepage copy, renamed the Russian primary action to «Приступить» and header dashboard link to «Кабинет», and updated all six locales.
- Simplified the homepage footer and corrected its repository link to `artemk1337/new-api-v2`.

## v1.1.187

- Split large channel, option, relay override, and tiered-pricing UI files along feature boundaries without changing their public contracts.
- Added a hierarchical set of `AGENTS.md` instructions for backend, relay, internal library, and frontend areas, and reduced the root guide to shared rules and links.

## v1.1.186

- Added direct USDT checkout for TRON, TON, and Solana with immutable receiving-wallet snapshots, exact-amount matching, and on-chain confirmation before crediting.
- Added an optional cents-only exact-amount policy and administrator-managed receiving-wallet pools. Duplicate pending amounts for one user are blocked, while matching amounts can be distributed across wallets.
- Added payment cancellation, a way to reopen pending invoices from billing history, and non-crediting reconciliation records for unmatched or late transfers.
- Hid transfer instructions after an invoice closes and serialized reconciliation with settlement to avoid conflicting outcomes for the same chain event.

## v1.1.185

- Reworked the Russian `/docs` API-key guide with shorter explanations and clearer Claude Code, Codex CLI, URL, authentication, and troubleshooting instructions.

## v1.1.184

- Added Codex CLI setup documentation for connecting through a custom OpenAI-compatible provider.

## v1.1.183

- Made upstream pricing synchronization automatic: configured highest/lowest/average conflict rules now resolve compatible upstream price differences without a manual confirmation dialog.
- Replaced stale local billing categories when synchronized upstream sources agree, while preserving protection for incompatible fixed-price and ratio sources.
- Removed obsolete per-model source overrides; synchronization state is cleaned up when sources are removed, and unsupported upstream models no longer block valid synchronization.

## v1.1.181

- Added a local, navigable API-key setup guide under `/docs`, including desktop and mobile section navigation.
- Documented Claude Code onboarding with CLI configuration and one successful CLI request required before opening the application or integration.
- Routed the migrated Google Docs guide to local `/docs` while preserving other configured external documentation URLs.

## v1.1.180

- Added per-group latency and availability chart series in model performance details, with line and point colors matching the group badges.
- Removed the aggregate performance cards and duplicate group selector while preserving the per-group performance table and external group filters.

## v1.1.179

- Fixed payment-method reordering so legacy Crypto entries retain their configured order when moved together with another payment method.

## v1.1.178

- Added an administrator-managed IP blacklist in System settings → Security. It accepts individual IPv4/IPv6 addresses and CIDR ranges and rejects matching requests before authentication, rate limiting, and route handlers.
- Validate blacklist entries consistently in the dashboard and backend, including IPv4-mapped IPv6 addresses, and apply updates atomically while requests are in flight.

## v1.1.177

- Made the Crypto payment method name configurable in administrator settings and preserved the configured label in wallet cards and payment history.

## v1.1.176

- Added mandatory account verification with an administrator-selected provider: Email, Telegram, or GitHub; any selected provider is sufficient.
- Added administrator controls for the verification deadline, in-app reminders, automatic freezing after the configured delay, and permanent deletion 30 days after freezing.
- Added recovery-aware authentication, verification lifecycle status in user APIs, localized signup/profile notices, and cleanup of OAuth bindings, tokens, passkeys, and 2FA credentials on deletion.

## v1.1.175

- Added up/down controls for administrator-configured payment methods and preserved their configured order in the wallet.
- Kept Crypto canonicalization and legacy duplicate suppression while honoring its configured position.

## v1.1.174

- Added automatic expiration handling for terminal NOWPayments payment statuses.
- Added a user-triggered payment-status check for pending crypto top-ups with provider-side verification before crediting balance.

## v1.1.173

- Added configurable administrator controls for password-signup attempt and successful-account limits per client IP, backed by atomic Redis reservations with a safe in-memory fallback.
- Added one-shot, action-bound Turnstile verification for signup and email verification, with localized administrator settings and validation.
- Added explicit trusted-proxy configuration for reliable client IP handling and fail-closed registration protection when configured Redis is unavailable.

## v1.1.172

- Fixed authenticated page overflow so payment settings and header actions stay within the available width beside the sidebar.

## v1.1.171

- Updated the payment-method currency regression test for the configurable direct-transfer method.

## v1.1.170

- Fixed visibility of configurable direct-transfer payments when legacy EPay is disabled.
- Preserved the messenger link and operator description in the wallet, and added `LuExternalLink` to the payment icon library.

## v1.1.169

- Replaced the separate manual-payment card with a configurable Direct transfer payment method: administrators set its name, description, messenger URL, RUB minimum, and commission group alongside other payment methods.
- Open Direct transfer only after its converted minimum is met; it never creates an automatic invoice or credits a balance. Restrict messenger links to approved HTTPS hosts and keep RUB availability protected while the method is configured.

## v1.1.168

- Added a referral program with a dedicated page, referral-code registration and OAuth support, configurable qualifying top-up amount, and direct-inviter rewards only.
- Added per-tier referral cashback with validation and regular-cashback fallback; wallet previews and balances show the referral rate separately.
- Retired Creem checkout while preserving signed settlement of existing pending orders, and updated payment settings to avoid horizontal scrolling.

## v1.1.167

- Added a YooKassa payment check next to pending and expired payments in the wallet history for both administrators and payment owners.
- Reconcile late YooKassa payments only after server-side provider verification of the final status, amount, currency, and order metadata; quota crediting remains idempotent.

## v1.1.166

- Show the administrator YooKassa payment check beside the status of each pending or expired payment in billing history.

## v1.1.165

- Added a dedicated Manual payment settings tab with a Telegram contact URL and RUB minimum.
- Enable the wallet's manual-payment Telegram redirect only after the configured minimum is entered, including token display mode; hide the card if the RUB rate is unavailable.
- Restrict manual payment contacts to `https://t.me/...` and localize the validation message.

## v1.1.164

- Renamed the public model catalog to “Models” in the navigation, page heading, and header settings.

## v1.1.163

- Added an administrator-only YooKassa payment check in billing history for pending and expired orders. Verified late payments can be reconciled safely with exact provider snapshot validation and idempotent quota crediting.

## v1.1.162

- Keep the Dashboard navigation highlighted for Flow and administrator User Analytics sections.

## v1.1.161

- Added a configurable manual large-payment card in the wallet: it shows the RUB threshold, opens the manager's Telegram link directly, and never creates an automatic payment.
- Require a valid manager contact URL and positive RUB minimum before enabling the manual payment option.

## v1.1.160

- Localized the Telegram sign-in error in the selected interface language and explain how to bind the account.
- Release built-in and custom OAuth bindings when an account is deleted, including a safe startup cleanup for previously deleted users.

## v1.1.159

- Added direct USDT top-ups to administrator-controlled wallets on TRON, TON, and Solana, with immutable invoices, exact-amount matching, confirmation-aware watchers, reconciliation, and idempotent settlement.
- Added per-method payment configuration for minimum amount, expiration, administrator-only visibility, coefficient group, and Crypto network receiving addresses; direct Crypto is always settled in USDT.
- Updated the wallet payment flow with per-method minimum validation, a Crypto network picker, exact-payment instructions, and configurable rate limits for creating direct crypto invoices.

## v1.1.158

- Limit verification-email resends to one per email address every 120 seconds in both the UI and backend.
- Send the verification email subject and content in English.

## v1.1.157

- Added per-API-key model mapping with JSON aliases, group access validation, model listing support, and key-level cache invalidation.
- Apply key aliases before channel routing and billing, including compact responses and fixed-channel requests; reject conflicting or cyclic key-to-channel mapping chains before quota reservation.
- Preserved requested aliases in usage and error logs, with safe compatibility for rolling database migrations.

## v1.1.156

- Исправлен адаптивный перенос кнопок управления 2FA: кнопка отключения переносится под генерацию резервных кодов при недостатке ширины.

## v1.1.155

- Enable Passkey (WebAuthn) login by default while preserving the administrator's ability to disable it explicitly.

## v1.1.154

- Make insufficient Auto-reserve errors show the input and maximum output token estimate used for token-based reservation, while keeping task and fixed-price errors accurate.

## v1.1.153

- Synchronize a platform currency's first USD rate before enabling it, so payment quotes cannot be created with an empty exchange rate.

## v1.1.152

- Added Russian localization for the users' top-up history label.

## v1.1.151

- Allow active payment currencies to be edited, synchronized, or disabled while keeping deletion protected and rejecting unusable currencies at checkout.

## v1.1.150

- Hardened payment-method snapshots and server-authoritative top-up quotes, including exact decimal conversion, provider availability checks, and safer payment metadata lookups.
- Aligned wallet previews with backend rounding and commission/cashback calculations, and redirected retired currency settings to platform currencies.

## v1.1.149

- Redesigned wallet top-ups with payment-method comparison, paginated history, promo and referral details, and configurable cashback thresholds.
- Added platform currencies and per-payment-method settlement currency, commission, rate synchronization, and server-authoritative checkout quotes.
- Hardened payment settlement with immutable provider snapshots, configurable pending-payment expiry and creation limits, direct-referral rewards, and concurrency-safe quota updates.

## v1.1.148

- Normalize Claude-to-OpenAI-compatible cache usage before billing so cached input is not charged twice.
- Preserve generic and split 5-minute/1-hour cache-creation tokens in tiered billing and context-length tiers.

## v1.1.145

- Keep renamed channel models available to users while inheriting the original model's pricing, quota, compact, task, audio, and retry billing rules.
- Preserve mapped targets during channel synchronization and pricing resolution, including duplicate aliases and empty mappings.

## v1.1.144

- Preserve provider models used as mapping targets during channel auto-sync, including duplicate aliases pointing to one model.

## v1.1.143

- Return HTTP 429 for explicitly saturated or overloaded upstream 502 responses while preserving ordinary 502 errors.

## v1.1.142

- Fixed structured dynamic pricing display on pricing pages without a request-selected tier.
- Kept usage-log dynamic pricing details on a safe raw-expression fallback when the logged tier is missing or unknown.

## v1.1.141

- Added configurable referral rewards from successful wallet top-ups, with atomic callback handling and referral-balance transfer support.
- Added a dedicated Referral Program section to billing settings.

## v1.1.140

- Fixed Claude usage-log details to keep text input separate from cache tokens.

## v1.1.139

- Show input and output rates in billing details while keeping token breakdowns count-only.

## v1.1.138

- Removed the provider-returned model explanatory text from usage-log details.

## v1.1.137

- Made usage-log billing details compact and consistent across fixed, per-call, and dynamic pricing.
- Show the matched dynamic tier, its conditions, actual billed token categories, and a reconciled calculation.
- Correctly represent cache-read tokens in dynamic pricing details for both Claude and OpenAI-compatible usage semantics.
- Added a repeatable local billing-details demo seed.

## v1.1.136

- Display requested, sent upstream, and provider-returned model details in the usage-log dialog when available.

## v1.1.135

- Sort pricing sidebar groups alphabetically by their display names.

## v1.1.134

- Renamed the Russian FAQ settings heading to “FAQ”.

## v1.1.133

- Added requested, sent upstream, and provider-returned model names to usage-log details when explicitly available from the provider response.

## v1.1.132

- Fixed Anthropic streaming tool-use SSE block indexing so content_block_start, content_block_delta, and content_block_stop remain matched for sparse, parallel, and metadata-only streams.

## v1.1.131

- Support ranged video proxy streaming, including HTTP 206 partial responses.
- Safely auto-fallback known upstream saturation and concurrency-limit 429 errors.
- Avoid routing unsupported Alibaba TTS requests upstream.

## v1.1.130

- Added configurable fixed per-call pricing for task models, preventing duration multipliers from being applied to providers that charge per request.
- Use the task's original upstream key when polling Gemini and Vertex video tasks in real time.

## v1.1.129

- Added an API-key onboarding dialog after creating a key, with a protected revealable secret, Base URL, and copyable cURL, Python, Node.js, and Go examples.
- Kept API-key onboarding responsive and safe: code samples are scroll-free, language tabs adapt to mobile, and full secrets are fetched only through the protected token endpoint.

## v1.1.128

- Added total, active, and inactive channel counts to each admin pricing group.

## v1.1.127

- Added a Yesterday quick date-range preset to the usage journal.

## v1.1.126

- Automatically remove unavailable upstream models during channel auto-sync and report those removals accurately in update task summaries and notifications.

## v1.1.125

- Keep incomplete pricing model-card rows left-aligned with stable card widths.

## v1.1.124

- Automatically associate Veo video models with Google and display the Gemini provider icon in the pricing catalog.

## v1.1.123

- Made the pricing sidebar height dynamic so it no longer has an internal scroll area.
- Added a model-card page-size selector to choose how many pricing models are shown per page.

## v1.1.122

- Renamed the dynamic pricing tier Length field to Context in the model details view.

## v1.1.121

- Added an idempotent one-click API-key onboarding flow on Dashboard Overview with safe first-key defaults and atomic duplicate and limit protection.
- Removed the redundant Create API Key action from the expanded setup guide.

## v1.1.120

- Sort pricing models by benefit by default and place the Benefit option first in the sort menu.

## v1.1.119

- Highlight ready-to-deploy new system-update releases with a subtle green glowing card border.

## v1.1.118

- Replaced top-up discounts with threshold-based cashback while keeping payment totals at full price.
- Added cashback configuration and previews to the admin and wallet interfaces across supported locales.
- Persisted the exact cashback-adjusted quota on new payment orders so later configuration changes cannot alter fulfillment.
- Made provider and manual top-up completion atomic and idempotent, with guarded legacy recovery and fail-closed handling for ambiguous quotas.

## v1.1.117

- Restored system updates from the admin UI after a release image is published and ready.
- Safely deploy updates with a verified PostgreSQL backup, health/version checks, rollback, and host-correct Docker Compose paths.

## v1.1.116

- Consolidated usage logs into one Journal page with General, Drawing, and Tasks tabs while preserving direct section links.
- Renamed the Russian sidebar entry to "Журнал" and removed the duplicate task-log entry.

## v1.1.115

- Prevented system updates to releases whose Docker image is still building or not marked ready for deployment; enforced readiness validation in both the update UI and backend.

## v1.1.114

- Clarified sidebar navigation labels for Overview and Dashboard across supported locales.

## v1.1.113

- Simplified profile security cards by removing the unused Passkey last-used status and redundant two-factor authentication guidance.

## v1.1.112

- Show update and rollback releases together in the system update dialog, separated by clear headings and a divider.
- Do not present an older rollback release as a new version.

## v1.1.111

- Replaced in-container automatic updates with a safe host-side update script and recovery checks.
- Made telemetry agent controls idempotent and added a manual host-side agent setup command.

## v1.1.110

- Renamed the Russian wallet top-up heading to "Пополнение" and removed its redundant payment-method hint.

## v1.1.109

- Removed the legacy Chat tab, presets, and related admin settings; renamed Playground to Chat and moved it to General.

## v1.1.108

- Removed quota and request statistics from the profile header and wallet page.
## v1.1.107

- Renamed the Russian dashboard overview block to "Статистика".

## v1.1.106

- Automatically identify Midjourney `mj_*` models and show their Midjourney provider icon, including existing model metadata without a provider.

## v1.1.105

- Separated available updates from previous rollback versions in the system update dialog.
- Kept rollback actions available in a collapsed section and added localized release group labels.

## v1.1.104

- Added a Benefit sort option to the pricing catalog, ordering models from the largest displayed savings to the smallest.

## v1.1.103

- Fixed channel group search to match displayed group names as well as internal IDs.
- Removed the preselected default group when creating a channel.

## v1.1.102

- Added suggestions of existing channel tags in the channel editor while allowing custom values.
- Clarified internal notes as user-invisible and removed duplicate helper text.

## v1.1.101

- Updated pricing preview cards with group-aware current and base token prices, a savings percentage, and compact responsive layout.
- Added clearer price comparison styling: green savings and red strikethrough base prices, with copy and details actions retained.

## v1.1.100

- Added a smooth animation when opening model details in the pricing catalog, while respecting reduced-motion preferences.

## v1.1.99

- Read update build statuses from GitHub Actions in one request instead of checking every release image serially.
- Keep the registry manifest check only when starting the selected update.

## v1.1.98

- Removed the Performance health panel from the dashboard overview.

## v1.1.97

- Automatically schedule an updater-sidecar upgrade to the selected release after a successful system update.
- Run the sidecar replacement through a detached helper so the updater can safely replace itself.

## v1.1.96

- Added dollar symbols to preset top-up amounts in the recharge form.

## v1.1.95

- Added version-specific system updates with selectable stable releases and safe rollback support.
- Show whether each release image is ready, building, or unavailable; installation is enabled only after its image is ready.
- Added updater-sidecar image readiness checks and GitHub Actions build tracking for tagged releases.

## v1.1.94

- Added fractional top-up amounts across payment providers, including configurable minimums and preset amounts.
- Accepted both `.` and `,` decimal separators in wallet and payment settings inputs.
- Preserved the requested fractional amount in top-up history while keeping legacy records compatible.

## v1.1.93

- Show each top-up coefficient group together with its coefficient when configuring a payment method.

## v1.1.92

- Added an explicit NOWPayments enable switch in payment settings. Disabling it hides new crypto top-ups while preserving webhook processing for pending payments.

## v1.1.91

- Added a configurable top-up coefficient group for each payment method, so preset prices and charged amounts use the same method-specific calculation.
- Removed the payment compliance confirmation gate from payment settings, top-ups, redemption codes, subscriptions, and referral transfers.

## v1.1.90

- Removed the introductory description from the Model Square header.

## v1.1.89

- Simplified pricing model cards by removing descriptions, group and endpoint labels, and redundant billing-type labels while preserving aggregated latency, throughput, and status metrics.

## v1.1.88

- Removed the global Auto group allowlist. Auto now always uses pricing groups available to the user, while API keys can still limit their own candidate groups.
## v1.1.87

- Added configurable exchange-rate history with a master-only background updater.
- Added Bybit P2P USDT/RUB quotes based on the median of current sell advertisements, plus the Bank of Russia USD/RUB provider.
- Added billing settings for the provider and update period from one minute to one day.

## v1.1.86

- Removed the Uptime Kuma dashboard widget, console settings, status API, and unused configuration support.

## v1.1.85

- Removed the remaining Classic UI configuration, translations, documentation, and internal migration tooling while preserving redirects for legacy `/console/*` links.

## v1.1.84

- Sorted model group pricing from the lowest effective coefficient to the highest, matching the Auto group routing chain.

## v1.1.83

- Fixed clipped left-axis labels in the System Telemetry I/O wait chart.

## v1.1.82

- Fixed incremental `<think>` parsing for multiple tags in one stream chunk and partial tags split across chunks.

## v1.1.81

- Optimized streaming chat rendering: incremental reasoning parsing, memoized message rows, and lightweight code fences while responses stream.
- Improved admin user filtering by avoiding empty substring scans and adding indexes for group, role, and status filters.
- Reduced pricing catalog recomputation by indexing vendors and processing each enabled model only once per metadata rule.

## v1.1.80

- Made pricing sync clearly separate protected manual prices from automatically managed models, with per-model and filtered bulk controls to restore Auto mode.
- Preserved each model's pricing mode when applying checked prices and added version-safe snapshots so stale checks cannot overwrite newer configuration.
- Added frontend test automation for the default admin interface.

## v1.1.79

- Hid the secondary load-average axis in System Telemetry so both charts share the same horizontal time scale.

## v1.1.78

- Added searchable selection of pricing groups when configuring group request-rate limits, while retaining support for custom user-group and `auto` keys.
- Prevented duplicate group-rate-limit selections and preserved accessible validation feedback in the shared combobox input.

## v1.1.77

- Added a selectable model request rate-limit period in seconds, minutes, or hours.
- Preserved compatibility with the legacy minute-based setting and added validation for canonical periods such as `10s`, `5m`, and `1h`.
- Switched rate-limit counters safely across rolling replicas while keeping Redis and in-memory windows consistent with the selected period.

## v1.1.76

- Stopped repeated telemetry-agent error notifications when its controller is unavailable or has not yet been upgraded.
- Show the controller as unavailable and disable its controls until it can be reached.

## v1.1.75

- Added an independent host telemetry agent that records CPU, memory, swap, I/O wait, load, disk usage, and the top three CPU-consuming processes every 10 seconds.
- Added 24-hour telemetry history with hourly retention cleanup, Root-only API controls, and System Info charts for 1, 6, and 24-hour periods.
- Added fixed updater-sidecar controls for starting and stopping the telemetry agent, plus release images for amd64 and arm64.

## v1.1.74

- Replaced the Chinese channel-test log labels with the English `Model test` text.

## v1.1.73

- Removed the legacy frontend and its runtime theme switcher; the platform now serves only the default interface.
- Simplified Docker, local development, Electron, and release builds to build one frontend only.
- Removed obsolete frontend-theme settings and the legacy synchronous log-cleanup endpoint.

## v1.1.72

- Added reasoning-output pricing to synchronized Yunwu tier contracts, including OpenAI, Gemini, Responses, and realtime usage normalization.
- Made reasoning settlement conservative when upstream usage omits the reasoning-token split, with AST validation that prevents unsafe billing expressions.
- Added reasoning pricing controls and accurate cost previews to both admin interfaces while preserving explicit zero-price lanes and warning before unsupported visual conversions.

## v1.1.71

- Renamed the header documentation link in Russian from «Документы» to «Документация».

## v1.1.70

- Displayed group names instead of technical IDs in the model rate-limits table.

## v1.1.69

- Fixed the displayed Auto group chain on model pricing pages so it follows the effective price order used for routing.

## v1.1.68

- Moved upstream pricing synchronization from environment variables into persisted channel settings in both admin interfaces, with per-channel endpoint mode and update interval.
- Added confirmed upstream price snapshots, conflict resolution strategies, per-model source selection, and safe price removal when a selected source disappears.
- Models without a positive base price or a valid tiered billing expression are no longer listed or relayed.
- Translated Chinese log messages into English and sanitized backend logs to prevent CJK text from reaching log outputs.

## v1.1.67

- Restricted manual upstream pricing synchronization to the Yunwu-compatible `/api/pricing` format and removed misleading endpoint-type choices from the channel selector.

## v1.1.66

- Added a guarded one-minute upstream pricing synchronization task for allowlisted Yunwu channels: it applies only unanimous model prices after two identical checks and reports unsupported or conflicting models.
- Converted supported upstream context tiers into billing expressions, including cache and audio pricing, and kept realtime tiered settlement consistent with accumulated upstream usage.
- Added concurrent-safe pricing configuration updates and surfaced skipped-pricing warnings in both admin interfaces.

## v1.1.64

- Made the Telegram sign-in action match the default OAuth button layout and moved the provider widget into a dialog.

## v1.1.63

- Simplified the Auto-group description in API-key creation and moved detailed routing and reserve guidance into an accessible popover.

## v1.1.62

- Fixed Auto group descriptions overflowing the API-key creation drawer by wrapping the text within the selected-group control.

## v1.1.61

- Returned the reserved quota for upstream errors unless the response explicitly confirms a charge; errors without billing evidence are no longer charged by estimate.

## v1.1.60

- Made Auto consider every pricing group available to the user; the legacy global Auto-group list no longer restricts routing or API-key group choices.

## v1.1.59

- Clarified the Russian Auto-group guidance: failover conditions, reserve return after a successful request, and insufficient-balance recovery.

## v1.1.58

- Fixed API-key group descriptions overflowing the group selection card by wrapping long text within the available width.

## v1.1.57

- Added the `Auto` token group: it tries eligible pricing groups from the lowest effective price to the highest and transparently switches only after an upstream-confirmed no-charge failure.
- Made token group selection mandatory, migrated legacy empty selections to `Auto`, and clarified group and Auto behavior in both interfaces.
- Reserved Auto requests at the highest eligible group price and added clear insufficient-reserve guidance.
- Preserved billing and usage logs for charged failures, including asynchronous task settlement and retryable log delivery.

## v1.1.56

- Fixed duplicate-looking Telegram Login Widget rendering while keeping it centered in the OAuth form.

## v1.1.55

- Aligned the Telegram Login Widget with the default frontend OAuth button layout.

## v1.1.54

- Added Telegram Login Widget support in the default frontend for sign-in and account binding.
- Masked saved Telegram bot tokens in system settings and made Telegram OAuth configuration validation safer.

## v1.1.53

- Shortened Russian labels in the system-settings sidebar and clarified its section names.
- Added sidebar-specific translation keys so shared labels outside the menu remain unchanged.

## v1.1.52

- Reduced database load from admin user searches by debouncing the search input.
- Removed the unnecessary read transaction around user search queries, reducing the time SQLite read snapshots are held.

## v1.1.51

- Close the release dialog after a system update is successfully started.

## v1.1.50

- Refined the quota adjustment dialog with a clear segmented mode selector and an action-specific primary button.

## v1.1.49

- Removed the auxiliary pricing-group labels below group names.

## v1.1.48

- Removed the recommended actions card from the dashboard overview.

## v1.1.47

- Renamed the pricing filter sharing button to “Share” and added localized labels.

## v1.1.46

- Added a copyable link for sharing the current pricing-page filters.
- Shortened the Russian text showing the number of available models.

## v1.1.45

- Made `PricingGroups[].selectable` the source of user-visible pricing groups across model listings, pricing responses, API keys, and auto-group selection.
- Migrated legacy group availability safely into canonical pricing groups while preserving stable IDs, descriptions, and rollback compatibility.
- Rebuilt incomplete channel abilities atomically and invalidated pricing data immediately after group or channel-status changes.

## v1.1.44

- Вынесено управление новостями в отдельный раздел меню Super Admin с сохранением совместимости со старыми настройками анонсов.

## v1.1.43

- Переведены сообщения и экран двухфакторной аутентификации с китайского на русский язык.

## v1.1.42

- Normalized relay channel-selection failures to English for 503 cases, including model/group no-available-channel errors.

## v1.1.41

- Added a visible NOWPayments configuration tab to payment settings.
- Restored NOWPayments as a selectable crypto top-up method in the wallet.

## v1.1.39

- Normalized saturated upstream-model errors to English relay messages.

## v1.1.38

- Replaced hardcoded Chinese YooKassa top-up messages and logs with English text.

## v1.1.37

- Display quota-warning thresholds in the configured platform currency in both interfaces, including decimal input and correct conversion back to internal quota units.
- Keep quota-warning threshold values synchronized when the platform currency configuration changes.

## v1.1.36

- Added Telegram notifications for quota warnings, channel events, and upstream model updates, with per-user Chat ID settings and Worker support.
- Added localized Telegram notification settings in the Default and Classic interfaces.

## v1.1.34

- Normalized relay/admin error logs for known upstream Chinese errors while preserving raw diagnostics in structured log metadata.

## v1.1.33

- Redesigned the system update progress block with vertical stage indicators and localized stage labels.
- Redirected users to the dashboard sign-in route after a completed system update and hid the completed update block.

## v1.1.32

- Fixed pricing-group renames so storefront-usable groups and channel abilities are normalized to stable group ids before display names change.
- Restored model storefront visibility for channels bound to renamed pricing groups.

## v1.1.31

- Fixed stale system update notifications after a newer version is already running.

## v1.1.30

- Fixed updater readiness checks to recognize the current `/api/status` response shape and avoid rolling back a healthy updated service.

## v1.1.29

- Renamed the billing settings group and model pricing sections to Groups and Models in the default frontend.

## v1.1.28

- Renamed the top navigation Console tab to Dashboard in the default frontend.

## v1.1.27

- Changed the platform default interface language to Russian while preserving saved user language preferences.
- Reordered language selectors so Russian is first, English is second, and the remaining languages follow after them.

## v1.1.26

- Completed pricing group migration to stable internal ids while keeping names as UI display labels across channels, tokens, pricing, logs, flow data, tasks, performance metrics, and model listings.
- Added id/name companion refs and catalog responses for pricing-group API surfaces, with legacy name input normalized to id values at backend boundaries.
- Preserved user-group domains for users, subscriptions, top-up ratios, and rate-limit settings so they are not rewritten as pricing-group ids.
- Hardened pricing group settings: duplicate trimmed names are rejected, `default` keeps reserved id `1`, and default deletion is blocked.
- Fixed pricing group edge cases for model storefront visibility, auto-group/error logs, legacy channel/ability/token/task migration, and model request rate-limit updates.

## v1.1.24

- Finished pricing group id hardening across backend and default/classic UI: pricing requests now keep id values while display surfaces resolve names through group refs/catalogs.
- Fixed playground, API key, channel, usage log, performance, flow, and task billing group handling so legacy names are normalized at boundaries without overwriting user-group domains.
- Kept users, top-up ratios, and subscription upgrade/downgrade groups in the user-group domain instead of reading pricing groups.
- Added admin visibility for pricing group ids, blocked reserved default pricing group deletion, and preserved duplicate-name validation.
- Added/updated regression coverage for legacy pricing-group migration, channel/ability normalization, playground locked token groups, task/log/flow refs, and user-group boundaries.
- Added YooKassa payment return synchronization so users can refresh a pending payment by trade number after returning to the wallet page.

## v1.1.20

- Fixed the system update UI so a completed deploying task does not trigger repeated reloads after the target version is already running.

## v1.1.19

- Fixed wallet top-up amount discounts so JSON map entries are treated as minimum amount thresholds, matching the admin visual editor and payment calculation behavior.
- Updated the payment settings hint to describe amount discount maps as threshold-based discounts.

## v1.1.18

- Removed the updater's dependency on the installation directory name by reusing the Docker Compose project label from the running service.
- Kept explicit compose project overrides via environment variables and `.env` for operators who set them intentionally.

## v1.1.17

- Fixed fresh installs to pin the Docker Compose project name to `new-api`, keeping initial deployment, updater deployment, and rollback on the same Compose project regardless of install directory.

## v1.1.16

- Fixed updater deployments to use a stable Docker Compose project name when running from the sidecar workspace, avoiding container-name conflicts during update and rollback.
- Included Docker command output in updater errors so failed Compose operations show the real stderr in the admin UI.

## v1.1.15

- Switched default Chinese provider names in pricing facets to English names.
- Added compatibility mapping so existing legacy Chinese vendor records are displayed with English names without changing stored data.

## v1.1.12

- Removed the redundant enable flag from the system update flow.
- Made update checks always fetch stable tags and show changelog entries for each newer version, while update installation is gated by updater sidecar credentials.

## v1.1.11

- Added production deployment guardrails requiring prebuilt Docker images by release tag and forbidding server-side builds.
- Documented the image-only production deployment flow in README, AGENTS, and the local Codex deployment skill.

## v1.1.10

- Added automatic group selection for API keys without an explicit group, choosing the lowest-priced accessible group that supports the requested model.
- Updated API key creation UI to leave the group empty by default, explain automatic selection, and allow clearing a selected group.

## v1.1.9

- Added a safe one-command install script that pins the selected release tag in `.env`, starts the updater sidecar, and preserves existing Docker volumes.

## v1.1.8

- Fixed the Electron build workflow to install and build `web/classic` separately, matching the release workflow dependency layout.

## v1.1.7

- Fixed the Electron build workflow to build both `web/default` and `web/classic` before compiling the embedded Windows binary.

## v1.1.6

- Removed the legacy `UPDATE_REPOSITORY` compatibility alias from update checks.

## v1.1.5

- Published the updater sidecar as a prebuilt GHCR image and switched Docker Compose to pull it instead of building it on the server.
- Removed the unused Git package from the updater image.
- Fixed the Electron build workflow to run the frontend build from `web/default`.

## v1.1.4

- Changed the updater sidecar to pull prebuilt GHCR images instead of cloning the repository and building Docker images on the server.
- Removed updater repository cache settings and compose volumes that were only needed for server-side builds.

## v1.1.3

- Switched Docker image publishing and deployment defaults from the legacy Docker Hub image to `ghcr.io/artemk1337/new-api-v2`.
- Updated system update defaults to check `artemk1337/new-api-v2`.

## v1.1.2

- Updated the Bun lockfile so Docker production builds pass with the pinned Bun image and frozen lockfile checks.

## v1.1.1

- Switched system update checks from GitHub releases to stable GitHub tags and ignore pre-release tags for latest-version detection.
- Made the updater sidecar opt-in, disabled self-updates by default, and protected updater endpoints with a shared token.
- Added manual installation of a specific tag in the admin UI so operators can roll back to an older tagged version.
- Persisted updater environment settings during self-update so the update flow remains available after restart.
- Changed saturated group 429 errors to English and recommend switching to another group.
- Documented database migration rollback expectations for future schema changes.

## v1.0.0-rc.11

- Added root-only system update checks and tag-based self-update task flow.
- Added updater container support for building selected release tags and redeploying via Docker Compose.
- Added deploy health checks, version verification, and rollback to the previous container version on failed updates.
- Added admin UI controls for checking, starting, and tracking system updates with translated status messages.
