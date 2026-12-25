// SPDX-FileCopyrightText: 2026 Xquik contributors
//
// SPDX-License-Identifier: Apache-2.0

package customvalidator

import (
	"context"
	"fmt"
	"regexp"
	"unicode/utf16"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var singleSpacedWords = regexp.MustCompile(`^[^\t-\r\p{Z}\x{feff}]+(?: [^\t-\r\p{Z}\x{feff}]+)*$`)

func MonitorText(maxLength int) []validator.String {
	return []validator.String{
		utf16LengthBetween{min: 1, max: maxLength},
		stringvalidator.RegexMatches(singleSpacedWords, "must separate words with 1 plain space and have no other whitespace"),
	}
}

func NewMonitorIsActive(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || !req.State.Raw.IsNull() {
		return
	}
	var active types.Bool
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("is_active"), &active)...)
	if active.Equal(types.BoolValue(false)) {
		resp.Diagnostics.AddAttributeError(path.Root("is_active"), "New or replaced monitors must start active", "Set is_active to false only on an existing monitor that stays in place. To change username or query on a paused monitor, set is_active to true or omit it, apply, then set is_active back to false and apply again.")
	}
}

type utf16LengthBetween struct {
	min, max int
}

func (v utf16LengthBetween) Description(context.Context) string {
	return fmt.Sprintf("must have %d to %d characters, where an emoji counts as 2", v.min, v.max)
}

func (v utf16LengthBetween) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v utf16LengthBetween) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if length := len(utf16.Encode([]rune(req.ConfigValue.ValueString()))); length < v.min || length > v.max {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid text length", fmt.Sprintf("Use %d to %d characters, and count each emoji as 2. This value has %d.", v.min, v.max, length))
	}
}
