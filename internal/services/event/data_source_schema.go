// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package event

import (
	"context"
	"slices"

	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/apienum"
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*EventDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	eventTypes := slices.Concat(apienum.EventType, apienum.PostEventType)
	return schema.Schema{
		Description: "Read an event from an account, keyword or post monitor.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required: true,
			},
			"monitor_id": schema.StringAttribute{
				Computed: true,
			},
			"monitor_type": schema.StringAttribute{
				Description: "The source monitor watches an account, a keyword query or a post.",
				Computed:    true,
			},
			"monitor_name": schema.StringAttribute{
				Description: "Label when Xquik created the event. Renaming a monitor leaves earlier labels intact.",
				Computed:    true,
			},
			"x_user_id": schema.StringAttribute{
				Description: "Permanent X user ID of the monitored account.",
				Computed:    true,
			},
			"query": schema.StringAttribute{
				Description: "Search query that matched the post.",
				Computed:    true,
			},
			"keyword_monitor_id": schema.StringAttribute{
				Description: "ID of the keyword monitor.",
				Computed:    true,
			},
			"post_id": schema.StringAttribute{
				Description: "ID of the monitored post.",
				Computed:    true,
			},
			"post_url": schema.StringAttribute{
				Description: "Link to the monitored post.",
				Computed:    true,
			},
			"author_id": schema.StringAttribute{
				Description: "Permanent X user ID of the monitored post’s author.",
				Computed:    true,
			},
			"author_username": schema.StringAttribute{
				Description: "Current username of the monitored post’s author.",
				Computed:    true,
			},
			"occurred_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"type": schema.StringAttribute{
				Description: apienum.Describe(eventTypes),
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive(eventTypes...),
				},
			},
			"username": schema.StringAttribute{
				Computed: true,
			},
			"x_event_id": schema.StringAttribute{
				Computed: true,
			},
			"data": schema.MapAttribute{
				Computed:    true,
				CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
				ElementType: jsontypes.NormalizedType{},
			},
		},
	}
}

func (d *EventDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *EventDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
