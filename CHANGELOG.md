# Changelog

## 0.11.0 (2026-12-24)

This release expands the `account`, `monitor`, `monitor_post`, `monitor_keyword`, `event`, `x_tweet`, and profile schemas with the latest Xquik API fields and builds on Go SDK `0.26.0` (Go 1.27.5 required to build). New account and keyword monitors must start active. Terraform now refuses a new account monitor (`monitor`) with `is_active = false`, a new keyword monitor (`monitor_keyword`) with `is_active = false`, or a paused monitor that Terraform must replace because its `username` or `query` changed. The check runs in the plan, so Terraform refuses the change before it removes the old monitor. Existing monitors can still be paused. As in 0.10.0, removing a keyword or post monitor deletes it in Xquik. Removing an account monitor only drops it from Terraform state, and changing its username creates a new monitor while leaving the old one active in Xquik. To change `username` or `query` on a paused monitor, set `is_active = true` or omit it, apply, then set `is_active = false` and apply again. This release also updates HTTP redirect handling and path ID validation, and provider blocks that set a custom `base_url` starting with `http://xquik.com` or `https://www.xquik.com` must switch to `https://xquik.com/api/v1`.

* A provider block with a custom `base_url` starting with `http://xquik.com` or `https://www.xquik.com` must use `https://xquik.com/api/v1`, since requests to those addresses return HTTP 401. The default `base_url` is not affected.
* On a redirect to another scheme, host, or port, the provider sends the redirected request without the headers tied to the configured address. Requests with a body return an error on HTTP 307 and 308 redirects to another address.
* Path IDs of `.` or `..` return an error before a request is sent.
* `account` shows subscription status, billing dates and whether automatic top-ups stopped.
* `monitor` accepts account labels and reports all 3 pause reasons. New account monitors start active.
* `monitor_post` returns the author's badge, media, baseline counts and changes since tracking began.
* `x_tweet` includes community details, missing counts, parent posts, media and author fields.
* Profile lookups show work history, affiliation labels and the verification year.

* The `event` data source returns the monitor label and type, account ID, keyword query and monitor ID, and the monitored post and author details when present.
* The `monitor_keyword` resource and data source expose the label and pause details. Remove `name` from the configuration to clear the label.
* Keyword monitors accept the ten supported tweet events. Terraform flags profile events, duplicate events and invalid query or label lengths before sending a request.
* Terraform refuses a new `monitor` or `monitor_keyword` with `is_active = false` in the plan, including a paused monitor that Terraform must replace because its `username` (account monitor) or `query` (keyword monitor) changed. Because the check runs in the plan, Terraform refuses the change before it removes the old monitor. Existing monitors can still be paused. As in 0.10.0, removing a keyword monitor (`monitor_keyword`) or post monitor (`monitor_post`) deletes it in Xquik. Removing an account monitor (`monitor`) only drops it from Terraform state so it stays active and billed in Xquik. Changing its `username` creates a new monitor and drops the old one from Terraform state, so both stay active and billed until you delete the old one in the dashboard or with `DELETE /api/v1/monitors/{id}`. To change `username` or `query` on a paused monitor, set `is_active = true` or omit it, apply, then set `is_active = false` and apply again.
* Builds require Go 1.27.5 and use `golang.org/x/net` 0.64.0 to fix eight audit findings.

## 0.10.0 (2026-11-18)

[Full changelog from v0.9.0 to v0.10.0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.9.0...v0.10.0)

### Features

* The new `monitor_post` resource watches 1 post's replies, quotes, counts, edits & deletion. Import it by its monitor ID.
* `is_active = false` on a new `monitor_post` creates it paused. A paused monitor reads nothing & costs nothing until you set it to true.
* The new `x_tweet_bookmark`, `x_tweet_unbookmark`, `x_user_block`, `x_user_unblock`, `x_user_mute` and `x_user_unmute` resources bookmark a post, block or mute an account, and undo each one.

### Bug Fixes

