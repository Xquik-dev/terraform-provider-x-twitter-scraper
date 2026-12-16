// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package event

import (
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type EventDataSourceModel struct {
	ID               types.String                          `tfsdk:"id" path:"id,required"`
	MonitorID        types.String                          `tfsdk:"monitor_id" json:"monitorId" api:"computed"`
	MonitorType      types.String                          `tfsdk:"monitor_type" json:"monitorType" api:"computed"`
	MonitorName      types.String                          `tfsdk:"monitor_name" json:"monitorName" api:"computed"`
	XUserID          types.String                          `tfsdk:"x_user_id" json:"xUserId" api:"computed"`
	Query            types.String                          `tfsdk:"query" json:"query" api:"computed"`
	KeywordMonitorID types.String                          `tfsdk:"keyword_monitor_id" json:"keywordMonitorId" api:"computed"`
	PostID           types.String                          `tfsdk:"post_id" json:"postId" api:"computed"`
	PostURL          types.String                          `tfsdk:"post_url" json:"postUrl" api:"computed"`
	AuthorID         types.String                          `tfsdk:"author_id" json:"authorId" api:"computed"`
	AuthorUsername   types.String                          `tfsdk:"author_username" json:"authorUsername" api:"computed"`
	OccurredAt       timetypes.RFC3339                     `tfsdk:"occurred_at" json:"occurredAt" api:"computed" format:"date-time"`
	Type             types.String                          `tfsdk:"type" json:"type" api:"computed"`
	Username         types.String                          `tfsdk:"username" json:"username" api:"computed"`
	XEventID         types.String                          `tfsdk:"x_event_id" json:"xEventId" api:"computed"`
	Data             customfield.Map[jsontypes.Normalized] `tfsdk:"data" json:"data" api:"computed"`
}
