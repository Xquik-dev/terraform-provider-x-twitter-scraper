// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package internal

import (
	"context"
	"embed"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

//go:embed testdata/data_sources
var dataSourceFixtures embed.FS

func TestDataSourcesReadTheSpecExamples(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		typeName string
		id       string
		path     string
		fixture  string
		want     map[string]stateWant
	}{
		{"x-twitter-scraper_account", "", "/api/v1/account", "account.json", map[string]stateWant{
			"subscription.status":                              wantText("active"),
			"subscription.tier":                                wantText("pro"),
			"subscription.current_period_end":                  wantText("2026-10-01T00:00:00Z"),
			"credit_info.auto_topup_stopped":                   wantBool(false),
			"monitor_billing.active_daily_estimate":            wantText("3360"),
			"monitor_billing.active_hourly_burn":               wantText("140"),
			"monitor_billing.credits_per_active_monitor_day":   wantText("1440"),
			"monitor_billing.credits_per_active_monitor_hour":  wantText("60"),
			"monitor_billing.credits_per_monitor_hour.account": wantText("40"),
			"monitor_billing.credits_per_monitor_hour.keyword": wantText("60"),
			"monitor_billing.credits_per_monitor_hour.post":    wantText("40"),
		}},
		{"x-twitter-scraper_monitor", "12", "/api/v1/monitors/12", "monitor.json", map[string]stateWant{
			"name": wantText("Launch"), "paused_reason": wantText("x_account_protected"),
		}},
		{"x-twitter-scraper_event", "9", "/api/v1/events/9", "event_post.json", map[string]stateWant{
			"monitor_type":    wantText("post"),
			"monitor_name":    wantText("Launch"),
			"post_id":         wantText("42"),
			"post_url":        wantText("https://x.com/example/status/42"),
			"author_id":       wantText("123"),
			"author_username": wantText("example"),
			"x_user_id":       wantNull{},
		}},
		{"x-twitter-scraper_event", "9", "/api/v1/events/9", "event_account.json", map[string]stateWant{
			"x_user_id":    wantText("321"),
			"monitor_type": wantText("account"),
			"author_id":    wantNull{},
			"post_url":     wantNull{},
		}},
		{"x-twitter-scraper_event", "9", "/api/v1/events/9", "event_keyword.json", map[string]stateWant{
			"keyword_monitor_id": wantText("21"),
			"query":              wantText("launch"),
			"monitor_type":       wantText("keyword"),
			"monitor_name":       wantNull{},
		}},
		{"x-twitter-scraper_monitor_keyword", "21", "/api/v1/monitors/keywords/21", "monitor_keyword_paused.json", map[string]stateWant{
			"name":          wantText("Launch"),
			"paused_at":     wantText("2026-01-01T13:00:00Z"),
			"paused_reason": wantText("insufficient_credits"),
			"event_types.0": wantText("tweet.link"),
		}},
		{"x-twitter-scraper_x_list", "4143408", "/api/v1/x/lists/4143408", "x_list.json", map[string]stateWant{
			"id":                    wantText("4143408"),
			"list.id":               wantText("4143408"),
			"list.name":             wantText("NASA Centers"),
			"list.description":      wantText("NASA has 10 centers"),
			"list.member_count":     wantNumber(11),
			"list.subscriber_count": wantNumber(859),
			"list.owner.id":         wantText("11348282"),
			"list.owner.username":   wantText("NASA"),
			"list.url":              wantText("https://x.com/i/lists/4143408"),
			"list.created_at":       wantText("2009-12-02T22:41:02.000Z"),
			"list.banner_url":       wantText("https://pbs.twimg.com/media/example.png"),
			"list.members_context":  wantText("11 members"),
		}},
		{"x-twitter-scraper_x_job", "1899202395210649861", "/api/v1/x/jobs/1899202395210649861", "x_job.json", map[string]stateWant{
			"job.id":                    wantText("1899202395210649861"),
			"job.title":                 wantText("Engineer"),
			"job.location_type":         wantText("remote"),
			"job.employment_type":       wantText("full_time"),
			"job.seniority_level":       wantText("lead"),
			"job.salary_min":            wantNumber(225000),
			"job.salary_currency_code":  wantText("USD"),
			"job.featured":              wantBool(true),
			"job.description_markdown":  wantText("# What is Commonware?"),
			"job.account.username":      wantText("commonwarexyz"),
			"job.account.verified":      wantBool(true),
			"job.account.verified_type": wantText("Business"),
		}},
		{"x-twitter-scraper_x_space", "1OGwblLjnQMKB", "/api/v1/x/spaces/1OGwblLjnQMKB", "x_space.json", map[string]stateWant{
			"space.id":                   wantText("1OGwblLjnQMKB"),
			"space.title":                wantText("Extending the Network to the Edge"),
			"space.state":                wantText("Ended"),
			"space.started_at":           wantText("2026-03-11T17:00:26.227Z"),
			"space.total_live_listeners": wantNumber(841),
			"space.total_replay_watched": wantNumber(609),
			"space.creator.username":     wantText("solana"),
			"space.admins.0.id":          wantText("951329744804392960"),
			"space.admins.0.username":    wantText("solana"),
			"space.tweet.text":           wantText("Extending the Network to the Edge"),
			"space.sharings.0.tweet":     wantTweetJSON{text: "Join the Space", urls: []string{}},
			"space.sharings.1.tweet":     wantTweetJSON{text: "Replay the Space", urls: []string{"https://x.com/i/spaces/1OGwblLjnQMKB"}},
		}},
		{"x-twitter-scraper_x_user", "NASA", "/api/v1/x/users/NASA", "x_user.json", map[string]stateWant{
			"username":                                wantText("NASA"),
			"followers":                               wantNumber(92376187),
			"verified_type":                           wantText("Government"),
			"profile_picture_original":                wantText("https://pbs.twimg.com/profile_images/1321163587679784960/0ZxKlEKB.jpg"),
			"birthdate.year":                          wantNumber(1958),
			"birthdate.month":                         wantNumber(10),
			"contact_info.links.0.url":                wantText("http://www.nasa.gov/"),
			"contact_info.links.0.network":            wantText("website"),
			"verification_reason.entities.0.url_type": wantText("ExternalUrl"),
		}},
		{"x-twitter-scraper_x_broadcast", "1nGeLMWbkpaKX", "/api/v1/x/broadcasts/1nGeLMWbkpaKX", "x_broadcast.json", map[string]stateWant{
			"broadcast.id":             wantText("1nGeLMWbkpaKX"),
			"broadcast.title":          wantText("USSF-259 Mission"),
			"broadcast.state":          wantText("Ended"),
			"broadcast.ended_at":       wantText("2026-09-17T01:17:35.036Z"),
			"broadcast.total_watched":  wantNumber(161758),
			"broadcast.total_watching": wantNumber(21639),
			"broadcast.width":          wantNumber(3840),
			"broadcast.creator.name":   wantText("SpaceX"),
			"broadcast.tweet.text":     wantText("USSF-259 Mission"),
		}},
		{"x-twitter-scraper_x_account", "42", "/api/v1/x/accounts/42", "x_account.json", map[string]stateWant{
			"x_username":   wantText("example"),
			"connected_at": wantText("2025-03-10T08:30:00Z"),
		}},
		{"x-twitter-scraper_x_account", "43", "/api/v1/x/accounts/43", "x_account_before_login.json", map[string]stateWant{
			"x_username":   wantText("example_new"),
			"connected_at": wantNull{},
		}},
		{"x-twitter-scraper_x_tweet", "2031735300000000000", "/api/v1/x/tweets/2031735300000000000", "x_tweet.json", map[string]stateWant{
			"tweet.community_unavailable.reason":                                 wantText("Suspended"),
			"tweet.quoted_tweet.community_unavailable.reason":                    wantText("Deleted"),
			"tweet.retweeted_tweet.community_unavailable":                        wantNull{},
			"tweet.parent_tweet.communityUnavailable.reason":                     wantText("Private"),
			"tweet.unknown_counts.0":                                             wantText("likeCount"),
			"tweet.media.0.other_sensitive_content":                              wantBool(false),
			"tweet.media.0.tags.0.user_id":                                       wantText("12"),
			"tweet.is_retweet":                                                   wantBool(true),
			"author.work_experience.0.company_name":                              wantText("Example"),
			"author.affiliates_highlighted_label.auxiliary_labels.0.description": wantText("Automated"),
			"author.identity_verification.override_verified_year":                wantNumber(2020),
			"tweet.id":                                   wantText("2031735300000000000"),
			"tweet.quoted_tweet.quoted_tweet.text":       wantText("Quoted quote"),
			"tweet.quoted_tweet.retweeted_tweet.text":    wantText("Quoted retweet"),
			"tweet.retweeted_tweet.quoted_tweet.text":    wantText("Retweeted quote"),
			"tweet.retweeted_tweet.retweeted_tweet.text": wantText("Retweeted retweet"),
		}},
		{"x-twitter-scraper_activity", "naF3xqHLWDTs", "/api/v1/activity/naF3xqHLWDTs", "activity.json", map[string]stateWant{
			"kind":                  wantText("monitor_change"),
			"status":                wantText("completed"),
			"request_id":            wantText("9f2c1d7e4b8a4c55a1e0d3b2c6f7a8e9"),
			"timestamps.created_at": wantText("2026-10-28T20:22:13.481Z"),
			"request.method":        wantText("PATCH"),
			"request.http_status":   wantNumber(200),
			"request.duration_ms":   wantNumber(37),
			"caller.auth_method":    wantText("api_key"),
			"caller.api_key.prefix": wantText("xq_ab12"),
			"caller.oauth_client":   wantNull{},
			"charge":                wantNull{},
			"details.monitorKind":   wantText(`"account"`),
			"related.0.id":          wantText("Q7wErTyUiOpA"),
			"related.0.created_at":  wantText("2026-10-21T09:12:40.002Z"),
		}},
		{"x-twitter-scraper_activity", "Q7wErTyUiOpA", "/api/v1/activity/Q7wErTyUiOpA", "activity_oauth_charged.json", map[string]stateWant{
			"request_id":                    wantNull{},
			"request":                       wantNull{},
			"caller.auth_method":            wantText("oauth"),
			"caller.api_key":                wantNull{},
			"caller.oauth_client.id":        wantText("claude"),
			"caller.oauth_client.name":      wantText("Claude"),
			"charge.credits":                wantNumber(1300),
			"charge.balance_after":          wantNumber(898700),
			"charge.at":                     wantText("2026-10-28T20:22:13.900Z"),
			"timestamps.created_at":         wantText("2026-10-28T20:22:13.481Z"),
			"timestamps.updated_at":         wantText("2026-10-28T20:22:14.002Z"),
			"timestamps.completed_at":       wantText("2026-10-28T20:22:13.950Z"),
			"timestamps.confirmed_at":       wantText("2026-10-28T20:22:13.900Z"),
			"timestamps.expires_at":         wantText("2026-10-29T20:22:13.481Z"),
			"timestamps.occurred_at":        wantText("2026-10-28T20:22:11.000Z"),
			"timestamps.discovered_at":      wantText("2026-10-28T20:22:12.204Z"),
			"timestamps.posted_at":          wantText("2026-10-27T15:00:00.000Z"),
			"timestamps.first_attempted_at": wantText("2026-10-28T20:22:13.610Z"),
			"timestamps.delivered_at":       wantText("2026-10-28T20:22:13.702Z"),
			"timestamps.next_retry_at":      wantText("2026-10-28T20:23:13.610Z"),
			"timestamps.exhausted_at":       wantText("2026-10-29T20:22:13.610Z"),
			"timestamps.drawn_at":           wantText("2026-10-28T20:22:15.330Z"),
			"timestamps.last_used_at":       wantText("2026-10-29T08:01:44.120Z"),
			"timestamps.paused_at":          wantText("2026-10-29T09:00:00.000Z"),
		}},
	} {
		t.Run(test.typeName, func(t *testing.T) {
			t.Parallel()

			fixture, err := dataSourceFixtures.ReadFile(path.Join("testdata", "data_sources", test.fixture))
			if err != nil {
				t.Fatal(err)
			}
			var requested string
			client := xtwitterscraper.NewClient(
				option.WithAPIKey("test-api-key"),
				option.WithBaseURL("https://example.invalid/api/v1/"),
				option.WithMaxRetries(0),
				option.WithMiddleware(func(request *http.Request, _ option.MiddlewareNext) (*http.Response, error) {
					requested = request.Method + " " + request.URL.Path
					response := httptest.NewRecorder()
					response.Header().Set("Content-Type", "application/json")
					_, _ = response.Write(fixture)
					return response.Result(), nil
				}),
			)

			state := readDataSource(t, dataSourceNamed(t, test.typeName), &client, test.id)

			assertEqual(t, "request", requested, "GET "+test.path)
			for attributePath, want := range test.want {
				want.check(t, attributePath, stateAt(t, state, attributePath))
			}
		})
	}
}

