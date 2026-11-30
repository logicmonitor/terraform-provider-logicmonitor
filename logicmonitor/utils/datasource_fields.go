package utils

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// SuppressTrailingWhitespace ignores trailing whitespace; LogicMonitor strips it from scripts, so a script read with
// file() (ending in a newline) would otherwise show a diff forever.
func SuppressTrailingWhitespace(_ string, oldValue, newValue string, _ *schema.ResourceData) bool {
	return strings.TrimRight(oldValue, " \t\r\n") == strings.TrimRight(newValue, " \t\r\n")
}
