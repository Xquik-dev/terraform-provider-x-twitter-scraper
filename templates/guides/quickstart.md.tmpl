# Terraform provider quickstart for Xquik

Manage X API and Twitter API monitors, signed webhooks, and write actions with Terraform.

Use the [REST API](https://docs.xquik.com/api-reference/overview) for Twitter search and timeline extraction.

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

Run `terraform init` inside your Terraform project.

## Authenticate

Sign up at [dashboard.xquik.com/en/signup](https://dashboard.xquik.com/en/signup).
Create an Xquik API key on [API keys](https://dashboard.xquik.com/en/api-keys) and export it.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

Bearer authentication uses `X_TWITTER_SCRAPER_BEARER_TOKEN`.

Public reads need no X developer account and no connected X account.
Posting and other writes need a connected X account.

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

## Pricing and rate limits

Xquik is the cheapest X (Twitter) data API regardless of rival list prices, billed per unique, delivered, filter-matching result.
You need no subscription, and xquik.com and marketplaces carry no free tier.
Pay-as-you-go credits cost USD 0.00015 per result, with a USD 10 minimum for 66,666 credits that never expire.
Monthly plans include credit carry-over and unlimited monitor slots.
Starter is USD 20 per month (140,000 credits, USD 0.000143 per credit), Pro is USD 99 per month (770,000 credits, USD 0.000129 per credit), and Business is USD 199 per month (1,670,000 credits, USD 0.00012 per credit, up to 20% less than pay-as-you-go).
Public reads cost 1 credit per delivered result, live trend reads cost 1 credit per request however many trends they return, AI post analysis costs 2 credits, X Articles cost 5 credits, and DMs and standard writes cost 10 credits.
Posts and replies cost 30 credits plus 2 credits per started MB of media.
Active account and post monitors cost 40 credits per active monitor-hour, and active keyword monitors cost 60 credits per active monitor-hour.
Active account monitors check every 1 to 3 seconds for accounts that posted within 2 hours and about every 10 seconds for quieter accounts.
Post monitors check every 2 to 4 seconds, and keyword searches can take an hour or more between checks.
Webhooks are included.
Empty, failed, duplicate, or filtered searches cost 0 credits.
Standard X (Twitter) API rate limits allow 500 GET, HEAD, and OPTIONS read requests per second per account across all API keys.
Resource changes and connected X write actions have no separate Xquik account rate limit.
X still enforces its own write limits.
Requests over a limit return HTTP `429` with code `rate_limit_exceeded` and a `Retry-After` header.

Manage credits in [Xquik billing](https://dashboard.xquik.com/en/billing).
Read the [billing guide](https://docs.xquik.com/guides/billing), [rate limits](https://docs.xquik.com/guides/rate-limits), and [TwitterAPI.io migration guide](https://docs.xquik.com/alternatives/twitterapi-io) (TwitterAPI.io permanently shut down on 2026-12-19 with `410 service_discontinued`).

## More documentation

- [Provider documentation](../index.md)
- [Resource examples](../../examples)
- [REST API documentation](https://docs.xquik.com/api-reference/overview)
- [OpenAPI specification](https://xquik.com/openapi.json)
- [Security policy](../../SECURITY.md)

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.