func TestDataSourceSchemasHaveNoDynamicAttributesInCollections(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	providerUnderTest := testProvider(t)
	for _, factory := range providerUnderTest.DataSources(ctx) {
		dataSourceUnderTest := factory()
		var metadata datasource.MetadataResponse
		dataSourceUnderTest.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "x-twitter-scraper"}, &metadata)
		t.Run(metadata.TypeName, func(t *testing.T) {
			t.Parallel()

			var schemaResponse datasource.SchemaResponse
			dataSourceUnderTest.Schema(ctx, datasource.SchemaRequest{}, &schemaResponse)
			if schemaResponse.Diagnostics.HasError() {
				t.Fatalf("data source schema failed with %v", schemaResponse.Diagnostics)
			}

			var walk func(tftypes.Type, string, bool)
			walk = func(attributeType tftypes.Type, attributePath string, inCollection bool) {
				if inCollection && attributeType.Is(tftypes.DynamicPseudoType) {
					t.Errorf("%s has a dynamic attribute inside a collection", attributePath)
				}
				switch attributeType := attributeType.(type) {
				case tftypes.Object:
					for name, childType := range attributeType.AttributeTypes {
						walk(childType, attributePath+"."+name, inCollection)
					}
				case tftypes.List:
					walk(attributeType.ElementType, attributePath+"[]", true)
				case tftypes.Set:
					walk(attributeType.ElementType, attributePath+"[]", true)
				case tftypes.Map:
					walk(attributeType.ElementType, attributePath+"[]", true)
				}
			}
			walk(schemaResponse.Schema.Type().TerraformType(ctx), metadata.TypeName, false)
		})
	}
}

