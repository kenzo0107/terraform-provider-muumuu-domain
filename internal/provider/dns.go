package provider

import (
	"regexp"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	muumuu "github.com/kenzo0107/muumuu-domain"
)

func normalizeFQDN(s string) string {
	return strings.ToLower(strings.TrimSuffix(s, "."))
}

// Why not keep the API's form: an imported record would otherwise plan a replacement for "www.example.com." vs "www.example.com".
func fqdnValidator() validator.String {
	return stringvalidator.RegexMatches(
		regexp.MustCompile(`^[a-z0-9_*]([a-z0-9_*-]*\.)+[a-z0-9-]*[a-z0-9]$`),
		"must be a lower-case FQDN including the domain name, without a trailing dot",
	)
}

func dnsValueEqual(a, b string) bool {
	return strings.TrimSuffix(a, ".") == strings.TrimSuffix(b, ".")
}

var (
	txtQuotedStrings = regexp.MustCompile(`^"(?:[^"\\]|\\.)*"(?:\s+"(?:[^"\\]|\\.)*")*$`)
	txtQuotedString  = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
)

func txtContent(s string) string {
	s = strings.TrimSpace(s)
	if !txtQuotedStrings.MatchString(s) {
		return s
	}
	var b strings.Builder
	for _, m := range txtQuotedString.FindAllStringSubmatch(s, -1) {
		b.WriteString(m[1])
	}
	return b.String()
}

// Why not dnsValueEqual for TXT: `"a" "b"` and `ab` are served as the same TXT data, so either form must identify the record and keep the configured form.
func dnsRecordValueEqual(recordType, a, b string) bool {
	if recordType == muumuu.DNSRecordTypeTXT {
		return txtContent(a) == txtContent(b)
	}
	return dnsValueEqual(a, b)
}

func dnsValue(recordType string, prior types.String, actual string) types.String {
	if !prior.IsNull() && !prior.IsUnknown() && dnsRecordValueEqual(recordType, prior.ValueString(), actual) {
		return prior
	}
	return types.StringValue(actual)
}

func nameserversEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	na := make([]string, len(a))
	nb := make([]string, len(b))
	for i := range a {
		na[i] = normalizeFQDN(a[i])
		nb[i] = normalizeFQDN(b[i])
	}
	slices.Sort(na)
	slices.Sort(nb)
	return slices.Equal(na, nb)
}
