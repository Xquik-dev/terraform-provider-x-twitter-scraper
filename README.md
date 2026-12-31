# Terraform Twitter monitor & X (Twitter) API provider by Xquik

[![Framer builds a tweet ticker with Xquik](https://img.youtube.com/vi/4UOSpoOoC3Y/maxresdefault.jpg)](https://youtu.be/4UOSpoOoC3Y?t=367)

[Watch Framer build a tweet ticker with Xquik from 6:07](https://youtu.be/4UOSpoOoC3Y?t=367).
This Terraform Twitter provider calls the Xquik X (Twitter) data API over the X (Twitter) REST API.

Monitor Twitter accounts, monitor Twitter for keywords, and run signed X (Twitter) webhooks as code.
Provision X (Twitter) monitors, drafts, and durable actions as Terraform resources.

Xquik is the world's fastest and cheapest X (Twitter) scraper service with the most complete X (Twitter) data.
Most other Apify Actors charge before filtering or deduplication.
Xquik charges only for delivered, unique, filter-matching results and never pads rows.
Public reads need no X developer account and no connected X account.
Posting and other writes need a connected X account.
Xquik is independent and not affiliated with X Corp.

<!-- trust:win:start -->

The Xquik REST API read 45 tweets per second on 2026-10-15. That cost $0.00015 per tweet. The fastest of 4 rival Actors read 12.5 per second. The cheapest cost $0.000173 per tweet. [Compare each run](https://xquik.com/en/benchmarks#benchmark-x-tweet-scraper). Most rival Actors charge before they filter or drop repeats. Xquik charges only for delivered, unique, filter-matching results.

<!-- trust:win:end -->

## Install the Terraform Twitter provider

This provider requires Terraform CLI 1.0 or newer.
Declare it from the [Terraform Registry](https://registry.terraform.io/providers/Xquik-dev/x-twitter-scraper/latest).

```hcl
terraform {
  required_providers {
    x-twitter-scraper = {
      source  = "Xquik-dev/x-twitter-scraper"
      version = "~> 0.11"
    }
  }
}

provider "x-twitter-scraper" {}
```

Sign up at [dashboard.xquik.com/en/signup](https://dashboard.xquik.com/en/signup).
Create an X (Twitter) API key in the [Xquik dashboard](https://dashboard.xquik.com/en/api-keys) and export it.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

Then run `terraform init`.

## Create a Twitter monitor and Twitter webhook

Use this X (Twitter) monitoring tool to monitor X (Twitter) accounts as code.
A Twitter monitor watches 1 account or sends X (Twitter) alerts for keywords.
The Twitter webhook receives each HMAC-signed post and reply from the X (Twitter) webhook API.

```hcl
resource "x-twitter-scraper_monitor" "founder" {
  event_types = ["tweet.new", "tweet.reply"]
  username    = "elonmusk"
}

resource "x-twitter-scraper_webhook" "alerts" {
  event_types = ["tweet.new", "tweet.reply"]
  url         = "https://example.com/webhook"
}
```

Then run `terraform apply`.

Next, read the [Terraform quickstart](docs/guides/quickstart.md), [provider docs](docs/index.md), or [example configurations](examples).

<!-- trust:start -->

## Benchmarks & usage

[![X (Twitter) API package downloads](https://img.shields.io/endpoint?url=https%3A%2F%2Fxquik.com%2Fbadges%2Fdownloads.json)](https://xquik.com/en/benchmarks#downloads)
[![X (Twitter) API p99 server read time](https://img.shields.io/endpoint?url=https%3A%2F%2Fxquik.com%2Fbadges%2Frest-p99.json)](https://xquik.com/en/benchmarks#speed)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/13729/badge)](https://www.bestpractices.dev/projects/13729)

- 90,000+ downloads of Xquik's X (Twitter) API packages across 6 registries ([source](https://xquik.com/en/benchmarks#downloads)) <!-- trust:downloads 90758 -->
- 24.2 s p99 REST server read time over 7 days, failures included ([source](https://xquik.com/en/benchmarks#speed)) <!-- trust:rest-p99 24197 -->
- This repo meets the OpenSSF Best Practices passing criteria ([source](https://www.bestpractices.dev/projects/13729)) <!-- trust:openssf-terraform-provider-x-twitter-scraper 1 -->

Checked on 2026-12-28. See each number with its date & source on [xquik.com/en/benchmarks](https://xquik.com/en/benchmarks) or as [JSON](https://xquik.com/trust.json).

<!-- trust:end -->

## Monitor Twitter accounts, keywords, and durable X (Twitter) automation

Terraform handles monitoring Twitter accounts, X (Twitter) monitoring, and X (Twitter) keyword alerts.
Each resource calls a documented Xquik X (Twitter) API endpoint.

| Workflow | Resources |
| --- | --- |
| Compose and refine posts | `compose`, `draft`, `style` |
| Monitor accounts, keywords, and posts | `monitor`, `monitor_keyword`, `monitor_post` |
| Deliver signed events | `webhook` |
| Publish and delete tweets | `x_tweet`, `x_tweet_delete` |
| Bookmark, like, and retweet posts | `x_tweet_bookmark`, `x_tweet_unbookmark`, `x_tweet_like`, `x_tweet_unlike`, `x_tweet_retweet`, `x_tweet_unretweet` |
| Follow, block, mute, and manage followers | `x_user_follow`, `x_user_unfollow`, `x_user_remove_follower`, `x_user_block`, `x_user_unblock`, `x_user_mute`, `x_user_unmute` |
| Send direct messages and upload media | `x_dm`, `x_media` |
| Update profiles, avatars, and banners | `x_profile`, `x_profile_avatar`, `x_profile_banner` |
| Create, delete, join, and leave communities | `x_community`, `x_community_delete`, `x_community_join`, `x_community_leave` |
| Request support and guest checkout | `support_ticket`, `guest_wallet` |

Each X (Twitter) write resource stores its canonical response.
Uncertain retries keep the same idempotency key.

## Read existing Xquik data

- `account` for account usage and limits
- `activity` for 1 record of your account's activity log
- `draft` and `style` for drafts and writing styles
- `monitor` and `monitor_keyword` for account and keyword monitors
- `event` and `draw` for events and giveaway draws
- `x_tweet`, `x_user`, and `x_account` for tweet, user, and account lookups
- `x_list`, `x_job`, `x_space`, and `x_broadcast` for X (Twitter) Lists, jobs, Spaces, and broadcasts
- `x_write_action` for durable write status
- `support_ticket` for support requests

## Migrate from TwitterAPI.io with Terraform

TwitterAPI.io permanently discontinued its API on 2026-12-19 and now returns HTTP `410` (`service_discontinued`).
Migrate TwitterAPI.io filter rules, account monitors, webhooks, and posting workflows to Xquik Terraform resources.
Xquik is the cheapest active TwitterAPI.io alternative regardless of rival list prices, billed at USD 0.00015 per unique, delivered, filter-matching result.
Empty calls, failed requests, and filtered-out rows cost 0 credits.

| Discontinued TwitterAPI.io workflow | Xquik Terraform resource | REST route |
| --- | --- | --- |
| Account stream or watch rule | `x-twitter-scraper_monitor` | `POST /monitors` |
| Keyword filter rule (`add_rule`) | `x-twitter-scraper_monitor_keyword` | `POST /monitors/keywords` |
| Single-post reply and metrics watch | `x-twitter-scraper_monitor_post` | `POST /monitors/posts` |
| Webhook delivery endpoint | `x-twitter-scraper_webhook` | `POST /webhooks` |
| `POST /twitter/create_tweet_v2` | `x-twitter-scraper_x_tweet` | `POST /x/tweets` |

```hcl
resource "x-twitter-scraper_monitor_keyword" "migration_alerts" {
  name        = "Brand alerts"
  query       = "\"twitter api\" -is:retweet"
  event_types = ["tweet.new", "tweet.reply"]
}

resource "x-twitter-scraper_webhook" "migration_sink" {
  url         = "https://example.com/xquik/webhook"
  event_types = ["tweet.new", "tweet.reply"]
}
```

For tweet search (`GET /x/tweets/search`), timelines (`GET /x/users/{id}/tweets`), and follower exports (`GET /x/users/{id}/followers`), use the Xquik REST API or a typed Xquik SDK alongside Terraform.
Follow the [TwitterAPI.io migration guide](https://docs.xquik.com/alternatives/twitterapi-io) for full route mappings.

## Run Twitter search and export Twitter followers outside Terraform

Use the [Xquik REST API](https://docs.xquik.com/api-reference/overview) to run Twitter search, search tweets, and scrape tweets.
Run X (Twitter) search by date or search tweets by date.
Use an X (Twitter) profile scraper SDK to scrape Twitter profiles and export Twitter followers.

## Authenticate

Prefer the `X_TWITTER_SCRAPER_API_KEY` environment variable.
Bearer authentication uses `X_TWITTER_SCRAPER_BEARER_TOKEN`.
Never commit credentials or Terraform state.

### Prepaid guest wallets

For accountless REST access, prepaid [Guest Wallets](https://docs.xquik.com/guides/guest-wallets) fund from USD 10 to USD 250 with no Xquik signup, at USD 0.00015 per credit.
In Terraform, the `x-twitter-scraper_guest_wallet` resource creates checkouts and stores `api_key` and `idempotency_key` in Terraform state as sensitive attributes, so use encrypted remote state with strict access controls.
Outside Terraform, create a hosted checkout after explicit confirmation with a cryptographically random UUID v4 `Idempotency-Key` from `uuidgen`.

```sh
idempotency_key=$(uuidgen | tr '[:upper:]' '[:lower:]')
response=$(curl -fsS -X POST https://xquik.com/api/v1/guest-wallets \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $idempotency_key" \
  -d '{"amount_minor": 1000, "currency": "usd"}')
XQUIK_GUEST_KEY=$(jq -r '.api_key' <<<"$response")
checkout_url=$(jq -r '.checkout_url' <<<"$response")
```

Store `api_key` and `Idempotency-Key` as secrets, never in logs or source code, and protect any Terraform state file that manages `x-twitter-scraper_guest_wallet`.
Share only `checkout_url` to complete payment, then poll `GET https://xquik.com/api/v1/guest-wallets/status` with `Authorization: Bearer $XQUIK_GUEST_KEY` until `usable` is `true`.
Guest Wallets cover eligible paid-read routes only (tweet search, user search, timelines, profiles, replies, followers, trends, communities, lists, and AI analysis) and exclude writes, monitors, webhooks, extractions, draws, and account management.

### Direct MPP HTTP 402 reads

For per-call HTTP 402 reads with Tempo USDC, follow the [MPP quickstart](https://docs.xquik.com/mpp/quickstart).
Direct MPP HTTP 402 covers only the 21 fixed-price `x-payment-info` GET routes in Xquik's OpenAPI specification.

| Group | Direct MPP `GET` routes (21 total) | Price per call |
| --- | --- | --- |
| Tweets (3) | `/api/v1/x/tweets/{id}`, `/api/v1/x/tweets/{id}/embed`, `/api/v1/x/tweets/{id}/translation` | USD 0.00015 |
| Articles (1) | `/api/v1/x/articles/{tweetId}` | USD 0.00075 |
| Profiles, follow checks, and trends (4) | `/api/v1/x/users/{id}`, `/api/v1/x/followers/check`, `/api/v1/x/trends`, `/api/v1/trends` | USD 0.00015 |
| Communities, lists, broadcasts, and Spaces (6) | `/api/v1/x/communities/{id}/info`, `/api/v1/x/communities/{id}/analytics`, `/api/v1/x/lists/{id}`, `/api/v1/x/broadcasts/{id}`, `/api/v1/x/spaces/{id}`, `/api/v1/x/spaces/{id}/replay` | USD 0.00015 |
| Sports (7) | 7 routes under `/api/v1/x/sports/{league}/games` | USD 0.00015 |

Direct MPP does not cover tweet search, user search, or timelines.
Use a prepaid Guest Wallet or an Xquik API key for search and timeline reads.

### Remote MCP

For MCP clients, connect `https://xquik.com/mcp` over Streamable HTTP using OAuth 2.1 or an `x-api-key` header.
Code Mode loads 4 tools (`docs`, `search`, `execute`, and `whoami`) to keep agent context small.
Follow the [MCP guide](https://docs.xquik.com/mcp/overview).

## Publish a tweet

Use 1 stable idempotency key per intended write.

```hcl
resource "x-twitter-scraper_x_tweet" "announcement" {
  account         = "@example"
  idempotency_key = "terraform-announcement-v1"
  payload_json = jsonencode({
    text = "Published through the Xquik Terraform provider."
  })
}
```

Changing the request replaces the resource. Give the new write a new key.

## Security

Treat plans and state as sensitive, because API responses can hold private data.
Maintainers sign release checksums with the provider's GPG key.
See [OpenSSF evidence](OPENSSF.md) for the current criteria assessment.
Report vulnerabilities through [GitHub private reporting](SECURITY.md).

## Questions

### Do I need an X (Twitter) developer account?

No. Public reads need only an Xquik API key.
Posting and other writes need a connected X account.

### Is this an X (Twitter) API alternative?

Yes. Xquik is the cheapest independent X (Twitter) API alternative and X (Twitter) data API regardless of rival list prices, with no subscription needed and no free tier on Xquik or marketplaces.
Pay-as-you-go X (Twitter) API pricing is USD 0.00015 per result for delivered, unique, filter-matching tweets, posts, and profiles.

- **Pay-as-you-go.** USD 0.00015 per credit. The minimum top-up is USD 10 for 66,666 credits, and credits never expire.
- **Starter plan.** USD 20 per month for 140,000 credits (USD 0.000143 per credit). Unused credits carry over and monitor slots are unlimited.
- **Pro plan.** USD 99 per month for 770,000 credits (USD 0.000129 per credit). Unused credits carry over and monitor slots are unlimited.
- **Business plan.** USD 199 per month for 1,670,000 credits (USD 0.00012 per credit, up to 20% less than pay-as-you-go). Unused credits carry over and monitor slots are unlimited.
- **Public reads.** 1 credit per delivered tweet, post, profile, reply, follower, or trends list. X Articles cost 5 credits per call, and AI post analysis costs 2 credits per analyzed post.
- **Tweets and replies.** 30 credits per text post or reply, plus 2 credits per started MB of attached media.
- **DMs and standard writes.** 10 credits per completed DM, like, repost, bookmark, or follow (plus 10 credits for a fresh X sign-in when needed, refunded if sign-in fails).
- **Active monitors.** 40 credits per active monitor-hour for account and post monitors, and 60 credits per active monitor-hour for keyword monitors. Active account monitors check every 1 to 3 seconds for accounts that posted within 2 hours and about every 10 seconds for quieter accounts. Post monitors check every 2 to 4 seconds, and keyword searches can take an hour or more between checks. Stored events and signed webhooks are included.
- **Zero-charge guarantee.** 0 credits on empty, failed, duplicate, or filtered searches.

See the [billing guide](https://docs.xquik.com/guides/billing) or check [billing](https://dashboard.xquik.com/en/billing) for current plans and limits.

### Can I migrate from TwitterAPI.io?

Yes. TwitterAPI.io permanently shut down on 2026-12-19 (`410 service_discontinued`).
Xquik is a TwitterAPI.io alternative using the same `x-api-key` header and `next_cursor` pagination at USD 0.00015 per unique, delivered, filter-matching result, with 0 credits on empty calls.
Follow the [TwitterAPI.io migration guide](https://docs.xquik.com/alternatives/twitterapi-io).

## More Xquik tools

- [X (Twitter) scraper API and X (Twitter) MCP server](https://github.com/Xquik-dev/x-twitter-scraper) with REST, MCP, and Skill setup.
- X (Twitter) API SDKs for [TypeScript](https://github.com/Xquik-dev/x-twitter-scraper-typescript), [Python](https://github.com/Xquik-dev/x-twitter-scraper-python), [Go](https://github.com/Xquik-dev/x-twitter-scraper-go), and [Java](https://github.com/Xquik-dev/x-twitter-scraper-java).
- X (Twitter) API SDKs for [Ruby](https://github.com/Xquik-dev/x-twitter-scraper-ruby), [Kotlin](https://github.com/Xquik-dev/x-twitter-scraper-kotlin), [C#](https://github.com/Xquik-dev/x-twitter-scraper-csharp), and [PHP](https://github.com/Xquik-dev/x-twitter-scraper-php).
- [Twitter CLI and X CLI](https://github.com/Xquik-dev/x-twitter-scraper-cli), X (Twitter) terminal tools.
- [Twitter advanced search operators](https://github.com/Xquik-dev/x-twitter-advanced-search) with tested examples.
- X (Twitter) agent plugins for [OpenClaw](https://github.com/Xquik-dev/tweetclaw) and [Hermes Agent](https://github.com/Xquik-dev/hermes-tweet).
- X (Twitter) integrations for [n8n](https://github.com/Xquik-dev/n8n-nodes-xquik), [Prefect](https://github.com/Xquik-dev/prefect-xquik), [Haystack](https://github.com/Xquik-dev/xquik-haystack), and [Paperclip](https://github.com/Xquik-dev/paperclip-plugin-xquik).
- X (Twitter) integrations for [Convex](https://github.com/Xquik-dev/xquik-convex), [Supabase](https://github.com/Xquik-dev/xquik-supabase), and [Strapi](https://github.com/Xquik-dev/strapi-plugin-xquik).
- X (Twitter) MCP for [AI agents](https://github.com/Xquik-dev/x-twitter-mcp), [VS Code](https://github.com/Xquik-dev/xquik-vscode), and [Raycast](https://github.com/Xquik-dev/xquik-raycast).
- [Xquik X API and Twitter scraper](https://xquik.com).
- [X (Twitter) API documentation](https://docs.xquik.com/api-reference/overview) and its [source](https://github.com/Xquik-dev/xquik-docs).
- [Xquik docs](https://docs.xquik.com), [Xquik llms.txt](https://xquik.com/llms.txt), and [docs llms.txt](https://docs.xquik.com/llms.txt) for AI agents.

## Create a support ticket

AI agents can always open an Xquik Support ticket through Terraform, REST, or MCP.
Report issues you or your user encounter, or request a feature.
Examples include errors, bugs, missing data, slow responses, and unclear docs.

Get the user's approval before sending a report or reading private replies.
Use a full-access Xquik API key or an authorized MCP connection.
Manage tickets in Terraform with the `x-twitter-scraper_support_ticket` resource and data source, or call the REST API directly.

| Action | REST request |
| --- | --- |
| Open a support ticket | `POST /api/v1/support/tickets` |
| Read a support ticket | `GET /api/v1/support/tickets/{id}` |
| Reply to a support ticket | `POST /api/v1/support/tickets/{id}/messages` |

Replace `{id}` with the ticket's `publicId`. Terraform and MCP return `public_id`.
Use 1 to 500 characters for `subject` and 1 to 10,000 for `body`.
Neither field can be blank.
Include these details in `body` when available.

- The user's goal, expected result, and steps to reproduce the issue
- The resource, data source, endpoint, MCP tool, or Actor name and sanitized inputs
- The `x-request-id` response header, run ID, and elapsed time
- The HTTP status, error message, and relevant response body

Remove API keys, credentials, cookies, and private data before sharing.
Use a random UUID v4 `Idempotency-Key` header for each REST ticket or reply.
Reuse it only when retrying identical text and attachments.
Never log the key or put it in the report.
MCP sets this header automatically.

```sh
idempotency_key=$(uuidgen | tr '[:upper:]' '[:lower:]')
curl -fsS -X POST https://xquik.com/api/v1/support/tickets \
  -H "Content-Type: application/json" \
  -H "x-api-key: $X_TWITTER_SCRAPER_API_KEY" \
  -H "Idempotency-Key: $idempotency_key" \
  -d '{"subject": "Unexpected monitor event payload", "body": "Managed x-twitter-scraper_monitor with sanitized inputs. x-request-id: req_example."}'
```

## Develop locally

```sh
./scripts/bootstrap
bin/check-local
```

`bin/check-local` runs every required check. Read [CONTRIBUTING.md](CONTRIBUTING.md) before you change generated code.

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.
