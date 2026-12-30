# Changelog

Notable changes to the Unitpost Go SDK. Changes to the API itself (new
operations, new fields, behavior changes) are in the API changelog:
https://www.unitpost.com/docs/changelog.

To release, move the `Unreleased` items under a `## X.Y.Z` heading in the same
change that bumps the version (docs/sdk/RELEASING.md).

## Unreleased

## 0.14.0

- New: `Email.Templates.GetVersion` reads one version of an email template with its subject and body, before you restore it.
- New: `status` on `Email.Campaigns.List` and `Sms.Campaigns.List`: only the campaigns in these states, comma-separated (`scheduled,paused`).
- New: `archived` on `Segments.Update`, `Email.Topics.Update` and `Sms.Topics.Update`: `false`, sent alone, restores one within 30 days.
- Docs: the README's webhook examples read a batched request (`{ batch_id, events }`, what a new endpoint gets) as well as a single event.

## 0.13.0

- Docs: a workspace has one brand. `BrandKits.Create` names it while it is empty and is a `403 limit_reached` once it is set up; `BrandKits.Import` without a `brand_kit_id` is a `409` then.
- Added: the attribution settings read takes `expand: "choices"` for the reporting currencies and the custom events a conversion can count.
- Docs: the revenue report takes `grain` (`day`, `week`, `month`) with `tz` for a `series` of the period, and `top_limit` (1–100) for longer top lists.
- Docs: `Integrations.Deliveries.List` also filters by `topic`, `contact_id`, `order_id`, `received_after` and `received_before`; each delivery carries `order_id`.
- Added: `WebhookEvents(payload)` returns a verified delivery's events as a list, for an endpoint that gets one event per request and for a batched one (`{ batch_id, events }`, created with `batched: true`).
- Added: `ContactFields.GetWithParams(ctx, id, map[string]string{"expand": "used_in"})` also returns `used_in`: every template, unsent campaign and automation that reads the field. It needs `templates:read`, `campaigns:read` and `automations:read` besides `contacts:read`.
- Added: `Email.Deliverability.Get(ctx, map[string]string{"domain_id": id})`: how one sending domain's mail is arriving, with its score, what to do first, each mail provider and how many emails it can safely send today (advice, nothing is refused above it). `Email.Deliverability.Warmup.Update(ctx, body)` turns the domain's warmup on or off, and `Email.Deliverability.Todos.Update(ctx, body)` hides one of its to-dos for a while or brings it back. In beta: fields may be added, none is removed without notice.
- Added: `Email.Deliverability.LeaveOut.Get(ctx)` reads whom your marketing leaves out because of the address (typos, temporary inboxes, a mail provider for a while), and `Email.Deliverability.LeaveOut.Update(ctx, body)` changes it; `dry_run` only counts. `Email.Deliverability.Providers.Get(ctx, "gmail", nil)` reads one mail provider in detail, and `Contacts.KeepAddress(ctx, id, body)` sends marketing to one contact in spite of what its checks found. `Email.Deliverability.Gmail.Update(ctx, body)` says a domain was shared with us in Google Postmaster Tools, so its numbers are read. In beta: fields may be added, none is removed without notice.
- Added: `Email.Campaigns.SendWith(ctx, id, body)` with a `pace` key sends one campaign over several days: `{"mode": "safe"}`, `{"mode": "fixed", "per_day": 500}`, or days of your own with `{"mode": "custom", "parts": [...]}`. `Email.Campaigns.ValidateWith(ctx, id, params)` with the same `pace` as JSON shows the days first, `Email.Campaigns.ListParts(ctx, id)` lists the parts with their `stats`, and `Email.Campaigns.ChangePace(ctx, id, pace)` changes the ones that still wait (`{"mode": "all"}` sends to everybody who still waits, now).
- Added: `Email.Campaigns.ChangeTemplate(ctx, id, body)` gives everybody who still waits for such a campaign, or for a paused one, another template, subject or preview text; `Email.Campaigns.ListTemplates(ctx, id)` lists the templates it went out with, and which part used which. `Email.Campaigns.GetFollowUp(ctx, id)` says how many people joined the segment since, and `Email.Campaigns.CreateFollowUp(ctx, id)` makes a sent or canceled campaign's follow-up: a draft that skips everyone it reached.
- Added: `Contacts.CheckEmail(ctx, body)` checks whether an email address is real; `Contacts.CancelEmailCheck(ctx, id)` stops a contact's check. `Contacts.Checks` checks many contacts: `Create`, `Start`, `Get`, `List`, `ListAll`, `Cancel`. Create counts and prices it for free, start runs it and costs money. `Contacts.Create` and `Contacts.Update` take `deep_check`.
- Fixed: an API key with a line break or a space at its ends, common when it comes from a file or a Windows `.env`, works.
- Fixed: a response cut off on the way is a `network_error`, retried when that is safe, and a `2xx` that is not JSON is an `invalid_response`. Both returned `nil, nil`, which read as a success with no data.

