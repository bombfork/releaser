package release

import (
	"errors"
	"strings"
	"testing"
)

func TestWritePublishOutputs(t *testing.T) {
	const published = "published=true\ntag=v1.2.0\nrelease-url=https://github.com/acme/tool/releases/tag/v1.2.0\n"
	cases := []struct {
		name   string
		report publishReport
		err    error
		want   string
	}{
		{
			name:   "release created",
			report: publishReport{Repo: "acme/tool", Tag: "v1.2.0", ReleaseCreated: true},
			want:   published,
		},
		{
			// A run that completes what an earlier one left unfinished.
			name:   "assets attached to an existing release",
			report: publishReport{Repo: "acme/tool", Tag: "v1.2.0", AssetsUploaded: 2},
			want:   published,
		},
		{
			// Running the workflow again must not announce twice.
			name:   "release already complete",
			report: publishReport{Repo: "acme/tool", Tag: "v1.2.0", AssetsSkipped: 2},
		},
		{
			name:   "nothing to publish",
			report: publishReport{Repo: "acme/tool", Outcome: "noop"},
		},
		{
			name:   "dry run",
			report: publishReport{Repo: "acme/tool", Tag: "v1.2.0", DryRun: true, ReleaseCreated: true},
		},
		{
			name:   "release created, then the build failed",
			report: publishReport{Repo: "acme/tool", Tag: "v1.2.0", ReleaseCreated: true},
			err:    errors.New("run build: exit status 1"),
		},
	}
	for _, c := range cases {
		var b strings.Builder
		writePublishOutputs(&b, &c.report, c.err)
		if b.String() != c.want {
			t.Errorf("%s: outputs = %q, want %q", c.name, b.String(), c.want)
		}
	}
}

func TestWritePrepareOutputs(t *testing.T) {
	cases := []struct {
		name   string
		report prepareReport
		err    error
		want   string
	}{
		{
			name:   "pull request left open",
			report: prepareReport{Repo: "acme/tool", PRNumber: 12},
			want:   "pull-request=https://github.com/acme/tool/pull/12\n",
		},
		{
			name:   "nothing to release",
			report: prepareReport{Repo: "acme/tool", Outcome: "noop"},
		},
		{
			name:   "dry run",
			report: prepareReport{Repo: "acme/tool", PRNumber: 12, DryRun: true},
		},
		{
			name:   "failed",
			report: prepareReport{Repo: "acme/tool", PRNumber: 12},
			err:    errors.New("update pull request: 500"),
		},
	}
	for _, c := range cases {
		var b strings.Builder
		writePrepareOutputs(&b, &c.report, c.err)
		if b.String() != c.want {
			t.Errorf("%s: outputs = %q, want %q", c.name, b.String(), c.want)
		}
	}
}