* The `monitor` resource and data source take all 30 account event types the API lists, up from 21. `follower.added`, `follower.removed`, `following.added`, `following.removed`, `profile.followers.changed`, `profile.following.changed`, `tweet.deleted`, `broadcast.started` and `space.started` now pass validation.
* The `webhook` resource takes the 30 account event types and the 10 `post.*` event types, up from 21.
* The `event` data source lists the 40 event types the API sends. `follower.added` and `follower.removed` replace `follower.gained` and `follower.lost`, which the API dropped.

### Chores

* Build with Go SDK 0.23.0.

## 0.9.0 (2026-11-03)

[Full changelog from v0.8.0 to v0.9.0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.8.0...v0.9.0)

### Breaking changes

* The `x_account` data source replaces a timestamp attribute with `connected_at`, which holds the same value. If `terraform plan` reports an unsupported `x_account` attribute, read `connected_at` instead.

### Features

* The new `activity` data source reads 1 activity of your account by its ID. It returns the request, the caller, the charge, every timestamp and up to 5 related activities.

### Security

* Build with Go 1.27.3, which fixes GO-2026-6809 in the standard library.
* Build with golang.org/x/net 0.62.0, which fixes GO-2026-6860 and GO-2026-6866. Both are in its `html` package, which the provider never imports.

### Chores

* Lint fails on any untyped declaration, type escape hatch or staticcheck finding.

## 0.8.0 (2026-10-16)

[Full changelog from v0.7.5 to v0.8.0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.7.5...v0.8.0)

### Features

* New data sources `x_list`, `x_job`, `x_space` and `x_broadcast` read 1 X List, job listing, Space or live broadcast by its ID or URL.
* A Space or broadcast returns its top-level tweet as an untyped object. Read the tweet with the `x_tweet` data source and `tweet_id` for typed fields.
* Each Space sharing's `tweet` is a JSON string. Read its fields with `jsondecode`.
* The `x_user` data source returns 32 more profile fields that the API sends, such as `listed_count`, `birthdate`, `contact_info`, `verification_reason` and `profile_picture_original`.

### Bug Fixes

* A nested tweet that holds an empty list, such as a tweet with no URLs, reads as the tweet instead of null. That covers the quoted and retweeted tweets of `x_tweet` and the tweets of `x_space` and `x_broadcast`.
* Date-time attributes keep their fractional seconds. A time the API sent as 01:17:35.036 showed 01:17:35 before ([7f77c73](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/7f77c733a8eefa498ccc42ca44528a8879808249)).

### Chores

* Build with Go SDK 0.20.0.
* `bin/check-local` fails when the API has an operation that the provider neither sends nor excludes with a reason in `excluded-operations.json` ([6ef47bf](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/6ef47bf91f1ada6e39d9cc83725f5e36d7de226e)). The provider sends 49 of the 185 operations in the public spec.

## 0.7.5 (2026-10-13)

[Full changelog from v0.7.4 to v0.7.5](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.7.4...v0.7.5)

### Security

* Build with Go 1.27.2, grpc 1.84.0 & golang.org/x/net 0.61.0. Release 0.7.4 had 16 advisories in them.
* The fixed advisories are GO-2026-6348, GO-2026-6441 & GO-2026-6443 in grpc, and GO-2026-6599, GO-2026-6600, GO-2026-6603, GO-2026-6604, GO-2026-6605, GO-2026-6607, GO-2026-6608, GO-2026-6609, GO-2026-6610, GO-2026-6611, GO-2026-6612, GO-2026-6613 & GO-2026-6617 in Go.
* 11 of them cannot affect the provider. It runs no HTTP server and uses no affected template, file server, Windows path or xDS feature.
* 3 sit on the local plugin socket that Terraform itself uses, which needs Terraform's own client certificate. Only GO-2026-6348 applies there without features the provider never turns on.
* GO-2026-6611 lets a malicious HTTP/2 API server waste the provider's CPU, and GO-2026-6610 lets it send malformed headers. Both need a base URL you point at that server.

### Requirements

* The provider now needs macOS 13 Ventura or later, because Go 1.27 dropped macOS 12. Linux, Windows & FreeBSD support is unchanged.

### Documentation

* The README title is now "X API & Twitter API Terraform provider by Xquik".
* The README & the registry docs lead with what the provider manages, then the positioning, billing & legal lines.

### Chores

* Update every Go module to its latest release.
* Release assets no longer include a provenance file, since releases now run from a maintainer's machine.

