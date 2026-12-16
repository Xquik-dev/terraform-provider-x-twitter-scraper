// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package monitorkeyword

import (
	"context"

	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/apienum"
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/customvalidator"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*MonitorKeywordResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Watch public posts that match an X search query.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description: "Label that appears on new events from this monitor. Use 1 to 80 characters with single spaces between words. Remove the label to clear it.",
				Optional:    true,
				Validators:  customvalidator.MonitorText(80),
			},
			"paused_at": schema.StringAttribute{
				Description: "When Xquik paused this monitor.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"paused_reason": schema.StringAttribute{
				Description: "Xquik reports insufficient_credits when the balance cannot cover the next hour.",
				Computed:    true,
			},
			"query": schema.StringAttribute{
				Description:   "X search query. Use 1 to 512 characters with single spaces between words.",
				Validators:    customvalidator.MonitorText(512),
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"event_types": schema.ListAttribute{
				Description: "Choose 1 to 10 distinct keyword events. " + apienum.Describe(apienum.KeywordEventType),
				Required:    true,
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 10),
					listvalidator.UniqueValues(),
					listvalidator.ValueStringsAre(stringvalidator.OneOf(apienum.KeywordEventType...)),
				},
				ElementType: types.StringType,
			},
			"is_active": schema.BoolAttribute{
				Description:   "New keyword monitors start active. Set this to false to pause an existing monitor or true to resume it.",
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
				Optional:      true,
			},
			"created_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"next_billing_at": schema.StringAttribute{
				Description: "Next hourly credit charge time for this keyword query monitor.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
		},
	}
}

func (r *MonitorKeywordResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *MonitorKeywordResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}
