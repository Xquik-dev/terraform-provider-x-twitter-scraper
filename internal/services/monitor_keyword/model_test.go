// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package monitorkeyword

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestKeywordMonitorRequests(t *testing.T) {
	t.Parallel()
	state := MonitorKeywordModel{
		Query:      types.StringValue("launch"),
		EventTypes: &[]types.String{types.StringValue("tweet.link")},
		Name:       types.StringValue("Launch"),
		IsActive:   types.BoolValue(true),
	}
	create, err := state.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(create, &fields); err != nil {
		t.Fatal(err)
	}
	want := map[string]json.RawMessage{"query": json.RawMessage(`"launch"`), "name": json.RawMessage(`"Launch"`), "eventTypes": json.RawMessage(`["tweet.link"]`)}
	if !maps.EqualFunc(fields, want, func(a, b json.RawMessage) bool { return string(a) == string(b) }) {
		t.Errorf("unexpected create request %s", create)
	}
	for _, value := range []types.Bool{types.BoolNull(), types.BoolUnknown()} {
		plan := state
		plan.IsActive = value
		body, err := plan.MarshalJSON()
		if err != nil || string(body) != string(create) {
			t.Errorf("creating with is_active %v sent %s with error %v", value, body, err)
		}
		if err := apijson.UnmarshalComputed([]byte(`{"isActive":true}`), &plan); err != nil || !plan.IsActive.ValueBool() {
			t.Errorf("failed to read the initial active status %v", err)
		}
	}
	plan := state
	plan.Name = types.StringNull()
	patch, err := plan.MarshalJSONForUpdate(state)
	if err != nil || string(patch) != `{"name":null}` {
		t.Errorf("clearing the label sent %s with error %v", patch, err)
	}
	plan = state
	plan.IsActive = types.BoolValue(false)
	if _, err := plan.MarshalJSON(); err == nil {
		t.Error("a keyword monitor always starts active")
	}
	patch, err = plan.MarshalJSONForUpdate(state)
	if err != nil || string(patch) != `{"isActive":false}` {
		t.Errorf("pausing sent %s with error %v", patch, err)
	}
}

func TestKeywordMonitorRefresh(t *testing.T) {
	t.Parallel()
	var state MonitorKeywordModel
	if err := apijson.Unmarshal([]byte(`{"name":"Launch","isActive":false,"pausedAt":"2026-01-01T13:00:00Z","pausedReason":"insufficient_credits"}`), &state); err != nil {
		t.Fatal(err)
	}
	if state.Name.ValueString() != "Launch" || state.PausedAt.ValueString() != "2026-01-01T13:00:00Z" || state.PausedReason.ValueString() != "insufficient_credits" {
		t.Errorf("missing label or pause details %v", state)
	}
	if err := apijson.Unmarshal([]byte(`{"isActive":true}`), &state); err != nil {
		t.Fatal(err)
	}
	if !state.Name.IsNull() || !state.PausedAt.IsNull() || !state.PausedReason.IsNull() {
		t.Errorf("refresh kept stale details %v", state)
	}
}
