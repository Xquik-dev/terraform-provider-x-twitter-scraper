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

Create an Xquik API key on [API keys](https://dashboard.xquik.com/en/api-keys) and export it.

```sh
export X_TWITTER_SCRAPER_API_KEY="your-api-key"
```

Bearer authentication uses `X_TWITTER_SCRAPER_BEARER_TOKEN`.

Public reads and monitors need only an Xquik API key.
Write actions need a connected X (Twitter) account.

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

Pay-as-you-go credits cost $0.00015 each, starting with a $10 top-up.
Monthly plans start at $20 and save up to 20%.
Active monitors cost 30 credits per hour.
Standard limits allow 500 reads per second and 6,000 Xquik changes per minute.
Connected X (Twitter) write actions allow 120 requests per minute.

Manage credits in [Xquik billing](https://dashboard.xquik.com/en/billing).
Read the [billing guide](https://docs.xquik.com/guides/billing) and [rate limits](https://docs.xquik.com/guides/rate-limits).

## More documentation

- [Provider documentation](../index.md)
- [Resource examples](../../examples)
- [REST API documentation](https://docs.xquik.com/api-reference/overview)
- [OpenAPI specification](https://xquik.com/openapi.json)
- [Security policy](../../SECURITY.md)

Xquik is an independent third-party service. Not affiliated with X Corp. "Twitter" and "X" are trademarks of X Corp.