## 0.7.4 (2026-08-21)

Full Changelog: [v0.7.3...v0.7.4](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.7.3...v0.7.4)

### Documentation

* tighten Terraform provider copy ([#43](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/43)) ([b124bab](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/b124babbfade9d62da29ed657e3d879c1526ca65))

## 0.7.3 (2026-08-20)

Full Changelog: [v0.7.2...v0.7.3](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.7.2...v0.7.3)

### Documentation

* rewrite public provider text ([#41](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/41)) ([d6bad5f](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/d6bad5f6a85501083226c9391818e4048387890d))

## 0.7.2 (2026-08-18)

Full Changelog: [v0.7.1...v0.7.2](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.7.1...v0.7.2)

### Build System

* update all stable dependencies ([#39](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/39)) ([8832517](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/8832517567bb9eca0160d6e3e3e259f791243c43))

## 0.7.1 (2026-08-11)

Full Changelog: [v0.7.0...v0.7.1](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.7.0...v0.7.1)

### Bug Fixes

* upload assets to the verified release ([52eeba1](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/52eeba102ca71003fe235e72c36094e87e09c779))

## 0.7.0 (2026-08-11)

Full Changelog: [v0.6.0...v0.7.0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.6.0...v0.7.0)

### Features

* **api:** api update ([803242b](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/803242bc167c7bb6212ae2e1681d9f48ebef904e))
* **api:** api update ([5f13a18](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/5f13a18d1537ddc5197370f3daea23e560d09bd3))


### Chores

* **internal:** version bump ([f7d991f](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/f7d991f0c878eba5e127594d7940ddc2193c5321))


### Documentation

* refresh generated provider reference ([874e053](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/874e053039bfa3d3318fd7fbf19e2c53216535ec))

## 0.6.0 (2026-08-11)

Full Changelog: [v0.5.1...v0.6.0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.5.1...v0.6.0)

### Features

* **api:** align reply extraction contracts ([16d5952](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/16d5952b4c6a76317dee7d766b27ab004977c3a4))

## 0.5.1 (2026-08-11)

Full Changelog: [v0.5.0...v0.5.1](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.5.0...v0.5.1)

### Chores

* **deps:** bump actions/attest from 4.2.1 to 4.2.2 ([#34](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/34)) ([b395d09](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/b395d09baa293170ee652369a7d4d2c4fdc92c62))
* **deps:** bump github/codeql-action/upload-sarif from 4.37.1 to 4.37.6 ([#27](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/27)) ([ea32ed0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/ea32ed0df0a4fefbaff4cbde2d692e81899db19b))
* **deps:** bump ossf/scorecard-action from 2.4.3 to 2.4.4 ([#31](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/31)) ([9a3ee78](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/9a3ee78bd858904472ef4936e66994579ef58974))

## 0.5.0 (2026-08-01)

Full Changelog: [v0.4.0...v0.5.0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.4.0...v0.5.0)

### Features

* **api:** api update ([3f1f391](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/3f1f39116af9700ac4bffc70014ca803e932d91e))
* **api:** api update ([58203b6](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/58203b626bccda299f4f155227a21c13aae6050d))
* **api:** api update ([5114703](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/51147038dafba1b26206d577ece63fec1b6d0cc4))


### Bug Fixes

* make draft release lookup reliable ([#22](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/22)) ([3431508](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/343150844f33dc41e7ef17969e978da857d38796))
* make JSON encoder cache concurrency-safe ([7b3e09a](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/7b3e09a8e87fe5a380a0809b8bf97e0495b6adfe))
* publish assets before immutable release ([#17](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/17)) ([216c7bb](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/216c7bbbc0f4d504a5731af9072f6930393de13c))
* remove stale integration provider surface ([8fe2514](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/8fe251402e2f2170a8b0f222bf19d44241dc1cc1))
* update grpc-go for security advisory ([#15](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/15)) ([a181f76](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/a181f76e190f1cf61cd3efc8abcf931b6e3a65a0))


### Chores

* add per-file license evidence ([67d833d](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/67d833d47eb6edaeb4ebee870494539e17afc175))
* avoid failing Context7 refresh without secret ([c8bb791](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/c8bb7910cda65c2d02613354af0b37974ae4412d))
* **deps:** bump actions/checkout from 7.0.0 to 7.0.1 ([#20](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/20)) ([a74a9be](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/a74a9be72b7af74a53585177a76cc84d607a7e08))
* **deps:** bump actions/setup-go from 6.5.0 to 7.0.0 ([#19](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/19)) ([4e8e587](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/4e8e587a3e0e2851dbd907695447392923e5d6c0))
* enforce OpenSSF Gold quality gates ([02e56c2](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/02e56c2f421da6bc704f5d5985a7a74176da59d6))
* **internal:** codegen related update ([3f35f15](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/3f35f156efe4456f045727f5c43cbb3f402c817d))
* **internal:** version bump ([7fa34e8](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/7fa34e8ffa870f81e9f40acc58ee7b71d617b0f4))
* **internal:** version bump ([a1b46e4](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/a1b46e4d0112ff16b4fbc495ee740ea6588f12ab))
* **internal:** version bump ([e366cf0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/e366cf0a9830d9b5f1e85a673bec0cbe93fbdc0a))
* prepare v0.2.2 ([f59f21b](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/f59f21bb1a3ba8b8fe2ef855e208afcb5238ab20))
* prepare v0.2.3 ([a2610cc](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/a2610cc99d0ac5f6cb598be85508a37f5bd8bfa7))
* refresh Terraform provider JSON deps ([e395bdf](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/e395bdf0f9a204705baa883567cbee1eea17fdb3))
* sync generated SDK contracts ([496e12c](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/496e12c2c55a1417b2f4138cb52cbc2f9e6a34b8))
* update SDK settings ([7d3ff2b](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/7d3ff2be7ed845e126b47333a217d60ec3d2f9c1))
* update SDK settings ([f249e51](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/f249e5172109d4c406666ef227d78c4c4c6b2f97))
* update SDK settings ([22e5552](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/22e5552b3f56350ca04cba6c98e706d2e963f953))
* update SDK settings ([c25906d](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/c25906db34d19793829daab7f07dd8dd085adfb6))
* update SDK settings ([3933381](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/3933381cdc79cb408ecb416f67c3ba0f503d4288))
* update SDK settings ([f81776c](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/f81776cc84adf76f4e823f019d2121ba1296246b))
* update SDK settings ([02a5ae1](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/02a5ae17d27c1cacfbc3a6ac4aa9a918962a3144))


### Documentation

* add Contributor Covenant 2.1 Code of Conduct ([4e0d175](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/4e0d175a8d789f320c5bed9d1c5c6277b589e458))
* add DeepWiki badge ([c5fb7e5](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/c5fb7e5155cf5ffd2532486aa13158ea0507f423))
* clarify repository discovery ([cbded21](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/cbded216b7cb33aeaa85ebaa3d29a25fb0804eee))
* map common Terraform workflows ([#9](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/9)) ([746b306](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/746b3069736a93d53ed86162cf4cb0c1018b4240))
* remove generator vendor disclosure ([961a0c6](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/961a0c6a9ad167569f21b013c4e1ccdbeb4af1ed))

## 0.4.0 (2026-07-28)

Full Changelog: [v0.3.3...v0.4.0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.3.3...v0.4.0)

### Features

* **api:** api update ([3f1f391](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/3f1f39116af9700ac4bffc70014ca803e932d91e))
* **api:** api update ([58203b6](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/58203b626bccda299f4f155227a21c13aae6050d))
* **api:** api update ([5114703](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/51147038dafba1b26206d577ece63fec1b6d0cc4))


### Bug Fixes

* make JSON encoder cache concurrency-safe ([7b3e09a](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/7b3e09a8e87fe5a380a0809b8bf97e0495b6adfe))
* publish assets before immutable release ([#17](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/17)) ([216c7bb](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/216c7bbbc0f4d504a5731af9072f6930393de13c))
* remove stale integration provider surface ([8fe2514](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/8fe251402e2f2170a8b0f222bf19d44241dc1cc1))
* update grpc-go for security advisory ([#15](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/15)) ([a181f76](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/a181f76e190f1cf61cd3efc8abcf931b6e3a65a0))


### Chores

* add per-file license evidence ([67d833d](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/67d833d47eb6edaeb4ebee870494539e17afc175))
* avoid failing Context7 refresh without secret ([c8bb791](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/c8bb7910cda65c2d02613354af0b37974ae4412d))
* **deps:** bump actions/checkout from 7.0.0 to 7.0.1 ([#20](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/20)) ([a74a9be](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/a74a9be72b7af74a53585177a76cc84d607a7e08))
* **deps:** bump actions/setup-go from 6.5.0 to 7.0.0 ([#19](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/19)) ([4e8e587](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/4e8e587a3e0e2851dbd907695447392923e5d6c0))
* enforce OpenSSF Gold quality gates ([02e56c2](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/02e56c2f421da6bc704f5d5985a7a74176da59d6))
* prepare v0.2.2 ([f59f21b](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/f59f21bb1a3ba8b8fe2ef855e208afcb5238ab20))
* prepare v0.2.3 ([a2610cc](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/a2610cc99d0ac5f6cb598be85508a37f5bd8bfa7))
* refresh Terraform provider JSON deps ([e395bdf](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/e395bdf0f9a204705baa883567cbee1eea17fdb3))
* sync generated SDK contracts ([496e12c](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/496e12c2c55a1417b2f4138cb52cbc2f9e6a34b8))
* update SDK settings ([7d3ff2b](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/7d3ff2be7ed845e126b47333a217d60ec3d2f9c1))
* update SDK settings ([f249e51](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/f249e5172109d4c406666ef227d78c4c4c6b2f97))
* update SDK settings ([22e5552](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/22e5552b3f56350ca04cba6c98e706d2e963f953))
* update SDK settings ([c25906d](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/c25906db34d19793829daab7f07dd8dd085adfb6))
* update SDK settings ([3933381](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/3933381cdc79cb408ecb416f67c3ba0f503d4288))
* update SDK settings ([f81776c](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/f81776cc84adf76f4e823f019d2121ba1296246b))
* update SDK settings ([02a5ae1](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/02a5ae17d27c1cacfbc3a6ac4aa9a918962a3144))


### Documentation

* add Contributor Covenant 2.1 Code of Conduct ([4e0d175](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/4e0d175a8d789f320c5bed9d1c5c6277b589e458))
* add DeepWiki badge ([c5fb7e5](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/c5fb7e5155cf5ffd2532486aa13158ea0507f423))
* clarify repository discovery ([cbded21](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/cbded216b7cb33aeaa85ebaa3d29a25fb0804eee))
* map common Terraform workflows ([#9](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/9)) ([746b306](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/746b3069736a93d53ed86162cf4cb0c1018b4240))
* remove generator vendor disclosure ([961a0c6](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/961a0c6a9ad167569f21b013c4e1ccdbeb4af1ed))

## 0.3.3 (2026-07-25)

Full Changelog: [v0.3.2...v0.3.3](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.3.2...v0.3.3)

### Bug Fixes

* publish assets before immutable release ([#17](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/17)) ([216c7bb](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/216c7bbbc0f4d504a5731af9072f6930393de13c))
* update grpc-go for security advisory ([#15](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/15)) ([a181f76](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/a181f76e190f1cf61cd3efc8abcf931b6e3a65a0))

## 0.3.2 (2026-07-24)

Full Changelog: [v0.3.1...v0.3.2](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.3.1...v0.3.2)

### Bug Fixes

* make JSON encoder cache concurrency-safe ([7b3e09a](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/7b3e09a8e87fe5a380a0809b8bf97e0495b6adfe))


### Chores

* add per-file license evidence ([67d833d](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/67d833d47eb6edaeb4ebee870494539e17afc175))
* enforce OpenSSF Gold quality gates ([02e56c2](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/02e56c2f421da6bc704f5d5985a7a74176da59d6))


### Documentation

* clarify repository discovery ([cbded21](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/cbded216b7cb33aeaa85ebaa3d29a25fb0804eee))
* remove generator vendor disclosure ([961a0c6](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/961a0c6a9ad167569f21b013c4e1ccdbeb4af1ed))

## 0.3.1 (2026-07-23)

Full Changelog: [v0.3.0...v0.3.1](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.3.0...v0.3.1)

### Chores

* sync generated SDK contracts ([d882c64](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/d882c64902d51cfc5e405ce0c285fdf47a015c7c))


### Documentation

* map common Terraform workflows ([#9](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/issues/9)) ([746b306](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/746b3069736a93d53ed86162cf4cb0c1018b4240))

## 0.3.0 (2026-07-22)

Full Changelog: [v0.2.3...v0.3.0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.2.3...v0.3.0)

### Features

* **api:** propagate durable write actions ([2594085](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/259408527c83bc6d2c864947abc1f153d7b5dba2))
* **api:** propagate production write-action contract ([69b9125](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/69b91258cbfe5cfae7a6811ffa19cdadc378ef91))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([e6ab555](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/e6ab555bf9f3ef27c1f30423dde530f4b52326d5))


### Chores

* **internal:** codegen related update ([e145803](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/e1458031ea157c0706c3e04b480d36e4390ee0db))

## 0.2.1 (2026-07-13)

Full Changelog: [v0.2.0...v0.2.1](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.2.0...v0.2.1)

### Bug Fixes

* remove stale integration provider surface ([8fe2514](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/8fe251402e2f2170a8b0f222bf19d44241dc1cc1))


### Chores

* avoid failing Context7 refresh without secret ([c8bb791](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/c8bb7910cda65c2d02613354af0b37974ae4412d))
* refresh Terraform provider JSON deps ([e395bdf](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/e395bdf0f9a204705baa883567cbee1eea17fdb3))
* sync repo ([efde3b4](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/efde3b424e0fe7c5cb6d584285f52643bda425be))


### Documentation

* add Contributor Covenant 2.1 Code of Conduct ([4e0d175](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/4e0d175a8d789f320c5bed9d1c5c6277b589e458))
* add DeepWiki badge ([c5fb7e5](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/c5fb7e5155cf5ffd2532486aa13158ea0507f423))

## 0.2.0 (2026-04-01)

Full Changelog: [v0.1.0...v0.2.0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.1.0...v0.2.0)

### Features

* **api:** api update ([b327aed](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/b327aed5bf26b6fdb0aaf32ec0f801bd5f51277c))
* **api:** api update ([5e00339](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/5e0033925c0f005a19704795b558e98d3b021fe7))
* **api:** api update ([afc24cc](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/afc24ccc552306a7e29188446b4ac30de43277d2))


### Chores

* update SDK settings ([2571949](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/25719493602ba1074555bda63fc7de3b7fd71a94))
* update SDK settings ([fa6de94](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/fa6de9436ec2cd89355641cf22d372f20143fef0))
* update SDK settings ([ff45c69](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/ff45c69d72fe14b0cc2c597d4dadb9518e2e1e89))

## 0.1.0 (2026-03-30)

Full Changelog: [v0.0.1...v0.1.0](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/compare/v0.0.1...v0.1.0)

### Features

* **api:** api update ([3f1f391](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/3f1f39116af9700ac4bffc70014ca803e932d91e))
* **api:** api update ([58203b6](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/58203b626bccda299f4f155227a21c13aae6050d))
* **api:** api update ([5114703](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/51147038dafba1b26206d577ece63fec1b6d0cc4))


### Chores

* update SDK settings ([6d3dce5](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/6d3dce541ad3f460cdc9b8fe482baa0a782d5172))
* update SDK settings ([7d3ff2b](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/7d3ff2be7ed845e126b47333a217d60ec3d2f9c1))
* update SDK settings ([f249e51](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/f249e5172109d4c406666ef227d78c4c4c6b2f97))
* update SDK settings ([22e5552](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/22e5552b3f56350ca04cba6c98e706d2e963f953))
* update SDK settings ([c25906d](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/c25906db34d19793829daab7f07dd8dd085adfb6))
* update SDK settings ([3933381](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/3933381cdc79cb408ecb416f67c3ba0f503d4288))
* update SDK settings ([f81776c](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/f81776cc84adf76f4e823f019d2121ba1296246b))
* update SDK settings ([02a5ae1](https://github.com/Xquik-dev/terraform-provider-x-twitter-scraper/commit/02a5ae17d27c1cacfbc3a6ac4aa9a918962a3144))
