// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package internal

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/services/monitor"
	monitorkeyword "github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/services/monitor_keyword"
)

func TestPlanRefusesANewPausedMonitor(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, monitorResource := range map[string]resource.Resource{"monitor": monitor.NewResource(), "monitor_keyword": monitorkeyword.NewResource()} {
		var schemaResponse resource.SchemaResponse
		monitorResource.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)
		objectType, ok := schemaResponse.Schema.Type().TerraformType(ctx).(tftypes.Object)
		if !ok {
			t.Fatalf("%s schema is not an object", name)
		}
		values := func(active tftypes.Value) tftypes.Value {
			attributes := map[string]tftypes.Value{}
			for attribute, attributeType := range objectType.AttributeTypes {
				attributes[attribute] = tftypes.NewValue(attributeType, nil)
			}
			attributes["is_active"] = active
			return tftypes.NewValue(objectType, attributes)
		}
		missing := tftypes.NewValue(objectType, nil)
		off, on, unset := tftypes.NewValue(tftypes.Bool, false), tftypes.NewValue(tftypes.Bool, true), tftypes.NewValue(tftypes.Bool, nil)
		for _, test := range []struct {
			name        string
			state, plan tftypes.Value
			refused     bool
		}{
			{"new and paused", missing, values(off), true},
			{"new and active", missing, values(on), false},
			{"new without is_active", missing, values(unset), false},
			{"existing and paused", values(on), values(off), false},
			{"removed", values(off), missing, false},
		} {
			modifier, ok := monitorResource.(resource.ResourceWithModifyPlan)
			if !ok {
				t.Fatalf("%s does not check its plan", name)
			}
			var response resource.ModifyPlanResponse
			modifier.ModifyPlan(ctx, resource.ModifyPlanRequest{
				Config: tfsdk.Config{Raw: test.plan, Schema: schemaResponse.Schema},
				Plan:   tfsdk.Plan{Raw: test.plan, Schema: schemaResponse.Schema},
				State:  tfsdk.State{Raw: test.state, Schema: schemaResponse.Schema},
			}, &response)
			if refused := response.Diagnostics.HasError(); refused != test.refused {
				t.Errorf("%s, %s: refused = %t, want %t: %v", name, test.name, refused, test.refused, response.Diagnostics)
			}
		}
	}
}
