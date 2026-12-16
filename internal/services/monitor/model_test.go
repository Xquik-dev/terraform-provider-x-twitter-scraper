// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package monitor

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
	"testing"
)

func TestAccountMonitorLabelAndStatus(t *testing.T) {
	t.Parallel()
	state := MonitorModel{Username: types.StringValue("example"), EventTypes: &[]types.String{types.StringValue("tweet.new")}, Name: types.StringValue("Launch"), IsActive: types.BoolValue(true)}
	body, err := state.MarshalJSON()
	if err != nil || gjson.GetBytes(body, "name").String() != "Launch" || gjson.GetBytes(body, "isActive").Exists() {
		t.Fatalf("unexpected monitor creation %s, error %v", body, err)
	}
	plan := state
	plan.Name = types.StringNull()
	patch, err := plan.MarshalJSONForUpdate(state)
	if err != nil || string(patch) != `{"name":null}` {
		t.Errorf("clearing the name sent %s, error %v", patch, err)
	}
	plan = state
	plan.IsActive = types.BoolValue(false)
	if _, err := plan.MarshalJSON(); err == nil {
		t.Error("a new account monitor cannot start paused")
	}
	patch, err = plan.MarshalJSONForUpdate(state)
	if err != nil || string(patch) != `{"isActive":false}` {
		t.Errorf("pausing sent %s, error %v", patch, err)
	}
}
