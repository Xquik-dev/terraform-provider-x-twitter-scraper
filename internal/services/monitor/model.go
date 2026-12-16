// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package monitor

import (
	"errors"

	"github.com/Xquik-dev/terraform-provider-x-twitter-scraper/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type MonitorModel struct {
	ID            types.String      `tfsdk:"id" json:"id" api:"computed"`
	Username      types.String      `tfsdk:"username" json:"username" api:"required"`
	EventTypes    *[]types.String   `tfsdk:"event_types" json:"eventTypes" api:"required"`
	IsActive      types.Bool        `tfsdk:"is_active" json:"isActive" api:"computed_optional"`
	CreatedAt     timetypes.RFC3339 `tfsdk:"created_at" json:"createdAt" api:"computed" format:"date-time"`
	NextBillingAt timetypes.RFC3339 `tfsdk:"next_billing_at" json:"nextBillingAt" api:"computed" format:"date-time"`
	PausedAt      timetypes.RFC3339 `tfsdk:"paused_at" json:"pausedAt" api:"computed" format:"date-time"`
	PausedReason  types.String      `tfsdk:"paused_reason" json:"pausedReason" api:"computed"`
	XUserID       types.String      `tfsdk:"x_user_id" json:"xUserId" api:"computed"`
	Name          types.String      `tfsdk:"name" json:"name" api:"optional"`
}

func (m MonitorModel) MarshalJSON() (data []byte, err error) {
	if m.IsActive.Equal(types.BoolValue(false)) {
		return nil, errors.New("account monitors start active. Set is_active to false only on an existing monitor")
	}
	m.IsActive = types.BoolNull()
	return apijson.MarshalRoot(m)
}

func (m MonitorModel) MarshalJSONForUpdate(state MonitorModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}
