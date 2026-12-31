# Context7 guide for the Xquik Terraform provider

Use this guide for the Terraform X (Twitter) data API provider contract.
Terraform manages X (Twitter) API monitors, keyword alerts, webhooks, and drafts.
It also runs approved X (Twitter) actions.
Use the Xquik REST API for Twitter search, timelines, followers, and export jobs.

## Install

```hcl
terraform {
  required_providers {
    x-twitter-scraper = {
      source  = "Xquik-dev/x-twitter-scraper"
      version = "~> 0.11"
    }
  }
}
```

Run `terraform init`.

## Authenticate

Sign up at [dashboard.xquik.com/en/signup](https://dashboard.xquik.com/en/signup).
Create an Xquik API key on [API keys](https://dashboard.xquik.com/en/api-keys) and export it.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

Bearer authentication uses `X_TWITTER_SCRAPER_BEARER_TOKEN`.

Public reads need no X developer account and no connected X account.
Posting and other writes need a connected X account.

Never commit credentials, Terraform state, logs, or local plugin configuration.

## Configure

```hcl
provider "x-twitter-scraper" {}
```

Run `terraform validate` before applying changes.

## Monitor accounts and deliver events

```hcl
resource "x-twitter-scraper_monitor" "nasa" {
  username    = "NASA"
  event_types = ["tweet.new"]
}

resource "x-twitter-scraper_webhook" "events" {
  url         = "https://example.com/xquik/webhook"
  event_types = ["tweet.new"]
}
```

Store the returned webhook HMAC secret in a secure secret manager.

## Create a durable write

```hcl
resource "x-twitter-scraper_x_tweet" "announcement" {
  account         = "@example"
  idempotency_key = "terraform-announcement-v1"
  payload_json = jsonencode({
    text = "Published through the Xquik Terraform provider."
  })
}
```

Give each intended request 1 stable idempotency key.
Changing the request replaces the resource, so give the new write a new key.
The provider waits for a terminal state and never retries an uncertain dispatch.

## Resource map

- `compose`, `draft`, and `style` for content
- `monitor`, `monitor_keyword`, `monitor_post`, and `webhook` for monitoring
- `x_tweet` and `x_tweet_delete` for posts
- `x_tweet_bookmark`, `x_tweet_unbookmark`, `x_tweet_like`, `x_tweet_unlike`, `x_tweet_retweet`, and `x_tweet_unretweet` for engagement
- `x_user_follow`, `x_user_unfollow`, `x_user_remove_follower`, `x_user_block`, `x_user_unblock`, `x_user_mute`, and `x_user_unmute` for relationships
- `x_dm` and `x_media` for messages and media
- `x_profile`, `x_profile_avatar`, and `x_profile_banner` for profiles
- `x_community`, `x_community_delete`, `x_community_join`, and `x_community_leave` for communities
- `support_ticket` and `guest_wallet` for support and checkout

Prefix each name with `x-twitter-scraper_` inside Terraform blocks.

## Data source map

- `account` for usage
- `activity` for activity log records
- `draft` and `style` for content
- `monitor`, `monitor_keyword`, and `event` for monitoring
- `draw` for giveaway draws
- `x_tweet`, `x_user`, and `x_account` for X lookups
- `x_list`, `x_job`, `x_space`, and `x_broadcast` for Lists, jobs, Spaces, and broadcasts
- `x_write_action` for write status
- `support_ticket` for support

Data sources read existing state. They do not run Twitter search or scrape timelines.

## Public references

- [Quickstart](guides/quickstart.md)
- [Generated resources](resources)
- [Generated data sources](data-sources)
- [Examples](../examples)
- [REST API](https://docs.xquik.com/api-reference/overview)
- [Xquik llms.txt](https://xquik.com/llms.txt)
- [Docs llms.txt](https://docs.xquik.com/llms.txt)
- [Guest Wallets guide](https://docs.xquik.com/guides/guest-wallets) (USD 10 to USD 250 prepaid reads created with a random UUID v4 `Idempotency-Key` from `uuidgen`)
- [MPP quickstart](https://docs.xquik.com/mpp/quickstart) (exact 21 fixed-price `x-payment-info` GET routes only, excluding tweet search and timelines)
- [MCP guide](https://docs.xquik.com/mcp/overview) (remote Streamable HTTP endpoint at `https://xquik.com/mcp`)
- [Billing guide](https://docs.xquik.com/guides/billing) (cheapest regardless of rival list prices, billed per unique, delivered, filter-matching result. PAYG is USD 0.00015 per credit with a USD 10 minimum for 66,666 credits. Starter is USD 20 for 140,000 at USD 0.000143, Pro is USD 99 for 770,000 at USD 0.000129, and Business is USD 199 for 1,670,000 at USD 0.00012. Active account and post monitors cost 40 credits per active monitor-hour, and active keyword monitors cost 60 credits per active monitor-hour. Empty, failed, duplicate, or filtered calls cost 0 credits, and xquik.com and marketplaces carry no free tier)
- [TwitterAPI.io migration](https://docs.xquik.com/alternatives/twitterapi-io) (TwitterAPI.io shut down on 2026-12-19 with `410 service_discontinued`)
- [Rate limits](https://docs.xquik.com/guides/rate-limits)
- [Xquik API keys](https://dashboard.xquik.com/en/api-keys)
- [Xquik billing](https://dashboard.xquik.com/en/billing)
- [OpenAPI](https://xquik.com/openapi.json)
- [Security policy](../SECURITY.md)

## Agent rules

- Read generated schema pages before writing Terraform.
- Never invent fields from REST request bodies.
- Preserve `payload_json` as an operation-specific JSON object.
- Never place `account` inside `payload_json`.
- Never replace idempotency keys during uncertain retries.
- Treat plans, state, credentials, and webhook secrets as sensitive.
- Use only documented resource and data source names.

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.
