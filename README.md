# unitpost-go

Official Unitpost SDK for Go.

```bash
go get github.com/unitpostcom/unitpost-go
```

```go
client := unitpost.New() // reads UNITPOST_API_KEY
data, err := client.Email.Send(ctx, map[string]any{
    "from": "Acme <team@acme.com>",
    "to":   "user@example.com",
    "html": "<p>Hi</p>",
})
```

`client.Sms` is the SMS channel (Send, Get, List, Brands, Numbers, contact SMS consent). Available on paid plans: on the free plan `Send` returns a `403` with code `limit_reached`, while the reads keep working.

`client.Automations` builds and runs automations, event-driven journeys (`atm_` ids), and their runs (`run_` ids): `List`, `ListAll`, `Create` (from a graph or a `blueprint`; takes `WithIdempotencyKey`), `Get`, `Update`, `Delete`, `Blueprints`, `Catalog`, `Validate`, `Simulate` (a dry run, nothing sent), `PublishPreview`, `Publish` (takes `WithIdempotencyKey`), `Pause`, `Resume`, `Unpublish`, `Archive` (runs in progress canceled, deleted at `delete_after` unless unarchived), `Unarchive`, `Stats`; runs: `ListRuns`, `ListAllRuns`, `ListRunsForContact`, `GetRun`, `Enroll` (takes `WithIdempotencyKey`), `PreviewEnrollment`, `CancelRun`, `CancelRuns`, `CancelRunsForContact`, `SkipWait`, `RetryRun`, `RetryFailedRuns`. Writes that can send need `automations:publish`. `client.Events` is custom events: `Emit` (needs `events:emit`, which a Sending key created before automations launched doesn't have; takes `WithIdempotencyKey`) starts the automations that listen for it, and `ListDefinitions` lists the event names and payload keys seen.

`client.ContactTags` manages contact tags (`List`, `ListAll`, `Create`, `Get`, `Update`, `Delete`); `client.Contacts` reads and changes one contact's tags (`ListTags`, `UpdateTags`), adds and removes tags on up to 1,000 contacts or a whole segment (`SetTags`, a background job), and lists a contact's orders from connected stores (`ListOrders`). `client.Products` and `client.Collections` search the stores' catalog (`Search`). `client.Segments` lists ready-made segments (`ListStarters`); `client.Events` records up to 500 events in one call (`EmitBatch`); `client.Sms` says whether the workspace can text a country now (`Readiness`). Connected stores and revenue attribution: `client.Integrations` (`Connections`, `Deliveries`, `Imports`) and `client.Attribution` (`Settings`, `Report`, and `List`, `ListAll`, `Get` for the orders behind the figures).

`client.Contacts.CheckEmail` tells whether an email address is real (UnitGuard), and `client.Contacts.Checks` checks many contacts (`Create`, `Start`, `Get`, `List`, `ListAll`, `Cancel`): creating a check counts and prices it for free, starting it costs money.

`client.Email.Campaigns.SendWith` sends a campaign over several days when its body has `pace`, `client.Email.Campaigns.ListParts` reads the parts with their results, and `client.Email.Campaigns.ChangePace` changes the ones that wait. `client.Email.Campaigns.ChangeTemplate` gives the people who still wait another template, and `client.Email.Campaigns.CreateFollowUp` makes a follow-up for people who joined after the campaign.

`client.Email.Deliverability.Get` reads how one sending domain's mail is arriving: its score, what to do first, each mail provider and how many emails it can safely send today (advice, nothing is refused above it). `client.Email.Deliverability.Warmup.Update` turns its warmup on or off, and `client.Email.Deliverability.Todos.Update` hides one of its to-dos for a while or brings it back. `client.Email.Deliverability.LeaveOut.Update` chooses whom your marketing leaves out because of the address, and `client.Email.Deliverability.Providers.Get` reads one mail provider in detail. `client.Email.Deliverability.Gmail.Update` connects Google's own numbers for a domain. All of them are in beta: fields may be added, none is removed without notice.

## Organization keys

A platform that gives each of its customers a workspace uses an organization key (`ok_live_…`) with the second client, `OrganizationClient`. It takes the key and the organization's id (`org_…`), and reads `UNITPOST_ORG_KEY` and `UNITPOST_ORGANIZATION_ID` when you leave them out (like `New`, it panics with a `*unitpost.Error`, code `missing_api_key` or `missing_organization_id`, when one is missing):

```go
org := unitpost.NewOrganizationWithOptions(unitpost.OrganizationOptions{
    APIKey:         os.Getenv("UNITPOST_ORG_KEY"),
    OrganizationID: os.Getenv("UNITPOST_ORGANIZATION_ID"),
})

ws, err := org.Workspaces.Create(ctx, map[string]any{"name": "Acme Bakery", "external_id": "cust_42"})
minted, err := org.WorkspaceKeys.Create(ctx, ws.(map[string]any)["id"].(string), map[string]any{"name": "Production", "scope": "sending"})

// Work inside that workspace with its own key.
acme := unitpost.NewWithOptions(unitpost.Options{APIKey: minted.(map[string]any)["key"].(string)})
```

| Field | Covers |
| --- | --- |
| `Workspaces` | `List` (`external_id` filter), `ListAll`, `Create` (takes `WithIdempotencyKey`), `Get`, `Update`, `Close`, `Restore` |
| `WorkspaceKeys` | `Create(ctx, workspaceID, body)`: mint a workspace key; the secret is in that answer only |
| `Webhooks` | The organization's endpoints (events from every workspace, each with `workspace_id` and `external_id`): `List`, `ListAll`, `Create`, `Get`, `Update`, `Delete`, `RotateSecret`, `Test`, `ListDeliveries` (needs `organizations:write`), `ListAllDeliveries`, `ReplayDelivery`, `Flush`, `Verify` |
| `Usage` | `List` (`"period"`), `ListAll`: usage per workspace for its billing period |
| `PlanQuotes` | Change a workspace's plan: `Create` prices it, `Get`, `Confirm` applies and charges it (takes `WithIdempotencyKey`) |
| `SharedPlan` | The organization's shared plan: `Get`, `ListWorkspaces`, `AddWorkspace`, `UpdateWorkspace` (its cap), `RemoveWorkspace` (adding and removing take `WithIdempotencyKey`) |

Each client takes one kind of key: the organization client only calls `/organizations/{id}/…` routes, and the API answers `401` to an organization key on any other route. An Owner or Admin makes the key in the dashboard under Organization → API.

## Idempotency

`Email.Send`, `Email.Batch` and `Sms.Send` always carry an `Idempotency-Key`: the SDK mints one per call so its own automatic retries can never send twice. Pass your own key to dedupe across separate calls (for example a job retried after your process crashed): the API replays the first result for the same key for 24 hours instead of sending again.

```go
client.Email.Send(ctx, body, unitpost.WithIdempotencyKey("order-1234-receipt"))
client.Email.Batch(ctx, emails, unitpost.WithIdempotencyKey("digest-2026-10-24"))
client.Sms.Send(ctx, sms, unitpost.WithIdempotencyKey("otp-5678"))
```

## Retries

Transient failures are retried automatically: `429`, `5xx` and transport errors (timeouts, network failures) are retried up to 2 times by default (3 attempts in all). When the error response carries a `Retry-After` header (a `429` always does), the client waits that long, read as seconds or an HTTP date and capped at 20 seconds. Otherwise it waits with exponential backoff and full jitter: a random time up to 500 ms × 2^attempt, also capped at 20 seconds. A cancelled `ctx` ends the wait. Client errors (`401`/`403`/`404`/`409`/`422`) are never retried. A `429` that is a sending cap (`quota_exceeded`, which is also the account review's daily cap with `details[].code` `risk_throttled`, or `overage_cap_exceeded`) is returned at once, not retried: it clears in hours, not seconds. When the retries run out, the returned `*unitpost.Error` carries the server's `Retry-After` as `RetryAfterSeconds` (whole seconds, rounded up; `nil` when the response sent none), so you can schedule the next try.

Only requests that are safe to replay are retried: `GET`s and writes that carry an idempotency key (`Email.Send`, `Email.Batch` and `Sms.Send` always do, see above). Any other write without a key is sent once.

The retry count is the only setting; the delays are fixed. `MaxRetries` applies when `MaxRetriesSet` is true:

```go
// No retries at all.
client := unitpost.NewWithOptions(unitpost.Options{MaxRetries: 0, MaxRetriesSet: true})
```

## Pagination

List endpoints are cursor-paginated. `list` returns one page; the iterator below walks every page, following `has_more` with the last row's `id` as the next `after` cursor. Filters you pass ride along on every page.

```go
p := client.Contacts.ListAll(map[string]string{"limit": "100"})
for p.Next(ctx) {
    contact := p.Current() // map[string]any
    fmt.Println(contact["email"])
}
if err := p.Err(); err != nil { /* *unitpost.Error */ }
```

## Start an automation from your app

An automation is a journey (a trigger, then waits, branches and sends) that you build once. Your backend then starts it for each contact by emitting the event it listens for, and its runs show what happened to each one. Drafts, validation and dry runs never send; publishing makes it live. Emitting needs a key with `events:emit` (a Sending key created before automations launched doesn't have it: create a new one), and publishing needs `automations:publish`.

```go
client := unitpost.New() // reads UNITPOST_API_KEY
ctx := context.Background()

// 1. Build it once: a draft from a blueprint, checked, then published.
created, err := client.Automations.Create(ctx, map[string]any{
    "name":      "Abandoned cart",
    "blueprint": "abandoned-cart", // Automations.Blueprints lists each one and its params
    "blueprint_params": map[string]any{
        "from":              "Acme <hello@mail.acme.com>", // an address on a verified domain
        "template_reminder": "tmpl_...",                  // the reminder's template
    },
})
if err != nil {
    log.Fatal(err)
}
id := created.(map[string]any)["id"].(string)

check, _ := client.Automations.Validate(ctx, id, nil)
if c, _ := check.(map[string]any); c["ok"] != true {
    fmt.Println(c["errors"]) // each with code, node_id and path
}

client.Automations.Publish(ctx, id, nil) // live: from now on it can send

// 2. Your backend emits the event. Every live automation listening for it starts a run.
client.Events.Emit(ctx, map[string]any{
    "name":  "cart.updated",
    "email": "jane@example.com",
    "data":  map[string]any{"cart_url": "https://shop.acme.com/cart/42"},
})

// 3. See the runs, and why one failed.
failed, _ := client.Automations.ListRuns(ctx, id, map[string]string{"status": "failed"})
runs, _ := failed.(map[string]any)["data"].([]any)
for _, r := range runs {
    runID := r.(map[string]any)["id"].(string)
    run, _ := client.Automations.GetRun(ctx, runID)
    steps, _ := run.(map[string]any)["steps"].([]any)
    for _, s := range steps {
        if step := s.(map[string]any); step["error"] != nil {
            fmt.Println(runID, step["node_id"], step["error"])
        }
    }
    // Once the cause is fixed: client.Automations.RetryRun(ctx, runID)
}
```

The CLI does the same: `unitpost automations create --body @automation.json`, `unitpost automations validate <id>`, `unitpost automations publish <id>`, `unitpost events emit --name cart.updated --email jane@example.com`, `unitpost automations list-runs <id> --status failed` and `unitpost automations get-run <run_id>`.

## Receive a text and answer it

US toll-free, 10DLC and Canadian numbers take replies (`two_way` is true on `client.Sms.Numbers`). Subscribe a webhook to `sms.received`, skip STOP and texts Unitpost already answered, read the conversation with `participant`, and answer without `from` so the reply leaves from the number they texted.

New endpoints get their events in batches, `{ batch_id, events }` with up to 100 events a request, unless you create them with `batched: false`. `unitpost.WebhookEvents` gives a verified request's events as a list for either format.

```go
// Your webhook endpoint, subscribed to sms.received.
func onWebhook(client *unitpost.Client) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        raw, _ := io.ReadAll(r.Body) // the RAW body
        payload, err := client.Webhooks.Verify(string(raw), os.Getenv("UNITPOST_WEBHOOK_SECRET"), r.Header, 0) // whsec_…; 0 = 300s tolerance
        if err != nil {
            http.Error(w, "bad signature", http.StatusBadRequest)
            return
        }
        for _, event := range unitpost.WebhookEvents(payload) {
            e, _ := event.(map[string]any)
            reply, _ := e["data"].(map[string]any)
            if e["type"] != "sms.received" || reply["keyword"] == "OPT_OUT" || reply["auto_replied"] == true {
                continue // not a reply, STOP, or already answered
            }
            from, _ := reply["from"].(string)
            body, _ := reply["body"].(string) // empty when the reply carried no text

            // The whole conversation with this person, both directions, newest first.
            // Other filters: direction, status, from, to, contact_id, campaign_id,
            // created_after, created_before.
            history, _ := client.Sms.List(r.Context(), map[string]string{"participant": from, "limit": "20"})
            answer := yourAgent(history, body)

            // No "from": the answer goes out from the number they texted.
            client.Sms.Send(r.Context(), map[string]any{"to": from, "body": answer})
        }
    }
}
```

Docs: https://www.unitpost.com/docs
