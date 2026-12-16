// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package xtweet

import (
	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type XTweetDataSourceModel struct {
	ID     types.String                                          `tfsdk:"id" path:"id,required"`
	Author customfield.NestedObject[XTweetAuthorDataSourceModel] `tfsdk:"author" json:"author" api:"computed"`
	Tweet  customfield.NestedObject[XTweetTweetDataSourceModel]  `tfsdk:"tweet" json:"tweet" api:"computed"`
}

type XTweetAuthorDataSourceModel struct {
	ID                              types.String                                                                    `tfsdk:"id" json:"id" api:"computed"`
	Name                            types.String                                                                    `tfsdk:"name" json:"name" api:"computed"`
	Username                        types.String                                                                    `tfsdk:"username" json:"username" api:"computed"`
	AffiliatesHighlightedLabel      customfield.NestedObject[XTweetAuthorAffiliatesHighlightedLabelDataSourceModel] `tfsdk:"affiliates_highlighted_label" json:"affiliatesHighlightedLabel" api:"computed"`
	AutomatedBy                     types.String                                                                    `tfsdk:"automated_by" json:"automatedBy" api:"computed"`
	BusinessAccountAffiliatesCount  types.Int64                                                                     `tfsdk:"business_account_affiliates_count" json:"businessAccountAffiliatesCount" api:"computed"`
	CommunityRole                   types.String                                                                    `tfsdk:"community_role" json:"communityRole" api:"computed"`
	CoverPicture                    types.String                                                                    `tfsdk:"cover_picture" json:"coverPicture" api:"computed"`
	CreatedAt                       types.String                                                                    `tfsdk:"created_at" json:"createdAt" api:"computed"`
	CreatorSubscriptionsCount       types.Int64                                                                     `tfsdk:"creator_subscriptions_count" json:"creatorSubscriptionsCount" api:"computed"`
	Description                     types.String                                                                    `tfsdk:"description" json:"description" api:"computed"`
	FavouritesCount                 types.Int64                                                                     `tfsdk:"favourites_count" json:"favouritesCount" api:"computed"`
	Followers                       types.Int64                                                                     `tfsdk:"followers" json:"followers" api:"computed"`
	Following                       types.Int64                                                                     `tfsdk:"following" json:"following" api:"computed"`
	HasCustomTimelines              types.Bool                                                                      `tfsdk:"has_custom_timelines" json:"hasCustomTimelines" api:"computed"`
	HasGraduatedAccess              types.Bool                                                                      `tfsdk:"has_graduated_access" json:"hasGraduatedAccess" api:"computed"`
	HasHiddenSubscriptionsOnProfile types.Bool                                                                      `tfsdk:"has_hidden_subscriptions_on_profile" json:"hasHiddenSubscriptionsOnProfile" api:"computed"`
	HighlightsInfo                  customfield.NestedObject[XTweetAuthorHighlightsInfoDataSourceModel]             `tfsdk:"highlights_info" json:"highlightsInfo" api:"computed"`
	IdentityVerification            customfield.NestedObject[XTweetAuthorIdentityVerificationDataSourceModel]       `tfsdk:"identity_verification" json:"identityVerification" api:"computed"`
	IsAutomated                     types.Bool                                                                      `tfsdk:"is_automated" json:"isAutomated" api:"computed"`
	IsBlueVerified                  types.Bool                                                                      `tfsdk:"is_blue_verified" json:"isBlueVerified" api:"computed"`
	IsProfileTranslatable           types.Bool                                                                      `tfsdk:"is_profile_translatable" json:"isProfileTranslatable" api:"computed"`
	IsTranslator                    types.Bool                                                                      `tfsdk:"is_translator" json:"isTranslator" api:"computed"`
	IsVerified                      types.Bool                                                                      `tfsdk:"is_verified" json:"isVerified" api:"computed"`
	Location                        types.String                                                                    `tfsdk:"location" json:"location" api:"computed"`
	MediaCount                      types.Int64                                                                     `tfsdk:"media_count" json:"mediaCount" api:"computed"`
	ParodyCommentaryFanLabel        types.String                                                                    `tfsdk:"parody_commentary_fan_label" json:"parodyCommentaryFanLabel" api:"computed"`
	PinnedTweetIDs                  customfield.List[types.String]                                                  `tfsdk:"pinned_tweet_ids" json:"pinnedTweetIds" api:"computed"`
	PossiblySensitive               types.Bool                                                                      `tfsdk:"possibly_sensitive" json:"possiblySensitive" api:"computed"`
	ProfileBio                      customfield.Map[jsontypes.Normalized]                                           `tfsdk:"profile_bio" json:"profile_bio" api:"computed"`
	ProfileBannerURL                types.String                                                                    `tfsdk:"profile_banner_url" json:"profileBannerUrl" api:"computed"`
	ProfileDescriptionLanguage      types.String                                                                    `tfsdk:"profile_description_language" json:"profileDescriptionLanguage" api:"computed"`
	ProfileImageShape               types.String                                                                    `tfsdk:"profile_image_shape" json:"profileImageShape" api:"computed"`
	ProfileInterstitialType         types.String                                                                    `tfsdk:"profile_interstitial_type" json:"profileInterstitialType" api:"computed"`
	ProfilePicture                  types.String                                                                    `tfsdk:"profile_picture" json:"profilePicture" api:"computed"`
	ProfileSortEnabled              types.Bool                                                                      `tfsdk:"profile_sort_enabled" json:"profileSortEnabled" api:"computed"`
	ProfileTranslatorType           types.String                                                                    `tfsdk:"profile_translator_type" json:"profileTranslatorType" api:"computed"`
	Protected                       types.Bool                                                                      `tfsdk:"protected" json:"protected" api:"computed"`
	StatusesCount                   types.Int64                                                                     `tfsdk:"statuses_count" json:"statusesCount" api:"computed"`
	SuperFollowEligible             types.Bool                                                                      `tfsdk:"super_follow_eligible" json:"superFollowEligible" api:"computed"`
	Unavailable                     types.Bool                                                                      `tfsdk:"unavailable" json:"unavailable" api:"computed"`
	UnavailableReason               types.String                                                                    `tfsdk:"unavailable_reason" json:"unavailableReason" api:"computed"`
	URL                             types.String                                                                    `tfsdk:"url" json:"url" api:"computed"`
	Verified                        types.Bool                                                                      `tfsdk:"verified" json:"verified" api:"computed"`
	VerifiedType                    types.String                                                                    `tfsdk:"verified_type" json:"verifiedType" api:"computed"`
	WithheldInCountries             customfield.List[types.String]                                                  `tfsdk:"withheld_in_countries" json:"withheldInCountries" api:"computed"`
	AccountBasedIn                  customfield.NestedObject[AccountBasedInModel]                                   `tfsdk:"account_based_in" json:"accountBasedIn" api:"computed"`
	AccountBasedInAccurate          types.Bool                                                                      `tfsdk:"account_based_in_accurate" json:"accountBasedInAccurate" api:"computed"`
	AccountBasedInUnavailable       types.Bool                                                                      `tfsdk:"account_based_in_unavailable" json:"accountBasedInUnavailable" api:"computed"`
	AdvertiserAccountServiceLevels  customfield.List[types.String]                                                  `tfsdk:"advertiser_account_service_levels" json:"advertiserAccountServiceLevels" api:"computed"`
	AdvertiserAccountType           types.String                                                                    `tfsdk:"advertiser_account_type" json:"advertiserAccountType" api:"computed"`
	AffiliateUsername               types.String                                                                    `tfsdk:"affiliate_username" json:"affiliateUsername" api:"computed"`
	Birthdate                       customfield.NestedObject[BirthdateModel]                                        `tfsdk:"birthdate" json:"birthdate" api:"computed"`
	BusinessProfileState            types.String                                                                    `tfsdk:"business_profile_state" json:"businessProfileState" api:"computed"`
	ConnectedVia                    types.String                                                                    `tfsdk:"connected_via" json:"connectedVia" api:"computed"`
	ConnectedViaAccurate            types.Bool                                                                      `tfsdk:"connected_via_accurate" json:"connectedViaAccurate" api:"computed"`
	ContactInfo                     customfield.NestedObject[ProfileContactInfoModel]                               `tfsdk:"contact_info" json:"contactInfo" api:"computed"`
	DefaultProfile                  types.Bool                                                                      `tfsdk:"default_profile" json:"defaultProfile" api:"computed"`
	DefaultProfileImage             types.Bool                                                                      `tfsdk:"default_profile_image" json:"defaultProfileImage" api:"computed"`
	Email                           types.String                                                                    `tfsdk:"email" json:"email" api:"computed"`
	FastFollowersCount              types.Int64                                                                     `tfsdk:"fast_followers_count" json:"fastFollowersCount" api:"computed"`
	GeoEnabled                      types.Bool                                                                      `tfsdk:"geo_enabled" json:"geoEnabled" api:"computed"`
	GrokTranslatedBio               customfield.Map[jsontypes.Normalized]                                           `tfsdk:"grok_translated_bio" json:"grokTranslatedBio" api:"computed"`
	HasExtendedProfile              types.Bool                                                                      `tfsdk:"has_extended_profile" json:"hasExtendedProfile" api:"computed"`
	IsTranslationEnabled            types.Bool                                                                      `tfsdk:"is_translation_enabled" json:"isTranslationEnabled" api:"computed"`
	ListedCount                     types.Int64                                                                     `tfsdk:"listed_count" json:"listedCount" api:"computed"`
	NormalFollowersCount            types.Int64                                                                     `tfsdk:"normal_followers_count" json:"normalFollowersCount" api:"computed"`
	Professional                    customfield.Map[jsontypes.Normalized]                                           `tfsdk:"professional" json:"professional" api:"computed"`
	ProfilePictureOriginal          types.String                                                                    `tfsdk:"profile_picture_original" json:"profilePictureOriginal" api:"computed"`
	RedirectsToUsername             types.String                                                                    `tfsdk:"redirects_to_username" json:"redirectsToUsername" api:"computed"`
	RetweetedAt                     types.String                                                                    `tfsdk:"retweeted_at" json:"retweetedAt" api:"computed"`
	SubscribersCount                types.Int64                                                                     `tfsdk:"subscribers_count" json:"subscribersCount" api:"computed"`
	SuperFollowsUserProfileActive   types.Bool                                                                      `tfsdk:"super_follows_user_profile_active" json:"superFollowsUserProfileActive" api:"computed"`
	TipJar                          customfield.NestedObject[UserTipJarModel]                                       `tfsdk:"tip_jar" json:"tipJar" api:"computed"`
	UsernameChanges                 customfield.NestedObject[UsernameChangesModel]                                  `tfsdk:"username_changes" json:"usernameChanges" api:"computed"`
	VerificationReason              customfield.NestedObject[VerificationReasonModel]                               `tfsdk:"verification_reason" json:"verificationReason" api:"computed"`
	WithheldScope                   types.String                                                                    `tfsdk:"withheld_scope" json:"withheldScope" api:"computed"`
	WorkExperience                  customfield.NestedObjectList[UserWorkExperienceEntryModel]                      `tfsdk:"work_experience" json:"workExperience" api:"computed"`
}

type XTweetAuthorAffiliatesHighlightedLabelDataSourceModel struct {
	BadgeURL             types.String                                          `tfsdk:"badge_url" json:"badgeUrl" api:"computed"`
	Description          types.String                                          `tfsdk:"description" json:"description" api:"computed"`
	URL                  types.String                                          `tfsdk:"url" json:"url" api:"computed"`
	URLType              types.String                                          `tfsdk:"url_type" json:"urlType" api:"computed"`
	UserLabelDisplayType types.String                                          `tfsdk:"user_label_display_type" json:"userLabelDisplayType" api:"computed"`
	UserLabelType        types.String                                          `tfsdk:"user_label_type" json:"userLabelType" api:"computed"`
	AuxiliaryLabels      customfield.NestedObjectList[UserAuxiliaryLabelModel] `tfsdk:"auxiliary_labels" json:"auxiliaryLabels" api:"computed"`
	LongDescription      customfield.Map[jsontypes.Normalized]                 `tfsdk:"long_description" json:"longDescription" api:"computed"`
}

type XTweetAuthorHighlightsInfoDataSourceModel struct {
	CanHighlightTweets types.Bool   `tfsdk:"can_highlight_tweets" json:"canHighlightTweets" api:"computed"`
	HighlightedTweets  types.String `tfsdk:"highlighted_tweets" json:"highlightedTweets" api:"computed"`
}

type XTweetAuthorIdentityVerificationDataSourceModel struct {
	Description          types.String `tfsdk:"description" json:"description" api:"computed"`
	IsIdentityVerified   types.Bool   `tfsdk:"is_identity_verified" json:"isIdentityVerified" api:"computed"`
	VerifiedSinceMsec    types.String `tfsdk:"verified_since_msec" json:"verifiedSinceMsec" api:"computed"`
	OverrideVerifiedYear types.Int64  `tfsdk:"override_verified_year" json:"overrideVerifiedYear" api:"computed"`
}

type XTweetTweetDataSourceModel struct {
	ID                     types.String                                                          `tfsdk:"id" json:"id" api:"computed"`
	BookmarkCount          types.Int64                                                           `tfsdk:"bookmark_count" json:"bookmarkCount" api:"computed"`
	LikeCount              types.Int64                                                           `tfsdk:"like_count" json:"likeCount" api:"computed"`
	QuoteCount             types.Int64                                                           `tfsdk:"quote_count" json:"quoteCount" api:"computed"`
	ReplyCount             types.Int64                                                           `tfsdk:"reply_count" json:"replyCount" api:"computed"`
	RetweetCount           types.Int64                                                           `tfsdk:"retweet_count" json:"retweetCount" api:"computed"`
	Text                   types.String                                                          `tfsdk:"text" json:"text" api:"computed"`
	ViewCount              types.Int64                                                           `tfsdk:"view_count" json:"viewCount" api:"computed"`
	Article                customfield.NestedObject[XTweetTweetArticleDataSourceModel]           `tfsdk:"article" json:"article" api:"computed"`
	Author                 customfield.NestedObject[XTweetTweetAuthorDataSourceModel]            `tfsdk:"author" json:"author" api:"computed"`
	Card                   customfield.NestedObject[XTweetTweetCardDataSourceModel]              `tfsdk:"card" json:"card" api:"computed"`
	CommunityNote          customfield.NestedObject[XTweetTweetCommunityNoteDataSourceModel]     `tfsdk:"community_note" json:"communityNote" api:"computed"`
	ContentDisclosure      customfield.NestedObject[XTweetTweetContentDisclosureDataSourceModel] `tfsdk:"content_disclosure" json:"contentDisclosure" api:"computed"`
	ConversationID         types.String                                                          `tfsdk:"conversation_id" json:"conversationId" api:"computed"`
	CreatedAt              types.String                                                          `tfsdk:"created_at" json:"createdAt" api:"computed"`
	DisplayTextRange       customfield.List[types.Int64]                                         `tfsdk:"display_text_range" json:"displayTextRange" api:"computed"`
	Edit                   customfield.NestedObject[XTweetTweetEditDataSourceModel]              `tfsdk:"edit" json:"edit" api:"computed"`
	Entities               customfield.Map[jsontypes.Normalized]                                 `tfsdk:"entities" json:"entities" api:"computed"`
	InReplyToID            types.String                                                          `tfsdk:"in_reply_to_id" json:"inReplyToId" api:"computed"`
	InReplyToUserID        types.String                                                          `tfsdk:"in_reply_to_user_id" json:"inReplyToUserId" api:"computed"`
	InReplyToUsername      types.String                                                          `tfsdk:"in_reply_to_username" json:"inReplyToUsername" api:"computed"`
	IsLimitedReply         types.Bool                                                            `tfsdk:"is_limited_reply" json:"isLimitedReply" api:"computed"`
	IsNoteTweet            types.Bool                                                            `tfsdk:"is_note_tweet" json:"isNoteTweet" api:"computed"`
	IsQuoteStatus          types.Bool                                                            `tfsdk:"is_quote_status" json:"isQuoteStatus" api:"computed"`
	IsReply                types.Bool                                                            `tfsdk:"is_reply" json:"isReply" api:"computed"`
	IsTranslatable         types.Bool                                                            `tfsdk:"is_translatable" json:"isTranslatable" api:"computed"`
	Lang                   types.String                                                          `tfsdk:"lang" json:"lang" api:"computed"`
	Media                  customfield.NestedObjectList[XTweetTweetMediaDataSourceModel]         `tfsdk:"media" json:"media" api:"computed"`
	NoteTweet              customfield.NestedObject[XTweetTweetNoteTweetDataSourceModel]         `tfsdk:"note_tweet" json:"noteTweet" api:"computed"`
	Place                  customfield.NestedObject[XTweetTweetPlaceDataSourceModel]             `tfsdk:"place" json:"place" api:"computed"`
	PossiblySensitive      types.Bool                                                            `tfsdk:"possibly_sensitive" json:"possiblySensitive" api:"computed"`
	PreviousCounts         customfield.NestedObject[XTweetTweetPreviousCountsDataSourceModel]    `tfsdk:"previous_counts" json:"previousCounts" api:"computed"`
	QuotedTweet            customfield.NestedObject[XTweetTweetQuotedTweetDataSourceModel]       `tfsdk:"quoted_tweet" json:"quoted_tweet" api:"computed"`
	RetweetedTweet         customfield.NestedObject[XTweetTweetRetweetedTweetDataSourceModel]    `tfsdk:"retweeted_tweet" json:"retweeted_tweet" api:"computed"`
	Source                 types.String                                                          `tfsdk:"source" json:"source" api:"computed"`
	Type                   types.String                                                          `tfsdk:"type" json:"type" api:"computed"`
	URL                    types.String                                                          `tfsdk:"url" json:"url" api:"computed"`
	ViewState              types.String                                                          `tfsdk:"view_state" json:"viewState" api:"computed"`
	AuthorUnavailable      customfield.NestedObject[TweetAuthorUnavailableModel]                 `tfsdk:"author_unavailable" json:"authorUnavailable" api:"computed"`
	CashtagAttachments     customfield.NestedObjectList[CashtagAttachmentsModel]                 `tfsdk:"cashtag_attachments" json:"cashtagAttachments" api:"computed"`
	CommunityID            types.String                                                          `tfsdk:"community_id" json:"communityId" api:"computed"`
	CommunityName          types.String                                                          `tfsdk:"community_name" json:"communityName" api:"computed"`
	CommunityUnavailable   customfield.NestedObject[UnavailableReasonModel]                      `tfsdk:"community_unavailable" json:"communityUnavailable" api:"computed"`
	ConversationControl    customfield.NestedObject[ConversationControlModel]                    `tfsdk:"conversation_control" json:"conversationControl" api:"computed"`
	Coordinates            customfield.NestedObject[TweetPointModel]                             `tfsdk:"coordinates" json:"coordinates" api:"computed"`
	ExclusiveContent       customfield.NestedObject[TweetExclusiveContentModel]                  `tfsdk:"exclusive_content" json:"exclusiveContent" api:"computed"`
	Geo                    customfield.NestedObject[TweetPointModel]                             `tfsdk:"geo" json:"geo" api:"computed"`
	GrokShareAttachment    customfield.Map[jsontypes.Normalized]                                 `tfsdk:"grok_share_attachment" json:"grokShareAttachment" api:"computed"`
	GrokTranslatedPost     customfield.Map[jsontypes.Normalized]                                 `tfsdk:"grok_translated_post" json:"grokTranslatedPost" api:"computed"`
	HasCommunityNotes      types.Bool                                                            `tfsdk:"has_community_notes" json:"hasCommunityNotes" api:"computed"`
	Interstitial           customfield.NestedObject[TweetInterstitialModel]                      `tfsdk:"interstitial" json:"interstitial" api:"computed"`
	IsPinned               types.Bool                                                            `tfsdk:"is_pinned" json:"isPinned" api:"computed"`
	IsRetweet              types.Bool                                                            `tfsdk:"is_retweet" json:"isRetweet" api:"computed"`
	JetfuelAttachment      customfield.Map[jsontypes.Normalized]                                 `tfsdk:"jetfuel_attachment" json:"jetfuelAttachment" api:"computed"`
	LimitedActions         customfield.NestedObjectList[LimitedActionsModel]                     `tfsdk:"limited_actions" json:"limitedActions" api:"computed"`
	LiveEventContext       customfield.NestedObject[LiveEventContextModel]                       `tfsdk:"live_event_context" json:"liveEventContext" api:"computed"`
	ParentTweet            customfield.NormalizedDynamicValue                                    `tfsdk:"parent_tweet" json:"parentTweet" api:"computed"`
	PostCTA                customfield.Map[jsontypes.Normalized]                                 `tfsdk:"post_cta" json:"postCta" api:"computed"`
	QuotedTweetID          types.String                                                          `tfsdk:"quoted_tweet_id" json:"quotedTweetId" api:"computed"`
	QuotedTweetPermalink   customfield.NestedObject[QuotedTweetPermalinkModel]                   `tfsdk:"quoted_tweet_permalink" json:"quotedTweetPermalink" api:"computed"`
	QuotedTweetUnavailable customfield.NestedObject[UnavailableReasonModel]                      `tfsdk:"quoted_tweet_unavailable" json:"quotedTweetUnavailable" api:"computed"`
	ReactionContext        customfield.NormalizedDynamicValue                                    `tfsdk:"reaction_context" json:"reactionContext" api:"computed"`
	RetweetedAt            types.String                                                          `tfsdk:"retweeted_at" json:"retweetedAt" api:"computed"`
	Scopes                 customfield.Map[jsontypes.Normalized]                                 `tfsdk:"scopes" json:"scopes" api:"computed"`
	SoftIntervention       customfield.NestedObject[SoftInterventionModel]                       `tfsdk:"soft_intervention" json:"softIntervention" api:"computed"`
	SportsContext          customfield.NestedObject[SportsContextModel]                          `tfsdk:"sports_context" json:"sportsContext" api:"computed"`
	SubscriberBadge        customfield.NestedObject[TweetSubscriberBadgeModel]                   `tfsdk:"subscriber_badge" json:"subscriberBadge" api:"computed"`
	TextHighlights         customfield.NestedObjectList[TextHighlightsModel]                     `tfsdk:"text_highlights" json:"textHighlights" api:"computed"`
	Tombstone              customfield.NestedObject[TweetTombstoneModel]                         `tfsdk:"tombstone" json:"tombstone" api:"computed"`
	UnavailableAuthorID    types.String                                                          `tfsdk:"unavailable_author_id" json:"unavailableAuthorId" api:"computed"`
	UnknownCounts          customfield.List[types.String]                                        `tfsdk:"unknown_counts" json:"unknownCounts" api:"computed"`
	UnknownFields          customfield.List[types.String]                                        `tfsdk:"unknown_fields" json:"unknownFields" api:"computed"`
	UnmentionedUserIDs     customfield.List[types.String]                                        `tfsdk:"unmentioned_user_ids" json:"unmentionedUserIds" api:"computed"`
}

type XTweetTweetArticleDataSourceModel struct {
	ID             types.String                          `tfsdk:"id" json:"id" api:"computed"`
	CoverMediaURL  types.String                          `tfsdk:"cover_media_url" json:"coverMediaUrl" api:"computed"`
	PreviewText    types.String                          `tfsdk:"preview_text" json:"previewText" api:"computed"`
	Title          types.String                          `tfsdk:"title" json:"title" api:"computed"`
	CoverMedia     customfield.Map[jsontypes.Normalized] `tfsdk:"cover_media" json:"coverMedia" api:"computed"`
	LifecycleState customfield.Map[jsontypes.Normalized] `tfsdk:"lifecycle_state" json:"lifecycleState" api:"computed"`
	Metadata       customfield.Map[jsontypes.Normalized] `tfsdk:"metadata" json:"metadata" api:"computed"`
}

type XTweetTweetAuthorDataSourceModel struct {
	ID                              types.String                                                                         `tfsdk:"id" json:"id" api:"computed"`
	Name                            types.String                                                                         `tfsdk:"name" json:"name" api:"computed"`
	Username                        types.String                                                                         `tfsdk:"username" json:"username" api:"computed"`
	AffiliatesHighlightedLabel      customfield.NestedObject[XTweetTweetAuthorAffiliatesHighlightedLabelDataSourceModel] `tfsdk:"affiliates_highlighted_label" json:"affiliatesHighlightedLabel" api:"computed"`
	AutomatedBy                     types.String                                                                         `tfsdk:"automated_by" json:"automatedBy" api:"computed"`
	BusinessAccountAffiliatesCount  types.Int64                                                                          `tfsdk:"business_account_affiliates_count" json:"businessAccountAffiliatesCount" api:"computed"`
	CommunityRole                   types.String                                                                         `tfsdk:"community_role" json:"communityRole" api:"computed"`
	CoverPicture                    types.String                                                                         `tfsdk:"cover_picture" json:"coverPicture" api:"computed"`
	CreatedAt                       types.String                                                                         `tfsdk:"created_at" json:"createdAt" api:"computed"`
	CreatorSubscriptionsCount       types.Int64                                                                          `tfsdk:"creator_subscriptions_count" json:"creatorSubscriptionsCount" api:"computed"`
	Description                     types.String                                                                         `tfsdk:"description" json:"description" api:"computed"`
	FavouritesCount                 types.Int64                                                                          `tfsdk:"favourites_count" json:"favouritesCount" api:"computed"`
	Followers                       types.Int64                                                                          `tfsdk:"followers" json:"followers" api:"computed"`
	Following                       types.Int64                                                                          `tfsdk:"following" json:"following" api:"computed"`
	HasCustomTimelines              types.Bool                                                                           `tfsdk:"has_custom_timelines" json:"hasCustomTimelines" api:"computed"`
	HasGraduatedAccess              types.Bool                                                                           `tfsdk:"has_graduated_access" json:"hasGraduatedAccess" api:"computed"`
	HasHiddenSubscriptionsOnProfile types.Bool                                                                           `tfsdk:"has_hidden_subscriptions_on_profile" json:"hasHiddenSubscriptionsOnProfile" api:"computed"`
	HighlightsInfo                  customfield.NestedObject[XTweetTweetAuthorHighlightsInfoDataSourceModel]             `tfsdk:"highlights_info" json:"highlightsInfo" api:"computed"`
	IdentityVerification            customfield.NestedObject[XTweetTweetAuthorIdentityVerificationDataSourceModel]       `tfsdk:"identity_verification" json:"identityVerification" api:"computed"`
	IsAutomated                     types.Bool                                                                           `tfsdk:"is_automated" json:"isAutomated" api:"computed"`
	IsBlueVerified                  types.Bool                                                                           `tfsdk:"is_blue_verified" json:"isBlueVerified" api:"computed"`
	IsProfileTranslatable           types.Bool                                                                           `tfsdk:"is_profile_translatable" json:"isProfileTranslatable" api:"computed"`
	IsTranslator                    types.Bool                                                                           `tfsdk:"is_translator" json:"isTranslator" api:"computed"`
	IsVerified                      types.Bool                                                                           `tfsdk:"is_verified" json:"isVerified" api:"computed"`
	Location                        types.String                                                                         `tfsdk:"location" json:"location" api:"computed"`
	MediaCount                      types.Int64                                                                          `tfsdk:"media_count" json:"mediaCount" api:"computed"`
	ParodyCommentaryFanLabel        types.String                                                                         `tfsdk:"parody_commentary_fan_label" json:"parodyCommentaryFanLabel" api:"computed"`
	PinnedTweetIDs                  customfield.List[types.String]                                                       `tfsdk:"pinned_tweet_ids" json:"pinnedTweetIds" api:"computed"`
	PossiblySensitive               types.Bool                                                                           `tfsdk:"possibly_sensitive" json:"possiblySensitive" api:"computed"`
	ProfileBio                      customfield.Map[jsontypes.Normalized]                                                `tfsdk:"profile_bio" json:"profile_bio" api:"computed"`
	ProfileBannerURL                types.String                                                                         `tfsdk:"profile_banner_url" json:"profileBannerUrl" api:"computed"`
	ProfileDescriptionLanguage      types.String                                                                         `tfsdk:"profile_description_language" json:"profileDescriptionLanguage" api:"computed"`
	ProfileImageShape               types.String                                                                         `tfsdk:"profile_image_shape" json:"profileImageShape" api:"computed"`
	ProfileInterstitialType         types.String                                                                         `tfsdk:"profile_interstitial_type" json:"profileInterstitialType" api:"computed"`
	ProfilePicture                  types.String                                                                         `tfsdk:"profile_picture" json:"profilePicture" api:"computed"`
	ProfileSortEnabled              types.Bool                                                                           `tfsdk:"profile_sort_enabled" json:"profileSortEnabled" api:"computed"`
	ProfileTranslatorType           types.String                                                                         `tfsdk:"profile_translator_type" json:"profileTranslatorType" api:"computed"`
	Protected                       types.Bool                                                                           `tfsdk:"protected" json:"protected" api:"computed"`
	StatusesCount                   types.Int64                                                                          `tfsdk:"statuses_count" json:"statusesCount" api:"computed"`
	SuperFollowEligible             types.Bool                                                                           `tfsdk:"super_follow_eligible" json:"superFollowEligible" api:"computed"`
	Unavailable                     types.Bool                                                                           `tfsdk:"unavailable" json:"unavailable" api:"computed"`
	UnavailableReason               types.String                                                                         `tfsdk:"unavailable_reason" json:"unavailableReason" api:"computed"`
	URL                             types.String                                                                         `tfsdk:"url" json:"url" api:"computed"`
	Verified                        types.Bool                                                                           `tfsdk:"verified" json:"verified" api:"computed"`
	VerifiedType                    types.String                                                                         `tfsdk:"verified_type" json:"verifiedType" api:"computed"`
	WithheldInCountries             customfield.List[types.String]                                                       `tfsdk:"withheld_in_countries" json:"withheldInCountries" api:"computed"`
	AccountBasedIn                  customfield.NestedObject[AccountBasedInModel]                                        `tfsdk:"account_based_in" json:"accountBasedIn" api:"computed"`
	AccountBasedInAccurate          types.Bool                                                                           `tfsdk:"account_based_in_accurate" json:"accountBasedInAccurate" api:"computed"`
	AccountBasedInUnavailable       types.Bool                                                                           `tfsdk:"account_based_in_unavailable" json:"accountBasedInUnavailable" api:"computed"`
	AdvertiserAccountServiceLevels  customfield.List[types.String]                                                       `tfsdk:"advertiser_account_service_levels" json:"advertiserAccountServiceLevels" api:"computed"`
	AdvertiserAccountType           types.String                                                                         `tfsdk:"advertiser_account_type" json:"advertiserAccountType" api:"computed"`
	AffiliateUsername               types.String                                                                         `tfsdk:"affiliate_username" json:"affiliateUsername" api:"computed"`
	Birthdate                       customfield.NestedObject[BirthdateModel]                                             `tfsdk:"birthdate" json:"birthdate" api:"computed"`
	BusinessProfileState            types.String                                                                         `tfsdk:"business_profile_state" json:"businessProfileState" api:"computed"`
	ConnectedVia                    types.String                                                                         `tfsdk:"connected_via" json:"connectedVia" api:"computed"`
	ConnectedViaAccurate            types.Bool                                                                           `tfsdk:"connected_via_accurate" json:"connectedViaAccurate" api:"computed"`
	ContactInfo                     customfield.NestedObject[ProfileContactInfoModel]                                    `tfsdk:"contact_info" json:"contactInfo" api:"computed"`
	DefaultProfile                  types.Bool                                                                           `tfsdk:"default_profile" json:"defaultProfile" api:"computed"`
	DefaultProfileImage             types.Bool                                                                           `tfsdk:"default_profile_image" json:"defaultProfileImage" api:"computed"`
	Email                           types.String                                                                         `tfsdk:"email" json:"email" api:"computed"`
	FastFollowersCount              types.Int64                                                                          `tfsdk:"fast_followers_count" json:"fastFollowersCount" api:"computed"`
	GeoEnabled                      types.Bool                                                                           `tfsdk:"geo_enabled" json:"geoEnabled" api:"computed"`
	GrokTranslatedBio               customfield.Map[jsontypes.Normalized]                                                `tfsdk:"grok_translated_bio" json:"grokTranslatedBio" api:"computed"`
	HasExtendedProfile              types.Bool                                                                           `tfsdk:"has_extended_profile" json:"hasExtendedProfile" api:"computed"`
	IsTranslationEnabled            types.Bool                                                                           `tfsdk:"is_translation_enabled" json:"isTranslationEnabled" api:"computed"`
	ListedCount                     types.Int64                                                                          `tfsdk:"listed_count" json:"listedCount" api:"computed"`
	NormalFollowersCount            types.Int64                                                                          `tfsdk:"normal_followers_count" json:"normalFollowersCount" api:"computed"`
	Professional                    customfield.Map[jsontypes.Normalized]                                                `tfsdk:"professional" json:"professional" api:"computed"`
	ProfilePictureOriginal          types.String                                                                         `tfsdk:"profile_picture_original" json:"profilePictureOriginal" api:"computed"`
	RedirectsToUsername             types.String                                                                         `tfsdk:"redirects_to_username" json:"redirectsToUsername" api:"computed"`
	RetweetedAt                     types.String                                                                         `tfsdk:"retweeted_at" json:"retweetedAt" api:"computed"`
	SubscribersCount                types.Int64                                                                          `tfsdk:"subscribers_count" json:"subscribersCount" api:"computed"`
	SuperFollowsUserProfileActive   types.Bool                                                                           `tfsdk:"super_follows_user_profile_active" json:"superFollowsUserProfileActive" api:"computed"`
	TipJar                          customfield.NestedObject[UserTipJarModel]                                            `tfsdk:"tip_jar" json:"tipJar" api:"computed"`
	UsernameChanges                 customfield.NestedObject[UsernameChangesModel]                                       `tfsdk:"username_changes" json:"usernameChanges" api:"computed"`
	VerificationReason              customfield.NestedObject[VerificationReasonModel]                                    `tfsdk:"verification_reason" json:"verificationReason" api:"computed"`
	WithheldScope                   types.String                                                                         `tfsdk:"withheld_scope" json:"withheldScope" api:"computed"`
	WorkExperience                  customfield.NestedObjectList[UserWorkExperienceEntryModel]                           `tfsdk:"work_experience" json:"workExperience" api:"computed"`
}

type XTweetTweetAuthorAffiliatesHighlightedLabelDataSourceModel struct {
	BadgeURL             types.String                                          `tfsdk:"badge_url" json:"badgeUrl" api:"computed"`
	Description          types.String                                          `tfsdk:"description" json:"description" api:"computed"`
	URL                  types.String                                          `tfsdk:"url" json:"url" api:"computed"`
	URLType              types.String                                          `tfsdk:"url_type" json:"urlType" api:"computed"`
	UserLabelDisplayType types.String                                          `tfsdk:"user_label_display_type" json:"userLabelDisplayType" api:"computed"`
	UserLabelType        types.String                                          `tfsdk:"user_label_type" json:"userLabelType" api:"computed"`
	AuxiliaryLabels      customfield.NestedObjectList[UserAuxiliaryLabelModel] `tfsdk:"auxiliary_labels" json:"auxiliaryLabels" api:"computed"`
	LongDescription      customfield.Map[jsontypes.Normalized]                 `tfsdk:"long_description" json:"longDescription" api:"computed"`
}

type XTweetTweetAuthorHighlightsInfoDataSourceModel struct {
	CanHighlightTweets types.Bool   `tfsdk:"can_highlight_tweets" json:"canHighlightTweets" api:"computed"`
	HighlightedTweets  types.String `tfsdk:"highlighted_tweets" json:"highlightedTweets" api:"computed"`
}

type XTweetTweetAuthorIdentityVerificationDataSourceModel struct {
	Description          types.String `tfsdk:"description" json:"description" api:"computed"`
	IsIdentityVerified   types.Bool   `tfsdk:"is_identity_verified" json:"isIdentityVerified" api:"computed"`
	VerifiedSinceMsec    types.String `tfsdk:"verified_since_msec" json:"verifiedSinceMsec" api:"computed"`
	OverrideVerifiedYear types.Int64  `tfsdk:"override_verified_year" json:"overrideVerifiedYear" api:"computed"`
}

type XTweetTweetCardDataSourceModel struct {
	ID                  types.String                                           `tfsdk:"id" json:"id" api:"computed"`
	BindingValues       customfield.Map[jsontypes.Normalized]                  `tfsdk:"binding_values" json:"bindingValues" api:"computed"`
	Name                types.String                                           `tfsdk:"name" json:"name" api:"computed"`
	URL                 types.String                                           `tfsdk:"url" json:"url" api:"computed"`
	Platform            customfield.Map[jsontypes.Normalized]                  `tfsdk:"platform" json:"platform" api:"computed"`
	UserReferenceErrors customfield.NestedObjectList[UserReferenceErrorsModel] `tfsdk:"user_reference_errors" json:"userReferenceErrors" api:"computed"`
	UserReferences      customfield.NormalizedDynamicValue                     `tfsdk:"user_references" json:"userReferences" api:"computed"`
}

type XTweetTweetCommunityNoteDataSourceModel struct {
	ID             types.String                          `tfsdk:"id" json:"id" api:"computed"`
	DestinationURL types.String                          `tfsdk:"destination_url" json:"destinationUrl" api:"computed"`
	Footer         types.String                          `tfsdk:"footer" json:"footer" api:"computed"`
	ShortTitle     types.String                          `tfsdk:"short_title" json:"shortTitle" api:"computed"`
	Subtitle       types.String                          `tfsdk:"subtitle" json:"subtitle" api:"computed"`
	Title          types.String                          `tfsdk:"title" json:"title" api:"computed"`
	VisualStyle    types.String                          `tfsdk:"visual_style" json:"visualStyle" api:"computed"`
	FooterIconType types.String                          `tfsdk:"footer_icon_type" json:"footerIconType" api:"computed"`
	IconType       types.String                          `tfsdk:"icon_type" json:"iconType" api:"computed"`
	Metadata       customfield.Map[jsontypes.Normalized] `tfsdk:"metadata" json:"metadata" api:"computed"`
}

type XTweetTweetContentDisclosureDataSourceModel struct {
	Advertising customfield.NestedObject[XTweetTweetContentDisclosureAdvertisingDataSourceModel] `tfsdk:"advertising" json:"advertising" api:"computed"`
	AIGenerated customfield.NestedObject[XTweetTweetContentDisclosureAIGeneratedDataSourceModel] `tfsdk:"ai_generated" json:"aiGenerated" api:"computed"`
}

type XTweetTweetContentDisclosureAdvertisingDataSourceModel struct {
	IsPaidPromotion types.Bool `tfsdk:"is_paid_promotion" json:"isPaidPromotion" api:"computed"`
}

type XTweetTweetContentDisclosureAIGeneratedDataSourceModel struct {
	DetectionSource     types.String `tfsdk:"detection_source" json:"detectionSource" api:"computed"`
	HasAIGeneratedMedia types.Bool   `tfsdk:"has_ai_generated_media" json:"hasAiGeneratedMedia" api:"computed"`
}

type XTweetTweetEditDataSourceModel struct {
	EditableUntilMsecs types.String                   `tfsdk:"editable_until_msecs" json:"editableUntilMsecs" api:"computed"`
	EditTweetIDs       customfield.List[types.String] `tfsdk:"edit_tweet_ids" json:"editTweetIds" api:"computed"`
	InitialTweetID     types.String                   `tfsdk:"initial_tweet_id" json:"initialTweetId" api:"computed"`
}

type XTweetTweetMediaDataSourceModel struct {
	MediaURL               types.String                                                                            `tfsdk:"media_url" json:"mediaUrl" api:"computed"`
	Type                   types.String                                                                            `tfsdk:"type" json:"type" api:"computed"`
	URL                    types.String                                                                            `tfsdk:"url" json:"url" api:"computed"`
	ID                     types.String                                                                            `tfsdk:"id" json:"id" api:"computed"`
	AllowDownload          types.Bool                                                                              `tfsdk:"allow_download" json:"allowDownload" api:"computed"`
	AltText                types.String                                                                            `tfsdk:"alt_text" json:"altText" api:"computed"`
	AspectRatio            customfield.List[types.Int64]                                                           `tfsdk:"aspect_ratio" json:"aspectRatio" api:"computed"`
	AvailabilityStatus     types.String                                                                            `tfsdk:"availability_status" json:"availabilityStatus" api:"computed"`
	DisplayURL             types.String                                                                            `tfsdk:"display_url" json:"displayUrl" api:"computed"`
	DurationMillis         types.Int64                                                                             `tfsdk:"duration_millis" json:"durationMillis" api:"computed"`
	ExpandedURL            types.String                                                                            `tfsdk:"expanded_url" json:"expandedUrl" api:"computed"`
	FaceRects              customfield.Map[customfield.NestedObjectList[XTweetTweetMediaFaceRectsDataSourceModel]] `tfsdk:"face_rects" json:"faceRects" api:"computed"`
	FocusRects             customfield.NestedObjectList[XTweetTweetMediaFocusRectsDataSourceModel]                 `tfsdk:"focus_rects" json:"focusRects" api:"computed"`
	Height                 types.Int64                                                                             `tfsdk:"height" json:"height" api:"computed"`
	Indices                customfield.List[types.Int64]                                                           `tfsdk:"indices" json:"indices" api:"computed"`
	MediaKey               types.String                                                                            `tfsdk:"media_key" json:"mediaKey" api:"computed"`
	Monetizable            types.Bool                                                                              `tfsdk:"monetizable" json:"monetizable" api:"computed"`
	Sizes                  customfield.NestedObjectMap[XTweetTweetMediaSizesDataSourceModel]                       `tfsdk:"sizes" json:"sizes" api:"computed"`
	VideoVariants          customfield.NestedObjectList[XTweetTweetMediaVideoVariantsDataSourceModel]              `tfsdk:"video_variants" json:"videoVariants" api:"computed"`
	Width                  types.Int64                                                                             `tfsdk:"width" json:"width" api:"computed"`
	AdultContent           types.Bool                                                                              `tfsdk:"adult_content" json:"adultContent" api:"computed"`
	AvailabilityReason     types.String                                                                            `tfsdk:"availability_reason" json:"availabilityReason" api:"computed"`
	Description            types.String                                                                            `tfsdk:"description" json:"description" api:"computed"`
	EditedWithNativeEditor types.Bool                                                                              `tfsdk:"edited_with_native_editor" json:"editedWithNativeEditor" api:"computed"`
	Embeddable             types.Bool                                                                              `tfsdk:"embeddable" json:"embeddable" api:"computed"`
	GraphicViolence        types.Bool                                                                              `tfsdk:"graphic_violence" json:"graphicViolence" api:"computed"`
	GrokImageAnnotation    customfield.NestedObject[GrokImageAnnotationModel]                                      `tfsdk:"grok_image_annotation" json:"grokImageAnnotation" api:"computed"`
	GrokPostID             types.String                                                                            `tfsdk:"grok_post_id" json:"grokPostId" api:"computed"`
	OtherSensitiveContent  types.Bool                                                                              `tfsdk:"other_sensitive_content" json:"otherSensitiveContent" api:"computed"`
	SourceStatusID         types.String                                                                            `tfsdk:"source_status_id" json:"sourceStatusId" api:"computed"`
	SourceUser             jsontypes.Normalized                                                                    `tfsdk:"source_user" json:"sourceUser" api:"computed"`
	SourceUserID           types.String                                                                            `tfsdk:"source_user_id" json:"sourceUserId" api:"computed"`
	Tags                   customfield.NestedObjectList[TagsModel]                                                 `tfsdk:"tags" json:"tags" api:"computed"`
	Title                  types.String                                                                            `tfsdk:"title" json:"title" api:"computed"`
	VisitSiteURL           types.String                                                                            `tfsdk:"visit_site_url" json:"visitSiteUrl" api:"computed"`
	WatchNowURL            types.String                                                                            `tfsdk:"watch_now_url" json:"watchNowUrl" api:"computed"`
}

type XTweetTweetMediaFaceRectsDataSourceModel struct {
	H types.Int64 `tfsdk:"h" json:"h" api:"required"`
	W types.Int64 `tfsdk:"w" json:"w" api:"required"`
	X types.Int64 `tfsdk:"x" json:"x" api:"required"`
	Y types.Int64 `tfsdk:"y" json:"y" api:"required"`
}

type XTweetTweetMediaFocusRectsDataSourceModel struct {
	H types.Int64 `tfsdk:"h" json:"h" api:"computed"`
	W types.Int64 `tfsdk:"w" json:"w" api:"computed"`
	X types.Int64 `tfsdk:"x" json:"x" api:"computed"`
	Y types.Int64 `tfsdk:"y" json:"y" api:"computed"`
}

type XTweetTweetMediaSizesDataSourceModel struct {
	H      types.Int64  `tfsdk:"h" json:"h" api:"computed"`
	Resize types.String `tfsdk:"resize" json:"resize" api:"computed"`
	W      types.Int64  `tfsdk:"w" json:"w" api:"computed"`
}

type XTweetTweetMediaVideoVariantsDataSourceModel struct {
	ContentType types.String `tfsdk:"content_type" json:"contentType" api:"computed"`
	URL         types.String `tfsdk:"url" json:"url" api:"computed"`
	Bitrate     types.Int64  `tfsdk:"bitrate" json:"bitrate" api:"computed"`
}

type XTweetTweetNoteTweetDataSourceModel struct {
	Text         types.String                                                                  `tfsdk:"text" json:"text" api:"computed"`
	ID           types.String                                                                  `tfsdk:"id" json:"id" api:"computed"`
	Entities     customfield.Map[jsontypes.Normalized]                                         `tfsdk:"entities" json:"entities" api:"computed"`
	IsExpandable types.Bool                                                                    `tfsdk:"is_expandable" json:"isExpandable" api:"computed"`
	RichtextTags customfield.NestedObjectList[XTweetTweetNoteTweetRichtextTagsDataSourceModel] `tfsdk:"richtext_tags" json:"richtextTags" api:"computed"`
	InlineMedia  customfield.NestedObjectList[InlineMediaModel]                                `tfsdk:"inline_media" json:"inlineMedia" api:"computed"`
	NoteID       types.String                                                                  `tfsdk:"note_id" json:"noteId" api:"computed"`
}

type XTweetTweetNoteTweetRichtextTagsDataSourceModel struct {
	FromIndex types.Int64                    `tfsdk:"from_index" json:"fromIndex" api:"computed"`
	ToIndex   types.Int64                    `tfsdk:"to_index" json:"toIndex" api:"computed"`
	Types     customfield.List[types.String] `tfsdk:"types" json:"types" api:"computed"`
}

type XTweetTweetPlaceDataSourceModel struct {
	ID          types.String                          `tfsdk:"id" json:"id" api:"computed"`
	BoundingBox customfield.Map[jsontypes.Normalized] `tfsdk:"bounding_box" json:"boundingBox" api:"computed"`
	Country     types.String                          `tfsdk:"country" json:"country" api:"computed"`
	CountryCode types.String                          `tfsdk:"country_code" json:"countryCode" api:"computed"`
	FullName    types.String                          `tfsdk:"full_name" json:"fullName" api:"computed"`
	Name        types.String                          `tfsdk:"name" json:"name" api:"computed"`
	PlaceType   types.String                          `tfsdk:"place_type" json:"placeType" api:"computed"`
	URL         types.String                          `tfsdk:"url" json:"url" api:"computed"`
}

type XTweetTweetPreviousCountsDataSourceModel struct {
	BookmarkCount types.Int64 `tfsdk:"bookmark_count" json:"bookmarkCount" api:"computed"`
	LikeCount     types.Int64 `tfsdk:"like_count" json:"likeCount" api:"computed"`
	QuoteCount    types.Int64 `tfsdk:"quote_count" json:"quoteCount" api:"computed"`
	ReplyCount    types.Int64 `tfsdk:"reply_count" json:"replyCount" api:"computed"`
	RetweetCount  types.Int64 `tfsdk:"retweet_count" json:"retweetCount" api:"computed"`
}

type XTweetTweetQuotedTweetDataSourceModel struct {
	ID                     types.String                                                                     `tfsdk:"id" json:"id" api:"computed"`
	BookmarkCount          types.Int64                                                                      `tfsdk:"bookmark_count" json:"bookmarkCount" api:"computed"`
	LikeCount              types.Int64                                                                      `tfsdk:"like_count" json:"likeCount" api:"computed"`
	QuoteCount             types.Int64                                                                      `tfsdk:"quote_count" json:"quoteCount" api:"computed"`
	ReplyCount             types.Int64                                                                      `tfsdk:"reply_count" json:"replyCount" api:"computed"`
	RetweetCount           types.Int64                                                                      `tfsdk:"retweet_count" json:"retweetCount" api:"computed"`
	Text                   types.String                                                                     `tfsdk:"text" json:"text" api:"computed"`
	ViewCount              types.Int64                                                                      `tfsdk:"view_count" json:"viewCount" api:"computed"`
	Article                customfield.NestedObject[XTweetTweetQuotedTweetArticleDataSourceModel]           `tfsdk:"article" json:"article" api:"computed"`
	Author                 customfield.NestedObject[XTweetTweetQuotedTweetAuthorDataSourceModel]            `tfsdk:"author" json:"author" api:"computed"`
	Card                   customfield.NestedObject[XTweetTweetQuotedTweetCardDataSourceModel]              `tfsdk:"card" json:"card" api:"computed"`
	CommunityNote          customfield.NestedObject[XTweetTweetQuotedTweetCommunityNoteDataSourceModel]     `tfsdk:"community_note" json:"communityNote" api:"computed"`
	ContentDisclosure      customfield.NestedObject[XTweetTweetQuotedTweetContentDisclosureDataSourceModel] `tfsdk:"content_disclosure" json:"contentDisclosure" api:"computed"`
	ConversationID         types.String                                                                     `tfsdk:"conversation_id" json:"conversationId" api:"computed"`
	CreatedAt              types.String                                                                     `tfsdk:"created_at" json:"createdAt" api:"computed"`
	DisplayTextRange       customfield.List[types.Int64]                                                    `tfsdk:"display_text_range" json:"displayTextRange" api:"computed"`
	Edit                   customfield.NestedObject[XTweetTweetQuotedTweetEditDataSourceModel]              `tfsdk:"edit" json:"edit" api:"computed"`
	Entities               customfield.Map[jsontypes.Normalized]                                            `tfsdk:"entities" json:"entities" api:"computed"`
	InReplyToID            types.String                                                                     `tfsdk:"in_reply_to_id" json:"inReplyToId" api:"computed"`
	InReplyToUserID        types.String                                                                     `tfsdk:"in_reply_to_user_id" json:"inReplyToUserId" api:"computed"`
	InReplyToUsername      types.String                                                                     `tfsdk:"in_reply_to_username" json:"inReplyToUsername" api:"computed"`
	IsLimitedReply         types.Bool                                                                       `tfsdk:"is_limited_reply" json:"isLimitedReply" api:"computed"`
	IsNoteTweet            types.Bool                                                                       `tfsdk:"is_note_tweet" json:"isNoteTweet" api:"computed"`
	IsQuoteStatus          types.Bool                                                                       `tfsdk:"is_quote_status" json:"isQuoteStatus" api:"computed"`
	IsReply                types.Bool                                                                       `tfsdk:"is_reply" json:"isReply" api:"computed"`
	IsTranslatable         types.Bool                                                                       `tfsdk:"is_translatable" json:"isTranslatable" api:"computed"`
	Lang                   types.String                                                                     `tfsdk:"lang" json:"lang" api:"computed"`
	Media                  customfield.NestedObjectList[XTweetTweetQuotedTweetMediaDataSourceModel]         `tfsdk:"media" json:"media" api:"computed"`
	NoteTweet              customfield.NestedObject[XTweetTweetQuotedTweetNoteTweetDataSourceModel]         `tfsdk:"note_tweet" json:"noteTweet" api:"computed"`
	Place                  customfield.NestedObject[XTweetTweetQuotedTweetPlaceDataSourceModel]             `tfsdk:"place" json:"place" api:"computed"`
	PossiblySensitive      types.Bool                                                                       `tfsdk:"possibly_sensitive" json:"possiblySensitive" api:"computed"`
	PreviousCounts         customfield.NestedObject[XTweetTweetQuotedTweetPreviousCountsDataSourceModel]    `tfsdk:"previous_counts" json:"previousCounts" api:"computed"`
	QuotedTweet            customfield.NormalizedDynamicValue                                               `tfsdk:"quoted_tweet" json:"quoted_tweet" api:"computed"`
	RetweetedTweet         customfield.NormalizedDynamicValue                                               `tfsdk:"retweeted_tweet" json:"retweeted_tweet" api:"computed"`
	Source                 types.String                                                                     `tfsdk:"source" json:"source" api:"computed"`
	Type                   types.String                                                                     `tfsdk:"type" json:"type" api:"computed"`
	URL                    types.String                                                                     `tfsdk:"url" json:"url" api:"computed"`
	ViewState              types.String                                                                     `tfsdk:"view_state" json:"viewState" api:"computed"`
	AuthorUnavailable      customfield.NestedObject[TweetAuthorUnavailableModel]                            `tfsdk:"author_unavailable" json:"authorUnavailable" api:"computed"`
	CashtagAttachments     customfield.NestedObjectList[CashtagAttachmentsModel]                            `tfsdk:"cashtag_attachments" json:"cashtagAttachments" api:"computed"`
	CommunityID            types.String                                                                     `tfsdk:"community_id" json:"communityId" api:"computed"`
	CommunityName          types.String                                                                     `tfsdk:"community_name" json:"communityName" api:"computed"`
	CommunityUnavailable   customfield.NestedObject[UnavailableReasonModel]                                 `tfsdk:"community_unavailable" json:"communityUnavailable" api:"computed"`
	ConversationControl    customfield.NestedObject[ConversationControlModel]                               `tfsdk:"conversation_control" json:"conversationControl" api:"computed"`
	Coordinates            customfield.NestedObject[TweetPointModel]                                        `tfsdk:"coordinates" json:"coordinates" api:"computed"`
	ExclusiveContent       customfield.NestedObject[TweetExclusiveContentModel]                             `tfsdk:"exclusive_content" json:"exclusiveContent" api:"computed"`
	Geo                    customfield.NestedObject[TweetPointModel]                                        `tfsdk:"geo" json:"geo" api:"computed"`
	GrokShareAttachment    customfield.Map[jsontypes.Normalized]                                            `tfsdk:"grok_share_attachment" json:"grokShareAttachment" api:"computed"`
	GrokTranslatedPost     customfield.Map[jsontypes.Normalized]                                            `tfsdk:"grok_translated_post" json:"grokTranslatedPost" api:"computed"`
	HasCommunityNotes      types.Bool                                                                       `tfsdk:"has_community_notes" json:"hasCommunityNotes" api:"computed"`
	Interstitial           customfield.NestedObject[TweetInterstitialModel]                                 `tfsdk:"interstitial" json:"interstitial" api:"computed"`
	IsPinned               types.Bool                                                                       `tfsdk:"is_pinned" json:"isPinned" api:"computed"`
	IsRetweet              types.Bool                                                                       `tfsdk:"is_retweet" json:"isRetweet" api:"computed"`
	JetfuelAttachment      customfield.Map[jsontypes.Normalized]                                            `tfsdk:"jetfuel_attachment" json:"jetfuelAttachment" api:"computed"`
	LimitedActions         customfield.NestedObjectList[LimitedActionsModel]                                `tfsdk:"limited_actions" json:"limitedActions" api:"computed"`
	LiveEventContext       customfield.NestedObject[LiveEventContextModel]                                  `tfsdk:"live_event_context" json:"liveEventContext" api:"computed"`
	ParentTweet            customfield.NormalizedDynamicValue                                               `tfsdk:"parent_tweet" json:"parentTweet" api:"computed"`
	PostCTA                customfield.Map[jsontypes.Normalized]                                            `tfsdk:"post_cta" json:"postCta" api:"computed"`
	QuotedTweetID          types.String                                                                     `tfsdk:"quoted_tweet_id" json:"quotedTweetId" api:"computed"`
	QuotedTweetPermalink   customfield.NestedObject[QuotedTweetPermalinkModel]                              `tfsdk:"quoted_tweet_permalink" json:"quotedTweetPermalink" api:"computed"`
	QuotedTweetUnavailable customfield.NestedObject[UnavailableReasonModel]                                 `tfsdk:"quoted_tweet_unavailable" json:"quotedTweetUnavailable" api:"computed"`
	ReactionContext        customfield.NormalizedDynamicValue                                               `tfsdk:"reaction_context" json:"reactionContext" api:"computed"`
	RetweetedAt            types.String                                                                     `tfsdk:"retweeted_at" json:"retweetedAt" api:"computed"`
	Scopes                 customfield.Map[jsontypes.Normalized]                                            `tfsdk:"scopes" json:"scopes" api:"computed"`
	SoftIntervention       customfield.NestedObject[SoftInterventionModel]                                  `tfsdk:"soft_intervention" json:"softIntervention" api:"computed"`
	SportsContext          customfield.NestedObject[SportsContextModel]                                     `tfsdk:"sports_context" json:"sportsContext" api:"computed"`
	SubscriberBadge        customfield.NestedObject[TweetSubscriberBadgeModel]                              `tfsdk:"subscriber_badge" json:"subscriberBadge" api:"computed"`
	TextHighlights         customfield.NestedObjectList[TextHighlightsModel]                                `tfsdk:"text_highlights" json:"textHighlights" api:"computed"`
	Tombstone              customfield.NestedObject[TweetTombstoneModel]                                    `tfsdk:"tombstone" json:"tombstone" api:"computed"`
	UnavailableAuthorID    types.String                                                                     `tfsdk:"unavailable_author_id" json:"unavailableAuthorId" api:"computed"`
	UnknownCounts          customfield.List[types.String]                                                   `tfsdk:"unknown_counts" json:"unknownCounts" api:"computed"`
	UnknownFields          customfield.List[types.String]                                                   `tfsdk:"unknown_fields" json:"unknownFields" api:"computed"`
	UnmentionedUserIDs     customfield.List[types.String]                                                   `tfsdk:"unmentioned_user_ids" json:"unmentionedUserIds" api:"computed"`
}

type XTweetTweetQuotedTweetArticleDataSourceModel struct {
	ID             types.String                          `tfsdk:"id" json:"id" api:"computed"`
	CoverMediaURL  types.String                          `tfsdk:"cover_media_url" json:"coverMediaUrl" api:"computed"`
	PreviewText    types.String                          `tfsdk:"preview_text" json:"previewText" api:"computed"`
	Title          types.String                          `tfsdk:"title" json:"title" api:"computed"`
	CoverMedia     customfield.Map[jsontypes.Normalized] `tfsdk:"cover_media" json:"coverMedia" api:"computed"`
	LifecycleState customfield.Map[jsontypes.Normalized] `tfsdk:"lifecycle_state" json:"lifecycleState" api:"computed"`
	Metadata       customfield.Map[jsontypes.Normalized] `tfsdk:"metadata" json:"metadata" api:"computed"`
}

type XTweetTweetQuotedTweetAuthorDataSourceModel struct {
	ID                              types.String                                                                                    `tfsdk:"id" json:"id" api:"computed"`
	Name                            types.String                                                                                    `tfsdk:"name" json:"name" api:"computed"`
	Username                        types.String                                                                                    `tfsdk:"username" json:"username" api:"computed"`
	AffiliatesHighlightedLabel      customfield.NestedObject[XTweetTweetQuotedTweetAuthorAffiliatesHighlightedLabelDataSourceModel] `tfsdk:"affiliates_highlighted_label" json:"affiliatesHighlightedLabel" api:"computed"`
	AutomatedBy                     types.String                                                                                    `tfsdk:"automated_by" json:"automatedBy" api:"computed"`
	BusinessAccountAffiliatesCount  types.Int64                                                                                     `tfsdk:"business_account_affiliates_count" json:"businessAccountAffiliatesCount" api:"computed"`
	CommunityRole                   types.String                                                                                    `tfsdk:"community_role" json:"communityRole" api:"computed"`
	CoverPicture                    types.String                                                                                    `tfsdk:"cover_picture" json:"coverPicture" api:"computed"`
	CreatedAt                       types.String                                                                                    `tfsdk:"created_at" json:"createdAt" api:"computed"`
	CreatorSubscriptionsCount       types.Int64                                                                                     `tfsdk:"creator_subscriptions_count" json:"creatorSubscriptionsCount" api:"computed"`
	Description                     types.String                                                                                    `tfsdk:"description" json:"description" api:"computed"`
	FavouritesCount                 types.Int64                                                                                     `tfsdk:"favourites_count" json:"favouritesCount" api:"computed"`
	Followers                       types.Int64                                                                                     `tfsdk:"followers" json:"followers" api:"computed"`
	Following                       types.Int64                                                                                     `tfsdk:"following" json:"following" api:"computed"`
	HasCustomTimelines              types.Bool                                                                                      `tfsdk:"has_custom_timelines" json:"hasCustomTimelines" api:"computed"`
	HasGraduatedAccess              types.Bool                                                                                      `tfsdk:"has_graduated_access" json:"hasGraduatedAccess" api:"computed"`
	HasHiddenSubscriptionsOnProfile types.Bool                                                                                      `tfsdk:"has_hidden_subscriptions_on_profile" json:"hasHiddenSubscriptionsOnProfile" api:"computed"`
	HighlightsInfo                  customfield.NestedObject[XTweetTweetQuotedTweetAuthorHighlightsInfoDataSourceModel]             `tfsdk:"highlights_info" json:"highlightsInfo" api:"computed"`
	IdentityVerification            customfield.NestedObject[XTweetTweetQuotedTweetAuthorIdentityVerificationDataSourceModel]       `tfsdk:"identity_verification" json:"identityVerification" api:"computed"`
	IsAutomated                     types.Bool                                                                                      `tfsdk:"is_automated" json:"isAutomated" api:"computed"`
	IsBlueVerified                  types.Bool                                                                                      `tfsdk:"is_blue_verified" json:"isBlueVerified" api:"computed"`
	IsProfileTranslatable           types.Bool                                                                                      `tfsdk:"is_profile_translatable" json:"isProfileTranslatable" api:"computed"`
	IsTranslator                    types.Bool                                                                                      `tfsdk:"is_translator" json:"isTranslator" api:"computed"`
	IsVerified                      types.Bool                                                                                      `tfsdk:"is_verified" json:"isVerified" api:"computed"`
	Location                        types.String                                                                                    `tfsdk:"location" json:"location" api:"computed"`
	MediaCount                      types.Int64                                                                                     `tfsdk:"media_count" json:"mediaCount" api:"computed"`
	ParodyCommentaryFanLabel        types.String                                                                                    `tfsdk:"parody_commentary_fan_label" json:"parodyCommentaryFanLabel" api:"computed"`
	PinnedTweetIDs                  customfield.List[types.String]                                                                  `tfsdk:"pinned_tweet_ids" json:"pinnedTweetIds" api:"computed"`
	PossiblySensitive               types.Bool                                                                                      `tfsdk:"possibly_sensitive" json:"possiblySensitive" api:"computed"`
	ProfileBio                      customfield.Map[jsontypes.Normalized]                                                           `tfsdk:"profile_bio" json:"profile_bio" api:"computed"`
	ProfileBannerURL                types.String                                                                                    `tfsdk:"profile_banner_url" json:"profileBannerUrl" api:"computed"`
	ProfileDescriptionLanguage      types.String                                                                                    `tfsdk:"profile_description_language" json:"profileDescriptionLanguage" api:"computed"`
	ProfileImageShape               types.String                                                                                    `tfsdk:"profile_image_shape" json:"profileImageShape" api:"computed"`
	ProfileInterstitialType         types.String                                                                                    `tfsdk:"profile_interstitial_type" json:"profileInterstitialType" api:"computed"`
	ProfilePicture                  types.String                                                                                    `tfsdk:"profile_picture" json:"profilePicture" api:"computed"`
	ProfileSortEnabled              types.Bool                                                                                      `tfsdk:"profile_sort_enabled" json:"profileSortEnabled" api:"computed"`
	ProfileTranslatorType           types.String                                                                                    `tfsdk:"profile_translator_type" json:"profileTranslatorType" api:"computed"`
	Protected                       types.Bool                                                                                      `tfsdk:"protected" json:"protected" api:"computed"`
	StatusesCount                   types.Int64                                                                                     `tfsdk:"statuses_count" json:"statusesCount" api:"computed"`
	SuperFollowEligible             types.Bool                                                                                      `tfsdk:"super_follow_eligible" json:"superFollowEligible" api:"computed"`
	Unavailable                     types.Bool                                                                                      `tfsdk:"unavailable" json:"unavailable" api:"computed"`
	UnavailableReason               types.String                                                                                    `tfsdk:"unavailable_reason" json:"unavailableReason" api:"computed"`
	URL                             types.String                                                                                    `tfsdk:"url" json:"url" api:"computed"`
	Verified                        types.Bool                                                                                      `tfsdk:"verified" json:"verified" api:"computed"`
	VerifiedType                    types.String                                                                                    `tfsdk:"verified_type" json:"verifiedType" api:"computed"`
	WithheldInCountries             customfield.List[types.String]                                                                  `tfsdk:"withheld_in_countries" json:"withheldInCountries" api:"computed"`
	AccountBasedIn                  customfield.NestedObject[AccountBasedInModel]                                                   `tfsdk:"account_based_in" json:"accountBasedIn" api:"computed"`
	AccountBasedInAccurate          types.Bool                                                                                      `tfsdk:"account_based_in_accurate" json:"accountBasedInAccurate" api:"computed"`
	AccountBasedInUnavailable       types.Bool                                                                                      `tfsdk:"account_based_in_unavailable" json:"accountBasedInUnavailable" api:"computed"`
	AdvertiserAccountServiceLevels  customfield.List[types.String]                                                                  `tfsdk:"advertiser_account_service_levels" json:"advertiserAccountServiceLevels" api:"computed"`
	AdvertiserAccountType           types.String                                                                                    `tfsdk:"advertiser_account_type" json:"advertiserAccountType" api:"computed"`
	AffiliateUsername               types.String                                                                                    `tfsdk:"affiliate_username" json:"affiliateUsername" api:"computed"`
	Birthdate                       customfield.NestedObject[BirthdateModel]                                                        `tfsdk:"birthdate" json:"birthdate" api:"computed"`
	BusinessProfileState            types.String                                                                                    `tfsdk:"business_profile_state" json:"businessProfileState" api:"computed"`
	ConnectedVia                    types.String                                                                                    `tfsdk:"connected_via" json:"connectedVia" api:"computed"`
	ConnectedViaAccurate            types.Bool                                                                                      `tfsdk:"connected_via_accurate" json:"connectedViaAccurate" api:"computed"`
	ContactInfo                     customfield.NestedObject[ProfileContactInfoModel]                                               `tfsdk:"contact_info" json:"contactInfo" api:"computed"`
	DefaultProfile                  types.Bool                                                                                      `tfsdk:"default_profile" json:"defaultProfile" api:"computed"`
	DefaultProfileImage             types.Bool                                                                                      `tfsdk:"default_profile_image" json:"defaultProfileImage" api:"computed"`
	Email                           types.String                                                                                    `tfsdk:"email" json:"email" api:"computed"`
	FastFollowersCount              types.Int64                                                                                     `tfsdk:"fast_followers_count" json:"fastFollowersCount" api:"computed"`
	GeoEnabled                      types.Bool                                                                                      `tfsdk:"geo_enabled" json:"geoEnabled" api:"computed"`
	GrokTranslatedBio               customfield.Map[jsontypes.Normalized]                                                           `tfsdk:"grok_translated_bio" json:"grokTranslatedBio" api:"computed"`
	HasExtendedProfile              types.Bool                                                                                      `tfsdk:"has_extended_profile" json:"hasExtendedProfile" api:"computed"`
	IsTranslationEnabled            types.Bool                                                                                      `tfsdk:"is_translation_enabled" json:"isTranslationEnabled" api:"computed"`
	ListedCount                     types.Int64                                                                                     `tfsdk:"listed_count" json:"listedCount" api:"computed"`
	NormalFollowersCount            types.Int64                                                                                     `tfsdk:"normal_followers_count" json:"normalFollowersCount" api:"computed"`
	Professional                    customfield.Map[jsontypes.Normalized]                                                           `tfsdk:"professional" json:"professional" api:"computed"`
	ProfilePictureOriginal          types.String                                                                                    `tfsdk:"profile_picture_original" json:"profilePictureOriginal" api:"computed"`
	RedirectsToUsername             types.String                                                                                    `tfsdk:"redirects_to_username" json:"redirectsToUsername" api:"computed"`
	RetweetedAt                     types.String                                                                                    `tfsdk:"retweeted_at" json:"retweetedAt" api:"computed"`
	SubscribersCount                types.Int64                                                                                     `tfsdk:"subscribers_count" json:"subscribersCount" api:"computed"`
	SuperFollowsUserProfileActive   types.Bool                                                                                      `tfsdk:"super_follows_user_profile_active" json:"superFollowsUserProfileActive" api:"computed"`
	TipJar                          customfield.NestedObject[UserTipJarModel]                                                       `tfsdk:"tip_jar" json:"tipJar" api:"computed"`
	UsernameChanges                 customfield.NestedObject[UsernameChangesModel]                                                  `tfsdk:"username_changes" json:"usernameChanges" api:"computed"`
	VerificationReason              customfield.NestedObject[VerificationReasonModel]                                               `tfsdk:"verification_reason" json:"verificationReason" api:"computed"`
	WithheldScope                   types.String                                                                                    `tfsdk:"withheld_scope" json:"withheldScope" api:"computed"`
	WorkExperience                  customfield.NestedObjectList[UserWorkExperienceEntryModel]                                      `tfsdk:"work_experience" json:"workExperience" api:"computed"`
}

type XTweetTweetQuotedTweetAuthorAffiliatesHighlightedLabelDataSourceModel struct {
	BadgeURL             types.String                                          `tfsdk:"badge_url" json:"badgeUrl" api:"computed"`
	Description          types.String                                          `tfsdk:"description" json:"description" api:"computed"`
	URL                  types.String                                          `tfsdk:"url" json:"url" api:"computed"`
	URLType              types.String                                          `tfsdk:"url_type" json:"urlType" api:"computed"`
	UserLabelDisplayType types.String                                          `tfsdk:"user_label_display_type" json:"userLabelDisplayType" api:"computed"`
	UserLabelType        types.String                                          `tfsdk:"user_label_type" json:"userLabelType" api:"computed"`
	AuxiliaryLabels      customfield.NestedObjectList[UserAuxiliaryLabelModel] `tfsdk:"auxiliary_labels" json:"auxiliaryLabels" api:"computed"`
	LongDescription      customfield.Map[jsontypes.Normalized]                 `tfsdk:"long_description" json:"longDescription" api:"computed"`
}

type XTweetTweetQuotedTweetAuthorHighlightsInfoDataSourceModel struct {
	CanHighlightTweets types.Bool   `tfsdk:"can_highlight_tweets" json:"canHighlightTweets" api:"computed"`
	HighlightedTweets  types.String `tfsdk:"highlighted_tweets" json:"highlightedTweets" api:"computed"`
}

type XTweetTweetQuotedTweetAuthorIdentityVerificationDataSourceModel struct {
	Description          types.String `tfsdk:"description" json:"description" api:"computed"`
	IsIdentityVerified   types.Bool   `tfsdk:"is_identity_verified" json:"isIdentityVerified" api:"computed"`
	VerifiedSinceMsec    types.String `tfsdk:"verified_since_msec" json:"verifiedSinceMsec" api:"computed"`
	OverrideVerifiedYear types.Int64  `tfsdk:"override_verified_year" json:"overrideVerifiedYear" api:"computed"`
}

type XTweetTweetQuotedTweetCardDataSourceModel struct {
	ID                  types.String                                           `tfsdk:"id" json:"id" api:"computed"`
	BindingValues       customfield.Map[jsontypes.Normalized]                  `tfsdk:"binding_values" json:"bindingValues" api:"computed"`
	Name                types.String                                           `tfsdk:"name" json:"name" api:"computed"`
	URL                 types.String                                           `tfsdk:"url" json:"url" api:"computed"`
	Platform            customfield.Map[jsontypes.Normalized]                  `tfsdk:"platform" json:"platform" api:"computed"`
	UserReferenceErrors customfield.NestedObjectList[UserReferenceErrorsModel] `tfsdk:"user_reference_errors" json:"userReferenceErrors" api:"computed"`
	UserReferences      customfield.NormalizedDynamicValue                     `tfsdk:"user_references" json:"userReferences" api:"computed"`
}

type XTweetTweetQuotedTweetCommunityNoteDataSourceModel struct {
	ID             types.String                          `tfsdk:"id" json:"id" api:"computed"`
	DestinationURL types.String                          `tfsdk:"destination_url" json:"destinationUrl" api:"computed"`
	Footer         types.String                          `tfsdk:"footer" json:"footer" api:"computed"`
	ShortTitle     types.String                          `tfsdk:"short_title" json:"shortTitle" api:"computed"`
	Subtitle       types.String                          `tfsdk:"subtitle" json:"subtitle" api:"computed"`
	Title          types.String                          `tfsdk:"title" json:"title" api:"computed"`
	VisualStyle    types.String                          `tfsdk:"visual_style" json:"visualStyle" api:"computed"`
	FooterIconType types.String                          `tfsdk:"footer_icon_type" json:"footerIconType" api:"computed"`
	IconType       types.String                          `tfsdk:"icon_type" json:"iconType" api:"computed"`
	Metadata       customfield.Map[jsontypes.Normalized] `tfsdk:"metadata" json:"metadata" api:"computed"`
}

type XTweetTweetQuotedTweetContentDisclosureDataSourceModel struct {
	Advertising customfield.NestedObject[XTweetTweetQuotedTweetContentDisclosureAdvertisingDataSourceModel] `tfsdk:"advertising" json:"advertising" api:"computed"`
	AIGenerated customfield.NestedObject[XTweetTweetQuotedTweetContentDisclosureAIGeneratedDataSourceModel] `tfsdk:"ai_generated" json:"aiGenerated" api:"computed"`
}

type XTweetTweetQuotedTweetContentDisclosureAdvertisingDataSourceModel struct {
	IsPaidPromotion types.Bool `tfsdk:"is_paid_promotion" json:"isPaidPromotion" api:"computed"`
}

type XTweetTweetQuotedTweetContentDisclosureAIGeneratedDataSourceModel struct {
	DetectionSource     types.String `tfsdk:"detection_source" json:"detectionSource" api:"computed"`
	HasAIGeneratedMedia types.Bool   `tfsdk:"has_ai_generated_media" json:"hasAiGeneratedMedia" api:"computed"`
}

type XTweetTweetQuotedTweetEditDataSourceModel struct {
	EditableUntilMsecs types.String                   `tfsdk:"editable_until_msecs" json:"editableUntilMsecs" api:"computed"`
	EditTweetIDs       customfield.List[types.String] `tfsdk:"edit_tweet_ids" json:"editTweetIds" api:"computed"`
	InitialTweetID     types.String                   `tfsdk:"initial_tweet_id" json:"initialTweetId" api:"computed"`
}

type XTweetTweetQuotedTweetMediaDataSourceModel struct {
	MediaURL               types.String                                                                                       `tfsdk:"media_url" json:"mediaUrl" api:"computed"`
	Type                   types.String                                                                                       `tfsdk:"type" json:"type" api:"computed"`
	URL                    types.String                                                                                       `tfsdk:"url" json:"url" api:"computed"`
	ID                     types.String                                                                                       `tfsdk:"id" json:"id" api:"computed"`
	AllowDownload          types.Bool                                                                                         `tfsdk:"allow_download" json:"allowDownload" api:"computed"`
	AltText                types.String                                                                                       `tfsdk:"alt_text" json:"altText" api:"computed"`
	AspectRatio            customfield.List[types.Int64]                                                                      `tfsdk:"aspect_ratio" json:"aspectRatio" api:"computed"`
	AvailabilityStatus     types.String                                                                                       `tfsdk:"availability_status" json:"availabilityStatus" api:"computed"`
	DisplayURL             types.String                                                                                       `tfsdk:"display_url" json:"displayUrl" api:"computed"`
	DurationMillis         types.Int64                                                                                        `tfsdk:"duration_millis" json:"durationMillis" api:"computed"`
	ExpandedURL            types.String                                                                                       `tfsdk:"expanded_url" json:"expandedUrl" api:"computed"`
	FaceRects              customfield.Map[customfield.NestedObjectList[XTweetTweetQuotedTweetMediaFaceRectsDataSourceModel]] `tfsdk:"face_rects" json:"faceRects" api:"computed"`
	FocusRects             customfield.NestedObjectList[XTweetTweetQuotedTweetMediaFocusRectsDataSourceModel]                 `tfsdk:"focus_rects" json:"focusRects" api:"computed"`
	Height                 types.Int64                                                                                        `tfsdk:"height" json:"height" api:"computed"`
	Indices                customfield.List[types.Int64]                                                                      `tfsdk:"indices" json:"indices" api:"computed"`
	MediaKey               types.String                                                                                       `tfsdk:"media_key" json:"mediaKey" api:"computed"`
	Monetizable            types.Bool                                                                                         `tfsdk:"monetizable" json:"monetizable" api:"computed"`
	Sizes                  customfield.NestedObjectMap[XTweetTweetQuotedTweetMediaSizesDataSourceModel]                       `tfsdk:"sizes" json:"sizes" api:"computed"`
	VideoVariants          customfield.NestedObjectList[XTweetTweetQuotedTweetMediaVideoVariantsDataSourceModel]              `tfsdk:"video_variants" json:"videoVariants" api:"computed"`
	Width                  types.Int64                                                                                        `tfsdk:"width" json:"width" api:"computed"`
	AdultContent           types.Bool                                                                                         `tfsdk:"adult_content" json:"adultContent" api:"computed"`
	AvailabilityReason     types.String                                                                                       `tfsdk:"availability_reason" json:"availabilityReason" api:"computed"`
	Description            types.String                                                                                       `tfsdk:"description" json:"description" api:"computed"`
	EditedWithNativeEditor types.Bool                                                                                         `tfsdk:"edited_with_native_editor" json:"editedWithNativeEditor" api:"computed"`
	Embeddable             types.Bool                                                                                         `tfsdk:"embeddable" json:"embeddable" api:"computed"`
	GraphicViolence        types.Bool                                                                                         `tfsdk:"graphic_violence" json:"graphicViolence" api:"computed"`
	GrokImageAnnotation    customfield.NestedObject[GrokImageAnnotationModel]                                                 `tfsdk:"grok_image_annotation" json:"grokImageAnnotation" api:"computed"`
	GrokPostID             types.String                                                                                       `tfsdk:"grok_post_id" json:"grokPostId" api:"computed"`
	OtherSensitiveContent  types.Bool                                                                                         `tfsdk:"other_sensitive_content" json:"otherSensitiveContent" api:"computed"`
	SourceStatusID         types.String                                                                                       `tfsdk:"source_status_id" json:"sourceStatusId" api:"computed"`
	SourceUser             jsontypes.Normalized                                                                               `tfsdk:"source_user" json:"sourceUser" api:"computed"`
	SourceUserID           types.String                                                                                       `tfsdk:"source_user_id" json:"sourceUserId" api:"computed"`
	Tags                   customfield.NestedObjectList[TagsModel]                                                            `tfsdk:"tags" json:"tags" api:"computed"`
	Title                  types.String                                                                                       `tfsdk:"title" json:"title" api:"computed"`
	VisitSiteURL           types.String                                                                                       `tfsdk:"visit_site_url" json:"visitSiteUrl" api:"computed"`
	WatchNowURL            types.String                                                                                       `tfsdk:"watch_now_url" json:"watchNowUrl" api:"computed"`
}

type XTweetTweetQuotedTweetMediaFaceRectsDataSourceModel struct {
	H types.Int64 `tfsdk:"h" json:"h" api:"required"`
	W types.Int64 `tfsdk:"w" json:"w" api:"required"`
	X types.Int64 `tfsdk:"x" json:"x" api:"required"`
	Y types.Int64 `tfsdk:"y" json:"y" api:"required"`
}

type XTweetTweetQuotedTweetMediaFocusRectsDataSourceModel struct {
	H types.Int64 `tfsdk:"h" json:"h" api:"computed"`
	W types.Int64 `tfsdk:"w" json:"w" api:"computed"`
	X types.Int64 `tfsdk:"x" json:"x" api:"computed"`
	Y types.Int64 `tfsdk:"y" json:"y" api:"computed"`
}

type XTweetTweetQuotedTweetMediaSizesDataSourceModel struct {
	H      types.Int64  `tfsdk:"h" json:"h" api:"computed"`
	Resize types.String `tfsdk:"resize" json:"resize" api:"computed"`
	W      types.Int64  `tfsdk:"w" json:"w" api:"computed"`
}

type XTweetTweetQuotedTweetMediaVideoVariantsDataSourceModel struct {
	ContentType types.String `tfsdk:"content_type" json:"contentType" api:"computed"`
	URL         types.String `tfsdk:"url" json:"url" api:"computed"`
	Bitrate     types.Int64  `tfsdk:"bitrate" json:"bitrate" api:"computed"`
}

type XTweetTweetQuotedTweetNoteTweetDataSourceModel struct {
	Text         types.String                                                                             `tfsdk:"text" json:"text" api:"computed"`
	ID           types.String                                                                             `tfsdk:"id" json:"id" api:"computed"`
	Entities     customfield.Map[jsontypes.Normalized]                                                    `tfsdk:"entities" json:"entities" api:"computed"`
	IsExpandable types.Bool                                                                               `tfsdk:"is_expandable" json:"isExpandable" api:"computed"`
	RichtextTags customfield.NestedObjectList[XTweetTweetQuotedTweetNoteTweetRichtextTagsDataSourceModel] `tfsdk:"richtext_tags" json:"richtextTags" api:"computed"`
	InlineMedia  customfield.NestedObjectList[InlineMediaModel]                                           `tfsdk:"inline_media" json:"inlineMedia" api:"computed"`
	NoteID       types.String                                                                             `tfsdk:"note_id" json:"noteId" api:"computed"`
}

type XTweetTweetQuotedTweetNoteTweetRichtextTagsDataSourceModel struct {
	FromIndex types.Int64                    `tfsdk:"from_index" json:"fromIndex" api:"computed"`
	ToIndex   types.Int64                    `tfsdk:"to_index" json:"toIndex" api:"computed"`
	Types     customfield.List[types.String] `tfsdk:"types" json:"types" api:"computed"`
}

type XTweetTweetQuotedTweetPlaceDataSourceModel struct {
	ID          types.String                          `tfsdk:"id" json:"id" api:"computed"`
	BoundingBox customfield.Map[jsontypes.Normalized] `tfsdk:"bounding_box" json:"boundingBox" api:"computed"`
	Country     types.String                          `tfsdk:"country" json:"country" api:"computed"`
	CountryCode types.String                          `tfsdk:"country_code" json:"countryCode" api:"computed"`
	FullName    types.String                          `tfsdk:"full_name" json:"fullName" api:"computed"`
	Name        types.String                          `tfsdk:"name" json:"name" api:"computed"`
	PlaceType   types.String                          `tfsdk:"place_type" json:"placeType" api:"computed"`
	URL         types.String                          `tfsdk:"url" json:"url" api:"computed"`
}

type XTweetTweetQuotedTweetPreviousCountsDataSourceModel struct {
	BookmarkCount types.Int64 `tfsdk:"bookmark_count" json:"bookmarkCount" api:"computed"`
	LikeCount     types.Int64 `tfsdk:"like_count" json:"likeCount" api:"computed"`
	QuoteCount    types.Int64 `tfsdk:"quote_count" json:"quoteCount" api:"computed"`
	ReplyCount    types.Int64 `tfsdk:"reply_count" json:"replyCount" api:"computed"`
	RetweetCount  types.Int64 `tfsdk:"retweet_count" json:"retweetCount" api:"computed"`
}

type XTweetTweetRetweetedTweetDataSourceModel struct {
	ID                     types.String                                                                        `tfsdk:"id" json:"id" api:"computed"`
	BookmarkCount          types.Int64                                                                         `tfsdk:"bookmark_count" json:"bookmarkCount" api:"computed"`
	LikeCount              types.Int64                                                                         `tfsdk:"like_count" json:"likeCount" api:"computed"`
	QuoteCount             types.Int64                                                                         `tfsdk:"quote_count" json:"quoteCount" api:"computed"`
	ReplyCount             types.Int64                                                                         `tfsdk:"reply_count" json:"replyCount" api:"computed"`
	RetweetCount           types.Int64                                                                         `tfsdk:"retweet_count" json:"retweetCount" api:"computed"`
	Text                   types.String                                                                        `tfsdk:"text" json:"text" api:"computed"`
	ViewCount              types.Int64                                                                         `tfsdk:"view_count" json:"viewCount" api:"computed"`
	Article                customfield.NestedObject[XTweetTweetRetweetedTweetArticleDataSourceModel]           `tfsdk:"article" json:"article" api:"computed"`
	Author                 customfield.NestedObject[XTweetTweetRetweetedTweetAuthorDataSourceModel]            `tfsdk:"author" json:"author" api:"computed"`
	Card                   customfield.NestedObject[XTweetTweetRetweetedTweetCardDataSourceModel]              `tfsdk:"card" json:"card" api:"computed"`
	CommunityNote          customfield.NestedObject[XTweetTweetRetweetedTweetCommunityNoteDataSourceModel]     `tfsdk:"community_note" json:"communityNote" api:"computed"`
	ContentDisclosure      customfield.NestedObject[XTweetTweetRetweetedTweetContentDisclosureDataSourceModel] `tfsdk:"content_disclosure" json:"contentDisclosure" api:"computed"`
	ConversationID         types.String                                                                        `tfsdk:"conversation_id" json:"conversationId" api:"computed"`
	CreatedAt              types.String                                                                        `tfsdk:"created_at" json:"createdAt" api:"computed"`
	DisplayTextRange       customfield.List[types.Int64]                                                       `tfsdk:"display_text_range" json:"displayTextRange" api:"computed"`
	Edit                   customfield.NestedObject[XTweetTweetRetweetedTweetEditDataSourceModel]              `tfsdk:"edit" json:"edit" api:"computed"`
	Entities               customfield.Map[jsontypes.Normalized]                                               `tfsdk:"entities" json:"entities" api:"computed"`
	InReplyToID            types.String                                                                        `tfsdk:"in_reply_to_id" json:"inReplyToId" api:"computed"`
	InReplyToUserID        types.String                                                                        `tfsdk:"in_reply_to_user_id" json:"inReplyToUserId" api:"computed"`
	InReplyToUsername      types.String                                                                        `tfsdk:"in_reply_to_username" json:"inReplyToUsername" api:"computed"`
	IsLimitedReply         types.Bool                                                                          `tfsdk:"is_limited_reply" json:"isLimitedReply" api:"computed"`
	IsNoteTweet            types.Bool                                                                          `tfsdk:"is_note_tweet" json:"isNoteTweet" api:"computed"`
	IsQuoteStatus          types.Bool                                                                          `tfsdk:"is_quote_status" json:"isQuoteStatus" api:"computed"`
	IsReply                types.Bool                                                                          `tfsdk:"is_reply" json:"isReply" api:"computed"`
	IsTranslatable         types.Bool                                                                          `tfsdk:"is_translatable" json:"isTranslatable" api:"computed"`
	Lang                   types.String                                                                        `tfsdk:"lang" json:"lang" api:"computed"`
	Media                  customfield.NestedObjectList[XTweetTweetRetweetedTweetMediaDataSourceModel]         `tfsdk:"media" json:"media" api:"computed"`
	NoteTweet              customfield.NestedObject[XTweetTweetRetweetedTweetNoteTweetDataSourceModel]         `tfsdk:"note_tweet" json:"noteTweet" api:"computed"`
	Place                  customfield.NestedObject[XTweetTweetRetweetedTweetPlaceDataSourceModel]             `tfsdk:"place" json:"place" api:"computed"`
	PossiblySensitive      types.Bool                                                                          `tfsdk:"possibly_sensitive" json:"possiblySensitive" api:"computed"`
	PreviousCounts         customfield.NestedObject[XTweetTweetRetweetedTweetPreviousCountsDataSourceModel]    `tfsdk:"previous_counts" json:"previousCounts" api:"computed"`
	QuotedTweet            customfield.NormalizedDynamicValue                                                  `tfsdk:"quoted_tweet" json:"quoted_tweet" api:"computed"`
	RetweetedTweet         customfield.NormalizedDynamicValue                                                  `tfsdk:"retweeted_tweet" json:"retweeted_tweet" api:"computed"`
	Source                 types.String                                                                        `tfsdk:"source" json:"source" api:"computed"`
	Type                   types.String                                                                        `tfsdk:"type" json:"type" api:"computed"`
	URL                    types.String                                                                        `tfsdk:"url" json:"url" api:"computed"`
	ViewState              types.String                                                                        `tfsdk:"view_state" json:"viewState" api:"computed"`
	AuthorUnavailable      customfield.NestedObject[TweetAuthorUnavailableModel]                               `tfsdk:"author_unavailable" json:"authorUnavailable" api:"computed"`
	CashtagAttachments     customfield.NestedObjectList[CashtagAttachmentsModel]                               `tfsdk:"cashtag_attachments" json:"cashtagAttachments" api:"computed"`
	CommunityID            types.String                                                                        `tfsdk:"community_id" json:"communityId" api:"computed"`
	CommunityName          types.String                                                                        `tfsdk:"community_name" json:"communityName" api:"computed"`
	CommunityUnavailable   customfield.NestedObject[UnavailableReasonModel]                                    `tfsdk:"community_unavailable" json:"communityUnavailable" api:"computed"`
	ConversationControl    customfield.NestedObject[ConversationControlModel]                                  `tfsdk:"conversation_control" json:"conversationControl" api:"computed"`
	Coordinates            customfield.NestedObject[TweetPointModel]                                           `tfsdk:"coordinates" json:"coordinates" api:"computed"`
	ExclusiveContent       customfield.NestedObject[TweetExclusiveContentModel]                                `tfsdk:"exclusive_content" json:"exclusiveContent" api:"computed"`
	Geo                    customfield.NestedObject[TweetPointModel]                                           `tfsdk:"geo" json:"geo" api:"computed"`
	GrokShareAttachment    customfield.Map[jsontypes.Normalized]                                               `tfsdk:"grok_share_attachment" json:"grokShareAttachment" api:"computed"`
	GrokTranslatedPost     customfield.Map[jsontypes.Normalized]                                               `tfsdk:"grok_translated_post" json:"grokTranslatedPost" api:"computed"`
	HasCommunityNotes      types.Bool                                                                          `tfsdk:"has_community_notes" json:"hasCommunityNotes" api:"computed"`
	Interstitial           customfield.NestedObject[TweetInterstitialModel]                                    `tfsdk:"interstitial" json:"interstitial" api:"computed"`
	IsPinned               types.Bool                                                                          `tfsdk:"is_pinned" json:"isPinned" api:"computed"`
	IsRetweet              types.Bool                                                                          `tfsdk:"is_retweet" json:"isRetweet" api:"computed"`
	JetfuelAttachment      customfield.Map[jsontypes.Normalized]                                               `tfsdk:"jetfuel_attachment" json:"jetfuelAttachment" api:"computed"`
	LimitedActions         customfield.NestedObjectList[LimitedActionsModel]                                   `tfsdk:"limited_actions" json:"limitedActions" api:"computed"`
	LiveEventContext       customfield.NestedObject[LiveEventContextModel]                                     `tfsdk:"live_event_context" json:"liveEventContext" api:"computed"`
	ParentTweet            customfield.NormalizedDynamicValue                                                  `tfsdk:"parent_tweet" json:"parentTweet" api:"computed"`
	PostCTA                customfield.Map[jsontypes.Normalized]                                               `tfsdk:"post_cta" json:"postCta" api:"computed"`
	QuotedTweetID          types.String                                                                        `tfsdk:"quoted_tweet_id" json:"quotedTweetId" api:"computed"`
	QuotedTweetPermalink   customfield.NestedObject[QuotedTweetPermalinkModel]                                 `tfsdk:"quoted_tweet_permalink" json:"quotedTweetPermalink" api:"computed"`
	QuotedTweetUnavailable customfield.NestedObject[UnavailableReasonModel]                                    `tfsdk:"quoted_tweet_unavailable" json:"quotedTweetUnavailable" api:"computed"`
	ReactionContext        customfield.NormalizedDynamicValue                                                  `tfsdk:"reaction_context" json:"reactionContext" api:"computed"`
	RetweetedAt            types.String                                                                        `tfsdk:"retweeted_at" json:"retweetedAt" api:"computed"`
	Scopes                 customfield.Map[jsontypes.Normalized]                                               `tfsdk:"scopes" json:"scopes" api:"computed"`
	SoftIntervention       customfield.NestedObject[SoftInterventionModel]                                     `tfsdk:"soft_intervention" json:"softIntervention" api:"computed"`
	SportsContext          customfield.NestedObject[SportsContextModel]                                        `tfsdk:"sports_context" json:"sportsContext" api:"computed"`
	SubscriberBadge        customfield.NestedObject[TweetSubscriberBadgeModel]                                 `tfsdk:"subscriber_badge" json:"subscriberBadge" api:"computed"`
	TextHighlights         customfield.NestedObjectList[TextHighlightsModel]                                   `tfsdk:"text_highlights" json:"textHighlights" api:"computed"`
	Tombstone              customfield.NestedObject[TweetTombstoneModel]                                       `tfsdk:"tombstone" json:"tombstone" api:"computed"`
	UnavailableAuthorID    types.String                                                                        `tfsdk:"unavailable_author_id" json:"unavailableAuthorId" api:"computed"`
	UnknownCounts          customfield.List[types.String]                                                      `tfsdk:"unknown_counts" json:"unknownCounts" api:"computed"`
	UnknownFields          customfield.List[types.String]                                                      `tfsdk:"unknown_fields" json:"unknownFields" api:"computed"`
	UnmentionedUserIDs     customfield.List[types.String]                                                      `tfsdk:"unmentioned_user_ids" json:"unmentionedUserIds" api:"computed"`
}

type XTweetTweetRetweetedTweetArticleDataSourceModel struct {
	ID             types.String                          `tfsdk:"id" json:"id" api:"computed"`
	CoverMediaURL  types.String                          `tfsdk:"cover_media_url" json:"coverMediaUrl" api:"computed"`
	PreviewText    types.String                          `tfsdk:"preview_text" json:"previewText" api:"computed"`
	Title          types.String                          `tfsdk:"title" json:"title" api:"computed"`
	CoverMedia     customfield.Map[jsontypes.Normalized] `tfsdk:"cover_media" json:"coverMedia" api:"computed"`
	LifecycleState customfield.Map[jsontypes.Normalized] `tfsdk:"lifecycle_state" json:"lifecycleState" api:"computed"`
	Metadata       customfield.Map[jsontypes.Normalized] `tfsdk:"metadata" json:"metadata" api:"computed"`
}

type XTweetTweetRetweetedTweetAuthorDataSourceModel struct {
	ID                              types.String                                                                                       `tfsdk:"id" json:"id" api:"computed"`
	Name                            types.String                                                                                       `tfsdk:"name" json:"name" api:"computed"`
	Username                        types.String                                                                                       `tfsdk:"username" json:"username" api:"computed"`
	AffiliatesHighlightedLabel      customfield.NestedObject[XTweetTweetRetweetedTweetAuthorAffiliatesHighlightedLabelDataSourceModel] `tfsdk:"affiliates_highlighted_label" json:"affiliatesHighlightedLabel" api:"computed"`
	AutomatedBy                     types.String                                                                                       `tfsdk:"automated_by" json:"automatedBy" api:"computed"`
	BusinessAccountAffiliatesCount  types.Int64                                                                                        `tfsdk:"business_account_affiliates_count" json:"businessAccountAffiliatesCount" api:"computed"`
	CommunityRole                   types.String                                                                                       `tfsdk:"community_role" json:"communityRole" api:"computed"`
	CoverPicture                    types.String                                                                                       `tfsdk:"cover_picture" json:"coverPicture" api:"computed"`
	CreatedAt                       types.String                                                                                       `tfsdk:"created_at" json:"createdAt" api:"computed"`
	CreatorSubscriptionsCount       types.Int64                                                                                        `tfsdk:"creator_subscriptions_count" json:"creatorSubscriptionsCount" api:"computed"`
	Description                     types.String                                                                                       `tfsdk:"description" json:"description" api:"computed"`
	FavouritesCount                 types.Int64                                                                                        `tfsdk:"favourites_count" json:"favouritesCount" api:"computed"`
	Followers                       types.Int64                                                                                        `tfsdk:"followers" json:"followers" api:"computed"`
	Following                       types.Int64                                                                                        `tfsdk:"following" json:"following" api:"computed"`
	HasCustomTimelines              types.Bool                                                                                         `tfsdk:"has_custom_timelines" json:"hasCustomTimelines" api:"computed"`
	HasGraduatedAccess              types.Bool                                                                                         `tfsdk:"has_graduated_access" json:"hasGraduatedAccess" api:"computed"`
	HasHiddenSubscriptionsOnProfile types.Bool                                                                                         `tfsdk:"has_hidden_subscriptions_on_profile" json:"hasHiddenSubscriptionsOnProfile" api:"computed"`
	HighlightsInfo                  customfield.NestedObject[XTweetTweetRetweetedTweetAuthorHighlightsInfoDataSourceModel]             `tfsdk:"highlights_info" json:"highlightsInfo" api:"computed"`
	IdentityVerification            customfield.NestedObject[XTweetTweetRetweetedTweetAuthorIdentityVerificationDataSourceModel]       `tfsdk:"identity_verification" json:"identityVerification" api:"computed"`
	IsAutomated                     types.Bool                                                                                         `tfsdk:"is_automated" json:"isAutomated" api:"computed"`
	IsBlueVerified                  types.Bool                                                                                         `tfsdk:"is_blue_verified" json:"isBlueVerified" api:"computed"`
	IsProfileTranslatable           types.Bool                                                                                         `tfsdk:"is_profile_translatable" json:"isProfileTranslatable" api:"computed"`
	IsTranslator                    types.Bool                                                                                         `tfsdk:"is_translator" json:"isTranslator" api:"computed"`
	IsVerified                      types.Bool                                                                                         `tfsdk:"is_verified" json:"isVerified" api:"computed"`
	Location                        types.String                                                                                       `tfsdk:"location" json:"location" api:"computed"`
	MediaCount                      types.Int64                                                                                        `tfsdk:"media_count" json:"mediaCount" api:"computed"`
	ParodyCommentaryFanLabel        types.String                                                                                       `tfsdk:"parody_commentary_fan_label" json:"parodyCommentaryFanLabel" api:"computed"`
	PinnedTweetIDs                  customfield.List[types.String]                                                                     `tfsdk:"pinned_tweet_ids" json:"pinnedTweetIds" api:"computed"`
	PossiblySensitive               types.Bool                                                                                         `tfsdk:"possibly_sensitive" json:"possiblySensitive" api:"computed"`
	ProfileBio                      customfield.Map[jsontypes.Normalized]                                                              `tfsdk:"profile_bio" json:"profile_bio" api:"computed"`
	ProfileBannerURL                types.String                                                                                       `tfsdk:"profile_banner_url" json:"profileBannerUrl" api:"computed"`
	ProfileDescriptionLanguage      types.String                                                                                       `tfsdk:"profile_description_language" json:"profileDescriptionLanguage" api:"computed"`
	ProfileImageShape               types.String                                                                                       `tfsdk:"profile_image_shape" json:"profileImageShape" api:"computed"`
	ProfileInterstitialType         types.String                                                                                       `tfsdk:"profile_interstitial_type" json:"profileInterstitialType" api:"computed"`
	ProfilePicture                  types.String                                                                                       `tfsdk:"profile_picture" json:"profilePicture" api:"computed"`
	ProfileSortEnabled              types.Bool                                                                                         `tfsdk:"profile_sort_enabled" json:"profileSortEnabled" api:"computed"`
	ProfileTranslatorType           types.String                                                                                       `tfsdk:"profile_translator_type" json:"profileTranslatorType" api:"computed"`
	Protected                       types.Bool                                                                                         `tfsdk:"protected" json:"protected" api:"computed"`
	StatusesCount                   types.Int64                                                                                        `tfsdk:"statuses_count" json:"statusesCount" api:"computed"`
	SuperFollowEligible             types.Bool                                                                                         `tfsdk:"super_follow_eligible" json:"superFollowEligible" api:"computed"`
	Unavailable                     types.Bool                                                                                         `tfsdk:"unavailable" json:"unavailable" api:"computed"`
	UnavailableReason               types.String                                                                                       `tfsdk:"unavailable_reason" json:"unavailableReason" api:"computed"`
	URL                             types.String                                                                                       `tfsdk:"url" json:"url" api:"computed"`
	Verified                        types.Bool                                                                                         `tfsdk:"verified" json:"verified" api:"computed"`
	VerifiedType                    types.String                                                                                       `tfsdk:"verified_type" json:"verifiedType" api:"computed"`
	WithheldInCountries             customfield.List[types.String]                                                                     `tfsdk:"withheld_in_countries" json:"withheldInCountries" api:"computed"`
	AccountBasedIn                  customfield.NestedObject[AccountBasedInModel]                                                      `tfsdk:"account_based_in" json:"accountBasedIn" api:"computed"`
	AccountBasedInAccurate          types.Bool                                                                                         `tfsdk:"account_based_in_accurate" json:"accountBasedInAccurate" api:"computed"`
	AccountBasedInUnavailable       types.Bool                                                                                         `tfsdk:"account_based_in_unavailable" json:"accountBasedInUnavailable" api:"computed"`
	AdvertiserAccountServiceLevels  customfield.List[types.String]                                                                     `tfsdk:"advertiser_account_service_levels" json:"advertiserAccountServiceLevels" api:"computed"`
	AdvertiserAccountType           types.String                                                                                       `tfsdk:"advertiser_account_type" json:"advertiserAccountType" api:"computed"`
	AffiliateUsername               types.String                                                                                       `tfsdk:"affiliate_username" json:"affiliateUsername" api:"computed"`
	Birthdate                       customfield.NestedObject[BirthdateModel]                                                           `tfsdk:"birthdate" json:"birthdate" api:"computed"`
	BusinessProfileState            types.String                                                                                       `tfsdk:"business_profile_state" json:"businessProfileState" api:"computed"`
	ConnectedVia                    types.String                                                                                       `tfsdk:"connected_via" json:"connectedVia" api:"computed"`
	ConnectedViaAccurate            types.Bool                                                                                         `tfsdk:"connected_via_accurate" json:"connectedViaAccurate" api:"computed"`
	ContactInfo                     customfield.NestedObject[ProfileContactInfoModel]                                                  `tfsdk:"contact_info" json:"contactInfo" api:"computed"`
	DefaultProfile                  types.Bool                                                                                         `tfsdk:"default_profile" json:"defaultProfile" api:"computed"`
	DefaultProfileImage             types.Bool                                                                                         `tfsdk:"default_profile_image" json:"defaultProfileImage" api:"computed"`
	Email                           types.String                                                                                       `tfsdk:"email" json:"email" api:"computed"`
	FastFollowersCount              types.Int64                                                                                        `tfsdk:"fast_followers_count" json:"fastFollowersCount" api:"computed"`
	GeoEnabled                      types.Bool                                                                                         `tfsdk:"geo_enabled" json:"geoEnabled" api:"computed"`
	GrokTranslatedBio               customfield.Map[jsontypes.Normalized]                                                              `tfsdk:"grok_translated_bio" json:"grokTranslatedBio" api:"computed"`
	HasExtendedProfile              types.Bool                                                                                         `tfsdk:"has_extended_profile" json:"hasExtendedProfile" api:"computed"`
	IsTranslationEnabled            types.Bool                                                                                         `tfsdk:"is_translation_enabled" json:"isTranslationEnabled" api:"computed"`
	ListedCount                     types.Int64                                                                                        `tfsdk:"listed_count" json:"listedCount" api:"computed"`
	NormalFollowersCount            types.Int64                                                                                        `tfsdk:"normal_followers_count" json:"normalFollowersCount" api:"computed"`
	Professional                    customfield.Map[jsontypes.Normalized]                                                              `tfsdk:"professional" json:"professional" api:"computed"`
	ProfilePictureOriginal          types.String                                                                                       `tfsdk:"profile_picture_original" json:"profilePictureOriginal" api:"computed"`
	RedirectsToUsername             types.String                                                                                       `tfsdk:"redirects_to_username" json:"redirectsToUsername" api:"computed"`
	RetweetedAt                     types.String                                                                                       `tfsdk:"retweeted_at" json:"retweetedAt" api:"computed"`
	SubscribersCount                types.Int64                                                                                        `tfsdk:"subscribers_count" json:"subscribersCount" api:"computed"`
	SuperFollowsUserProfileActive   types.Bool                                                                                         `tfsdk:"super_follows_user_profile_active" json:"superFollowsUserProfileActive" api:"computed"`
	TipJar                          customfield.NestedObject[UserTipJarModel]                                                          `tfsdk:"tip_jar" json:"tipJar" api:"computed"`
	UsernameChanges                 customfield.NestedObject[UsernameChangesModel]                                                     `tfsdk:"username_changes" json:"usernameChanges" api:"computed"`
	VerificationReason              customfield.NestedObject[VerificationReasonModel]                                                  `tfsdk:"verification_reason" json:"verificationReason" api:"computed"`
	WithheldScope                   types.String                                                                                       `tfsdk:"withheld_scope" json:"withheldScope" api:"computed"`
	WorkExperience                  customfield.NestedObjectList[UserWorkExperienceEntryModel]                                         `tfsdk:"work_experience" json:"workExperience" api:"computed"`
}

type XTweetTweetRetweetedTweetAuthorAffiliatesHighlightedLabelDataSourceModel struct {
	BadgeURL             types.String                                          `tfsdk:"badge_url" json:"badgeUrl" api:"computed"`
	Description          types.String                                          `tfsdk:"description" json:"description" api:"computed"`
	URL                  types.String                                          `tfsdk:"url" json:"url" api:"computed"`
	URLType              types.String                                          `tfsdk:"url_type" json:"urlType" api:"computed"`
	UserLabelDisplayType types.String                                          `tfsdk:"user_label_display_type" json:"userLabelDisplayType" api:"computed"`
	UserLabelType        types.String                                          `tfsdk:"user_label_type" json:"userLabelType" api:"computed"`
	AuxiliaryLabels      customfield.NestedObjectList[UserAuxiliaryLabelModel] `tfsdk:"auxiliary_labels" json:"auxiliaryLabels" api:"computed"`
	LongDescription      customfield.Map[jsontypes.Normalized]                 `tfsdk:"long_description" json:"longDescription" api:"computed"`
}

type XTweetTweetRetweetedTweetAuthorHighlightsInfoDataSourceModel struct {
	CanHighlightTweets types.Bool   `tfsdk:"can_highlight_tweets" json:"canHighlightTweets" api:"computed"`
	HighlightedTweets  types.String `tfsdk:"highlighted_tweets" json:"highlightedTweets" api:"computed"`
}

type XTweetTweetRetweetedTweetAuthorIdentityVerificationDataSourceModel struct {
	Description          types.String `tfsdk:"description" json:"description" api:"computed"`
	IsIdentityVerified   types.Bool   `tfsdk:"is_identity_verified" json:"isIdentityVerified" api:"computed"`
	VerifiedSinceMsec    types.String `tfsdk:"verified_since_msec" json:"verifiedSinceMsec" api:"computed"`
	OverrideVerifiedYear types.Int64  `tfsdk:"override_verified_year" json:"overrideVerifiedYear" api:"computed"`
}

type XTweetTweetRetweetedTweetCardDataSourceModel struct {
	ID                  types.String                                           `tfsdk:"id" json:"id" api:"computed"`
	BindingValues       customfield.Map[jsontypes.Normalized]                  `tfsdk:"binding_values" json:"bindingValues" api:"computed"`
	Name                types.String                                           `tfsdk:"name" json:"name" api:"computed"`
	URL                 types.String                                           `tfsdk:"url" json:"url" api:"computed"`
	Platform            customfield.Map[jsontypes.Normalized]                  `tfsdk:"platform" json:"platform" api:"computed"`
	UserReferenceErrors customfield.NestedObjectList[UserReferenceErrorsModel] `tfsdk:"user_reference_errors" json:"userReferenceErrors" api:"computed"`
	UserReferences      customfield.NormalizedDynamicValue                     `tfsdk:"user_references" json:"userReferences" api:"computed"`
}

type XTweetTweetRetweetedTweetCommunityNoteDataSourceModel struct {
	ID             types.String                          `tfsdk:"id" json:"id" api:"computed"`
	DestinationURL types.String                          `tfsdk:"destination_url" json:"destinationUrl" api:"computed"`
	Footer         types.String                          `tfsdk:"footer" json:"footer" api:"computed"`
	ShortTitle     types.String                          `tfsdk:"short_title" json:"shortTitle" api:"computed"`
	Subtitle       types.String                          `tfsdk:"subtitle" json:"subtitle" api:"computed"`
	Title          types.String                          `tfsdk:"title" json:"title" api:"computed"`
	VisualStyle    types.String                          `tfsdk:"visual_style" json:"visualStyle" api:"computed"`
	FooterIconType types.String                          `tfsdk:"footer_icon_type" json:"footerIconType" api:"computed"`
	IconType       types.String                          `tfsdk:"icon_type" json:"iconType" api:"computed"`
	Metadata       customfield.Map[jsontypes.Normalized] `tfsdk:"metadata" json:"metadata" api:"computed"`
}

type XTweetTweetRetweetedTweetContentDisclosureDataSourceModel struct {
	Advertising customfield.NestedObject[XTweetTweetRetweetedTweetContentDisclosureAdvertisingDataSourceModel] `tfsdk:"advertising" json:"advertising" api:"computed"`
	AIGenerated customfield.NestedObject[XTweetTweetRetweetedTweetContentDisclosureAIGeneratedDataSourceModel] `tfsdk:"ai_generated" json:"aiGenerated" api:"computed"`
}

type XTweetTweetRetweetedTweetContentDisclosureAdvertisingDataSourceModel struct {
	IsPaidPromotion types.Bool `tfsdk:"is_paid_promotion" json:"isPaidPromotion" api:"computed"`
}

type XTweetTweetRetweetedTweetContentDisclosureAIGeneratedDataSourceModel struct {
	DetectionSource     types.String `tfsdk:"detection_source" json:"detectionSource" api:"computed"`
	HasAIGeneratedMedia types.Bool   `tfsdk:"has_ai_generated_media" json:"hasAiGeneratedMedia" api:"computed"`
}

type XTweetTweetRetweetedTweetEditDataSourceModel struct {
	EditableUntilMsecs types.String                   `tfsdk:"editable_until_msecs" json:"editableUntilMsecs" api:"computed"`
	EditTweetIDs       customfield.List[types.String] `tfsdk:"edit_tweet_ids" json:"editTweetIds" api:"computed"`
	InitialTweetID     types.String                   `tfsdk:"initial_tweet_id" json:"initialTweetId" api:"computed"`
}

type XTweetTweetRetweetedTweetMediaDataSourceModel struct {
	MediaURL               types.String                                                                                          `tfsdk:"media_url" json:"mediaUrl" api:"computed"`
	Type                   types.String                                                                                          `tfsdk:"type" json:"type" api:"computed"`
	URL                    types.String                                                                                          `tfsdk:"url" json:"url" api:"computed"`
	ID                     types.String                                                                                          `tfsdk:"id" json:"id" api:"computed"`
	AllowDownload          types.Bool                                                                                            `tfsdk:"allow_download" json:"allowDownload" api:"computed"`
	AltText                types.String                                                                                          `tfsdk:"alt_text" json:"altText" api:"computed"`
	AspectRatio            customfield.List[types.Int64]                                                                         `tfsdk:"aspect_ratio" json:"aspectRatio" api:"computed"`
	AvailabilityStatus     types.String                                                                                          `tfsdk:"availability_status" json:"availabilityStatus" api:"computed"`
	DisplayURL             types.String                                                                                          `tfsdk:"display_url" json:"displayUrl" api:"computed"`
	DurationMillis         types.Int64                                                                                           `tfsdk:"duration_millis" json:"durationMillis" api:"computed"`
	ExpandedURL            types.String                                                                                          `tfsdk:"expanded_url" json:"expandedUrl" api:"computed"`
	FaceRects              customfield.Map[customfield.NestedObjectList[XTweetTweetRetweetedTweetMediaFaceRectsDataSourceModel]] `tfsdk:"face_rects" json:"faceRects" api:"computed"`
	FocusRects             customfield.NestedObjectList[XTweetTweetRetweetedTweetMediaFocusRectsDataSourceModel]                 `tfsdk:"focus_rects" json:"focusRects" api:"computed"`
	Height                 types.Int64                                                                                           `tfsdk:"height" json:"height" api:"computed"`
	Indices                customfield.List[types.Int64]                                                                         `tfsdk:"indices" json:"indices" api:"computed"`
	MediaKey               types.String                                                                                          `tfsdk:"media_key" json:"mediaKey" api:"computed"`
	Monetizable            types.Bool                                                                                            `tfsdk:"monetizable" json:"monetizable" api:"computed"`
	Sizes                  customfield.NestedObjectMap[XTweetTweetRetweetedTweetMediaSizesDataSourceModel]                       `tfsdk:"sizes" json:"sizes" api:"computed"`
	VideoVariants          customfield.NestedObjectList[XTweetTweetRetweetedTweetMediaVideoVariantsDataSourceModel]              `tfsdk:"video_variants" json:"videoVariants" api:"computed"`
	Width                  types.Int64                                                                                           `tfsdk:"width" json:"width" api:"computed"`
	AdultContent           types.Bool                                                                                            `tfsdk:"adult_content" json:"adultContent" api:"computed"`
	AvailabilityReason     types.String                                                                                          `tfsdk:"availability_reason" json:"availabilityReason" api:"computed"`
	Description            types.String                                                                                          `tfsdk:"description" json:"description" api:"computed"`
	EditedWithNativeEditor types.Bool                                                                                            `tfsdk:"edited_with_native_editor" json:"editedWithNativeEditor" api:"computed"`
	Embeddable             types.Bool                                                                                            `tfsdk:"embeddable" json:"embeddable" api:"computed"`
	GraphicViolence        types.Bool                                                                                            `tfsdk:"graphic_violence" json:"graphicViolence" api:"computed"`
	GrokImageAnnotation    customfield.NestedObject[GrokImageAnnotationModel]                                                    `tfsdk:"grok_image_annotation" json:"grokImageAnnotation" api:"computed"`
	GrokPostID             types.String                                                                                          `tfsdk:"grok_post_id" json:"grokPostId" api:"computed"`
	OtherSensitiveContent  types.Bool                                                                                            `tfsdk:"other_sensitive_content" json:"otherSensitiveContent" api:"computed"`
	SourceStatusID         types.String                                                                                          `tfsdk:"source_status_id" json:"sourceStatusId" api:"computed"`
	SourceUser             jsontypes.Normalized                                                                                  `tfsdk:"source_user" json:"sourceUser" api:"computed"`
	SourceUserID           types.String                                                                                          `tfsdk:"source_user_id" json:"sourceUserId" api:"computed"`
	Tags                   customfield.NestedObjectList[TagsModel]                                                               `tfsdk:"tags" json:"tags" api:"computed"`
	Title                  types.String                                                                                          `tfsdk:"title" json:"title" api:"computed"`
	VisitSiteURL           types.String                                                                                          `tfsdk:"visit_site_url" json:"visitSiteUrl" api:"computed"`
	WatchNowURL            types.String                                                                                          `tfsdk:"watch_now_url" json:"watchNowUrl" api:"computed"`
}

type XTweetTweetRetweetedTweetMediaFaceRectsDataSourceModel struct {
	H types.Int64 `tfsdk:"h" json:"h" api:"required"`
	W types.Int64 `tfsdk:"w" json:"w" api:"required"`
	X types.Int64 `tfsdk:"x" json:"x" api:"required"`
	Y types.Int64 `tfsdk:"y" json:"y" api:"required"`
}

type XTweetTweetRetweetedTweetMediaFocusRectsDataSourceModel struct {
	H types.Int64 `tfsdk:"h" json:"h" api:"computed"`
	W types.Int64 `tfsdk:"w" json:"w" api:"computed"`
	X types.Int64 `tfsdk:"x" json:"x" api:"computed"`
	Y types.Int64 `tfsdk:"y" json:"y" api:"computed"`
}

type XTweetTweetRetweetedTweetMediaSizesDataSourceModel struct {
	H      types.Int64  `tfsdk:"h" json:"h" api:"computed"`
	Resize types.String `tfsdk:"resize" json:"resize" api:"computed"`
	W      types.Int64  `tfsdk:"w" json:"w" api:"computed"`
}

type XTweetTweetRetweetedTweetMediaVideoVariantsDataSourceModel struct {
	ContentType types.String `tfsdk:"content_type" json:"contentType" api:"computed"`
	URL         types.String `tfsdk:"url" json:"url" api:"computed"`
	Bitrate     types.Int64  `tfsdk:"bitrate" json:"bitrate" api:"computed"`
}

type XTweetTweetRetweetedTweetNoteTweetDataSourceModel struct {
	Text         types.String                                                                                `tfsdk:"text" json:"text" api:"computed"`
	ID           types.String                                                                                `tfsdk:"id" json:"id" api:"computed"`
	Entities     customfield.Map[jsontypes.Normalized]                                                       `tfsdk:"entities" json:"entities" api:"computed"`
	IsExpandable types.Bool                                                                                  `tfsdk:"is_expandable" json:"isExpandable" api:"computed"`
	RichtextTags customfield.NestedObjectList[XTweetTweetRetweetedTweetNoteTweetRichtextTagsDataSourceModel] `tfsdk:"richtext_tags" json:"richtextTags" api:"computed"`
	InlineMedia  customfield.NestedObjectList[InlineMediaModel]                                              `tfsdk:"inline_media" json:"inlineMedia" api:"computed"`
	NoteID       types.String                                                                                `tfsdk:"note_id" json:"noteId" api:"computed"`
}

type XTweetTweetRetweetedTweetNoteTweetRichtextTagsDataSourceModel struct {
	FromIndex types.Int64                    `tfsdk:"from_index" json:"fromIndex" api:"computed"`
	ToIndex   types.Int64                    `tfsdk:"to_index" json:"toIndex" api:"computed"`
	Types     customfield.List[types.String] `tfsdk:"types" json:"types" api:"computed"`
}

type XTweetTweetRetweetedTweetPlaceDataSourceModel struct {
	ID          types.String                          `tfsdk:"id" json:"id" api:"computed"`
	BoundingBox customfield.Map[jsontypes.Normalized] `tfsdk:"bounding_box" json:"boundingBox" api:"computed"`
	Country     types.String                          `tfsdk:"country" json:"country" api:"computed"`
	CountryCode types.String                          `tfsdk:"country_code" json:"countryCode" api:"computed"`
	FullName    types.String                          `tfsdk:"full_name" json:"fullName" api:"computed"`
	Name        types.String                          `tfsdk:"name" json:"name" api:"computed"`
	PlaceType   types.String                          `tfsdk:"place_type" json:"placeType" api:"computed"`
	URL         types.String                          `tfsdk:"url" json:"url" api:"computed"`
}

type XTweetTweetRetweetedTweetPreviousCountsDataSourceModel struct {
	BookmarkCount types.Int64 `tfsdk:"bookmark_count" json:"bookmarkCount" api:"computed"`
	LikeCount     types.Int64 `tfsdk:"like_count" json:"likeCount" api:"computed"`
	QuoteCount    types.Int64 `tfsdk:"quote_count" json:"quoteCount" api:"computed"`
	ReplyCount    types.Int64 `tfsdk:"reply_count" json:"replyCount" api:"computed"`
	RetweetCount  types.Int64 `tfsdk:"retweet_count" json:"retweetCount" api:"computed"`
}

type AccountBasedInModel struct {
	Level      types.String `tfsdk:"level" json:"level" api:"computed"`
	ObservedAt types.String `tfsdk:"observed_at" json:"observedAt" api:"computed"`
	Value      types.String `tfsdk:"value" json:"value" api:"computed"`
}

type BirthdateModel struct {
	Day   types.Int64 `tfsdk:"day" json:"day" api:"computed"`
	Month types.Int64 `tfsdk:"month" json:"month" api:"computed"`
	Year  types.Int64 `tfsdk:"year" json:"year" api:"computed"`
}

type ProfileContactInfoEmailsModel struct {
	Domain    types.String `tfsdk:"domain" json:"domain" api:"computed"`
	Source    types.String `tfsdk:"source" json:"source" api:"computed"`
	Value     types.String `tfsdk:"value" json:"value" api:"computed"`
	WrittenAs types.String `tfsdk:"written_as" json:"writtenAs" api:"computed"`
}

type ProfileContactInfoLinksModel struct {
	Network types.String `tfsdk:"network" json:"network" api:"computed"`
	Source  types.String `tfsdk:"source" json:"source" api:"computed"`
	URL     types.String `tfsdk:"url" json:"url" api:"computed"`
}

type ProfileContactInfoPhonesModel struct {
	Source    types.String `tfsdk:"source" json:"source" api:"computed"`
	Value     types.String `tfsdk:"value" json:"value" api:"computed"`
	WrittenAs types.String `tfsdk:"written_as" json:"writtenAs" api:"computed"`
}

type ProfileContactInfoModel struct {
	Emails customfield.NestedObjectList[ProfileContactInfoEmailsModel] `tfsdk:"emails" json:"emails" api:"computed"`
	Links  customfield.NestedObjectList[ProfileContactInfoLinksModel]  `tfsdk:"links" json:"links" api:"computed"`
	Phones customfield.NestedObjectList[ProfileContactInfoPhonesModel] `tfsdk:"phones" json:"phones" api:"computed"`
}

type UserTipJarModel struct {
	BandcampHandle types.String `tfsdk:"bandcamp_handle" json:"bandcampHandle" api:"computed"`
	BitcoinHandle  types.String `tfsdk:"bitcoin_handle" json:"bitcoinHandle" api:"computed"`
	CashAppHandle  types.String `tfsdk:"cash_app_handle" json:"cashAppHandle" api:"computed"`
	EthereumHandle types.String `tfsdk:"ethereum_handle" json:"ethereumHandle" api:"computed"`
	GofundmeHandle types.String `tfsdk:"gofundme_handle" json:"gofundmeHandle" api:"computed"`
	IsEnabled      types.Bool   `tfsdk:"is_enabled" json:"isEnabled" api:"computed"`
	PatreonHandle  types.String `tfsdk:"patreon_handle" json:"patreonHandle" api:"computed"`
	PayPalHandle   types.String `tfsdk:"pay_pal_handle" json:"payPalHandle" api:"computed"`
	VenmoHandle    types.String `tfsdk:"venmo_handle" json:"venmoHandle" api:"computed"`
}

type UsernameChangesModel struct {
	Count         types.Int64  `tfsdk:"count" json:"count" api:"computed"`
	LastChangedAt types.String `tfsdk:"last_changed_at" json:"lastChangedAt" api:"computed"`
}

type VerificationReasonEntitiesModel struct {
	FromIndex types.Int64  `tfsdk:"from_index" json:"fromIndex" api:"computed"`
	ToIndex   types.Int64  `tfsdk:"to_index" json:"toIndex" api:"computed"`
	URL       types.String `tfsdk:"url" json:"url" api:"computed"`
	URLType   types.String `tfsdk:"url_type" json:"urlType" api:"computed"`
}

type VerificationReasonModel struct {
	Entities customfield.NestedObjectList[VerificationReasonEntitiesModel] `tfsdk:"entities" json:"entities" api:"computed"`
	Text     types.String                                                  `tfsdk:"text" json:"text" api:"computed"`
}

type UserWorkExperienceCompanyImageModel struct {
	MediaID types.String `tfsdk:"media_id" json:"mediaId" api:"computed"`
	URL     types.String `tfsdk:"url" json:"url" api:"computed"`
}

type UserWorkExperienceCompanyUserModel struct {
	ID                     types.String `tfsdk:"id" json:"id" api:"computed"`
	Name                   types.String `tfsdk:"name" json:"name" api:"computed"`
	ProfilePicture         types.String `tfsdk:"profile_picture" json:"profilePicture" api:"computed"`
	ProfilePictureOriginal types.String `tfsdk:"profile_picture_original" json:"profilePictureOriginal" api:"computed"`
	Username               types.String `tfsdk:"username" json:"username" api:"computed"`
	VerifiedType           types.String `tfsdk:"verified_type" json:"verifiedType" api:"computed"`
}

type UserWorkExperienceEntryModel struct {
	CompanyImage   customfield.NestedObject[UserWorkExperienceCompanyImageModel] `tfsdk:"company_image" json:"companyImage" api:"computed"`
	CompanyName    types.String                                                  `tfsdk:"company_name" json:"companyName" api:"computed"`
	CompanyUser    customfield.NestedObject[UserWorkExperienceCompanyUserModel]  `tfsdk:"company_user" json:"companyUser" api:"computed"`
	Description    types.String                                                  `tfsdk:"description" json:"description" api:"computed"`
	EmploymentType types.String                                                  `tfsdk:"employment_type" json:"employmentType" api:"computed"`
	EndMonth       types.Int64                                                   `tfsdk:"end_month" json:"endMonth" api:"computed"`
	EndYear        types.Int64                                                   `tfsdk:"end_year" json:"endYear" api:"computed"`
	ID             types.String                                                  `tfsdk:"id" json:"id" api:"computed"`
	Location       types.String                                                  `tfsdk:"location" json:"location" api:"computed"`
	StartMonth     types.Int64                                                   `tfsdk:"start_month" json:"startMonth" api:"computed"`
	StartYear      types.Int64                                                   `tfsdk:"start_year" json:"startYear" api:"computed"`
	Title          types.String                                                  `tfsdk:"title" json:"title" api:"computed"`
}

type UserAuxiliaryLabelModel struct {
	BadgeURL             types.String `tfsdk:"badge_url" json:"badgeUrl" api:"computed"`
	Description          types.String `tfsdk:"description" json:"description" api:"computed"`
	URL                  types.String `tfsdk:"url" json:"url" api:"computed"`
	UserLabelDisplayType types.String `tfsdk:"user_label_display_type" json:"userLabelDisplayType" api:"computed"`
	UserLabelType        types.String `tfsdk:"user_label_type" json:"userLabelType" api:"computed"`
}

type TweetAuthorUnavailableModel struct {
	Message types.String `tfsdk:"message" json:"message" api:"computed"`
	Reason  types.String `tfsdk:"reason" json:"reason" api:"computed"`
}

type CashtagAttachmentsModel struct {
	CandleSize  types.String `tfsdk:"candle_size" json:"candleSize" api:"computed"`
	Cashtag     types.String `tfsdk:"cashtag" json:"cashtag" api:"computed"`
	EndTime     types.String `tfsdk:"end_time" json:"endTime" api:"computed"`
	SizeVariant types.Int64  `tfsdk:"size_variant" json:"sizeVariant" api:"computed"`
	StartTime   types.String `tfsdk:"start_time" json:"startTime" api:"computed"`
	Timeframe   types.String `tfsdk:"timeframe" json:"timeframe" api:"computed"`
}

type UnavailableReasonModel struct {
	Reason types.String `tfsdk:"reason" json:"reason" api:"computed"`
}

type ConversationControlModel struct {
	AllowedCountryCodes customfield.List[types.String] `tfsdk:"allowed_country_codes" json:"allowedCountryCodes" api:"computed"`
	InviteViaMention    types.Bool                     `tfsdk:"invite_via_mention" json:"inviteViaMention" api:"computed"`
	Mode                types.String                   `tfsdk:"mode" json:"mode" api:"computed"`
	OwnerID             types.String                   `tfsdk:"owner_id" json:"ownerId" api:"computed"`
	OwnerUsername       types.String                   `tfsdk:"owner_username" json:"ownerUsername" api:"computed"`
	Policy              types.String                   `tfsdk:"policy" json:"policy" api:"computed"`
}

type TweetPointModel struct {
	Coordinates customfield.List[types.Float64] `tfsdk:"coordinates" json:"coordinates" api:"computed"`
	Type        types.String                    `tfsdk:"type" json:"type" api:"computed"`
}

type TweetExclusiveContentModel struct {
	CreatorUserName types.String `tfsdk:"creator_user_name" json:"creatorUserName" api:"computed"`
	SubscribeURL    types.String `tfsdk:"subscribe_url" json:"subscribeUrl" api:"computed"`
}

type TweetInterstitialTextEntitiesRefModel struct {
	ScreenName types.String `tfsdk:"screen_name" json:"screenName" api:"computed"`
	Text       types.String `tfsdk:"text" json:"text" api:"computed"`
	Type       types.String `tfsdk:"type" json:"type" api:"computed"`
	URL        types.String `tfsdk:"url" json:"url" api:"computed"`
	URLType    types.String `tfsdk:"url_type" json:"urlType" api:"computed"`
}

type TweetInterstitialTextEntitiesModel struct {
	FromIndex types.Int64                                                     `tfsdk:"from_index" json:"fromIndex" api:"computed"`
	Ref       customfield.NestedObject[TweetInterstitialTextEntitiesRefModel] `tfsdk:"ref" json:"ref" api:"computed"`
	ToIndex   types.Int64                                                     `tfsdk:"to_index" json:"toIndex" api:"computed"`
}

type TweetInterstitialTextModel struct {
	Entities customfield.NestedObjectList[TweetInterstitialTextEntitiesModel] `tfsdk:"entities" json:"entities" api:"computed"`
	Rtl      types.Bool                                                       `tfsdk:"rtl" json:"rtl" api:"computed"`
	Text     types.String                                                     `tfsdk:"text" json:"text" api:"computed"`
}

type TweetInterstitialModel struct {
	DisplayType types.String                                         `tfsdk:"display_type" json:"displayType" api:"computed"`
	Text        customfield.NestedObject[TweetInterstitialTextModel] `tfsdk:"text" json:"text" api:"computed"`
}

type LimitedActionsPromptModel struct {
	CTAType  types.String                          `tfsdk:"cta_type" json:"ctaType" api:"computed"`
	Headline types.String                          `tfsdk:"headline" json:"headline" api:"computed"`
	Metadata customfield.Map[jsontypes.Normalized] `tfsdk:"metadata" json:"metadata" api:"computed"`
	Subtext  types.String                          `tfsdk:"subtext" json:"subtext" api:"computed"`
}

type LimitedActionsModel struct {
	Action types.String                                        `tfsdk:"action" json:"action" api:"computed"`
	Prompt customfield.NestedObject[LimitedActionsPromptModel] `tfsdk:"prompt" json:"prompt" api:"computed"`
}

type LiveEventContextModel struct {
	ImageURL types.String `tfsdk:"image_url" json:"imageUrl" api:"computed"`
	Title    types.String `tfsdk:"title" json:"title" api:"computed"`
	URL      types.String `tfsdk:"url" json:"url" api:"computed"`
}

type QuotedTweetPermalinkModel struct {
	DisplayURL  types.String `tfsdk:"display_url" json:"displayUrl" api:"computed"`
	ExpandedURL types.String `tfsdk:"expanded_url" json:"expandedUrl" api:"computed"`
	URL         types.String `tfsdk:"url" json:"url" api:"computed"`
}

type SoftInterventionTextEntitiesRefModel struct {
	ScreenName types.String `tfsdk:"screen_name" json:"screenName" api:"computed"`
	Text       types.String `tfsdk:"text" json:"text" api:"computed"`
	Type       types.String `tfsdk:"type" json:"type" api:"computed"`
	URL        types.String `tfsdk:"url" json:"url" api:"computed"`
	URLType    types.String `tfsdk:"url_type" json:"urlType" api:"computed"`
}

type SoftInterventionTextEntitiesModel struct {
	FromIndex types.Int64                                                    `tfsdk:"from_index" json:"fromIndex" api:"computed"`
	Ref       customfield.NestedObject[SoftInterventionTextEntitiesRefModel] `tfsdk:"ref" json:"ref" api:"computed"`
	ToIndex   types.Int64                                                    `tfsdk:"to_index" json:"toIndex" api:"computed"`
}

type SoftInterventionTextModel struct {
	Entities customfield.NestedObjectList[SoftInterventionTextEntitiesModel] `tfsdk:"entities" json:"entities" api:"computed"`
	Rtl      types.Bool                                                      `tfsdk:"rtl" json:"rtl" api:"computed"`
	Text     types.String                                                    `tfsdk:"text" json:"text" api:"computed"`
}

type SoftInterventionURLModel struct {
	URL     types.String `tfsdk:"url" json:"url" api:"computed"`
	URLType types.String `tfsdk:"url_type" json:"urlType" api:"computed"`
}

type SoftInterventionModel struct {
	DisplayType     types.String                                        `tfsdk:"display_type" json:"displayType" api:"computed"`
	EngagementNudge types.Bool                                          `tfsdk:"engagement_nudge" json:"engagementNudge" api:"computed"`
	Text            customfield.NestedObject[SoftInterventionTextModel] `tfsdk:"text" json:"text" api:"computed"`
	URL             customfield.NestedObject[SoftInterventionURLModel]  `tfsdk:"url" json:"url" api:"computed"`
}

type SportsContextCompetitorsModel struct {
	Abbreviation types.String `tfsdk:"abbreviation" json:"abbreviation" api:"computed"`
	Color        types.String `tfsdk:"color" json:"color" api:"computed"`
	DarkLogoURL  types.String `tfsdk:"dark_logo_url" json:"darkLogoUrl" api:"computed"`
	IsActive     types.Bool   `tfsdk:"is_active" json:"isActive" api:"computed"`
	IsWinner     types.Bool   `tfsdk:"is_winner" json:"isWinner" api:"computed"`
	LogoURL      types.String `tfsdk:"logo_url" json:"logoUrl" api:"computed"`
	Name         types.String `tfsdk:"name" json:"name" api:"computed"`
	Score        types.String `tfsdk:"score" json:"score" api:"computed"`
	TeamID       types.String `tfsdk:"team_id" json:"teamId" api:"computed"`
}

type SportsContextModel struct {
	Competitors   customfield.NestedObjectList[SportsContextCompetitorsModel] `tfsdk:"competitors" json:"competitors" api:"computed"`
	GameID        types.String                                                `tfsdk:"game_id" json:"gameId" api:"computed"`
	League        types.String                                                `tfsdk:"league" json:"league" api:"computed"`
	ScheduledAtMs types.Float64                                               `tfsdk:"scheduled_at_ms" json:"scheduledAtMs" api:"computed"`
	State         types.String                                                `tfsdk:"state" json:"state" api:"computed"`
	StatusText    types.String                                                `tfsdk:"status_text" json:"statusText" api:"computed"`
	Title         types.String                                                `tfsdk:"title" json:"title" api:"computed"`
	URL           types.String                                                `tfsdk:"url" json:"url" api:"computed"`
}

type TweetSubscriberBadgeModel struct {
	CreatorID types.String `tfsdk:"creator_id" json:"creatorId" api:"computed"`
}

type TextHighlightsModel struct {
	EndIndex   types.Int64 `tfsdk:"end_index" json:"endIndex" api:"computed"`
	StartIndex types.Int64 `tfsdk:"start_index" json:"startIndex" api:"computed"`
}

type TweetTombstoneTextEntitiesRefModel struct {
	ScreenName types.String `tfsdk:"screen_name" json:"screenName" api:"computed"`
	Text       types.String `tfsdk:"text" json:"text" api:"computed"`
	Type       types.String `tfsdk:"type" json:"type" api:"computed"`
	URL        types.String `tfsdk:"url" json:"url" api:"computed"`
	URLType    types.String `tfsdk:"url_type" json:"urlType" api:"computed"`
}

type TweetTombstoneTextEntitiesModel struct {
	FromIndex types.Int64                                                  `tfsdk:"from_index" json:"fromIndex" api:"computed"`
	Ref       customfield.NestedObject[TweetTombstoneTextEntitiesRefModel] `tfsdk:"ref" json:"ref" api:"computed"`
	ToIndex   types.Int64                                                  `tfsdk:"to_index" json:"toIndex" api:"computed"`
}

type TweetTombstoneTextModel struct {
	Entities customfield.NestedObjectList[TweetTombstoneTextEntitiesModel] `tfsdk:"entities" json:"entities" api:"computed"`
	Rtl      types.Bool                                                    `tfsdk:"rtl" json:"rtl" api:"computed"`
	Text     types.String                                                  `tfsdk:"text" json:"text" api:"computed"`
}

type TweetTombstoneModel struct {
	Text customfield.NestedObject[TweetTombstoneTextModel] `tfsdk:"text" json:"text" api:"computed"`
	Type types.String                                      `tfsdk:"type" json:"type" api:"computed"`
}

type UserReferenceErrorsModel struct {
	Message types.String `tfsdk:"message" json:"message" api:"computed"`
	Reason  types.String `tfsdk:"reason" json:"reason" api:"computed"`
}

type GrokImageAnnotationModel struct {
	Prompt          types.String `tfsdk:"prompt" json:"prompt" api:"computed"`
	UpsampledPrompt types.String `tfsdk:"upsampled_prompt" json:"upsampledPrompt" api:"computed"`
}

type TagsModel struct {
	Name       types.String `tfsdk:"name" json:"name" api:"computed"`
	ScreenName types.String `tfsdk:"screen_name" json:"screen_name" api:"computed"`
	Type       types.String `tfsdk:"type" json:"type" api:"computed"`
	UserID     types.String `tfsdk:"user_id" json:"user_id" api:"computed"`
}

type InlineMediaModel struct {
	Index   types.Int64  `tfsdk:"index" json:"index" api:"computed"`
	MediaID types.String `tfsdk:"media_id" json:"mediaId" api:"computed"`
}
