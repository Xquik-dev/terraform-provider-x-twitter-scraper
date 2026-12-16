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
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var singleSpacedWords = regexp.MustCompile(`^[^\t-\r\p{Z}\x{feff}]+(?: [^\t-\r\p{Z}\x{feff}]+)*$`)

func MonitorText(maxLength int) []validator.String {
	return []validator.String{
		utf16LengthBetween{min: 1, max: maxLength},
		stringvalidator.RegexMatches(singleSpacedWords, "must separate words with 1 plain space and have no other whitespace"),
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