func testProvider(t *testing.T) *XTwitterScraperProvider {
	t.Helper()
	providerUnderTest, ok := NewProvider("test")().(*XTwitterScraperProvider)
	if !ok {
		t.Fatal("NewProvider did not return *XTwitterScraperProvider")
	}
	return providerUnderTest
}

func dataSourceNamed(t *testing.T, typeName string) datasource.DataSource {
	t.Helper()
	providerUnderTest := testProvider(t)
	for _, factory := range providerUnderTest.DataSources(context.Background()) {
		dataSourceUnderTest := factory()
		var metadata datasource.MetadataResponse
		dataSourceUnderTest.Metadata(context.Background(), datasource.MetadataRequest{ProviderTypeName: "x-twitter-scraper"}, &metadata)
		if metadata.TypeName == typeName {
			return dataSourceUnderTest
		}
	}
	t.Fatalf("the provider has no data source %s", typeName)
	return nil
}

func readDataSource(t *testing.T, dataSourceUnderTest datasource.DataSource, client *xtwitterscraper.Client, id string) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	var schemaResponse datasource.SchemaResponse
	dataSourceUnderTest.Schema(ctx, datasource.SchemaRequest{}, &schemaResponse)
	var configureResponse datasource.ConfigureResponse
	configurable, ok := dataSourceUnderTest.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("data source does not accept a configured client")
	}
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("configure data source: %v", configureResponse.Diagnostics)
	}
	var readResponse datasource.ReadResponse
	readResponse.State.Schema = schemaResponse.Schema
	dataSourceUnderTest.Read(ctx, datasource.ReadRequest{
		Config: tfsdk.Config{Raw: rawObject(schemaResponse.Schema.Type(), map[string]string{"id": id}), Schema: schemaResponse.Schema},
	}, &readResponse)
	if readResponse.Diagnostics.HasError() {
		t.Fatalf("read data source: %v", readResponse.Diagnostics)
	}
	stateType := schemaResponse.Schema.Type().TerraformType(ctx)
	encoded, err := tfprotov6.NewDynamicValue(stateType, readResponse.State.Raw)
	if err != nil {
		t.Fatalf("encode data source state failed with %v", err)
	}
	state, err := encoded.Unmarshal(stateType)
	if err != nil {
		t.Fatalf("decode data source state failed with %v", err)
	}
	return state
}

