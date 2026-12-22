package converter

import (
	"strings"
	"testing"
)

func TestRenderLoonStripsCommentsAndKeepsValidRules(t *testing.T) {
	items := []Item{
		{Kind: ItemComment, Comment: "# include:google"},
		{Kind: ItemComment, Comment: "# regular comment"},
		{Kind: ItemRule, Rule: &Rule{Kind: RuleDomainSuffix, Value: "example.com", Comment: "@cn @telemetry"}},
		{Kind: ItemRule, Rule: &Rule{Kind: RuleDomain, Value: "api.example.com", Comment: "# inline"}},
		{Kind: ItemRule, Rule: &Rule{Kind: RuleDomainKeyword, Value: "example", Comment: "kw"}},
		{Kind: ItemRule, Rule: &Rule{Kind: RuleDomainRegex, Value: `^foo.*\.example\.com$`, Comment: "rx"}},
		{Kind: ItemRule, Rule: &Rule{Kind: RuleDomainRegex, Value: `.*`, Comment: "dangerous"}},
	}

	got := RenderLoon(items)
	if strings.Contains(got, "#") {
		t.Fatalf("RenderLoon 不应包含注释字符 #, got:\n%s", got)
	}

	want := strings.Join([]string{
		"DOMAIN-SUFFIX,example.com",
		"DOMAIN,api.example.com",
		"DOMAIN-KEYWORD,example",
		"DOMAIN-WILDCARD,foo*.example.com",
	}, "\n")

	if got != want {
		t.Fatalf("RenderLoon 输出不匹配\nwant:\n%s\ngot:\n%s", want, got)
	}
}
