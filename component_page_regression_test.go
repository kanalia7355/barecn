package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestComponentPageCopyFailureHandling(t *testing.T) {
	var buf bytes.Buffer
	data := componentPageData{SnippetJSON: `{}`, BotSpecJSON: `""`}
	if err := componentPageTmpl.Execute(&buf, data); err != nil {
		t.Fatalf("render component page: %v", err)
	}

	body := strings.Join(strings.Fields(buf.String()), " ")
	for _, want := range []string{
		`fetch("/llms-full.txt").then(function (r) { if (!r.ok) throw new Error(`,
		`}).catch(function () { window.barecn?.toast({ title: "Could not copy full agent spec"`,
		`var ok = document.execCommand("copy"); if (!ok) throw new Error(`,
		`} finally { ta.remove(); }`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("rendered component page missing %q", want)
		}
	}
}
