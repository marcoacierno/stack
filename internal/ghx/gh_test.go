package ghx

import "testing"

func TestParsePR(t *testing.T) {
	data := []byte(`{"number":7,"state":"OPEN","baseRefName":"main","body":"hello","url":"https://github.com/x/y/pull/7"}`)
	pr, err := parsePR(data)
	if err != nil {
		t.Fatal(err)
	}
	if pr.Number != 7 || pr.State != "OPEN" || pr.BaseRefName != "main" || pr.Body != "hello" {
		t.Fatalf("parsePR = %+v", pr)
	}
}

func TestPRCreateDryRun(t *testing.T) {
	gh := &GH{DryRun: true}
	url, err := gh.PRCreate("feat", "main", "title", "body", false)
	if err != nil {
		t.Fatalf("dry-run PRCreate errored: %v", err)
	}
	if url != "" {
		t.Fatalf("dry-run PRCreate returned url %q, want empty", url)
	}
}