type stateWant interface {
	check(t *testing.T, attributePath string, value tftypes.Value)
}

type wantText string

func (want wantText) check(t *testing.T, attributePath string, value tftypes.Value) {
	t.Helper()
	var text string
	if err := value.As(&text); err != nil || text != string(want) {
		t.Fatalf("%s = %q (%v), want %q", attributePath, text, err, string(want))
	}
}

type wantNull struct{}

func (wantNull) check(t *testing.T, attributePath string, value tftypes.Value) {
	t.Helper()
	if !value.IsNull() {
		t.Fatalf("%s = %v, want null", attributePath, value)
	}
}

type wantBool bool

func (want wantBool) check(t *testing.T, attributePath string, value tftypes.Value) {
	t.Helper()
	var flag bool
	if err := value.As(&flag); err != nil || flag != bool(want) {
		t.Fatalf("%s = %t (%v), want %t", attributePath, flag, err, bool(want))
	}
}

type wantNumber float64

func (want wantNumber) check(t *testing.T, attributePath string, value tftypes.Value) {
	t.Helper()
	number := new(big.Float)
	err := value.As(&number)
	if expected := big.NewFloat(float64(want)).String(); err != nil || number.String() != expected {
		t.Fatalf("%s = %s (%v), want %s", attributePath, number.String(), err, expected)
	}
}

