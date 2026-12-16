// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package monitorpost

import (
	"context"
	"regexp"
	"strings"

	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/apienum"
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/customfield"
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/customvalidator"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*MonitorPostResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Watches 1 post's replies, quotes, counts, edits & deletion",
		Attributes: map[string]schema.Attribute{
			"author_affiliate":  schema.SingleNestedAttribute{Description: "Organization badge beside the author.", Computed: true, CustomType: customfield.NewNestedObjectType[AuthorAffiliateModel](ctx), Attributes: authorAffiliateAttributes()},
			"author_avatar_url": schema.StringAttribute{Description: "Public profile image of the author.", Computed: true},
			"author_verified":   schema.StringAttribute{Description: "Verification badge on the author profile.", Computed: true},
			"baseline":          schema.SingleNestedAttribute{Description: "Counts when tracking began.", Computed: true, CustomType: customfield.NewNestedObjectType[BaselineModel](ctx), Attributes: baselineAttributes()},
			"media":             schema.ListNestedAttribute{Description: "Media in the order X displays it.", Computed: true, CustomType: customfield.NewNestedObjectListType[MediaModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: mediaAttributes()}},
			"metrics":           schema.SingleNestedAttribute{Description: "Current counts and changes since tracking began.", Computed: true, CustomType: customfield.NewNestedObjectType[PostMetricsModel](ctx), Attributes: postMetricsAttributes(ctx)},
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"post": schema.StringAttribute{
				Description: "Post link or ID. x.com, twitter.com, mobile & /i/web/status/ links work with any query string.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIf(
						requiresReplaceForAnotherPost,
						"A post other than post_id replaces the monitor.",
						"A post other than `post_id` replaces the monitor.",
					),
				},
			},
			"name": schema.StringAttribute{
				Description: "Your own label for the post monitor. Its events carry it as monitorName. Use 1 to 80 characters with single spaces between words.",
				Optional:    true,
				Validators:  customvalidator.MonitorText(80),
			},
			"event_types": schema.ListAttribute{
				Description: "Post event types to send. Without it, a monitor sends new replies, new quotes, like & retweet changes, edits & deletion.\n" + apienum.Describe(apienum.PostEventType),
				Optional:    true,
				Computed:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 10),
					listvalidator.UniqueValues(),
					listvalidator.ValueStringsAre(
						stringvalidator.OneOf(apienum.PostEventType...),
					),
				},
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"is_active": schema.BoolAttribute{
				Description:   "Set it to false to create the monitor paused or to pause it. A paused monitor reads nothing & costs nothing until you set it to true.",
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"post_id": schema.StringAttribute{
				Description: "ID of the post you gave.",
				Computed:    true,
			},
			"post_url": schema.StringAttribute{
				Computed: true,
			},
			"author_id": schema.StringAttribute{
				Description: "Permanent X user ID of the post's author.",
				Computed:    true,
			},
			"author_username": schema.StringAttribute{
				Computed: true,
			},
			"author_name": schema.StringAttribute{
				Computed: true,
			},
			"text": schema.StringAttribute{
				Description: "Text of the newest version Xquik read.",
				Computed:    true,
			},
			"posted_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"created_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"next_billing_at": schema.StringAttribute{
				Description: "Next hourly credit charge time for this post monitor.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"paused_reason": schema.StringAttribute{
				Description: "Why Xquik paused this post monitor, such as insufficient_credits or x_post_deleted.",
				Computed:    true,
			},
			"paused_at": schema.StringAttribute{
				Description: "When Xquik paused this post monitor.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
		},
	}
}

func (r *MonitorPostResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *MonitorPostResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}

var postStatusID = regexp.MustCompile(`^(\d+)$|/status(?:es)?/(\d+)(?:[/?#]|$)`)

func requiresReplaceForAnotherPost(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	var postID types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("post_id"), &postID)...)
	match := postStatusID.FindStringSubmatch(strings.TrimSpace(req.PlanValue.ValueString()))
	resp.RequiresReplace = match == nil || match[1]+match[2] != postID.ValueString()
}

func authorAffiliateAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"badge_url":   schema.StringAttribute{Computed: true},
		"description": schema.StringAttribute{Computed: true},
		"url":         schema.StringAttribute{Computed: true},
	}
}

func baselineAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"at":        schema.StringAttribute{Computed: true},
		"bookmarks": schema.Int64Attribute{Computed: true},
		"likes":     schema.Int64Attribute{Computed: true},
		"quotes":    schema.Int64Attribute{Computed: true},
		"replies":   schema.Int64Attribute{Computed: true},
		"retweets":  schema.Int64Attribute{Computed: true},
		"views":     schema.Int64Attribute{Computed: true},
	}
}

func mediaAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"kind": schema.StringAttribute{Computed: true},
		"url":  schema.StringAttribute{Computed: true},
	}
}

func postMetricReadingAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"current": schema.Int64Attribute{Computed: true},
		"gain":    schema.Int64Attribute{Computed: true},
	}
}

func postMetricsAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"bookmarks": schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[PostMetricReadingModel](ctx), Attributes: postMetricReadingAttributes()},
		"likes":     schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[PostMetricReadingModel](ctx), Attributes: postMetricReadingAttributes()},
		"quotes":    schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[PostMetricReadingModel](ctx), Attributes: postMetricReadingAttributes()},
		"replies":   schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[PostMetricReadingModel](ctx), Attributes: postMetricReadingAttributes()},
		"retweets":  schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[PostMetricReadingModel](ctx), Attributes: postMetricReadingAttributes()},
		"views":     schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[PostMetricReadingModel](ctx), Attributes: postMetricReadingAttributes()},
	}
}