## 0.12.0

- Added: `Sms.Campaigns.Stats(ctx, id)` and `Sms.Campaigns.ListStats(ctx, ids)`: an SMS campaign's results, or those of up to 100 campaigns at once: texts sent, delivered and failed, recipients skipped, texts held by quiet hours, tracked-link taps, segments billed, the delivery and click rates, and revenue.
- Added: `Attribution.List(ctx, params)` / `Attribution.ListAll(params)` and `Attribution.Get(ctx, id)`: the orders behind every revenue figure, each with the message credited with it (`GET /attributions`).
- Added: `Integrations.Connections.Create(ctx, body, unitpost.WithIdempotencyKey(k))`: a retry returns the first connection instead of making a second. A key is minted when you pass none.

## 0.11.0

- Removed: `ApiKeys.Create` and `ApiKeys.Delete`. Creating and revoking keys needs a signed-in dashboard session, so with an API key these calls were always refused; do it in the dashboard (API Keys). Listing keys and reading a key's usage stay.
- Added: `RetryAfterSeconds` (`*int`) on API errors: the server's `Retry-After` in whole seconds (429/503), so you can schedule the next try after the SDK's retries run out. Absent when the response sent none.
- Fixed: `VerifyWebhook` reads a signing secret written in standard base64 (`+` and `/` after `whsec_`), as svix libraries take it, not only base64url. Webhook signing secrets issued from 2026-12-20 are letters and digits only and read the same either way.

## 0.10.0

- Added: connected stores: `client.Integrations.Connections` (`List`, `ListAll`, `Create`, `Get`, `Update`, `Delete`, `SetSigningKey`, `SetCredentials`, `Test`, `ListWebhooks`, `SyncWebhooks`, `DeleteData`, `RestoreData`, `GetCatalog`, `SyncCatalog`, `Reconcile`, `ReleaseHold`), `client.Integrations.Deliveries` (`List`, `ListAll`, `Get`, `Replay`, `ReplayAll`), `client.Integrations.Imports` (`List`, `ListAll`, `Create`, `Get`, `Start`, `Cancel`), `client.Attribution.Settings` (`Get`, `Update`) and `client.Attribution.Report.Get`.
- Added: contact tags. `client.ContactTags` (`List`, `ListAll`, `Create`, `Get`, `Update`, `Delete`); one contact's tags with `client.Contacts.ListTags` and `client.Contacts.UpdateTags` (`add`, `remove`); `client.Contacts.SetTags` adds and removes tags on up to 1,000 contacts by id or email, or on a whole segment, as a job. The contacts list takes a `tag` filter, and creating a contact takes `tags`.
- Added: `external_id`, your own id for a person, on contact create and update, and as a filter on the contacts list.
- Added: shopping data from connected stores. `client.Contacts.ListOrders` lists a contact's orders; `expand: "commerce"` on the contacts list and on a contact's read adds their shopping totals. `client.Products.Search` and `client.Collections.Search` find the ids a segment's purchase rule names.
- Added: `client.Segments.ListStarters` lists ready-made segments. Segment filters take new condition kinds: tag, purchase, shopping totals, engagement, most engaged, member of another segment, reachable, event counts and sums, and consent.
- Added: `client.Events.EmitBatch` records up to 500 events in one call (one item's problem refuses only that item). An event takes `value` and `currency`, so it can count as revenue.
- Added: `client.Sms.Readiness` says whether the workspace can text a country now, and what is missing. An SMS send and SMS campaigns take `brand_id` and `click_tracking`; email and SMS campaigns and domain updates take `link_tagging`. Webhooks can receive `sms.clicked`.

## 0.9.0

- Added: `client.Contacts.BulkDelete` deletes up to 1,000 contacts in one call (`contact_ids` or `emails`), and `client.Suppressions.BulkDelete` removes up to 100 suppressions (`suppression_ids` or `emails`). Each answers `deleted`, `not_found` and `failed`; one that isn't there is not an error, so a retry after a timeout is safe. See the API changelog for 2026-12-11.
- Added: import a CSV file. `client.Contacts.CreateImportUpload` answers the import with `upload` (where to POST the file, up to 256 MB), `StartImport` queues it once the file is uploaded, and `RefreshImportUpload` gives a new `upload` while it still waits for its file. An import has a `phase` while it runs. See the API changelog for 2026-12-09.
- Added: an SMS number carries `transactional_only` (a Sender ID marketing never goes out over), and `sms_blocked` is a new SMS failure code. See the API changelog for 2026-12-10 and 2026-12-11.
- Added: `Contacts.ListImports` (params `status`) lists only the imports in the given statuses (`pending`, `processing`, `completed`, `failed`, `canceled`, comma-separated; `pending,processing` is the ones still running). A contact import (JSON body or CSV upload) takes `custom_field_types` (`{ "score": "number" }`): each new key is created as a field of that type before any row is written, so values are stored typed.
- Changed: webhook verification reads the version before the comma in each `svix-signature` entry and checks only `v1` (HMAC-SHA256) entries; an entry with any other version is skipped. Before, the version was ignored, so the `v1` HMAC under another version label verified. Unitpost signs with `v1` only, so deliveries verify as before, and a signature scheme added later can be sent next to `v1` without breaking this SDK.
- Fixed: if `crypto/rand` fails while making an idempotency key, the SDK now panics instead of sending an all-zero key that every such request would share.

## 0.8.0

- `client.Contacts.List` and `ListAll` take `"email"`: the contact with exactly that address (case-insensitive), or an empty list. A value that isn't a whole address is a `422`.
- `GET /contacts` now refuses a filter value it can't apply (a `422` naming the parameter, a `404` for a segment that isn't in the workspace) instead of dropping it, so a bad filter raises an error rather than listing every contact: see the API changelog for 2026-12-03.
- `GET /email`, `GET /email/stats`, `GET /sms`, `GET /suppressions` and the webhook delivery logs refuse a filter value they can't apply the same way (a `422` naming the parameter; a `404` for a campaign, batch, contact, domain or organization workspace that isn't there) instead of dropping it, and `GET /email/stats` refuses a period that doesn't add up: see the API changelog for 2026-12-03.
- A `q` that is a whole email address or a whole E.164 number now matches that one exactly on `GET /contacts`, `POST /contacts/export`, `GET /email`, `GET /email/threads`, `GET /suppressions`, `GET /sms` and an SMS campaign's recipients, and the response's `Unitpost-Warning` header says so. To match part of an address or number, as before, search a fragment: the domain (`@acme.com`) or the part before the `@`, or fewer digits without the `+`.
- Every list answers an id filter that isn't in the workspace with a `404` (`GET /sms`, the email and SMS campaign lists, `GET /email/senders`, `GET /email/received`, `GET /logs` and an automation's runs), and a malformed or blank id filter with a `422` on every list (`GET /activity` included), so it raises an error instead of returning an empty list or every row: see the API changelog for 2026-12-03.

