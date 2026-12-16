// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package internal

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/apienum"
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/services/event"
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/services/monitor"
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/services/monitor_keyword"
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/services/monitor_post"
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/services/webhook"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type describedAttribute interface {
	GetDescription() string
}

func validates(ctx context.Context, t *testing.T, attribute describedAttribute) func(string) bool {
	t.Helper()
	switch attribute := attribute.(type) {
	case interface{ ListValidators() []validator.List }:
		return func(value string) bool {
			request := validator.ListRequest{
				Path:        path.Root("event_types"),
				ConfigValue: types.ListValueMust(types.StringType, []attr.Value{types.StringValue(value)}),
			}
			for _, check := range attribute.ListValidators() {
				var response validator.ListResponse
				check.ValidateList(ctx, request, &response)
				if response.Diagnostics.HasError() {
					return false
				}
			}
			return true
		}
	case interface{ StringValidators() []validator.String }:
		return func(value string) bool {
			request := validator.StringRequest{Path: path.Root("type"), ConfigValue: types.StringValue(value)}
			for _, check := range attribute.StringValidators() {
				var response validator.StringResponse
				check.ValidateString(ctx, request, &response)
				if response.Diagnostics.HasError() {
					return false
				}
			}
			return true
		}
	}
	t.Fatalf("%T has neither list nor string validators", attribute)
	return nil
}

func TestEventTypeAttributesTakeEveryAPIEventType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	keyword := []string{
		"tweet.new", "tweet.reply", "tweet.retweet", "tweet.quote", "tweet.media",
		"tweet.link", "tweet.poll", "tweet.mention", "tweet.hashtag", "tweet.longform",
	}
	accountOnly := []string{
		"profile.avatar.changed", "profile.banner.changed", "profile.name.changed",
		"profile.username.changed", "profile.bio.changed", "profile.location.changed",
		"profile.url.changed", "profile.verified.changed", "profile.protected.changed",
		"profile.pinned_tweet.changed", "profile.unavailable.changed",
		"tweet.deleted", "broadcast.started", "space.started", "following.added",
		"following.removed", "follower.added", "follower.removed",
		"profile.followers.changed", "profile.following.changed",
	}
	account := slices.Concat(keyword, accountOnly)
	post := []string{
		"post.reply.new", "post.quote.new", "post.likes.changed", "post.retweets.changed",
		"post.replies.changed", "post.quotes.changed", "post.bookmarks.changed",
		"post.views.changed", "post.edited", "post.deleted",
	}
	invalidKeyword := slices.Concat(accountOnly, post, []string{"TWEET.NEW"})
	for _, test := range []struct {
		name      string
		attribute describedAttribute
		takes     []string
		refuses   []string
	}{
		{"monitor_keyword resource", monitorkeyword.ResourceSchema(ctx).Attributes["event_types"], keyword, invalidKeyword},
		{"monitor_keyword data source", monitorkeyword.DataSourceSchema(ctx).Attributes["event_types"], keyword, invalidKeyword},
		{"monitor resource", monitor.ResourceSchema(ctx).Attributes["event_types"], account, []string{"follower.gained", "post.reply.new"}},
		{"monitor data source", monitor.DataSourceSchema(ctx).Attributes["event_types"], account, []string{"follower.gained", "post.reply.new"}},
		{"webhook resource", webhook.ResourceSchema(ctx).Attributes["event_types"], slices.Concat(account, post), []string{"follower.gained", "follower.lost"}},
		{"event data source", event.DataSourceSchema(ctx).Attributes["type"], slices.Concat(account, post), []string{"follower.gained", "follower.lost"}},
		{"monitor_post resource", monitorpost.ResourceSchema(ctx).Attributes["event_types"], post, []string{"tweet.new", "follower.added"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			takes := validates(ctx, t, test.attribute)
			description := test.attribute.GetDescription()
			var refused, unlisted []string
			for _, value := range test.takes {
				if !takes(value) {
					refused = append(refused, value)
				}
				if !strings.Contains(description, strconv.Quote(value)) {
					unlisted = append(unlisted, value)
				}
			}
			if len(refused) > 0 || len(unlisted) > 0 {
				t.Errorf("The validators refuse %q, and the description leaves out %q.", refused, unlisted)
			}
			for _, value := range test.refuses {
				if takes(value) || strings.Contains(description, strconv.Quote(value)) {
					t.Errorf("The attribute takes or lists %q, which the API does not.", value)
				}
			}
		})
	}
}

func TestKeywordMonitorLimits(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	attributes := monitorkeyword.ResourceSchema(ctx).Attributes
	for name, limit := range map[string]int{"name": 80, "query": 512} {
		valid := validates(ctx, t, attributes[name])
		if valid("") || valid("  ") || valid(strings.Repeat("🚀", limit/2+1)) || !valid("x") || !valid(strings.Repeat("x", limit)) || valid(strings.Repeat("x", limit+1)) {
			t.Errorf("%s must take between 1 and %d characters", name, limit)
		}
	}
	attribute, ok := attributes["event_types"].(interface{ ListValidators() []validator.List })
	if !ok {
		t.Fatal("event_types must have list validators")
	}
	for _, test := range []struct {
		events []string
		valid  bool
	}{
		{nil, false},
		{[]string{"tweet.new"}, true},
		{[]string{"tweet.new", "tweet.new"}, false},
		{apienum.KeywordEventType, true},
		{slices.Concat(apienum.KeywordEventType, []string{"tweet.new"}), false},
	} {
		events := make([]attr.Value, len(test.events))
		for i, name := range test.events {
			events[i] = types.StringValue(name)
		}
		req := validator.ListRequest{Path: path.Root("event_types"), ConfigValue: types.ListValueMust(types.StringType, events)}
		var resp validator.ListResponse
		for _, check := range attribute.ListValidators() {
			check.ValidateList(ctx, req, &resp)
		}
		if resp.Diagnostics.HasError() == test.valid {
			t.Errorf("wrong validation result for %q", test.events)
		}
	}
}

func TestAccountMonitorLabelsAndPauseReasons(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	resource := monitor.ResourceSchema(ctx).Attributes
	valid := validates(ctx, t, resource["name"])
	if valid("") || valid(" two spaces") || !valid(strings.Repeat("x", 80)) || valid(strings.Repeat("x", 81)) {
		t.Error("account labels must use 1 to 80 characters with normalized spaces")
	}
	for _, attr := range []describedAttribute{resource["paused_reason"], monitor.DataSourceSchema(ctx).Attributes["paused_reason"]} {
		accepts := validates(ctx, t, attr)
		if !accepts("insufficient_credits") || !accepts("x_account_protected") || !accepts("x_user_not_found") || accepts("x_post_deleted") {
			t.Error("account monitor pause reasons differ from the API")
		}
	}
}
