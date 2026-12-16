// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtweet

import (
	"context"

	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*XTweetDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Description: "X post data lookup",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required: true,
			},
			"author": schema.SingleNestedAttribute{
				Description: "Tweet author profile. The lookup route always includes follower count and verification state. Other profile fields appear when available.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[XTweetAuthorDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"account_based_in":                  schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[AccountBasedInModel](ctx), Attributes: accountBasedInAttributes()},
					"account_based_in_accurate":         schema.BoolAttribute{Computed: true},
					"account_based_in_unavailable":      schema.BoolAttribute{Computed: true},
					"advertiser_account_service_levels": schema.ListAttribute{Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
					"advertiser_account_type":           schema.StringAttribute{Computed: true},
					"affiliate_username":                schema.StringAttribute{Computed: true},
					"birthdate":                         schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[BirthdateModel](ctx), Attributes: birthdateAttributes()},
					"business_profile_state":            schema.StringAttribute{Computed: true},
					"connected_via":                     schema.StringAttribute{Computed: true},
					"connected_via_accurate":            schema.BoolAttribute{Computed: true},
					"contact_info":                      schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[ProfileContactInfoModel](ctx), Attributes: profileContactInfoAttributes(ctx)},
					"default_profile":                   schema.BoolAttribute{Computed: true},
					"default_profile_image":             schema.BoolAttribute{Computed: true},
					"email":                             schema.StringAttribute{Computed: true},
					"fast_followers_count":              schema.Int64Attribute{Computed: true},
					"geo_enabled":                       schema.BoolAttribute{Computed: true},
					"grok_translated_bio":               schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
					"has_extended_profile":              schema.BoolAttribute{Computed: true},
					"is_translation_enabled":            schema.BoolAttribute{Computed: true},
					"listed_count":                      schema.Int64Attribute{Computed: true},
					"normal_followers_count":            schema.Int64Attribute{Computed: true},
					"professional":                      schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
					"profile_picture_original":          schema.StringAttribute{Computed: true},
					"redirects_to_username":             schema.StringAttribute{Computed: true},
					"retweeted_at":                      schema.StringAttribute{Computed: true},
					"subscribers_count":                 schema.Int64Attribute{Computed: true},
					"super_follows_user_profile_active": schema.BoolAttribute{Computed: true},
					"tip_jar":                           schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[UserTipJarModel](ctx), Attributes: userTipJarAttributes()},
					"username_changes":                  schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[UsernameChangesModel](ctx), Attributes: usernameChangesAttributes()},
					"verification_reason":               schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[VerificationReasonModel](ctx), Attributes: verificationReasonAttributes(ctx)},
					"withheld_scope":                    schema.StringAttribute{Computed: true},
					"work_experience":                   schema.ListNestedAttribute{Description: "Work history on the public profile.", Computed: true, CustomType: customfield.NewNestedObjectListType[UserWorkExperienceEntryModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userWorkExperienceEntryAttributes(ctx)}},
					"id": schema.StringAttribute{
						Computed: true,
					},
					"name": schema.StringAttribute{
						Computed: true,
					},
					"username": schema.StringAttribute{
						Computed: true,
					},
					"affiliates_highlighted_label": schema.SingleNestedAttribute{
						Description: "Organization affiliation label shown on an X profile.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetAuthorAffiliatesHighlightedLabelDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"auxiliary_labels": schema.ListNestedAttribute{Description: "Additional labels beside the affiliation.", Computed: true, CustomType: customfield.NewNestedObjectListType[UserAuxiliaryLabelModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userAuxiliaryLabelAttributes()}},
							"long_description": schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"badge_url": schema.StringAttribute{
								Computed: true,
							},
							"description": schema.StringAttribute{
								Computed: true,
							},
							"url": schema.StringAttribute{
								Computed: true,
							},
							"url_type": schema.StringAttribute{
								Computed: true,
							},
							"user_label_display_type": schema.StringAttribute{
								Computed: true,
							},
							"user_label_type": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"automated_by": schema.StringAttribute{
						Computed: true,
					},
					"business_account_affiliates_count": schema.Int64Attribute{
						Computed: true,
					},
					"community_role": schema.StringAttribute{
						Description: "Community role when returned by community member reads",
						Computed:    true,
					},
					"cover_picture": schema.StringAttribute{
						Computed: true,
					},
					"created_at": schema.StringAttribute{
						Computed: true,
					},
					"creator_subscriptions_count": schema.Int64Attribute{
						Computed: true,
					},
					"description": schema.StringAttribute{
						Computed: true,
					},
					"favourites_count": schema.Int64Attribute{
						Computed: true,
					},
					"followers": schema.Int64Attribute{
						Computed: true,
					},
					"following": schema.Int64Attribute{
						Computed: true,
					},
					"has_custom_timelines": schema.BoolAttribute{
						Computed: true,
					},
					"has_graduated_access": schema.BoolAttribute{
						Computed: true,
					},
					"has_hidden_subscriptions_on_profile": schema.BoolAttribute{
						Computed: true,
					},
					"highlights_info": schema.SingleNestedAttribute{
						Description: "Profile highlight availability and count metadata.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetAuthorHighlightsInfoDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"can_highlight_tweets": schema.BoolAttribute{
								Computed: true,
							},
							"highlighted_tweets": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"identity_verification": schema.SingleNestedAttribute{
						Description: "Identity verification metadata displayed by X.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetAuthorIdentityVerificationDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"override_verified_year": schema.Int64Attribute{Description: "Verification year shown on the profile.", Computed: true},
							"description": schema.StringAttribute{
								Computed: true,
							},
							"is_identity_verified": schema.BoolAttribute{
								Computed: true,
							},
							"verified_since_msec": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"is_automated": schema.BoolAttribute{
						Computed: true,
					},
					"is_blue_verified": schema.BoolAttribute{
						Description: "Whether X shows a blue verification badge",
						Computed:    true,
					},
					"is_profile_translatable": schema.BoolAttribute{
						Computed: true,
					},
					"is_translator": schema.BoolAttribute{
						Computed: true,
					},
					"is_verified": schema.BoolAttribute{
						Description: "Whether X marks the profile as verified",
						Computed:    true,
					},
					"location": schema.StringAttribute{
						Computed: true,
					},
					"media_count": schema.Int64Attribute{
						Computed: true,
					},
					"parody_commentary_fan_label": schema.StringAttribute{
						Computed: true,
					},
					"pinned_tweet_ids": schema.ListAttribute{
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"possibly_sensitive": schema.BoolAttribute{
						Computed: true,
					},
					"profile_bio": schema.MapAttribute{
						Description: "Structured profile bio with entity annotations",
						Computed:    true,
						CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
						ElementType: jsontypes.NormalizedType{},
					},
					"profile_banner_url": schema.StringAttribute{
						Description: "Original X profile banner field when available",
						Computed:    true,
					},
					"profile_description_language": schema.StringAttribute{
						Computed: true,
					},
					"profile_image_shape": schema.StringAttribute{
						Computed: true,
					},
					"profile_interstitial_type": schema.StringAttribute{
						Computed: true,
					},
					"profile_picture": schema.StringAttribute{
						Computed: true,
					},
					"profile_sort_enabled": schema.BoolAttribute{
						Computed: true,
					},
					"profile_translator_type": schema.StringAttribute{
						Computed: true,
					},
					"protected": schema.BoolAttribute{
						Description: "Whether the profile protects its posts",
						Computed:    true,
					},
					"statuses_count": schema.Int64Attribute{
						Computed: true,
					},
					"super_follow_eligible": schema.BoolAttribute{
						Computed: true,
					},
					"unavailable": schema.BoolAttribute{
						Computed: true,
					},
					"unavailable_reason": schema.StringAttribute{
						Computed: true,
					},
					"url": schema.StringAttribute{
						Computed: true,
					},
					"verified": schema.BoolAttribute{
						Computed: true,
					},
					"verified_type": schema.StringAttribute{
						Computed: true,
					},
					"withheld_in_countries": schema.ListAttribute{
						Computed:    true,
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
				},
			},
			"tweet": schema.SingleNestedAttribute{
				Description: "Full tweet with text, engagement metrics, media, and metadata. A zero metric can mean X did not report the count.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[XTweetTweetDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"author_unavailable":       schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetAuthorUnavailableModel](ctx), Attributes: tweetAuthorUnavailableAttributes()},
					"cashtag_attachments":      schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[CashtagAttachmentsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: cashtagAttachmentsAttributes()}},
					"community_id":             schema.StringAttribute{Computed: true},
					"community_name":           schema.StringAttribute{Computed: true},
					"community_unavailable":    schema.SingleNestedAttribute{Description: "Why X omitted the community.", Computed: true, CustomType: customfield.NewNestedObjectType[UnavailableReasonModel](ctx), Attributes: unavailableReasonAttributes()},
					"conversation_control":     schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[ConversationControlModel](ctx), Attributes: conversationControlAttributes(ctx)},
					"coordinates":              schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetPointModel](ctx), Attributes: tweetPointAttributes(ctx)},
					"exclusive_content":        schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetExclusiveContentModel](ctx), Attributes: tweetExclusiveContentAttributes()},
					"geo":                      schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetPointModel](ctx), Attributes: tweetPointAttributes(ctx)},
					"grok_share_attachment":    schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
					"grok_translated_post":     schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
					"has_community_notes":      schema.BoolAttribute{Computed: true},
					"interstitial":             schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetInterstitialModel](ctx), Attributes: tweetInterstitialAttributes(ctx)},
					"is_pinned":                schema.BoolAttribute{Computed: true},
					"is_retweet":               schema.BoolAttribute{Computed: true},
					"jetfuel_attachment":       schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
					"limited_actions":          schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[LimitedActionsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: limitedActionsAttributes(ctx)}},
					"live_event_context":       schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[LiveEventContextModel](ctx), Attributes: liveEventContextAttributes()},
					"parent_tweet":             schema.DynamicAttribute{Description: "Parent post with its original API field names.", Computed: true, CustomType: customfield.NormalizedDynamicType{}},
					"post_cta":                 schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
					"quoted_tweet_id":          schema.StringAttribute{Computed: true},
					"quoted_tweet_permalink":   schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[QuotedTweetPermalinkModel](ctx), Attributes: quotedTweetPermalinkAttributes()},
					"quoted_tweet_unavailable": schema.SingleNestedAttribute{Description: "Why X omitted the quoted post.", Computed: true, CustomType: customfield.NewNestedObjectType[UnavailableReasonModel](ctx), Attributes: unavailableReasonAttributes()},
					"reaction_context":         schema.DynamicAttribute{Computed: true, CustomType: customfield.NormalizedDynamicType{}},
					"retweeted_at":             schema.StringAttribute{Computed: true},
					"scopes":                   schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
					"soft_intervention":        schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[SoftInterventionModel](ctx), Attributes: softInterventionAttributes(ctx)},
					"sports_context":           schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[SportsContextModel](ctx), Attributes: sportsContextAttributes(ctx)},
					"subscriber_badge":         schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetSubscriberBadgeModel](ctx), Attributes: tweetSubscriberBadgeAttributes()},
					"text_highlights":          schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[TextHighlightsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: textHighlightsAttributes()}},
					"tombstone":                schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetTombstoneModel](ctx), Attributes: tweetTombstoneAttributes(ctx)},
					"unavailable_author_id":    schema.StringAttribute{Computed: true},
					"unknown_counts":           schema.ListAttribute{Description: "Counts that X omitted, even when their values appear as zero.", Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
					"unknown_fields":           schema.ListAttribute{Description: "Fields that X omitted from this post.", Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
					"unmentioned_user_ids":     schema.ListAttribute{Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
					"id": schema.StringAttribute{
						Computed: true,
					},
					"bookmark_count": schema.Int64Attribute{
						Computed: true,
					},
					"like_count": schema.Int64Attribute{
						Computed: true,
					},
					"quote_count": schema.Int64Attribute{
						Computed: true,
					},
					"reply_count": schema.Int64Attribute{
						Computed: true,
					},
					"retweet_count": schema.Int64Attribute{
						Computed: true,
					},
					"text": schema.StringAttribute{
						Computed: true,
					},
					"view_count": schema.Int64Attribute{
						Computed: true,
					},
					"article": schema.SingleNestedAttribute{
						Description: "Article metadata attached to a tweet.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetArticleDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"cover_media":     schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"lifecycle_state": schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"metadata":        schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"id": schema.StringAttribute{
								Computed: true,
							},
							"cover_media_url": schema.StringAttribute{
								Computed: true,
							},
							"preview_text": schema.StringAttribute{
								Computed: true,
							},
							"title": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"author": schema.SingleNestedAttribute{
						Description: "Tweet author profile. The lookup route always includes follower count and verification state. Other profile fields appear when available.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetAuthorDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"account_based_in":                  schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[AccountBasedInModel](ctx), Attributes: accountBasedInAttributes()},
							"account_based_in_accurate":         schema.BoolAttribute{Computed: true},
							"account_based_in_unavailable":      schema.BoolAttribute{Computed: true},
							"advertiser_account_service_levels": schema.ListAttribute{Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
							"advertiser_account_type":           schema.StringAttribute{Computed: true},
							"affiliate_username":                schema.StringAttribute{Computed: true},
							"birthdate":                         schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[BirthdateModel](ctx), Attributes: birthdateAttributes()},
							"business_profile_state":            schema.StringAttribute{Computed: true},
							"connected_via":                     schema.StringAttribute{Computed: true},
							"connected_via_accurate":            schema.BoolAttribute{Computed: true},
							"contact_info":                      schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[ProfileContactInfoModel](ctx), Attributes: profileContactInfoAttributes(ctx)},
							"default_profile":                   schema.BoolAttribute{Computed: true},
							"default_profile_image":             schema.BoolAttribute{Computed: true},
							"email":                             schema.StringAttribute{Computed: true},
							"fast_followers_count":              schema.Int64Attribute{Computed: true},
							"geo_enabled":                       schema.BoolAttribute{Computed: true},
							"grok_translated_bio":               schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"has_extended_profile":              schema.BoolAttribute{Computed: true},
							"is_translation_enabled":            schema.BoolAttribute{Computed: true},
							"listed_count":                      schema.Int64Attribute{Computed: true},
							"normal_followers_count":            schema.Int64Attribute{Computed: true},
							"professional":                      schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"profile_picture_original":          schema.StringAttribute{Computed: true},
							"redirects_to_username":             schema.StringAttribute{Computed: true},
							"retweeted_at":                      schema.StringAttribute{Computed: true},
							"subscribers_count":                 schema.Int64Attribute{Computed: true},
							"super_follows_user_profile_active": schema.BoolAttribute{Computed: true},
							"tip_jar":                           schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[UserTipJarModel](ctx), Attributes: userTipJarAttributes()},
							"username_changes":                  schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[UsernameChangesModel](ctx), Attributes: usernameChangesAttributes()},
							"verification_reason":               schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[VerificationReasonModel](ctx), Attributes: verificationReasonAttributes(ctx)},
							"withheld_scope":                    schema.StringAttribute{Computed: true},
							"work_experience":                   schema.ListNestedAttribute{Description: "Work history on the public profile.", Computed: true, CustomType: customfield.NewNestedObjectListType[UserWorkExperienceEntryModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userWorkExperienceEntryAttributes(ctx)}},
							"id": schema.StringAttribute{
								Computed: true,
							},
							"name": schema.StringAttribute{
								Computed: true,
							},
							"username": schema.StringAttribute{
								Computed: true,
							},
							"affiliates_highlighted_label": schema.SingleNestedAttribute{
								Description: "Organization affiliation label shown on an X profile.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetAuthorAffiliatesHighlightedLabelDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"auxiliary_labels": schema.ListNestedAttribute{Description: "Additional labels beside the affiliation.", Computed: true, CustomType: customfield.NewNestedObjectListType[UserAuxiliaryLabelModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userAuxiliaryLabelAttributes()}},
									"long_description": schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"badge_url": schema.StringAttribute{
										Computed: true,
									},
									"description": schema.StringAttribute{
										Computed: true,
									},
									"url": schema.StringAttribute{
										Computed: true,
									},
									"url_type": schema.StringAttribute{
										Computed: true,
									},
									"user_label_display_type": schema.StringAttribute{
										Computed: true,
									},
									"user_label_type": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"automated_by": schema.StringAttribute{
								Computed: true,
							},
							"business_account_affiliates_count": schema.Int64Attribute{
								Computed: true,
							},
							"community_role": schema.StringAttribute{
								Description: "Community role when returned by community member reads",
								Computed:    true,
							},
							"cover_picture": schema.StringAttribute{
								Computed: true,
							},
							"created_at": schema.StringAttribute{
								Computed: true,
							},
							"creator_subscriptions_count": schema.Int64Attribute{
								Computed: true,
							},
							"description": schema.StringAttribute{
								Computed: true,
							},
							"favourites_count": schema.Int64Attribute{
								Computed: true,
							},
							"followers": schema.Int64Attribute{
								Computed: true,
							},
							"following": schema.Int64Attribute{
								Computed: true,
							},
							"has_custom_timelines": schema.BoolAttribute{
								Computed: true,
							},
							"has_graduated_access": schema.BoolAttribute{
								Computed: true,
							},
							"has_hidden_subscriptions_on_profile": schema.BoolAttribute{
								Computed: true,
							},
							"highlights_info": schema.SingleNestedAttribute{
								Description: "Profile highlight availability and count metadata.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetAuthorHighlightsInfoDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"can_highlight_tweets": schema.BoolAttribute{
										Computed: true,
									},
									"highlighted_tweets": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"identity_verification": schema.SingleNestedAttribute{
								Description: "Identity verification metadata displayed by X.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetAuthorIdentityVerificationDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"override_verified_year": schema.Int64Attribute{Description: "Verification year shown on the profile.", Computed: true},
									"description": schema.StringAttribute{
										Computed: true,
									},
									"is_identity_verified": schema.BoolAttribute{
										Computed: true,
									},
									"verified_since_msec": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"is_automated": schema.BoolAttribute{
								Computed: true,
							},
							"is_blue_verified": schema.BoolAttribute{
								Description: "Whether X shows a blue verification badge",
								Computed:    true,
							},
							"is_profile_translatable": schema.BoolAttribute{
								Computed: true,
							},
							"is_translator": schema.BoolAttribute{
								Computed: true,
							},
							"is_verified": schema.BoolAttribute{
								Description: "Whether X marks the profile as verified",
								Computed:    true,
							},
							"location": schema.StringAttribute{
								Computed: true,
							},
							"media_count": schema.Int64Attribute{
								Computed: true,
							},
							"parody_commentary_fan_label": schema.StringAttribute{
								Computed: true,
							},
							"pinned_tweet_ids": schema.ListAttribute{
								Computed:    true,
								CustomType:  customfield.NewListType[types.String](ctx),
								ElementType: types.StringType,
							},
							"possibly_sensitive": schema.BoolAttribute{
								Computed: true,
							},
							"profile_bio": schema.MapAttribute{
								Description: "Structured profile bio with entity annotations",
								Computed:    true,
								CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
								ElementType: jsontypes.NormalizedType{},
							},
							"profile_banner_url": schema.StringAttribute{
								Description: "Original X profile banner field when available",
								Computed:    true,
							},
							"profile_description_language": schema.StringAttribute{
								Computed: true,
							},
							"profile_image_shape": schema.StringAttribute{
								Computed: true,
							},
							"profile_interstitial_type": schema.StringAttribute{
								Computed: true,
							},
							"profile_picture": schema.StringAttribute{
								Computed: true,
							},
							"profile_sort_enabled": schema.BoolAttribute{
								Computed: true,
							},
							"profile_translator_type": schema.StringAttribute{
								Computed: true,
							},
							"protected": schema.BoolAttribute{
								Description: "Whether the profile protects its posts",
								Computed:    true,
							},
							"statuses_count": schema.Int64Attribute{
								Computed: true,
							},
							"super_follow_eligible": schema.BoolAttribute{
								Computed: true,
							},
							"unavailable": schema.BoolAttribute{
								Computed: true,
							},
							"unavailable_reason": schema.StringAttribute{
								Computed: true,
							},
							"url": schema.StringAttribute{
								Computed: true,
							},
							"verified": schema.BoolAttribute{
								Computed: true,
							},
							"verified_type": schema.StringAttribute{
								Computed: true,
							},
							"withheld_in_countries": schema.ListAttribute{
								Computed:    true,
								CustomType:  customfield.NewListType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"card": schema.SingleNestedAttribute{
						Description: "Public card metadata attached to a tweet.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetCardDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"platform":              schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"user_reference_errors": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[UserReferenceErrorsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userReferenceErrorsAttributes()}},
							"user_references":       schema.DynamicAttribute{Computed: true, CustomType: customfield.NormalizedDynamicType{}},
							"id": schema.StringAttribute{
								Computed: true,
							},
							"binding_values": schema.MapAttribute{
								Computed:    true,
								CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
								ElementType: jsontypes.NormalizedType{},
							},
							"name": schema.StringAttribute{
								Computed: true,
							},
							"url": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"community_note": schema.SingleNestedAttribute{
						Description: "Community Note presentation metadata returned by X.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetCommunityNoteDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"footer_icon_type": schema.StringAttribute{Computed: true},
							"icon_type":        schema.StringAttribute{Computed: true},
							"metadata":         schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"id": schema.StringAttribute{
								Computed: true,
							},
							"destination_url": schema.StringAttribute{
								Computed: true,
							},
							"footer": schema.StringAttribute{
								Computed: true,
							},
							"short_title": schema.StringAttribute{
								Computed: true,
							},
							"subtitle": schema.StringAttribute{
								Computed: true,
							},
							"title": schema.StringAttribute{
								Computed: true,
							},
							"visual_style": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"content_disclosure": schema.SingleNestedAttribute{
						Description: "Content disclosure metadata shown by X when a tweet is labeled as paid partnership content or AI-generated media.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetContentDisclosureDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"advertising": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[XTweetTweetContentDisclosureAdvertisingDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"is_paid_promotion": schema.BoolAttribute{
										Description: "True when X labels the tweet as paid promotion content.",
										Computed:    true,
									},
								},
							},
							"ai_generated": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[XTweetTweetContentDisclosureAIGeneratedDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"detection_source": schema.StringAttribute{
										Description: "Source of the AI-generated media disclosure.",
										Computed:    true,
									},
									"has_ai_generated_media": schema.BoolAttribute{
										Description: "True when X labels the tweet as containing AI-generated media.",
										Computed:    true,
									},
								},
							},
						},
					},
					"conversation_id": schema.StringAttribute{
						Description: "ID of the root tweet in the conversation thread",
						Computed:    true,
					},
					"created_at": schema.StringAttribute{
						Computed: true,
					},
					"display_text_range": schema.ListAttribute{
						Description: "Start and end offsets for rendered tweet text",
						Computed:    true,
						CustomType:  customfield.NewListType[types.Int64](ctx),
						ElementType: types.Int64Type,
					},
					"edit": schema.SingleNestedAttribute{
						Description: "Edit history metadata returned by X.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetEditDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"initial_tweet_id": schema.StringAttribute{Computed: true},
							"editable_until_msecs": schema.StringAttribute{
								Computed: true,
							},
							"edit_tweet_ids": schema.ListAttribute{
								Computed:    true,
								CustomType:  customfield.NewListType[types.String](ctx),
								ElementType: types.StringType,
							},
						},
					},
					"entities": schema.MapAttribute{
						Description: "Parsed entities from the tweet text (URLs, mentions, hashtags, media)",
						Computed:    true,
						CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
						ElementType: jsontypes.NormalizedType{},
					},
					"in_reply_to_id": schema.StringAttribute{
						Description: "Tweet ID being replied to",
						Computed:    true,
					},
					"in_reply_to_user_id": schema.StringAttribute{
						Description: "User ID being replied to",
						Computed:    true,
					},
					"in_reply_to_username": schema.StringAttribute{
						Description: "Username being replied to",
						Computed:    true,
					},
					"is_limited_reply": schema.BoolAttribute{
						Description: "Whether replies are limited for this tweet",
						Computed:    true,
					},
					"is_note_tweet": schema.BoolAttribute{
						Description: "Whether this is a Note Tweet (long-form post, up to 25,000 characters)",
						Computed:    true,
					},
					"is_quote_status": schema.BoolAttribute{
						Description: "Whether this tweet quotes another tweet",
						Computed:    true,
					},
					"is_reply": schema.BoolAttribute{
						Description: "Whether this tweet is a reply to another tweet",
						Computed:    true,
					},
					"is_translatable": schema.BoolAttribute{
						Computed: true,
					},
					"lang": schema.StringAttribute{
						Description: "Tweet language code",
						Computed:    true,
					},
					"media": schema.ListNestedAttribute{
						Description: "Attached media items, omitted when the tweet has no media",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectListType[XTweetTweetMediaDataSourceModel](ctx),
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"adult_content":             schema.BoolAttribute{Computed: true},
								"availability_reason":       schema.StringAttribute{Computed: true},
								"description":               schema.StringAttribute{Computed: true},
								"edited_with_native_editor": schema.BoolAttribute{Computed: true},
								"embeddable":                schema.BoolAttribute{Computed: true},
								"graphic_violence":          schema.BoolAttribute{Computed: true},
								"grok_image_annotation":     schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[GrokImageAnnotationModel](ctx), Attributes: grokImageAnnotationAttributes()},
								"grok_post_id":              schema.StringAttribute{Computed: true},
								"other_sensitive_content":   schema.BoolAttribute{Computed: true},
								"source_status_id":          schema.StringAttribute{Computed: true},
								"source_user":               schema.StringAttribute{Description: "Source profile as JSON. Use jsondecode to read its fields.", Computed: true, CustomType: jsontypes.NormalizedType{}},
								"source_user_id":            schema.StringAttribute{Computed: true},
								"tags":                      schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[TagsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: tagsAttributes()}},
								"title":                     schema.StringAttribute{Computed: true},
								"visit_site_url":            schema.StringAttribute{Computed: true},
								"watch_now_url":             schema.StringAttribute{Computed: true},
								"media_url": schema.StringAttribute{
									Description: "Media preview URL",
									Computed:    true,
								},
								"type": schema.StringAttribute{
									Description: `Available values are "photo", "video" and "animated_gif".`,
									Computed:    true,
									Validators: []validator.String{
										stringvalidator.OneOfCaseInsensitive(
											"photo",
											"video",
											"animated_gif",
										),
									},
								},
								"url": schema.StringAttribute{
									Description: "X media link from the tweet",
									Computed:    true,
								},
								"id": schema.StringAttribute{
									Description: "X media entity ID.",
									Computed:    true,
								},
								"allow_download": schema.BoolAttribute{
									Description: "Whether X permits direct media download.",
									Computed:    true,
								},
								"alt_text": schema.StringAttribute{
									Description: "Accessibility text supplied for the media.",
									Computed:    true,
								},
								"aspect_ratio": schema.ListAttribute{
									Description: "Video aspect ratio as width and height.",
									Computed:    true,
									CustomType:  customfield.NewListType[types.Int64](ctx),
									ElementType: types.Int64Type,
								},
								"availability_status": schema.StringAttribute{
									Description: "Media availability state reported by X.",
									Computed:    true,
								},
								"display_url": schema.StringAttribute{
									Description: "Display-friendly media URL reported by X.",
									Computed:    true,
								},
								"duration_millis": schema.Int64Attribute{
									Description: "Video duration in milliseconds.",
									Computed:    true,
								},
								"expanded_url": schema.StringAttribute{
									Description: "Expanded X media URL.",
									Computed:    true,
								},
								"face_rects": schema.MapAttribute{
									Description: "Face-aware crop rectangles grouped by media size.",
									Computed:    true,
									CustomType:  customfield.NewMapType[customfield.NestedObjectList[XTweetTweetMediaFaceRectsDataSourceModel]](ctx),
									ElementType: types.ListType{
										ElemType: types.ObjectType{
											AttrTypes: map[string]attr.Type{"h": schema.Int64Attribute{
												Required: true,
											}.GetType(), "w": schema.Int64Attribute{
												Required: true,
											}.GetType(), "x": schema.Int64Attribute{
												Required: true,
											}.GetType(), "y": schema.Int64Attribute{
												Required: true,
											}.GetType()},
										},
									},
								},
								"focus_rects": schema.ListNestedAttribute{
									Description: "Suggested image crops reported by X.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[XTweetTweetMediaFocusRectsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"h": schema.Int64Attribute{
												Computed: true,
											},
											"w": schema.Int64Attribute{
												Computed: true,
											},
											"x": schema.Int64Attribute{
												Computed: true,
											},
											"y": schema.Int64Attribute{
												Computed: true,
											},
										},
									},
								},
								"height": schema.Int64Attribute{
									Description: "Original media height.",
									Computed:    true,
								},
								"indices": schema.ListAttribute{
									Description: "Media entity offsets in the tweet text.",
									Computed:    true,
									CustomType:  customfield.NewListType[types.Int64](ctx),
									ElementType: types.Int64Type,
								},
								"media_key": schema.StringAttribute{
									Description: "Stable X media key.",
									Computed:    true,
								},
								"monetizable": schema.BoolAttribute{
									Description: "Whether X reports the media as monetizable.",
									Computed:    true,
								},
								"sizes": schema.MapNestedAttribute{
									Description: "Named media renditions and resize modes.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectMapType[XTweetTweetMediaSizesDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"h": schema.Int64Attribute{
												Computed: true,
											},
											"resize": schema.StringAttribute{
												Computed: true,
											},
											"w": schema.Int64Attribute{
												Computed: true,
											},
										},
									},
								},
								"video_variants": schema.ListNestedAttribute{
									Description: "Available video encodings, ordered as returned",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[XTweetTweetMediaVideoVariantsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"content_type": schema.StringAttribute{
												Computed: true,
											},
											"url": schema.StringAttribute{
												Computed: true,
											},
											"bitrate": schema.Int64Attribute{
												Computed: true,
											},
										},
									},
								},
								"width": schema.Int64Attribute{
									Description: "Original media width.",
									Computed:    true,
								},
							},
						},
					},
					"note_tweet": schema.SingleNestedAttribute{
						Description: "Complete Note Tweet content and rich-text metadata.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetNoteTweetDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"inline_media": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[InlineMediaModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: inlineMediaAttributes()}},
							"note_id":      schema.StringAttribute{Computed: true},
							"text": schema.StringAttribute{
								Computed: true,
							},
							"id": schema.StringAttribute{
								Computed: true,
							},
							"entities": schema.MapAttribute{
								Computed:    true,
								CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
								ElementType: jsontypes.NormalizedType{},
							},
							"is_expandable": schema.BoolAttribute{
								Computed: true,
							},
							"richtext_tags": schema.ListNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectListType[XTweetTweetNoteTweetRichtextTagsDataSourceModel](ctx),
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"from_index": schema.Int64Attribute{
											Computed: true,
										},
										"to_index": schema.Int64Attribute{
											Computed: true,
										},
										"types": schema.ListAttribute{
											Computed:    true,
											CustomType:  customfield.NewListType[types.String](ctx),
											ElementType: types.StringType,
										},
									},
								},
							},
						},
					},
					"place": schema.SingleNestedAttribute{
						Description: "Public place metadata attached to a tweet.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetPlaceDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"id": schema.StringAttribute{
								Computed: true,
							},
							"bounding_box": schema.MapAttribute{
								Computed:    true,
								CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
								ElementType: jsontypes.NormalizedType{},
							},
							"country": schema.StringAttribute{
								Computed: true,
							},
							"country_code": schema.StringAttribute{
								Computed: true,
							},
							"full_name": schema.StringAttribute{
								Computed: true,
							},
							"name": schema.StringAttribute{
								Computed: true,
							},
							"place_type": schema.StringAttribute{
								Computed: true,
							},
							"url": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"possibly_sensitive": schema.BoolAttribute{
						Computed: true,
					},
					"previous_counts": schema.SingleNestedAttribute{
						Description: "Engagement counts retained from a prior tweet edit.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetPreviousCountsDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"bookmark_count": schema.Int64Attribute{
								Computed: true,
							},
							"like_count": schema.Int64Attribute{
								Computed: true,
							},
							"quote_count": schema.Int64Attribute{
								Computed: true,
							},
							"reply_count": schema.Int64Attribute{
								Computed: true,
							},
							"retweet_count": schema.Int64Attribute{
								Computed: true,
							},
						},
					},
					"quoted_tweet": schema.SingleNestedAttribute{
						Description: "Quoted or retweeted tweet context. Every object includes id, text, and engagement metrics. A zero metric can mean X did not report the count. Author, media, and conversation fields appear when available.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"author_unavailable":       schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetAuthorUnavailableModel](ctx), Attributes: tweetAuthorUnavailableAttributes()},
							"cashtag_attachments":      schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[CashtagAttachmentsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: cashtagAttachmentsAttributes()}},
							"community_id":             schema.StringAttribute{Computed: true},
							"community_name":           schema.StringAttribute{Computed: true},
							"community_unavailable":    schema.SingleNestedAttribute{Description: "Why X omitted the community.", Computed: true, CustomType: customfield.NewNestedObjectType[UnavailableReasonModel](ctx), Attributes: unavailableReasonAttributes()},
							"conversation_control":     schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[ConversationControlModel](ctx), Attributes: conversationControlAttributes(ctx)},
							"coordinates":              schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetPointModel](ctx), Attributes: tweetPointAttributes(ctx)},
							"exclusive_content":        schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetExclusiveContentModel](ctx), Attributes: tweetExclusiveContentAttributes()},
							"geo":                      schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetPointModel](ctx), Attributes: tweetPointAttributes(ctx)},
							"grok_share_attachment":    schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"grok_translated_post":     schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"has_community_notes":      schema.BoolAttribute{Computed: true},
							"interstitial":             schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetInterstitialModel](ctx), Attributes: tweetInterstitialAttributes(ctx)},
							"is_pinned":                schema.BoolAttribute{Computed: true},
							"is_retweet":               schema.BoolAttribute{Computed: true},
							"jetfuel_attachment":       schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"limited_actions":          schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[LimitedActionsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: limitedActionsAttributes(ctx)}},
							"live_event_context":       schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[LiveEventContextModel](ctx), Attributes: liveEventContextAttributes()},
							"parent_tweet":             schema.DynamicAttribute{Description: "Parent post with its original API field names.", Computed: true, CustomType: customfield.NormalizedDynamicType{}},
							"post_cta":                 schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"quoted_tweet_id":          schema.StringAttribute{Computed: true},
							"quoted_tweet_permalink":   schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[QuotedTweetPermalinkModel](ctx), Attributes: quotedTweetPermalinkAttributes()},
							"quoted_tweet_unavailable": schema.SingleNestedAttribute{Description: "Why X omitted the quoted post.", Computed: true, CustomType: customfield.NewNestedObjectType[UnavailableReasonModel](ctx), Attributes: unavailableReasonAttributes()},
							"reaction_context":         schema.DynamicAttribute{Computed: true, CustomType: customfield.NormalizedDynamicType{}},
							"retweeted_at":             schema.StringAttribute{Computed: true},
							"scopes":                   schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"soft_intervention":        schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[SoftInterventionModel](ctx), Attributes: softInterventionAttributes(ctx)},
							"sports_context":           schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[SportsContextModel](ctx), Attributes: sportsContextAttributes(ctx)},
							"subscriber_badge":         schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetSubscriberBadgeModel](ctx), Attributes: tweetSubscriberBadgeAttributes()},
							"text_highlights":          schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[TextHighlightsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: textHighlightsAttributes()}},
							"tombstone":                schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetTombstoneModel](ctx), Attributes: tweetTombstoneAttributes(ctx)},
							"unavailable_author_id":    schema.StringAttribute{Computed: true},
							"unknown_counts":           schema.ListAttribute{Description: "Counts that X omitted, even when their values appear as zero.", Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
							"unknown_fields":           schema.ListAttribute{Description: "Fields that X omitted from this post.", Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
							"unmentioned_user_ids":     schema.ListAttribute{Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
							"id": schema.StringAttribute{
								Computed: true,
							},
							"bookmark_count": schema.Int64Attribute{
								Computed: true,
							},
							"like_count": schema.Int64Attribute{
								Computed: true,
							},
							"quote_count": schema.Int64Attribute{
								Computed: true,
							},
							"reply_count": schema.Int64Attribute{
								Computed: true,
							},
							"retweet_count": schema.Int64Attribute{
								Computed: true,
							},
							"text": schema.StringAttribute{
								Computed: true,
							},
							"view_count": schema.Int64Attribute{
								Computed: true,
							},
							"article": schema.SingleNestedAttribute{
								Description: "Article metadata attached to a tweet.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetArticleDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"cover_media":     schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"lifecycle_state": schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"metadata":        schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"id": schema.StringAttribute{
										Computed: true,
									},
									"cover_media_url": schema.StringAttribute{
										Computed: true,
									},
									"preview_text": schema.StringAttribute{
										Computed: true,
									},
									"title": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"author": schema.SingleNestedAttribute{
								Description: "X user profile with bio, follower counts, and verification status.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetAuthorDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"account_based_in":                  schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[AccountBasedInModel](ctx), Attributes: accountBasedInAttributes()},
									"account_based_in_accurate":         schema.BoolAttribute{Computed: true},
									"account_based_in_unavailable":      schema.BoolAttribute{Computed: true},
									"advertiser_account_service_levels": schema.ListAttribute{Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
									"advertiser_account_type":           schema.StringAttribute{Computed: true},
									"affiliate_username":                schema.StringAttribute{Computed: true},
									"birthdate":                         schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[BirthdateModel](ctx), Attributes: birthdateAttributes()},
									"business_profile_state":            schema.StringAttribute{Computed: true},
									"connected_via":                     schema.StringAttribute{Computed: true},
									"connected_via_accurate":            schema.BoolAttribute{Computed: true},
									"contact_info":                      schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[ProfileContactInfoModel](ctx), Attributes: profileContactInfoAttributes(ctx)},
									"default_profile":                   schema.BoolAttribute{Computed: true},
									"default_profile_image":             schema.BoolAttribute{Computed: true},
									"email":                             schema.StringAttribute{Computed: true},
									"fast_followers_count":              schema.Int64Attribute{Computed: true},
									"geo_enabled":                       schema.BoolAttribute{Computed: true},
									"grok_translated_bio":               schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"has_extended_profile":              schema.BoolAttribute{Computed: true},
									"is_translation_enabled":            schema.BoolAttribute{Computed: true},
									"listed_count":                      schema.Int64Attribute{Computed: true},
									"normal_followers_count":            schema.Int64Attribute{Computed: true},
									"professional":                      schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"profile_picture_original":          schema.StringAttribute{Computed: true},
									"redirects_to_username":             schema.StringAttribute{Computed: true},
									"retweeted_at":                      schema.StringAttribute{Computed: true},
									"subscribers_count":                 schema.Int64Attribute{Computed: true},
									"super_follows_user_profile_active": schema.BoolAttribute{Computed: true},
									"tip_jar":                           schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[UserTipJarModel](ctx), Attributes: userTipJarAttributes()},
									"username_changes":                  schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[UsernameChangesModel](ctx), Attributes: usernameChangesAttributes()},
									"verification_reason":               schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[VerificationReasonModel](ctx), Attributes: verificationReasonAttributes(ctx)},
									"withheld_scope":                    schema.StringAttribute{Computed: true},
									"work_experience":                   schema.ListNestedAttribute{Description: "Work history on the public profile.", Computed: true, CustomType: customfield.NewNestedObjectListType[UserWorkExperienceEntryModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userWorkExperienceEntryAttributes(ctx)}},
									"id": schema.StringAttribute{
										Computed: true,
									},
									"name": schema.StringAttribute{
										Computed: true,
									},
									"username": schema.StringAttribute{
										Computed: true,
									},
									"affiliates_highlighted_label": schema.SingleNestedAttribute{
										Description: "Organization affiliation label shown on an X profile.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetAuthorAffiliatesHighlightedLabelDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"auxiliary_labels": schema.ListNestedAttribute{Description: "Additional labels beside the affiliation.", Computed: true, CustomType: customfield.NewNestedObjectListType[UserAuxiliaryLabelModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userAuxiliaryLabelAttributes()}},
											"long_description": schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
											"badge_url": schema.StringAttribute{
												Computed: true,
											},
											"description": schema.StringAttribute{
												Computed: true,
											},
											"url": schema.StringAttribute{
												Computed: true,
											},
											"url_type": schema.StringAttribute{
												Computed: true,
											},
											"user_label_display_type": schema.StringAttribute{
												Computed: true,
											},
											"user_label_type": schema.StringAttribute{
												Computed: true,
											},
										},
									},
									"automated_by": schema.StringAttribute{
										Computed: true,
									},
									"business_account_affiliates_count": schema.Int64Attribute{
										Computed: true,
									},
									"community_role": schema.StringAttribute{
										Description: "Community role when returned by community member reads",
										Computed:    true,
									},
									"cover_picture": schema.StringAttribute{
										Computed: true,
									},
									"created_at": schema.StringAttribute{
										Computed: true,
									},
									"creator_subscriptions_count": schema.Int64Attribute{
										Computed: true,
									},
									"description": schema.StringAttribute{
										Computed: true,
									},
									"favourites_count": schema.Int64Attribute{
										Computed: true,
									},
									"followers": schema.Int64Attribute{
										Computed: true,
									},
									"following": schema.Int64Attribute{
										Computed: true,
									},
									"has_custom_timelines": schema.BoolAttribute{
										Computed: true,
									},
									"has_graduated_access": schema.BoolAttribute{
										Computed: true,
									},
									"has_hidden_subscriptions_on_profile": schema.BoolAttribute{
										Computed: true,
									},
									"highlights_info": schema.SingleNestedAttribute{
										Description: "Profile highlight availability and count metadata.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetAuthorHighlightsInfoDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"can_highlight_tweets": schema.BoolAttribute{
												Computed: true,
											},
											"highlighted_tweets": schema.StringAttribute{
												Computed: true,
											},
										},
									},
									"identity_verification": schema.SingleNestedAttribute{
										Description: "Identity verification metadata displayed by X.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetAuthorIdentityVerificationDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"override_verified_year": schema.Int64Attribute{Description: "Verification year shown on the profile.", Computed: true},
											"description": schema.StringAttribute{
												Computed: true,
											},
											"is_identity_verified": schema.BoolAttribute{
												Computed: true,
											},
											"verified_since_msec": schema.StringAttribute{
												Computed: true,
											},
										},
									},
									"is_automated": schema.BoolAttribute{
										Computed: true,
									},
									"is_blue_verified": schema.BoolAttribute{
										Description: "Whether X shows a blue verification badge",
										Computed:    true,
									},
									"is_profile_translatable": schema.BoolAttribute{
										Computed: true,
									},
									"is_translator": schema.BoolAttribute{
										Computed: true,
									},
									"is_verified": schema.BoolAttribute{
										Description: "Whether X marks the profile as verified",
										Computed:    true,
									},
									"location": schema.StringAttribute{
										Computed: true,
									},
									"media_count": schema.Int64Attribute{
										Computed: true,
									},
									"parody_commentary_fan_label": schema.StringAttribute{
										Computed: true,
									},
									"pinned_tweet_ids": schema.ListAttribute{
										Computed:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"possibly_sensitive": schema.BoolAttribute{
										Computed: true,
									},
									"profile_bio": schema.MapAttribute{
										Description: "Structured profile bio with entity annotations",
										Computed:    true,
										CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
										ElementType: jsontypes.NormalizedType{},
									},
									"profile_banner_url": schema.StringAttribute{
										Description: "Original X profile banner field when available",
										Computed:    true,
									},
									"profile_description_language": schema.StringAttribute{
										Computed: true,
									},
									"profile_image_shape": schema.StringAttribute{
										Computed: true,
									},
									"profile_interstitial_type": schema.StringAttribute{
										Computed: true,
									},
									"profile_picture": schema.StringAttribute{
										Computed: true,
									},
									"profile_sort_enabled": schema.BoolAttribute{
										Computed: true,
									},
									"profile_translator_type": schema.StringAttribute{
										Computed: true,
									},
									"protected": schema.BoolAttribute{
										Description: "Whether the profile protects its posts",
										Computed:    true,
									},
									"statuses_count": schema.Int64Attribute{
										Computed: true,
									},
									"super_follow_eligible": schema.BoolAttribute{
										Computed: true,
									},
									"unavailable": schema.BoolAttribute{
										Computed: true,
									},
									"unavailable_reason": schema.StringAttribute{
										Computed: true,
									},
									"url": schema.StringAttribute{
										Computed: true,
									},
									"verified": schema.BoolAttribute{
										Computed: true,
									},
									"verified_type": schema.StringAttribute{
										Computed: true,
									},
									"withheld_in_countries": schema.ListAttribute{
										Computed:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
								},
							},
							"card": schema.SingleNestedAttribute{
								Description: "Public card metadata attached to a tweet.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetCardDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"platform":              schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"user_reference_errors": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[UserReferenceErrorsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userReferenceErrorsAttributes()}},
									"user_references":       schema.DynamicAttribute{Computed: true, CustomType: customfield.NormalizedDynamicType{}},
									"id": schema.StringAttribute{
										Computed: true,
									},
									"binding_values": schema.MapAttribute{
										Computed:    true,
										CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
										ElementType: jsontypes.NormalizedType{},
									},
									"name": schema.StringAttribute{
										Computed: true,
									},
									"url": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"community_note": schema.SingleNestedAttribute{
								Description: "Community Note presentation metadata returned by X.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetCommunityNoteDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"footer_icon_type": schema.StringAttribute{Computed: true},
									"icon_type":        schema.StringAttribute{Computed: true},
									"metadata":         schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"id": schema.StringAttribute{
										Computed: true,
									},
									"destination_url": schema.StringAttribute{
										Computed: true,
									},
									"footer": schema.StringAttribute{
										Computed: true,
									},
									"short_title": schema.StringAttribute{
										Computed: true,
									},
									"subtitle": schema.StringAttribute{
										Computed: true,
									},
									"title": schema.StringAttribute{
										Computed: true,
									},
									"visual_style": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"content_disclosure": schema.SingleNestedAttribute{
								Description: "Content disclosure metadata shown by X when a tweet is labeled as paid partnership content or AI-generated media.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetContentDisclosureDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"advertising": schema.SingleNestedAttribute{
										Computed:   true,
										CustomType: customfield.NewNestedObjectType[XTweetTweetQuotedTweetContentDisclosureAdvertisingDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"is_paid_promotion": schema.BoolAttribute{
												Description: "True when X labels the tweet as paid promotion content.",
												Computed:    true,
											},
										},
									},
									"ai_generated": schema.SingleNestedAttribute{
										Computed:   true,
										CustomType: customfield.NewNestedObjectType[XTweetTweetQuotedTweetContentDisclosureAIGeneratedDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"detection_source": schema.StringAttribute{
												Description: "Source of the AI-generated media disclosure.",
												Computed:    true,
											},
											"has_ai_generated_media": schema.BoolAttribute{
												Description: "True when X labels the tweet as containing AI-generated media.",
												Computed:    true,
											},
										},
									},
								},
							},
							"conversation_id": schema.StringAttribute{
								Computed: true,
							},
							"created_at": schema.StringAttribute{
								Computed: true,
							},
							"display_text_range": schema.ListAttribute{
								Computed:    true,
								CustomType:  customfield.NewListType[types.Int64](ctx),
								ElementType: types.Int64Type,
							},
							"edit": schema.SingleNestedAttribute{
								Description: "Edit history metadata returned by X.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetEditDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"initial_tweet_id": schema.StringAttribute{Computed: true},
									"editable_until_msecs": schema.StringAttribute{
										Computed: true,
									},
									"edit_tweet_ids": schema.ListAttribute{
										Computed:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
								},
							},
							"entities": schema.MapAttribute{
								Computed:    true,
								CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
								ElementType: jsontypes.NormalizedType{},
							},
							"in_reply_to_id": schema.StringAttribute{
								Computed: true,
							},
							"in_reply_to_user_id": schema.StringAttribute{
								Computed: true,
							},
							"in_reply_to_username": schema.StringAttribute{
								Computed: true,
							},
							"is_limited_reply": schema.BoolAttribute{
								Computed: true,
							},
							"is_note_tweet": schema.BoolAttribute{
								Computed: true,
							},
							"is_quote_status": schema.BoolAttribute{
								Computed: true,
							},
							"is_reply": schema.BoolAttribute{
								Computed: true,
							},
							"is_translatable": schema.BoolAttribute{
								Computed: true,
							},
							"lang": schema.StringAttribute{
								Computed: true,
							},
							"media": schema.ListNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectListType[XTweetTweetQuotedTweetMediaDataSourceModel](ctx),
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"adult_content":             schema.BoolAttribute{Computed: true},
										"availability_reason":       schema.StringAttribute{Computed: true},
										"description":               schema.StringAttribute{Computed: true},
										"edited_with_native_editor": schema.BoolAttribute{Computed: true},
										"embeddable":                schema.BoolAttribute{Computed: true},
										"graphic_violence":          schema.BoolAttribute{Computed: true},
										"grok_image_annotation":     schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[GrokImageAnnotationModel](ctx), Attributes: grokImageAnnotationAttributes()},
										"grok_post_id":              schema.StringAttribute{Computed: true},
										"other_sensitive_content":   schema.BoolAttribute{Computed: true},
										"source_status_id":          schema.StringAttribute{Computed: true},
										"source_user":               schema.StringAttribute{Description: "Source profile as JSON. Use jsondecode to read its fields.", Computed: true, CustomType: jsontypes.NormalizedType{}},
										"source_user_id":            schema.StringAttribute{Computed: true},
										"tags":                      schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[TagsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: tagsAttributes()}},
										"title":                     schema.StringAttribute{Computed: true},
										"visit_site_url":            schema.StringAttribute{Computed: true},
										"watch_now_url":             schema.StringAttribute{Computed: true},
										"media_url": schema.StringAttribute{
											Description: "Media preview URL",
											Computed:    true,
										},
										"type": schema.StringAttribute{
											Description: `Available values are "photo", "video" and "animated_gif".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"photo",
													"video",
													"animated_gif",
												),
											},
										},
										"url": schema.StringAttribute{
											Description: "X media link from the tweet",
											Computed:    true,
										},
										"id": schema.StringAttribute{
											Description: "X media entity ID.",
											Computed:    true,
										},
										"allow_download": schema.BoolAttribute{
											Description: "Whether X permits direct media download.",
											Computed:    true,
										},
										"alt_text": schema.StringAttribute{
											Description: "Accessibility text supplied for the media.",
											Computed:    true,
										},
										"aspect_ratio": schema.ListAttribute{
											Description: "Video aspect ratio as width and height.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.Int64](ctx),
											ElementType: types.Int64Type,
										},
										"availability_status": schema.StringAttribute{
											Description: "Media availability state reported by X.",
											Computed:    true,
										},
										"display_url": schema.StringAttribute{
											Description: "Display-friendly media URL reported by X.",
											Computed:    true,
										},
										"duration_millis": schema.Int64Attribute{
											Description: "Video duration in milliseconds.",
											Computed:    true,
										},
										"expanded_url": schema.StringAttribute{
											Description: "Expanded X media URL.",
											Computed:    true,
										},
										"face_rects": schema.MapAttribute{
											Description: "Face-aware crop rectangles grouped by media size.",
											Computed:    true,
											CustomType:  customfield.NewMapType[customfield.NestedObjectList[XTweetTweetQuotedTweetMediaFaceRectsDataSourceModel]](ctx),
											ElementType: types.ListType{
												ElemType: types.ObjectType{
													AttrTypes: map[string]attr.Type{"h": schema.Int64Attribute{
														Required: true,
													}.GetType(), "w": schema.Int64Attribute{
														Required: true,
													}.GetType(), "x": schema.Int64Attribute{
														Required: true,
													}.GetType(), "y": schema.Int64Attribute{
														Required: true,
													}.GetType()},
												},
											},
										},
										"focus_rects": schema.ListNestedAttribute{
											Description: "Suggested image crops reported by X.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectListType[XTweetTweetQuotedTweetMediaFocusRectsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"h": schema.Int64Attribute{
														Computed: true,
													},
													"w": schema.Int64Attribute{
														Computed: true,
													},
													"x": schema.Int64Attribute{
														Computed: true,
													},
													"y": schema.Int64Attribute{
														Computed: true,
													},
												},
											},
										},
										"height": schema.Int64Attribute{
											Description: "Original media height.",
											Computed:    true,
										},
										"indices": schema.ListAttribute{
											Description: "Media entity offsets in the tweet text.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.Int64](ctx),
											ElementType: types.Int64Type,
										},
										"media_key": schema.StringAttribute{
											Description: "Stable X media key.",
											Computed:    true,
										},
										"monetizable": schema.BoolAttribute{
											Description: "Whether X reports the media as monetizable.",
											Computed:    true,
										},
										"sizes": schema.MapNestedAttribute{
											Description: "Named media renditions and resize modes.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[XTweetTweetQuotedTweetMediaSizesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"h": schema.Int64Attribute{
														Computed: true,
													},
													"resize": schema.StringAttribute{
														Computed: true,
													},
													"w": schema.Int64Attribute{
														Computed: true,
													},
												},
											},
										},
										"video_variants": schema.ListNestedAttribute{
											Description: "Available video encodings, ordered as returned",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectListType[XTweetTweetQuotedTweetMediaVideoVariantsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"content_type": schema.StringAttribute{
														Computed: true,
													},
													"url": schema.StringAttribute{
														Computed: true,
													},
													"bitrate": schema.Int64Attribute{
														Computed: true,
													},
												},
											},
										},
										"width": schema.Int64Attribute{
											Description: "Original media width.",
											Computed:    true,
										},
									},
								},
							},
							"note_tweet": schema.SingleNestedAttribute{
								Description: "Complete Note Tweet content and rich-text metadata.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetNoteTweetDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"inline_media": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[InlineMediaModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: inlineMediaAttributes()}},
									"note_id":      schema.StringAttribute{Computed: true},
									"text": schema.StringAttribute{
										Computed: true,
									},
									"id": schema.StringAttribute{
										Computed: true,
									},
									"entities": schema.MapAttribute{
										Computed:    true,
										CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
										ElementType: jsontypes.NormalizedType{},
									},
									"is_expandable": schema.BoolAttribute{
										Computed: true,
									},
									"richtext_tags": schema.ListNestedAttribute{
										Computed:   true,
										CustomType: customfield.NewNestedObjectListType[XTweetTweetQuotedTweetNoteTweetRichtextTagsDataSourceModel](ctx),
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"from_index": schema.Int64Attribute{
													Computed: true,
												},
												"to_index": schema.Int64Attribute{
													Computed: true,
												},
												"types": schema.ListAttribute{
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
											},
										},
									},
								},
							},
							"place": schema.SingleNestedAttribute{
								Description: "Public place metadata attached to a tweet.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetPlaceDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Computed: true,
									},
									"bounding_box": schema.MapAttribute{
										Computed:    true,
										CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
										ElementType: jsontypes.NormalizedType{},
									},
									"country": schema.StringAttribute{
										Computed: true,
									},
									"country_code": schema.StringAttribute{
										Computed: true,
									},
									"full_name": schema.StringAttribute{
										Computed: true,
									},
									"name": schema.StringAttribute{
										Computed: true,
									},
									"place_type": schema.StringAttribute{
										Computed: true,
									},
									"url": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"possibly_sensitive": schema.BoolAttribute{
								Computed: true,
							},
							"previous_counts": schema.SingleNestedAttribute{
								Description: "Engagement counts retained from a prior tweet edit.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetQuotedTweetPreviousCountsDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"bookmark_count": schema.Int64Attribute{
										Computed: true,
									},
									"like_count": schema.Int64Attribute{
										Computed: true,
									},
									"quote_count": schema.Int64Attribute{
										Computed: true,
									},
									"reply_count": schema.Int64Attribute{
										Computed: true,
									},
									"retweet_count": schema.Int64Attribute{
										Computed: true,
									},
								},
							},
							"quoted_tweet": schema.DynamicAttribute{
								Description: "Quoted or retweeted tweet context. Every object includes id, text, and engagement metrics. A zero metric can mean X did not report the count. Author, media, and conversation fields appear when available.",
								Computed:    true,
								CustomType:  customfield.NormalizedDynamicType{},
							},
							"retweeted_tweet": schema.DynamicAttribute{
								Description: "Quoted or retweeted tweet context. Every object includes id, text, and engagement metrics. A zero metric can mean X did not report the count. Author, media, and conversation fields appear when available.",
								Computed:    true,
								CustomType:  customfield.NormalizedDynamicType{},
							},
							"source": schema.StringAttribute{
								Computed: true,
							},
							"type": schema.StringAttribute{
								Computed: true,
							},
							"url": schema.StringAttribute{
								Computed: true,
							},
							"view_state": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"retweeted_tweet": schema.SingleNestedAttribute{
						Description: "Quoted or retweeted tweet context. Every object includes id, text, and engagement metrics. A zero metric can mean X did not report the count. Author, media, and conversation fields appear when available.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"author_unavailable":       schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetAuthorUnavailableModel](ctx), Attributes: tweetAuthorUnavailableAttributes()},
							"cashtag_attachments":      schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[CashtagAttachmentsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: cashtagAttachmentsAttributes()}},
							"community_id":             schema.StringAttribute{Computed: true},
							"community_name":           schema.StringAttribute{Computed: true},
							"community_unavailable":    schema.SingleNestedAttribute{Description: "Why X omitted the community.", Computed: true, CustomType: customfield.NewNestedObjectType[UnavailableReasonModel](ctx), Attributes: unavailableReasonAttributes()},
							"conversation_control":     schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[ConversationControlModel](ctx), Attributes: conversationControlAttributes(ctx)},
							"coordinates":              schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetPointModel](ctx), Attributes: tweetPointAttributes(ctx)},
							"exclusive_content":        schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetExclusiveContentModel](ctx), Attributes: tweetExclusiveContentAttributes()},
							"geo":                      schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetPointModel](ctx), Attributes: tweetPointAttributes(ctx)},
							"grok_share_attachment":    schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"grok_translated_post":     schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"has_community_notes":      schema.BoolAttribute{Computed: true},
							"interstitial":             schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetInterstitialModel](ctx), Attributes: tweetInterstitialAttributes(ctx)},
							"is_pinned":                schema.BoolAttribute{Computed: true},
							"is_retweet":               schema.BoolAttribute{Computed: true},
							"jetfuel_attachment":       schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"limited_actions":          schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[LimitedActionsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: limitedActionsAttributes(ctx)}},
							"live_event_context":       schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[LiveEventContextModel](ctx), Attributes: liveEventContextAttributes()},
							"parent_tweet":             schema.DynamicAttribute{Description: "Parent post with its original API field names.", Computed: true, CustomType: customfield.NormalizedDynamicType{}},
							"post_cta":                 schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"quoted_tweet_id":          schema.StringAttribute{Computed: true},
							"quoted_tweet_permalink":   schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[QuotedTweetPermalinkModel](ctx), Attributes: quotedTweetPermalinkAttributes()},
							"quoted_tweet_unavailable": schema.SingleNestedAttribute{Description: "Why X omitted the quoted post.", Computed: true, CustomType: customfield.NewNestedObjectType[UnavailableReasonModel](ctx), Attributes: unavailableReasonAttributes()},
							"reaction_context":         schema.DynamicAttribute{Computed: true, CustomType: customfield.NormalizedDynamicType{}},
							"retweeted_at":             schema.StringAttribute{Computed: true},
							"scopes":                   schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
							"soft_intervention":        schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[SoftInterventionModel](ctx), Attributes: softInterventionAttributes(ctx)},
							"sports_context":           schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[SportsContextModel](ctx), Attributes: sportsContextAttributes(ctx)},
							"subscriber_badge":         schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetSubscriberBadgeModel](ctx), Attributes: tweetSubscriberBadgeAttributes()},
							"text_highlights":          schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[TextHighlightsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: textHighlightsAttributes()}},
							"tombstone":                schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetTombstoneModel](ctx), Attributes: tweetTombstoneAttributes(ctx)},
							"unavailable_author_id":    schema.StringAttribute{Computed: true},
							"unknown_counts":           schema.ListAttribute{Description: "Counts that X omitted, even when their values appear as zero.", Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
							"unknown_fields":           schema.ListAttribute{Description: "Fields that X omitted from this post.", Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
							"unmentioned_user_ids":     schema.ListAttribute{Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
							"id": schema.StringAttribute{
								Computed: true,
							},
							"bookmark_count": schema.Int64Attribute{
								Computed: true,
							},
							"like_count": schema.Int64Attribute{
								Computed: true,
							},
							"quote_count": schema.Int64Attribute{
								Computed: true,
							},
							"reply_count": schema.Int64Attribute{
								Computed: true,
							},
							"retweet_count": schema.Int64Attribute{
								Computed: true,
							},
							"text": schema.StringAttribute{
								Computed: true,
							},
							"view_count": schema.Int64Attribute{
								Computed: true,
							},
							"article": schema.SingleNestedAttribute{
								Description: "Article metadata attached to a tweet.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetArticleDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"cover_media":     schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"lifecycle_state": schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"metadata":        schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"id": schema.StringAttribute{
										Computed: true,
									},
									"cover_media_url": schema.StringAttribute{
										Computed: true,
									},
									"preview_text": schema.StringAttribute{
										Computed: true,
									},
									"title": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"author": schema.SingleNestedAttribute{
								Description: "X user profile with bio, follower counts, and verification status.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetAuthorDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"account_based_in":                  schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[AccountBasedInModel](ctx), Attributes: accountBasedInAttributes()},
									"account_based_in_accurate":         schema.BoolAttribute{Computed: true},
									"account_based_in_unavailable":      schema.BoolAttribute{Computed: true},
									"advertiser_account_service_levels": schema.ListAttribute{Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
									"advertiser_account_type":           schema.StringAttribute{Computed: true},
									"affiliate_username":                schema.StringAttribute{Computed: true},
									"birthdate":                         schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[BirthdateModel](ctx), Attributes: birthdateAttributes()},
									"business_profile_state":            schema.StringAttribute{Computed: true},
									"connected_via":                     schema.StringAttribute{Computed: true},
									"connected_via_accurate":            schema.BoolAttribute{Computed: true},
									"contact_info":                      schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[ProfileContactInfoModel](ctx), Attributes: profileContactInfoAttributes(ctx)},
									"default_profile":                   schema.BoolAttribute{Computed: true},
									"default_profile_image":             schema.BoolAttribute{Computed: true},
									"email":                             schema.StringAttribute{Computed: true},
									"fast_followers_count":              schema.Int64Attribute{Computed: true},
									"geo_enabled":                       schema.BoolAttribute{Computed: true},
									"grok_translated_bio":               schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"has_extended_profile":              schema.BoolAttribute{Computed: true},
									"is_translation_enabled":            schema.BoolAttribute{Computed: true},
									"listed_count":                      schema.Int64Attribute{Computed: true},
									"normal_followers_count":            schema.Int64Attribute{Computed: true},
									"professional":                      schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"profile_picture_original":          schema.StringAttribute{Computed: true},
									"redirects_to_username":             schema.StringAttribute{Computed: true},
									"retweeted_at":                      schema.StringAttribute{Computed: true},
									"subscribers_count":                 schema.Int64Attribute{Computed: true},
									"super_follows_user_profile_active": schema.BoolAttribute{Computed: true},
									"tip_jar":                           schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[UserTipJarModel](ctx), Attributes: userTipJarAttributes()},
									"username_changes":                  schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[UsernameChangesModel](ctx), Attributes: usernameChangesAttributes()},
									"verification_reason":               schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[VerificationReasonModel](ctx), Attributes: verificationReasonAttributes(ctx)},
									"withheld_scope":                    schema.StringAttribute{Computed: true},
									"work_experience":                   schema.ListNestedAttribute{Description: "Work history on the public profile.", Computed: true, CustomType: customfield.NewNestedObjectListType[UserWorkExperienceEntryModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userWorkExperienceEntryAttributes(ctx)}},
									"id": schema.StringAttribute{
										Computed: true,
									},
									"name": schema.StringAttribute{
										Computed: true,
									},
									"username": schema.StringAttribute{
										Computed: true,
									},
									"affiliates_highlighted_label": schema.SingleNestedAttribute{
										Description: "Organization affiliation label shown on an X profile.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetAuthorAffiliatesHighlightedLabelDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"auxiliary_labels": schema.ListNestedAttribute{Description: "Additional labels beside the affiliation.", Computed: true, CustomType: customfield.NewNestedObjectListType[UserAuxiliaryLabelModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userAuxiliaryLabelAttributes()}},
											"long_description": schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
											"badge_url": schema.StringAttribute{
												Computed: true,
											},
											"description": schema.StringAttribute{
												Computed: true,
											},
											"url": schema.StringAttribute{
												Computed: true,
											},
											"url_type": schema.StringAttribute{
												Computed: true,
											},
											"user_label_display_type": schema.StringAttribute{
												Computed: true,
											},
											"user_label_type": schema.StringAttribute{
												Computed: true,
											},
										},
									},
									"automated_by": schema.StringAttribute{
										Computed: true,
									},
									"business_account_affiliates_count": schema.Int64Attribute{
										Computed: true,
									},
									"community_role": schema.StringAttribute{
										Description: "Community role when returned by community member reads",
										Computed:    true,
									},
									"cover_picture": schema.StringAttribute{
										Computed: true,
									},
									"created_at": schema.StringAttribute{
										Computed: true,
									},
									"creator_subscriptions_count": schema.Int64Attribute{
										Computed: true,
									},
									"description": schema.StringAttribute{
										Computed: true,
									},
									"favourites_count": schema.Int64Attribute{
										Computed: true,
									},
									"followers": schema.Int64Attribute{
										Computed: true,
									},
									"following": schema.Int64Attribute{
										Computed: true,
									},
									"has_custom_timelines": schema.BoolAttribute{
										Computed: true,
									},
									"has_graduated_access": schema.BoolAttribute{
										Computed: true,
									},
									"has_hidden_subscriptions_on_profile": schema.BoolAttribute{
										Computed: true,
									},
									"highlights_info": schema.SingleNestedAttribute{
										Description: "Profile highlight availability and count metadata.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetAuthorHighlightsInfoDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"can_highlight_tweets": schema.BoolAttribute{
												Computed: true,
											},
											"highlighted_tweets": schema.StringAttribute{
												Computed: true,
											},
										},
									},
									"identity_verification": schema.SingleNestedAttribute{
										Description: "Identity verification metadata displayed by X.",
										Computed:    true,
										CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetAuthorIdentityVerificationDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"override_verified_year": schema.Int64Attribute{Description: "Verification year shown on the profile.", Computed: true},
											"description": schema.StringAttribute{
												Computed: true,
											},
											"is_identity_verified": schema.BoolAttribute{
												Computed: true,
											},
											"verified_since_msec": schema.StringAttribute{
												Computed: true,
											},
										},
									},
									"is_automated": schema.BoolAttribute{
										Computed: true,
									},
									"is_blue_verified": schema.BoolAttribute{
										Description: "Whether X shows a blue verification badge",
										Computed:    true,
									},
									"is_profile_translatable": schema.BoolAttribute{
										Computed: true,
									},
									"is_translator": schema.BoolAttribute{
										Computed: true,
									},
									"is_verified": schema.BoolAttribute{
										Description: "Whether X marks the profile as verified",
										Computed:    true,
									},
									"location": schema.StringAttribute{
										Computed: true,
									},
									"media_count": schema.Int64Attribute{
										Computed: true,
									},
									"parody_commentary_fan_label": schema.StringAttribute{
										Computed: true,
									},
									"pinned_tweet_ids": schema.ListAttribute{
										Computed:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
									"possibly_sensitive": schema.BoolAttribute{
										Computed: true,
									},
									"profile_bio": schema.MapAttribute{
										Description: "Structured profile bio with entity annotations",
										Computed:    true,
										CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
										ElementType: jsontypes.NormalizedType{},
									},
									"profile_banner_url": schema.StringAttribute{
										Description: "Original X profile banner field when available",
										Computed:    true,
									},
									"profile_description_language": schema.StringAttribute{
										Computed: true,
									},
									"profile_image_shape": schema.StringAttribute{
										Computed: true,
									},
									"profile_interstitial_type": schema.StringAttribute{
										Computed: true,
									},
									"profile_picture": schema.StringAttribute{
										Computed: true,
									},
									"profile_sort_enabled": schema.BoolAttribute{
										Computed: true,
									},
									"profile_translator_type": schema.StringAttribute{
										Computed: true,
									},
									"protected": schema.BoolAttribute{
										Description: "Whether the profile protects its posts",
										Computed:    true,
									},
									"statuses_count": schema.Int64Attribute{
										Computed: true,
									},
									"super_follow_eligible": schema.BoolAttribute{
										Computed: true,
									},
									"unavailable": schema.BoolAttribute{
										Computed: true,
									},
									"unavailable_reason": schema.StringAttribute{
										Computed: true,
									},
									"url": schema.StringAttribute{
										Computed: true,
									},
									"verified": schema.BoolAttribute{
										Computed: true,
									},
									"verified_type": schema.StringAttribute{
										Computed: true,
									},
									"withheld_in_countries": schema.ListAttribute{
										Computed:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
								},
							},
							"card": schema.SingleNestedAttribute{
								Description: "Public card metadata attached to a tweet.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetCardDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"platform":              schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"user_reference_errors": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[UserReferenceErrorsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: userReferenceErrorsAttributes()}},
									"user_references":       schema.DynamicAttribute{Computed: true, CustomType: customfield.NormalizedDynamicType{}},
									"id": schema.StringAttribute{
										Computed: true,
									},
									"binding_values": schema.MapAttribute{
										Computed:    true,
										CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
										ElementType: jsontypes.NormalizedType{},
									},
									"name": schema.StringAttribute{
										Computed: true,
									},
									"url": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"community_note": schema.SingleNestedAttribute{
								Description: "Community Note presentation metadata returned by X.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetCommunityNoteDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"footer_icon_type": schema.StringAttribute{Computed: true},
									"icon_type":        schema.StringAttribute{Computed: true},
									"metadata":         schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
									"id": schema.StringAttribute{
										Computed: true,
									},
									"destination_url": schema.StringAttribute{
										Computed: true,
									},
									"footer": schema.StringAttribute{
										Computed: true,
									},
									"short_title": schema.StringAttribute{
										Computed: true,
									},
									"subtitle": schema.StringAttribute{
										Computed: true,
									},
									"title": schema.StringAttribute{
										Computed: true,
									},
									"visual_style": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"content_disclosure": schema.SingleNestedAttribute{
								Description: "Content disclosure metadata shown by X when a tweet is labeled as paid partnership content or AI-generated media.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetContentDisclosureDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"advertising": schema.SingleNestedAttribute{
										Computed:   true,
										CustomType: customfield.NewNestedObjectType[XTweetTweetRetweetedTweetContentDisclosureAdvertisingDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"is_paid_promotion": schema.BoolAttribute{
												Description: "True when X labels the tweet as paid promotion content.",
												Computed:    true,
											},
										},
									},
									"ai_generated": schema.SingleNestedAttribute{
										Computed:   true,
										CustomType: customfield.NewNestedObjectType[XTweetTweetRetweetedTweetContentDisclosureAIGeneratedDataSourceModel](ctx),
										Attributes: map[string]schema.Attribute{
											"detection_source": schema.StringAttribute{
												Description: "Source of the AI-generated media disclosure.",
												Computed:    true,
											},
											"has_ai_generated_media": schema.BoolAttribute{
												Description: "True when X labels the tweet as containing AI-generated media.",
												Computed:    true,
											},
										},
									},
								},
							},
							"conversation_id": schema.StringAttribute{
								Computed: true,
							},
							"created_at": schema.StringAttribute{
								Computed: true,
							},
							"display_text_range": schema.ListAttribute{
								Computed:    true,
								CustomType:  customfield.NewListType[types.Int64](ctx),
								ElementType: types.Int64Type,
							},
							"edit": schema.SingleNestedAttribute{
								Description: "Edit history metadata returned by X.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetEditDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"initial_tweet_id": schema.StringAttribute{Computed: true},
									"editable_until_msecs": schema.StringAttribute{
										Computed: true,
									},
									"edit_tweet_ids": schema.ListAttribute{
										Computed:    true,
										CustomType:  customfield.NewListType[types.String](ctx),
										ElementType: types.StringType,
									},
								},
							},
							"entities": schema.MapAttribute{
								Computed:    true,
								CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
								ElementType: jsontypes.NormalizedType{},
							},
							"in_reply_to_id": schema.StringAttribute{
								Computed: true,
							},
							"in_reply_to_user_id": schema.StringAttribute{
								Computed: true,
							},
							"in_reply_to_username": schema.StringAttribute{
								Computed: true,
							},
							"is_limited_reply": schema.BoolAttribute{
								Computed: true,
							},
							"is_note_tweet": schema.BoolAttribute{
								Computed: true,
							},
							"is_quote_status": schema.BoolAttribute{
								Computed: true,
							},
							"is_reply": schema.BoolAttribute{
								Computed: true,
							},
							"is_translatable": schema.BoolAttribute{
								Computed: true,
							},
							"lang": schema.StringAttribute{
								Computed: true,
							},
							"media": schema.ListNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectListType[XTweetTweetRetweetedTweetMediaDataSourceModel](ctx),
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"adult_content":             schema.BoolAttribute{Computed: true},
										"availability_reason":       schema.StringAttribute{Computed: true},
										"description":               schema.StringAttribute{Computed: true},
										"edited_with_native_editor": schema.BoolAttribute{Computed: true},
										"embeddable":                schema.BoolAttribute{Computed: true},
										"graphic_violence":          schema.BoolAttribute{Computed: true},
										"grok_image_annotation":     schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[GrokImageAnnotationModel](ctx), Attributes: grokImageAnnotationAttributes()},
										"grok_post_id":              schema.StringAttribute{Computed: true},
										"other_sensitive_content":   schema.BoolAttribute{Computed: true},
										"source_status_id":          schema.StringAttribute{Computed: true},
										"source_user":               schema.StringAttribute{Description: "Source profile as JSON. Use jsondecode to read its fields.", Computed: true, CustomType: jsontypes.NormalizedType{}},
										"source_user_id":            schema.StringAttribute{Computed: true},
										"tags":                      schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[TagsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: tagsAttributes()}},
										"title":                     schema.StringAttribute{Computed: true},
										"visit_site_url":            schema.StringAttribute{Computed: true},
										"watch_now_url":             schema.StringAttribute{Computed: true},
										"media_url": schema.StringAttribute{
											Description: "Media preview URL",
											Computed:    true,
										},
										"type": schema.StringAttribute{
											Description: `Available values are "photo", "video" and "animated_gif".`,
											Computed:    true,
											Validators: []validator.String{
												stringvalidator.OneOfCaseInsensitive(
													"photo",
													"video",
													"animated_gif",
												),
											},
										},
										"url": schema.StringAttribute{
											Description: "X media link from the tweet",
											Computed:    true,
										},
										"id": schema.StringAttribute{
											Description: "X media entity ID.",
											Computed:    true,
										},
										"allow_download": schema.BoolAttribute{
											Description: "Whether X permits direct media download.",
											Computed:    true,
										},
										"alt_text": schema.StringAttribute{
											Description: "Accessibility text supplied for the media.",
											Computed:    true,
										},
										"aspect_ratio": schema.ListAttribute{
											Description: "Video aspect ratio as width and height.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.Int64](ctx),
											ElementType: types.Int64Type,
										},
										"availability_status": schema.StringAttribute{
											Description: "Media availability state reported by X.",
											Computed:    true,
										},
										"display_url": schema.StringAttribute{
											Description: "Display-friendly media URL reported by X.",
											Computed:    true,
										},
										"duration_millis": schema.Int64Attribute{
											Description: "Video duration in milliseconds.",
											Computed:    true,
										},
										"expanded_url": schema.StringAttribute{
											Description: "Expanded X media URL.",
											Computed:    true,
										},
										"face_rects": schema.MapAttribute{
											Description: "Face-aware crop rectangles grouped by media size.",
											Computed:    true,
											CustomType:  customfield.NewMapType[customfield.NestedObjectList[XTweetTweetRetweetedTweetMediaFaceRectsDataSourceModel]](ctx),
											ElementType: types.ListType{
												ElemType: types.ObjectType{
													AttrTypes: map[string]attr.Type{"h": schema.Int64Attribute{
														Required: true,
													}.GetType(), "w": schema.Int64Attribute{
														Required: true,
													}.GetType(), "x": schema.Int64Attribute{
														Required: true,
													}.GetType(), "y": schema.Int64Attribute{
														Required: true,
													}.GetType()},
												},
											},
										},
										"focus_rects": schema.ListNestedAttribute{
											Description: "Suggested image crops reported by X.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectListType[XTweetTweetRetweetedTweetMediaFocusRectsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"h": schema.Int64Attribute{
														Computed: true,
													},
													"w": schema.Int64Attribute{
														Computed: true,
													},
													"x": schema.Int64Attribute{
														Computed: true,
													},
													"y": schema.Int64Attribute{
														Computed: true,
													},
												},
											},
										},
										"height": schema.Int64Attribute{
											Description: "Original media height.",
											Computed:    true,
										},
										"indices": schema.ListAttribute{
											Description: "Media entity offsets in the tweet text.",
											Computed:    true,
											CustomType:  customfield.NewListType[types.Int64](ctx),
											ElementType: types.Int64Type,
										},
										"media_key": schema.StringAttribute{
											Description: "Stable X media key.",
											Computed:    true,
										},
										"monetizable": schema.BoolAttribute{
											Description: "Whether X reports the media as monetizable.",
											Computed:    true,
										},
										"sizes": schema.MapNestedAttribute{
											Description: "Named media renditions and resize modes.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectMapType[XTweetTweetRetweetedTweetMediaSizesDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"h": schema.Int64Attribute{
														Computed: true,
													},
													"resize": schema.StringAttribute{
														Computed: true,
													},
													"w": schema.Int64Attribute{
														Computed: true,
													},
												},
											},
										},
										"video_variants": schema.ListNestedAttribute{
											Description: "Available video encodings, ordered as returned",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectListType[XTweetTweetRetweetedTweetMediaVideoVariantsDataSourceModel](ctx),
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"content_type": schema.StringAttribute{
														Computed: true,
													},
													"url": schema.StringAttribute{
														Computed: true,
													},
													"bitrate": schema.Int64Attribute{
														Computed: true,
													},
												},
											},
										},
										"width": schema.Int64Attribute{
											Description: "Original media width.",
											Computed:    true,
										},
									},
								},
							},
							"note_tweet": schema.SingleNestedAttribute{
								Description: "Complete Note Tweet content and rich-text metadata.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetNoteTweetDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"inline_media": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[InlineMediaModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: inlineMediaAttributes()}},
									"note_id":      schema.StringAttribute{Computed: true},
									"text": schema.StringAttribute{
										Computed: true,
									},
									"id": schema.StringAttribute{
										Computed: true,
									},
									"entities": schema.MapAttribute{
										Computed:    true,
										CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
										ElementType: jsontypes.NormalizedType{},
									},
									"is_expandable": schema.BoolAttribute{
										Computed: true,
									},
									"richtext_tags": schema.ListNestedAttribute{
										Computed:   true,
										CustomType: customfield.NewNestedObjectListType[XTweetTweetRetweetedTweetNoteTweetRichtextTagsDataSourceModel](ctx),
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"from_index": schema.Int64Attribute{
													Computed: true,
												},
												"to_index": schema.Int64Attribute{
													Computed: true,
												},
												"types": schema.ListAttribute{
													Computed:    true,
													CustomType:  customfield.NewListType[types.String](ctx),
													ElementType: types.StringType,
												},
											},
										},
									},
								},
							},
							"place": schema.SingleNestedAttribute{
								Description: "Public place metadata attached to a tweet.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetPlaceDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Computed: true,
									},
									"bounding_box": schema.MapAttribute{
										Computed:    true,
										CustomType:  customfield.NewMapType[jsontypes.Normalized](ctx),
										ElementType: jsontypes.NormalizedType{},
									},
									"country": schema.StringAttribute{
										Computed: true,
									},
									"country_code": schema.StringAttribute{
										Computed: true,
									},
									"full_name": schema.StringAttribute{
										Computed: true,
									},
									"name": schema.StringAttribute{
										Computed: true,
									},
									"place_type": schema.StringAttribute{
										Computed: true,
									},
									"url": schema.StringAttribute{
										Computed: true,
									},
								},
							},
							"possibly_sensitive": schema.BoolAttribute{
								Computed: true,
							},
							"previous_counts": schema.SingleNestedAttribute{
								Description: "Engagement counts retained from a prior tweet edit.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectType[XTweetTweetRetweetedTweetPreviousCountsDataSourceModel](ctx),
								Attributes: map[string]schema.Attribute{
									"bookmark_count": schema.Int64Attribute{
										Computed: true,
									},
									"like_count": schema.Int64Attribute{
										Computed: true,
									},
									"quote_count": schema.Int64Attribute{
										Computed: true,
									},
									"reply_count": schema.Int64Attribute{
										Computed: true,
									},
									"retweet_count": schema.Int64Attribute{
										Computed: true,
									},
								},
							},
							"quoted_tweet": schema.DynamicAttribute{
								Description: "Quoted or retweeted tweet context. Every object includes id, text, and engagement metrics. A zero metric can mean X did not report the count. Author, media, and conversation fields appear when available.",
								Computed:    true,
								CustomType:  customfield.NormalizedDynamicType{},
							},
							"retweeted_tweet": schema.DynamicAttribute{
								Description: "Quoted or retweeted tweet context. Every object includes id, text, and engagement metrics. A zero metric can mean X did not report the count. Author, media, and conversation fields appear when available.",
								Computed:    true,
								CustomType:  customfield.NormalizedDynamicType{},
							},
							"source": schema.StringAttribute{
								Computed: true,
							},
							"type": schema.StringAttribute{
								Computed: true,
							},
							"url": schema.StringAttribute{
								Computed: true,
							},
							"view_state": schema.StringAttribute{
								Computed: true,
							},
						},
					},
					"source": schema.StringAttribute{
						Description: "Client application used to post this tweet",
						Computed:    true,
					},
					"type": schema.StringAttribute{
						Description: "Tweet result type",
						Computed:    true,
					},
					"url": schema.StringAttribute{
						Description: "Tweet permalink URL",
						Computed:    true,
					},
					"view_state": schema.StringAttribute{
						Computed: true,
					},
				},
			},
		},
	}
}

func (d *XTweetDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *XTweetDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}

func accountBasedInAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"level":       schema.StringAttribute{Computed: true},
		"observed_at": schema.StringAttribute{Computed: true},
		"value":       schema.StringAttribute{Computed: true},
	}
}

func birthdateAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"day":   schema.Int64Attribute{Computed: true},
		"month": schema.Int64Attribute{Computed: true},
		"year":  schema.Int64Attribute{Computed: true},
	}
}

func profileContactInfoEmailsAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"domain":     schema.StringAttribute{Computed: true},
		"source":     schema.StringAttribute{Computed: true},
		"value":      schema.StringAttribute{Computed: true},
		"written_as": schema.StringAttribute{Computed: true},
	}
}

func profileContactInfoLinksAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"network": schema.StringAttribute{Computed: true},
		"source":  schema.StringAttribute{Computed: true},
		"url":     schema.StringAttribute{Computed: true},
	}
}

func profileContactInfoPhonesAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"source":     schema.StringAttribute{Computed: true},
		"value":      schema.StringAttribute{Computed: true},
		"written_as": schema.StringAttribute{Computed: true},
	}
}

func profileContactInfoAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"emails": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[ProfileContactInfoEmailsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: profileContactInfoEmailsAttributes()}},
		"links":  schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[ProfileContactInfoLinksModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: profileContactInfoLinksAttributes()}},
		"phones": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[ProfileContactInfoPhonesModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: profileContactInfoPhonesAttributes()}},
	}
}

func userTipJarAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"bandcamp_handle": schema.StringAttribute{Computed: true},
		"bitcoin_handle":  schema.StringAttribute{Computed: true},
		"cash_app_handle": schema.StringAttribute{Computed: true},
		"ethereum_handle": schema.StringAttribute{Computed: true},
		"gofundme_handle": schema.StringAttribute{Computed: true},
		"is_enabled":      schema.BoolAttribute{Computed: true},
		"patreon_handle":  schema.StringAttribute{Computed: true},
		"pay_pal_handle":  schema.StringAttribute{Computed: true},
		"venmo_handle":    schema.StringAttribute{Computed: true},
	}
}

func usernameChangesAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"count":           schema.Int64Attribute{Computed: true},
		"last_changed_at": schema.StringAttribute{Computed: true},
	}
}

func verificationReasonEntitiesAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"from_index": schema.Int64Attribute{Computed: true},
		"to_index":   schema.Int64Attribute{Computed: true},
		"url":        schema.StringAttribute{Computed: true},
		"url_type":   schema.StringAttribute{Computed: true},
	}
}

func verificationReasonAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"entities": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[VerificationReasonEntitiesModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: verificationReasonEntitiesAttributes()}},
		"text":     schema.StringAttribute{Computed: true},
	}
}

func userWorkExperienceCompanyImageAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"media_id": schema.StringAttribute{Computed: true},
		"url":      schema.StringAttribute{Computed: true},
	}
}

func userWorkExperienceCompanyUserAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id":                       schema.StringAttribute{Computed: true},
		"name":                     schema.StringAttribute{Computed: true},
		"profile_picture":          schema.StringAttribute{Computed: true},
		"profile_picture_original": schema.StringAttribute{Computed: true},
		"username":                 schema.StringAttribute{Computed: true},
		"verified_type":            schema.StringAttribute{Computed: true},
	}
}

func userWorkExperienceEntryAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"company_image":   schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[UserWorkExperienceCompanyImageModel](ctx), Attributes: userWorkExperienceCompanyImageAttributes()},
		"company_name":    schema.StringAttribute{Computed: true},
		"company_user":    schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[UserWorkExperienceCompanyUserModel](ctx), Attributes: userWorkExperienceCompanyUserAttributes()},
		"description":     schema.StringAttribute{Computed: true},
		"employment_type": schema.StringAttribute{Computed: true},
		"end_month":       schema.Int64Attribute{Computed: true},
		"end_year":        schema.Int64Attribute{Computed: true},
		"id":              schema.StringAttribute{Computed: true},
		"location":        schema.StringAttribute{Computed: true},
		"start_month":     schema.Int64Attribute{Computed: true},
		"start_year":      schema.Int64Attribute{Computed: true},
		"title":           schema.StringAttribute{Computed: true},
	}
}

func userAuxiliaryLabelAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"badge_url":               schema.StringAttribute{Computed: true},
		"description":             schema.StringAttribute{Computed: true},
		"url":                     schema.StringAttribute{Computed: true},
		"user_label_display_type": schema.StringAttribute{Computed: true},
		"user_label_type":         schema.StringAttribute{Computed: true},
	}
}

func tweetAuthorUnavailableAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"message": schema.StringAttribute{Computed: true},
		"reason":  schema.StringAttribute{Description: "Reason supplied by X.", Computed: true},
	}
}

func cashtagAttachmentsAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"candle_size":  schema.StringAttribute{Computed: true},
		"cashtag":      schema.StringAttribute{Computed: true},
		"end_time":     schema.StringAttribute{Computed: true},
		"size_variant": schema.Int64Attribute{Computed: true},
		"start_time":   schema.StringAttribute{Computed: true},
		"timeframe":    schema.StringAttribute{Computed: true},
	}
}

func unavailableReasonAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"reason": schema.StringAttribute{Description: "Reason supplied by X.", Computed: true},
	}
}

func conversationControlAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"allowed_country_codes": schema.ListAttribute{Computed: true, CustomType: customfield.NewListType[types.String](ctx), ElementType: types.StringType},
		"invite_via_mention":    schema.BoolAttribute{Computed: true},
		"mode":                  schema.StringAttribute{Computed: true},
		"owner_id":              schema.StringAttribute{Computed: true},
		"owner_username":        schema.StringAttribute{Computed: true},
		"policy":                schema.StringAttribute{Computed: true},
	}
}

func tweetPointAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"coordinates": schema.ListAttribute{Computed: true, CustomType: customfield.NewListType[types.Float64](ctx), ElementType: types.Float64Type},
		"type":        schema.StringAttribute{Computed: true},
	}
}

func tweetExclusiveContentAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"creator_user_name": schema.StringAttribute{Computed: true},
		"subscribe_url":     schema.StringAttribute{Computed: true},
	}
}

func tweetInterstitialTextEntitiesRefAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"screen_name": schema.StringAttribute{Computed: true},
		"text":        schema.StringAttribute{Computed: true},
		"type":        schema.StringAttribute{Computed: true},
		"url":         schema.StringAttribute{Computed: true},
		"url_type":    schema.StringAttribute{Computed: true},
	}
}

func tweetInterstitialTextEntitiesAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"from_index": schema.Int64Attribute{Computed: true},
		"ref":        schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetInterstitialTextEntitiesRefModel](ctx), Attributes: tweetInterstitialTextEntitiesRefAttributes()},
		"to_index":   schema.Int64Attribute{Computed: true},
	}
}

func tweetInterstitialTextAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"entities": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[TweetInterstitialTextEntitiesModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: tweetInterstitialTextEntitiesAttributes(ctx)}},
		"rtl":      schema.BoolAttribute{Computed: true},
		"text":     schema.StringAttribute{Computed: true},
	}
}

func tweetInterstitialAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"display_type": schema.StringAttribute{Computed: true},
		"text":         schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetInterstitialTextModel](ctx), Attributes: tweetInterstitialTextAttributes(ctx)},
	}
}

func limitedActionsPromptAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"cta_type": schema.StringAttribute{Computed: true},
		"headline": schema.StringAttribute{Computed: true},
		"metadata": schema.MapAttribute{Computed: true, CustomType: customfield.NewMapType[jsontypes.Normalized](ctx), ElementType: jsontypes.NormalizedType{}},
		"subtext":  schema.StringAttribute{Computed: true},
	}
}

func limitedActionsAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"action": schema.StringAttribute{Computed: true},
		"prompt": schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[LimitedActionsPromptModel](ctx), Attributes: limitedActionsPromptAttributes(ctx)},
	}
}

func liveEventContextAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"image_url": schema.StringAttribute{Computed: true},
		"title":     schema.StringAttribute{Computed: true},
		"url":       schema.StringAttribute{Computed: true},
	}
}

func quotedTweetPermalinkAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"display_url":  schema.StringAttribute{Computed: true},
		"expanded_url": schema.StringAttribute{Computed: true},
		"url":          schema.StringAttribute{Computed: true},
	}
}

func softInterventionTextEntitiesRefAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"screen_name": schema.StringAttribute{Computed: true},
		"text":        schema.StringAttribute{Computed: true},
		"type":        schema.StringAttribute{Computed: true},
		"url":         schema.StringAttribute{Computed: true},
		"url_type":    schema.StringAttribute{Computed: true},
	}
}

func softInterventionTextEntitiesAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"from_index": schema.Int64Attribute{Computed: true},
		"ref":        schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[SoftInterventionTextEntitiesRefModel](ctx), Attributes: softInterventionTextEntitiesRefAttributes()},
		"to_index":   schema.Int64Attribute{Computed: true},
	}
}

func softInterventionTextAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"entities": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[SoftInterventionTextEntitiesModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: softInterventionTextEntitiesAttributes(ctx)}},
		"rtl":      schema.BoolAttribute{Computed: true},
		"text":     schema.StringAttribute{Computed: true},
	}
}

func softInterventionURLAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"url":      schema.StringAttribute{Computed: true},
		"url_type": schema.StringAttribute{Computed: true},
	}
}

func softInterventionAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"display_type":     schema.StringAttribute{Computed: true},
		"engagement_nudge": schema.BoolAttribute{Computed: true},
		"text":             schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[SoftInterventionTextModel](ctx), Attributes: softInterventionTextAttributes(ctx)},
		"url":              schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[SoftInterventionURLModel](ctx), Attributes: softInterventionURLAttributes()},
	}
}

func sportsContextCompetitorsAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"abbreviation":  schema.StringAttribute{Computed: true},
		"color":         schema.StringAttribute{Computed: true},
		"dark_logo_url": schema.StringAttribute{Computed: true},
		"is_active":     schema.BoolAttribute{Computed: true},
		"is_winner":     schema.BoolAttribute{Computed: true},
		"logo_url":      schema.StringAttribute{Computed: true},
		"name":          schema.StringAttribute{Computed: true},
		"score":         schema.StringAttribute{Computed: true},
		"team_id":       schema.StringAttribute{Computed: true},
	}
}

func sportsContextAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"competitors":     schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[SportsContextCompetitorsModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: sportsContextCompetitorsAttributes()}},
		"game_id":         schema.StringAttribute{Computed: true},
		"league":          schema.StringAttribute{Computed: true},
		"scheduled_at_ms": schema.Float64Attribute{Computed: true},
		"state":           schema.StringAttribute{Computed: true},
		"status_text":     schema.StringAttribute{Computed: true},
		"title":           schema.StringAttribute{Computed: true},
		"url":             schema.StringAttribute{Computed: true},
	}
}

func tweetSubscriberBadgeAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"creator_id": schema.StringAttribute{Computed: true},
	}
}

func textHighlightsAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"end_index":   schema.Int64Attribute{Computed: true},
		"start_index": schema.Int64Attribute{Computed: true},
	}
}

func tweetTombstoneTextEntitiesRefAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"screen_name": schema.StringAttribute{Computed: true},
		"text":        schema.StringAttribute{Computed: true},
		"type":        schema.StringAttribute{Computed: true},
		"url":         schema.StringAttribute{Computed: true},
		"url_type":    schema.StringAttribute{Computed: true},
	}
}

func tweetTombstoneTextEntitiesAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"from_index": schema.Int64Attribute{Computed: true},
		"ref":        schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetTombstoneTextEntitiesRefModel](ctx), Attributes: tweetTombstoneTextEntitiesRefAttributes()},
		"to_index":   schema.Int64Attribute{Computed: true},
	}
}

func tweetTombstoneTextAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"entities": schema.ListNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectListType[TweetTombstoneTextEntitiesModel](ctx), NestedObject: schema.NestedAttributeObject{Attributes: tweetTombstoneTextEntitiesAttributes(ctx)}},
		"rtl":      schema.BoolAttribute{Computed: true},
		"text":     schema.StringAttribute{Computed: true},
	}
}

func tweetTombstoneAttributes(ctx context.Context) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"text": schema.SingleNestedAttribute{Computed: true, CustomType: customfield.NewNestedObjectType[TweetTombstoneTextModel](ctx), Attributes: tweetTombstoneTextAttributes(ctx)},
		"type": schema.StringAttribute{Computed: true},
	}
}

func userReferenceErrorsAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"message": schema.StringAttribute{Computed: true},
		"reason":  schema.StringAttribute{Description: "Reason supplied by X.", Computed: true},
	}
}

func grokImageAnnotationAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"prompt":           schema.StringAttribute{Computed: true},
		"upsampled_prompt": schema.StringAttribute{Computed: true},
	}
}

func tagsAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name":        schema.StringAttribute{Computed: true},
		"screen_name": schema.StringAttribute{Computed: true},
		"type":        schema.StringAttribute{Computed: true},
		"user_id":     schema.StringAttribute{Computed: true},
	}
}

func inlineMediaAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"index":    schema.Int64Attribute{Computed: true},
		"media_id": schema.StringAttribute{Computed: true},
	}
}
