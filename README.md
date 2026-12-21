# Terraform Twitter Monitor & X (Twitter) API Provider by Xquik

[![Framer builds a tweet ticker with Xquik](https://img.youtube.com/vi/4UOSpoOoC3Y/maxresdefault.jpg)](https://youtu.be/4UOSpoOoC3Y?t=367)

[Watch Framer build a tweet ticker with Xquik from 6:07](https://youtu.be/4UOSpoOoC3Y?t=367).
This Terraform Twitter provider calls the Xquik X (Twitter) data API.

Monitor Twitter accounts, monitor Twitter for keywords & run signed X (Twitter) webhooks as code.
Provision X (Twitter) monitors, drafts & durable actions as Terraform resources.

Xquik is the world's fastest and cheapest X (Twitter) scraper service with the most complete X (Twitter) data.
Most other Apify Actors charge before filtering or deduplication.
Xquik charges only for delivered, unique, filter-matching results and never pads rows.
Xquik is independent and not affiliated with X Corp.

<!-- trust:win:start -->

The Xquik REST API read 45 tweets per second on 2026-10-15. That cost $0.15 per 1,000. The fastest of 4 rival Actors read 12.5 per second. The cheapest cost $0.173 per 1,000. [Compare each run](https://xquik.com/en/benchmarks#benchmark-x-tweet-scraper). Most rival Actors charge before they filter or drop repeats. Xquik charges only for delivered, unique, filter-matching results.

<!-- trust:win:end -->

## Install the Terraform Twitter provider

This provider requires Terraform CLI 1.0 or newer.
Declare it from the [Terraform Registry](https://registry.terraform.io/providers/Xquik-dev/x-twitter-scraper/latest).

```hcl
terraform {
  required_providers {
    x-twitter-scraper = {
      source  = "Xquik-dev/x-twitter-scraper"
      version = "~> 0.9"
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

## Create a Twitter monitor & Twitter webhook

Use this X (Twitter) monitoring tool to monitor X (Twitter) accounts as code.
A Twitter monitor watches 1 account or sends X (Twitter) alerts for keywords.
The Twitter webhook receives each HMAC-signed post & reply from the X (Twitter) webhook API.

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

Next, read the [Terraform quickstart](docs/guides/quickstart.md), [provider docs](docs/index.md) or [example configurations](examples).

<!-- trust:start -->

## Benchmarks & usage

[![X (Twitter) API package downloads](https://img.shields.io/endpoint?url=https%3A%2F%2Fxquik.com%2Fbadges%2Fdownloads.json)](https://xquik.com/en/benchmarks#downloads)
[![X (Twitter) API p99 server read time](https://img.shields.io/endpoint?url=https%3A%2F%2Fxquik.com%2Fbadges%2Frest-p99.json)](https://xquik.com/en/benchmarks#speed)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/13729/badge)](https://www.bestpractices.dev/projects/13729)

- 84,000+ downloads of Xquik's X (Twitter) API packages across 6 registries ([source](https://xquik.com/en/benchmarks#downloads)) <!-- trust:downloads 84739 -->
- 24.2 s p99 REST server read time over 7 days, failures included ([source](https://xquik.com/en/benchmarks#speed)) <!-- trust:rest-p99 24197 -->
- This repo meets the OpenSSF Best Practices passing criteria ([source](https://www.bestpractices.dev/projects/13729)) <!-- trust:openssf-terraform-provider-x-twitter-scraper 1 -->

Checked on 2026-12-21. See each number with its date & source on [xquik.com/en/benchmarks](https://xquik.com/en/benchmarks) or as [JSON](https://xquik.com/trust.json).

<!-- trust:end -->

## Monitor Twitter accounts, keywords & durable X (Twitter) automation

Terraform handles monitoring Twitter accounts, X (Twitter) monitoring & X (Twitter) keyword alerts.
Each resource calls a documented Xquik X (Twitter) API endpoint.

| Workflow | Resources |
| --- | --- |
| Compose and refine posts | `compose`, `draft`, `style` |
| Monitor accounts, keywords and posts | `monitor`, `monitor_keyword`, `monitor_post` |
| Deliver signed events | `webhook` |
| Publish and delete tweets | `x_tweet`, `x_tweet_delete` |
| Like, unlike, retweet, and undo retweets | `x_tweet_like`, `x_tweet_unlike`, `x_tweet_retweet`, `x_tweet_unretweet` |
| Follow, unfollow, and remove followers | `x_user_follow`, `x_user_unfollow`, `x_user_remove_follower` |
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
- `monitor`, `monitor_keyword` and `monitor_post` for account, keyword and post monitors
- `event` and `draw` for events and giveaway draws
- `x_tweet`, `x_user` and `x_account` for tweet, user and account lookups
- `x_list`, `x_job`, `x_space` and `x_broadcast` for X (Twitter) Lists, jobs, Spaces and broadcasts
- `x_write_action` for durable write status
- `support_ticket` for support requests

## Run Twitter search & export Twitter followers outside Terraform

Use the [Xquik REST API](https://docs.xquik.com/api-reference/overview) to run Twitter search, search tweets & scrape tweets.
Run X (Twitter) search by date or search tweets by date.
Use an X (Twitter) profile scraper SDK to scrape Twitter profiles & export Twitter followers.

## Authenticate

Prefer the `X_TWITTER_SCRAPER_API_KEY` environment variable.
Bearer authentication uses `X_TWITTER_SCRAPER_BEARER_TOKEN`.
For accountless REST access, prepaid [Guest Wallets](https://docs.xquik.com/guides/guest-wallets) start at $10 with no signup, at $0.00015 per result, and the `x-twitter-scraper_guest_wallet` resource creates checkouts.
For per-call HTTP 402 reads with Tempo USDC, follow the [MPP quickstart](https://docs.xquik.com/mpp/quickstart).
For MCP clients, connect `https://xquik.com/mcp` per the [MCP guide](https://docs.xquik.com/mcp/overview).
Never commit credentials or Terraform state.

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

No. Public reads and monitors run on Xquik's infrastructure with only an Xquik API key.
Connected X (Twitter) accounts power private reads and write actions, never public reads.

### Is this an X (Twitter) API alternative?

Yes. Xquik is an independent, cheap X (Twitter) API alternative with its own REST API.
Pay-per-use X (Twitter) API pricing starts at $0.00015 per tweet or profile.
Monthly plans cost up to 20% less.
See the [billing guide](https://docs.xquik.com/guides/billing) for current plans and limits.

## More Xquik tools

- [X (Twitter) scraper API & X (Twitter) MCP server](https://github.com/Xquik-dev/x-twitter-scraper) with REST, MCP & Skill setup.
- X (Twitter) API SDKs for [TypeScript](https://github.com/Xquik-dev/x-twitter-scraper-typescript), [Python](https://github.com/Xquik-dev/x-twitter-scraper-python), [Go](https://github.com/Xquik-dev/x-twitter-scraper-go) & [Java](https://github.com/Xquik-dev/x-twitter-scraper-java).
- X (Twitter) API SDKs for [Ruby](https://github.com/Xquik-dev/x-twitter-scraper-ruby), [Kotlin](https://github.com/Xquik-dev/x-twitter-scraper-kotlin), [C#](https://github.com/Xquik-dev/x-twitter-scraper-csharp) & [PHP](https://github.com/Xquik-dev/x-twitter-scraper-php).
- [X (Twitter) CLI](https://github.com/Xquik-dev/x-twitter-scraper-cli), X (Twitter) terminal tools.
- [Twitter advanced search operators](https://github.com/Xquik-dev/x-twitter-advanced-search) with tested examples.
- X (Twitter) agent plugins for [OpenClaw](https://github.com/Xquik-dev/tweetclaw) & [Hermes Agent](https://github.com/Xquik-dev/hermes-tweet).
- X (Twitter) integrations for [n8n](https://github.com/Xquik-dev/n8n-nodes-xquik), [Prefect](https://github.com/Xquik-dev/prefect-xquik), [Haystack](https://github.com/Xquik-dev/xquik-haystack) & [Paperclip](https://github.com/Xquik-dev/paperclip-plugin-xquik).
- X (Twitter) integrations for [Convex](https://github.com/Xquik-dev/xquik-convex), [Supabase](https://github.com/Xquik-dev/xquik-supabase) & [Strapi](https://github.com/Xquik-dev/strapi-plugin-xquik).
- X (Twitter) MCP for [AI agents](https://github.com/Xquik-dev/xquik-mcp), [VS Code](https://github.com/Xquik-dev/xquik-vscode) & [Raycast](https://github.com/Xquik-dev/xquik-raycast).
- [Xquik X API & Twitter scraper](https://xquik.com).
- [X (Twitter) API documentation](https://docs.xquik.com/api-reference/overview) and its [source](https://github.com/Xquik-dev/xquik-docs).
- [Xquik docs](https://docs.xquik.com), [Xquik llms.txt](https://xquik.com/llms.txt) & [docs llms.txt](https://docs.xquik.com/llms.txt) for AI agents.

## Develop locally

```sh
./scripts/bootstrap
bin/check-local
```

`bin/check-local` runs every required check. Read [CONTRIBUTING.md](CONTRIBUTING.md) before you change generated code.

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.
