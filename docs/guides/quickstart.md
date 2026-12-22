# Terraform provider quickstart for Xquik

Manage X API & Twitter API monitors, signed webhooks, and write actions with Terraform.

Use the [REST API](https://docs.xquik.com/api-reference/overview) for Twitter search and timeline extraction.

## Install

```hcl
terraform {
  required_providers {
    x-twitter-scraper = {
      source  = "Xquik-dev/x-twitter-scraper"
      version = "~> 0.10"
    }
  }
}
```

Run `terraform init` inside your Terraform project.

## Authenticate

Sign up at [dashboard.xquik.com/en/signup](https://dashboard.xquik.com/en/signup).
Create an Xquik API key on [API keys](https://dashboard.xquik.com/en/api-keys) and export it.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

Bearer authentication uses `X_TWITTER_SCRAPER_BEARER_TOKEN`.

Public reads, search, and monitors run on Xquik's own infrastructure with 1 Xquik API key.
Connected X (Twitter) accounts serve only posting and write actions such as creating posts, replies, likes, reposts, bookmarks, follows, and direct messages.

Never commit credentials, Terraform state, or local plugin configuration.

## Configure

```hcl
provider "x-twitter-scraper" {}
```

Run `terraform validate` before applying changes.

## Monitor an X account

```hcl
resource "x-twitter-scraper_monitor" "nasa" {
  username    = "NASA"
  event_types = ["tweet.new"]
}
```

## Register a signed webhook

```hcl
resource "x-twitter-scraper_webhook" "events" {
  url         = "https://example.com/xquik/webhook"
  event_types = ["tweet.new"]
}
```

Store the returned HMAC secret in a secure secret manager.

## Publish a tweet

Give each intended write 1 stable idempotency key.

```hcl
resource "x-twitter-scraper_x_tweet" "announcement" {
  account         = "@example"
  idempotency_key = "terraform-announcement-v1"
  payload_json = jsonencode({
    text = "Published through the Xquik Terraform provider."
  })
}
```

Changing the request creates a new action. Give it a new key.

## Pricing & rate limits

Xquik is the cheapest X (Twitter) data API, with no subscription required and no free tier on xquik.com or marketplaces.
Pay-as-you-go credits cost USD 0.00015 each (USD 0.15 per 1,000 results, USD 10 minimum for 66,666 credits, never expire).
Monthly plans include credit carry-over and unlimited monitor slots: Starter USD 20 per month (140,000 credits, USD 0.000143 per credit), Pro USD 99 per month (770,000 credits, USD 0.000129 per credit), and Business USD 199 per month (1,670,000 credits, USD 0.000119 per credit, up to 20% less than pay-as-you-go).
Public reads cost 1 credit per delivered result, AI post analysis costs 2 credits, X Articles cost 5 credits, DMs and standard writes cost 10 credits, posts and replies cost 30 credits plus 2 credits per started MB of media, active monitors cost 30 credits per active monitor-hour (1-second checks for account and keyword monitors, 2 to 4 seconds for post monitors, webhooks included), and empty, failed, duplicate, retried, or filtered searches cost 0 credits.
Standard limits allow 500 reads per second and 6,000 Xquik changes per minute.
Connected X (Twitter) write actions allow 120 requests per minute.

Manage credits in [Xquik billing](https://dashboard.xquik.com/en/billing).
Read the [billing guide](https://docs.xquik.com/guides/billing), [rate limits](https://docs.xquik.com/guides/rate-limits), and [TwitterAPI.io migration guide](https://docs.xquik.com/alternatives/twitterapi-io) (TwitterAPI.io permanently shut down on 2026-12-19 with `410 service_discontinued`).

## More documentation

- [Provider documentation](../index.md)
- [Resource examples](../../examples)
- [REST API documentation](https://docs.xquik.com/api-reference/overview)
- [OpenAPI specification](https://xquik.com/openapi.json)
- [Security policy](../../SECURITY.md)

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.