## 0.7.0

- `Automations` (new, `Client.Automations`): create, read, update,
  delete, validate, simulate, publish, pause, resume, unpublish, archive and unarchive
  automations (`atm_` ids), and list, read, enroll, preview, cancel, skip a
  wait of and retry their runs (`run_` ids). `ListRuns(ctx, id, params)`
  pages by run id (`"after"` / `"before"`) and `ListAllRuns(id, params)`
  iterates them. `Stats(ctx, id, params...)` counts an automation's runs by
  status and per block over a window (`"days"`), and
  `ListRunsForContact(ctx, contactIDOrEmail)` lists one contact's runs
  across every automation. `Create`, `Publish` and `Enroll` mint an
  idempotency key unless you pass `WithIdempotencyKey` (`Enroll` sends it as
  the body's `idempotency_key`, unless the body has one).
- `CancelRunsForContact(ctx, contactIDOrEmail, body)` stops one contact's live runs in every automation, or only
  in `automation_ids` (needs `automations:write`).
- `Events` (new, `Client.Events`): `Emit(ctx, body, opts...)` records a
  custom event for a contact (it mints the body's `idempotency_key` unless
  the body has one or you pass `WithIdempotencyKey`) and
  `ListDefinitions(ctx)` lists the event names and payload keys this
  workspace has sent.
- `Delete` removes an automation for good. To keep one restorable, call
  `Archive` instead (`POST /automations/{id}/archive`) and `Unarchive` to
  bring it back.
- `*Error` has `DocURL`, the API's `error.doc_url`: a link to the guide that explains the error and how to fix it (for example the rate-limits guide on a `429`). `Details` is now filled from `error.details` (it was always empty), so a `429` sending cap tells you which cap in `Details[i]["code"]`: `daily_quota_exceeded`, `monthly_quota_exceeded`, `risk_throttled`, and others.
- A `429` sending cap (`quota_exceeded`, which is also the account review's daily cap with `details[].code` `risk_throttled`, or `overage_cap_exceeded`) is returned at once instead of retried: it clears in hours, so a retry only repeated the answer after a wait. A request-rate `429` still retries.

## 0.6.0

- Set one custom field on many contacts: `Contacts.SetField(ctx, body, WithIdempotencyKey(...))` (`key`, `value`, (exactly one of `contact_ids` or `emails`, up to 1,000, or `segment_id`; `only_empty` keeps the values contacts already have). It answers the job (202); follow it with `Jobs.Get`. The SDK mints an idempotency key when you pass none, so a retry answers the same job. Needs `contacts:write` (a segment also `segments:read`).
- `Segments.AddMember` also takes a list (`{"contact_ids": [...]}` or `{"emails": [...]}`, up to 1,000), which answers each listed contact's membership and `added`.

## 0.5.0

- `OrganizationClient` gains `SharedPlan`: `Get`, `ListWorkspaces`, `AddWorkspace`, `UpdateWorkspace`, `RemoveWorkspace` (the organization's shared plan; adding and removing take an optional `WithIdempotencyKey`, or the SDK mints one). Reads need `organizations:read`; the three writes need `organizations:billing`. Buying, upgrading or ending the shared plan stays in the dashboard.
- SMS tags: `"tags": []map[string]any{{"name": …, "value": …}}` in `Sms.Send`'s body (up to 10) and the `"tag"` filter on `Sms.List` / `Sms.ListAll` (`tag` is `name:value`; several comma-separated must all match; received texts have none). `Sms` carries `Tags` (`SmsTagsItem`).
- `OrganizationClient` iterators: `Webhooks.ListAll`, `Webhooks.ListAllDeliveries(webhookID, …)` and `Usage.ListAll` (pages by `workspace_id`). The delivery log needs `organizations:write`.
- `SpendCaps` (new, ADR-0172): the workspace's monthly spend caps. `Get(ctx)` reads the SMS-purchase cap, its `max_cents` and what it counted this UTC month; `Update(ctx, body)` sets or clears it and needs `spend_caps:write`, which no key preset includes. A workspace its organization pays for answers `403 billed_by_organization`.
- `OrganizationClient` (new, ADR-0171): the second client, for an organization key (`ok_live_…`). `NewOrganization()` reads `UNITPOST_ORG_KEY` and `UNITPOST_ORGANIZATION_ID`; `NewOrganizationWithOptions(OrganizationOptions{...})` takes them explicitly. `Workspaces` (list, `ListAll`, create, get, update, close, restore), `WorkspaceKeys`, `Webhooks`, `Usage` and `PlanQuotes`, over the same transport, retries and errors as `Client`. `Client` has no organization methods.
- `Sms.AddContact(ctx, id)`, `Sms.ListJoinKeywords(ctx, numberID)`, `Sms.AddJoinKeyword(ctx, numberID, body)`, `Sms.RemoveJoinKeyword(ctx, numberID, keywordID)`: add a texter as a contact and manage text-to-join keywords.
- `SmsFailureCode` gains `sms_not_in_plan`: SMS wasn't on the plan when a text was due (the paid plan ended after its grace, or the plan is 100% discounted). Not charged.
- SMS numbers and registrations, start to finish (ADR-0160, 2026-11-12):
  `Sms.GetNumber(ctx, id)`, `Sms.ReleaseNumber(ctx, id, body, opts...)`
  (permanent), `Sms.Registrations.Get(ctx, id)`, `Sms.Registrations.Remove`
  (a 10DLC setup with no number) and `Sms.Registrations.Replace` (an approved
  brand registration).
- Files and SMS onboarding by API (ADR-0159, 2026-11-12):
  - `Files` (new): `List(ctx, params)` (`"purpose"` filters), `Create(ctx,
    body, opts...)`, `Get(ctx, id)`, `Delete(ctx, id)`. A file (`file_` id)
    is bytes handed to the API for one `purpose` (`sms_opt_in_evidence`,
    `sms_document`, `image`) from a `url`, base64 `data`, or an upload
    session, used by `file_id` and expiring after 24 hours.
  - `Sms`: a brand's documents (`ListBrandDocuments(ctx, brandID)`,
    `AddBrandDocument(ctx, brandID, body, opts...)`, `GetBrandDocument`,
    `RemoveBrandDocument`, and `BrandDocumentUrl`, a 5-minute signed link),
    and `ResubmitNumber(ctx, numberID, body, opts...)` for a toll-free
    verification carriers sent back.
  - `Sms.Registrations`: `Resubmit(ctx, id, body, opts...)` for a 10DLC
    campaign carriers sent back, and `RequestNumber(ctx, id, nil, opts...)`
    to retry a failed number whose fee is committed.
  - Every new write mints an Idempotency-Key unless you pass
    `WithIdempotencyKey`.
- `Error.Details` entries document the optional `"code"`, a
  machine-readable reason for the entry, such as the SMS skip word on `to`
  (`out_of_reach`).
- The SMS list takes `sender_id`, a number's `snum_…` id: that number's
  texts, both directions. A value it can't apply is ignored and named in the
  `Unitpost-Warning` response header; `Unitpost-Strict: true` refuses it.
- `Sms.Quotes` (new): `Create(ctx, body)`, `Get(ctx, id)` and `Confirm(ctx,
  id, body, opts...)` buy SMS carrier resources (`squote_` ids): register a
  10DLC brand, vet it, register a campaign, order a number. `Confirm` mints an
  Idempotency-Key unless you pass `WithIdempotencyKey`, so a retry can't buy
  twice. `Create` prices the order and binds what it buys (the brand's and
  program's content, the price) and returns `due_now_cents`, `monthly_cents`,
  `line_items` and a single-use `confirm_token` (`sqct_`), only in that
  response; a quote lasts 10 minutes and charges nothing. The confirm places
  the order at that price, or answers `409` when the price or content changed.
  It needs `sms:purchase`, which no key preset includes, and the workspace
  owner's monthly cap for SMS purchases by API (no cap set refuses it). Show
  the person the price and get their yes before confirming.
- `Logs.List(ctx, params)` (new `Client.Logs`): the workspace's API request
  log, newest first and cursor-paginated (`rlog_` ids). Each row is one call:
  `method`, `path`, `status`, `duration_ms`, `api_key_id` and its
  `request_id` (the `x-request-id`), never the caller's IP or a body; rows are
  kept 30 days. Filters: `"status"` (a code or `"2xx"`…`"5xx"`),
  `"api_key_id"`, `"method"`, `"path_prefix"`, `"request_id"`,
  `"created_after"`, `"created_before"`. It needs `apikeys:read`, which no key
  preset includes.
- Opt many contacts out of a topic at once: `Email.Topics.OptOut(ctx, id,
  body, WithIdempotencyKey(key))` and `Sms.Topics.OptOut(...)` (exactly one
  of `contact_ids` or `emails`, up to 1,000, or `segment_id`). They answer
  the job (202); follow it with `Jobs.Get`. The SDK mints an idempotency key
  when you pass none, so a retry answers the same job. There is no bulk
  opt-in. Needs `topics:write` (a segment also `segments:read`).
- `Sms.Registrations.List`, `Sms.TestDestinations.List`,
  `Sms.ConsentSetups.List`, `Sms.Billing.ListResources` and
  `Sms.MessagingPrograms.List` take an optional params map with `"limit"`,
  `"after"` and `"before"` (`List(ctx)` still compiles): the five lists are
  cursor-paginated, newest first.
- New response fields are optional in the models (the API always sends
  them): pointers with `omitempty`, nil when absent. Keyed struct literals
  written against 0.4.0 still compile.
- The activity log, an API key's usage, several topic preferences at once and
  list search. `Workspace.ListActivity(ctx, params)` and
  `ListAllActivity(params)`: the workspace's activity log, newest first
  (cursor-paginated on `act_` ids): what changed, when, who (`actor.name`)
  and, for a change over the API, MCP or Ask Unit, how (`actor.via`, with the
  API key). Narrow it with `"subject"` (and `"subject_id"`), `"contact_id"`,
  `"campaign_id"`, `"q"` and `"channel": "email"` (an unknown key is a `422`).
  It needs `activity:read`. `ApiKeys.Usage(ctx, id)`: a key's requests in the
  last 24 hours (`requests_24h`, `client_errors_24h`, `server_errors_24h`,
  `rate_limited_24h`) and `last_used_at`. `ApiKeys.List` now also works with
  an API key or an MCP sign-in (it was dashboard-session only); with one,
  `List` and `Usage` need `apikeys:read`. Creating and revoking keys stay in
  the dashboard. No key preset includes `activity:read` or `apikeys:read`.
  `Email.Topics.UpdateTopics(ctx, contactID, {"topics": [{"topic_id": ...,
  "subscribed": ...}]})` (`PATCH /contacts/{id}/topics`, up to 50) changes
  several of a contact's preferences at once, leaves the others as they are,
  and answers the list (`"object": "list"`, `"data"`); `SetTopic` is
  unchanged. `Email.List` / `ListAll` take `"q"` (an
  exact recipient, or part of the subject or the sender), `"source"` (`api`,
  `smtp`, `test`, `batch`, `campaign` or `reply`) and `"outcome"`
  (`delivered`, `opened`, `clicked`, `unsubscribed`, `bounced`, `complained`,
  `failed` or `pending`; with `"campaign_id"`, who opened or clicked it).
  `Sms.List` / `ListAll` take `"q"` (the message text, or 3 or more digits of
  either number) and `"type"` (`transactional` or `marketing`). A `q`,
  `source`, `outcome` or `type` value the API can't apply is ignored and named
  in the `Unitpost-Warning` response header; `Unitpost-Strict: true` refuses
  it.
- List filters and a stats period. `Suppressions.List` / `ListAll` take `"q"`
  (part of the address), `"reason"`, `"created_after"` and `"created_before"`
  (`"scope"` stays, deprecated). `Webhooks.ListDeliveries` /
  `ListAllDeliveries` take `"status"` (comma-separated, e.g.
  `"failed,exhausted"`) and `"event_type"`. `Email.Stats` keeps `"days"` and
  takes a period instead: `"from"` / `"to"`, with `"grain"` (`5m`, `1h` or
  `1d`) and `"tz"` for `series`, the send volume per bucket, and `"domain_id"`
  for one sending domain. These lists ignored the filters before, so a value
  the API can't apply is ignored and named in the `Unitpost-Warning` response
  header; `Unitpost-Strict: true` refuses it. Responses: `Webhooks.Get` adds
  `backlog` (`queued`, `failed`: what a flush would send); `Email.Stats` adds
  the permanent and transient bounces, `suppressed`, `unsubscribed`,
  `rates.unsubscribe`, `domain_id`, `from`, `to` and `series`; topics add
  `subscriber_count` and `unsubscribed_count`; `Usage.Get` adds the plan's
  `limits` and `features`.
- Who is calling, an email's events, a received email's original and
  template rendering. `Workspace.Whoami(ctx)`: the workspace, the credential
  (an API key or an OAuth sign-in, never its secret), its `capabilities` and
  the workspace's rate limit; any valid credential may call it, so call it
  first to see what a key may do. `Email.ListEvents(ctx, id, params)`
  (`"limit"`, `"after"`, `"before"`): one email's delivery events, oldest
  first, with each event's detail under the webhook's names
  (cursor-paginated on `emev_` ids; no `ListAll`).
  `Email.ReceivedRaw(ctx, id)`: a signed URL (about 5 minutes) to a received
  message's original `.eml`, the way to read a body over 256 KB; a copy of
  your own send is a `403`. `Email.Templates.Render(ctx, id, body)`
  (`{"variables": ..., "subject": ..., "contact_id": ...}`, or `nil`): the
  subject, HTML and text a send would carry, and its `missing_variables`; it
  sends and stores nothing, so it takes no idempotency key. `ListEvents` and
  `ReceivedRaw` need `emails:read`; `Render` needs `templates:read`.
- SMS brands and registrations. On `Sms`:
  `CreateBrand(ctx, body, opts...)`, `GetBrand(ctx, id)` and
  `UpdateBrand(ctx, id, body)` (send `{"archived": ...}` alone to archive or
  restore). A new resource on `Sms`: `Sms.Registrations.List(ctx)`, which is
  cursor-paginated (no `ListAll`). Creating a brand is free and makes no
  carrier call; its tax id is write-only (read back as
  `tax_id_on_file`), and a locked brand refuses carrier-field edits with
  `409 brand_locked`. The reads need `sms:read`; the brand writes need
  `sms:manage`. Registering a brand with carriers (a paid step), ordering
  numbers and a brand's documents stay in the dashboard.
- SMS setup. On `Sms.Templates`: `Usage(ctx, id)` and
  `TestSend(ctx, id, body, opts...)`. Four new resources on `Sms`:
  `Sms.MessagingPrograms.List(ctx[, params])` (`{"archived": "true"}` includes
  archived ones), `Create(ctx, body, opts...)`, `Get(ctx, id)`,
  `Update(ctx, id, body)`, `Delete(ctx, id)` (it archives) and
  `Duplicate(ctx, id, opts...)`; `Sms.TestDestinations.List(ctx)` and
  `Delete(ctx, id)`; `Sms.ConsentSetups.List(ctx)`; and
  `Sms.Billing.ListResources(ctx)`. These four lists are cursor-paginated (no
  `ListAll`). A test text goes only to the simulator or a verified test
  number, and is billed like any text. The reads need `sms:read`
  (`Usage` needs `templates:read`); the test send needs `sms:send`; the
  program writes and removing a test number need `sms:manage` (FULL keys have
  it, SENDING keys don't). Ordering numbers, sender
  registrations and payments stay in the dashboard.
- Brand Kit writes and imports on `BrandKits`: `BrandKits.Create(ctx, body)`,
  `BrandKits.Update(ctx, id, body)`, `BrandKits.Delete(ctx, id)`,
  `BrandKits.Reset(ctx, id)`, `BrandKits.SetDefault(ctx, id)` and
  `BrandKits.AddGraphic(ctx, id, body)`; `BrandKits.Import(ctx, body)`,
  `BrandKits.GetImport(ctx, id)`,
  `BrandKits.AcceptImport(ctx, id, body)` (nil sends `{}`) and
  `BrandKits.CancelImport(ctx, id)`. An import builds a profile from a website
  (`url`) or the brand's own words (`text`) in the background (`202`; follow
  it with `GetImport`). By default it is applied when it lands; with
  `"review": true` it stops at a proposal for `AcceptImport`. Deleting the
  last profile is a `409` (reset it instead). `AddGraphic` brings an image
  from a public https URL into the image library and pins it. The writes, and
  starting, accepting or canceling an import, need the `branding:write`
  capability, which no key preset grants: tick it on the key. The reads stay
  `templates:read`.
- Three new resources. Image library: `LibraryImages.List(ctx, params)`,
  `LibraryImages.ListAll(params)`,
  `LibraryImages.Create(ctx, body, opts...)`, `LibraryImages.Get(ctx, id)`,
  `LibraryImages.Update(ctx, id, body)` and
  `LibraryImages.Delete(ctx, id)` / `ForceDelete(ctx, id)`. Branding: `Branding.Get(ctx)`,
  `Branding.Update(ctx, body)`, `Branding.SetLogo(ctx, body)` and
  `Branding.RemoveLogo(ctx)`.
  Workspace: `Workspace.Update(ctx, body)`, `Workspace.SetImage(ctx, body)`
  and `Workspace.RemoveImage(ctx)`. The library holds the images a template
  embeds: an image's `path` (`/img/…`) goes in a template's `<Image src>`.
  `Create` uploads from a public https `url` or base64 `data` (PNG, JPEG,
  GIF or WebP, up to 5 MB) and takes `WithIdempotencyKey`, minted when you
  don't pass one, so a retried upload stores one image. Deleting an image
  that a template, a campaign or sent mail uses is a `409` `resource_in_use`
  unless you pass `force` set to `true` (sent as `?force=true`). `Branding`
  is the look of marketing emails' footer and the hosted unsubscribe page,
  as Settings → Brand shows it (`null` restores a default). `Workspace`
  renames the workspace and sets its image. `RemoveLogo` and `RemoveImage`
  answer the updated object. The branding writes and every `Workspace` call
  need the `branding:write` capability, which no key preset grants: tick it
  on the key.
- Jobs: `Jobs.List(ctx, params)`, `Jobs.Cancel(ctx, id)`,
  `Jobs.Retry(ctx, id)` and `Jobs.Download(ctx, id)`. Contacts:
  `Contacts.Export(ctx, body)` (the filters of `Contacts.List`; nil exports
  every contact). Segments: `Segments.Preview(ctx, id)`,
  `Segments.PreviewFilter(ctx, body)`, `Segments.AllContacts(ctx)` and
  `Segments.UpdateMember(ctx, id, contact, body)`.
  `Export` starts a background job that writes a CSV of every contact, or
  of the ones the filters match (one export at a time: another while it runs
  is a `409`); follow it with `Jobs.Get`, then `Jobs.Download` gives a signed URL to
  the file that expires in 5 minutes. `Jobs.List` lists your background jobs;
  `Cancel` stops a queued or running one, and `Retry` resumes a `FAILED`
  one from where it stopped. `Preview` and `PreviewFilter`
  count who a saved segment or an unsaved filter reaches and how many of them
  a campaign would mail; nothing is saved. `AllContacts` returns the
  managed "All subscribed contacts" segment, made the first time you ask.
  `UpdateMember` opts a member out of a static segment's sends, or back
  in, without removing it. None of these takes an idempotency key.
- Webhooks: `Webhooks.ReplayDelivery(ctx, id, deliveryID)` and
  `Webhooks.Flush(ctx, id, body)`. Email:
  `Email.Retry(ctx, id, WithIdempotencyKey(key))` and
  `Email.ListBatches(ctx, params)`. Domains: sender addresses with
  `Email.Domains.ListSenders(ctx, params)`, `CreateSender(ctx, body)`,
  `GetSender(ctx, id)`, `UpdateSender(ctx, id, body)` and
  `DeleteSender(ctx, id)`.
  `ReplayDelivery` delivers one event again with the same event id, and `Flush`
  delivers the deliveries held while a webhook was suspended (with
  `include_failed`, also the ones that failed for good); both need the
  webhook enabled (`409` otherwise). `Retry` sends a failed email again on
  the same id (an email that can't be retried is a `409` saying why); it
  sends real email, so it takes an idempotency key and generates one when you
  don't pass it. `ListBatches` lists your batch sends with the same
  rollup as `GetBatch`. A
  sender is a saved From address on one of your domains; saving a mailbox
  that is already saved there is a `409`.
- Email templates:
  `Email.Templates.Duplicate(ctx, id, body, WithIdempotencyKey(key))`,
  `Email.Templates.FromLibrary(ctx, body, WithIdempotencyKey(key))`,
  `Email.Templates.Usage(ctx, id)`,
  `Email.Templates.ListVersions(ctx, id, params)` and
  `Email.Templates.RestoreVersion(ctx, id, version)`.
  `Duplicate` copies a template into a new draft, and `FromLibrary` adds a
  gallery email as a draft Design template (the ones marked for paid plans are
  `403 limit_reached` on the free plan); both take an idempotency key and
  generate one when you don't pass it. `Usage` says what uses a template and
  whether an edit would be accepted now. `ListVersions` pages by version
  number: pass the last row's `version` as `after`. `RestoreVersion` puts a
  version back and is refused with `409` while a live campaign renders the
  template.
- Inbox conversations: a new `Email.Threads` resource with
  `List(ctx, params)`, `Get(ctx, id)`, `Delete(ctx, id)` and
  `Reply(ctx, id, body, WithIdempotencyKey(key))`. A conversation is a
  received message plus the replies and forwards sent from it, as Emails →
  Received shows them. `List` pages with `next_cursor` (pass it as `after`; it
  is not a row id); `Delete` erases the received messages for good. `Reply` replies, replies all or forwards one
  received message and sends real email, so it takes an idempotency key and
  generates one when you don't pass it.
- Email campaigns: `Email.Campaigns.Stats(ctx, id)`,
  `Email.Campaigns.ListStats(ctx, ids)`,
  `Email.Campaigns.ListRecipients(ctx, id, params)`,
  `Email.Campaigns.ListAffected(ctx, id)`,
  `Email.Campaigns.RemoveAffected(ctx, id)` and
  `Email.Campaigns.RequestReview(ctx, id)`. SMS campaigns:
  `Sms.Campaigns.ListRecipients(ctx, id, params)`. `Stats` reads a campaign's
  results: delivered, unique opens and clicks, unsubscribes, bounces,
  complaints and their rates. `ListStats` reads them for up to 100 campaigns
  at once. On an email campaign, `ListRecipients` lists who a send now would
  reach and why any other member would be left out; pass the page's
  `next_cursor` as `after` for the next page. After an automatic quality
  pause, `ListAffected` lists the hard-bounced and complained addresses,
  `RemoveAffected` takes them out of the campaign's static segment, and
  `RequestReview` asks for the review a repeat pause needs before `Resume`.
  Both are safe to repeat: a second call removes no one and notifies no one.
  On an SMS campaign, `ListRecipients` lists how each recipient fared, with
  `skipped_by_reason` counts for the whole campaign.
- Contacts: `Contacts.Addresses(ctx, idOrEmail)`,
  `Contacts.Activity(ctx, idOrEmail, params)`,
  `Contacts.ListSegments(ctx, idOrEmail)` and
  `Contacts.RetryImport(ctx, id)`. SMS:
  `Sms.RequestSmsOptIn(ctx, contactID, body, opts...)`. `RequestSmsOptIn`
  texts the contact a request to reply YES to confirm
  marketing texts. It sends a real text, so it sends the idempotency key you
  pass, or one it makes up, and a retry returns the same text instead of
  sending another.
- Contacts carry `phone`, their SMS number in E.164, on create, update and
  read. `null` on update removes the number only with the `Unitpost-Strict: true` header; without it the number is kept and the response warns. Setting it records no SMS
  consent: record that with `Sms.RecordSmsConsent`.
- `Contacts.List` / `Contacts.ListAll` take `q`, `status` (`subscribed` |
  `unsubscribed`), `phone` (`has` | `none`), `segment_id` and
  `segment_subscription` (`subscribed` | `opted_out`) in `params`;
  `Email.List` / `Email.ListAll` take `to` and `contact_id`.
- Email and SMS campaigns: `Unschedule(ctx, id)` and `Duplicate(ctx, id, body, opts...)`. Unschedule moves a scheduled campaign
  back to a draft; duplicate copies a campaign into a new draft. Duplicate
  sends the idempotency key you pass, or one it makes up, so a retry returns
  the same copy instead of making a second one.
- The campaign update model takes `name`, `subject`, `from`, `preview_text`,
  `template_id` and `segment_id`: the API now edits these on a draft.
- The email campaign and segment lists take the optional `archived` query
  parameter (`archived=true` lists archived rows).
- The API now answers `422` for a misnamed send time (`send_at`,
  `scheduledAt` on SMS, …) on sends and campaign writes, instead of sending at
  once or dropping it. Use `scheduled_at`.
- Campaign create's `403` now says which refusal it is: `limit_reached` for
  the plan's contact limit, `domain_not_found` / `domain_blocked` /
  `domain_not_verified` for the sender (it was always `domain_not_verified`).
  Read `error.code` to tell them apart.
- Domains: the update model takes `capabilities` (`{ receiving: "enabled" |
  "disabled" }` turns receiving on or off), and domain reads carry
  `capabilities` and a `receiving` object (status, the MX record to publish,
  the last checks).
- A `429` whose `Retry-After` is an HTTP date now waits until that date
  (capped at 20 s); only the seconds form was read before, so a date fell back
  to the jittered backoff. `Retry-After: 0` now retries at once.

## 0.4.0

The release this changelog starts from. Earlier changes are in the git history
(tags `sdk-go-v*`).