type wantTweetJSON struct {
	text string
	urls []string
}

func (want wantTweetJSON) check(t *testing.T, attributePath string, value tftypes.Value) {
	t.Helper()
	var text string
	err := value.As(&text)
	var tweet struct {
		Text     string `json:"text"`
		Entities struct {
			URLs []struct {
				URL string `json:"url"`
			} `json:"urls"`
		} `json:"entities"`
	}
	if err == nil {
		decoder := json.NewDecoder(strings.NewReader(text))
		decoder.DisallowUnknownFields()
		err = decoder.Decode(&tweet)
	}
	urls := []string{}
	for _, url := range tweet.Entities.URLs {
		urls = append(urls, url.URL)
	}
	if err != nil || tweet.Text != want.text || !slices.Equal(urls, want.urls) {
		t.Fatalf("%s = %s (%v), want text %q and URLs %v", attributePath, text, err, want.text, want.urls)
	}
}

func stateAt(t *testing.T, state tftypes.Value, attributePath string) tftypes.Value {
	t.Helper()
	value := state
	for _, step := range strings.Split(attributePath, ".") {
		if index, err := strconv.Atoi(step); err == nil {
			var elements []tftypes.Value
			if err := value.As(&elements); err != nil || index >= len(elements) {
				t.Fatalf("%s is not in the state: %v", attributePath, err)
			}
			value = elements[index]
			continue
		}
		var attributes map[string]tftypes.Value
		if err := value.As(&attributes); err != nil {
			t.Fatalf("%s is not in the state: %v", attributePath, err)
		}
		child, ok := attributes[step]
		if !ok {
			t.Fatalf("%s is not in the state", attributePath)
		}
		value = child
	}
	return value
}
