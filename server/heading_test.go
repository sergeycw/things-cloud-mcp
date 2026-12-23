package main

import (
	"strings"
	"testing"
)

func TestResolveHeading(t *testing.T) {
	old := headingInProject
	defer func() { headingInProject = old }()
	headingInProject = func(projectUUID, title string) (string, error) {
		if projectUUID == "Dkpa9zsHddiXmkYUs51zmH" && strings.EqualFold(title, "Backlog") {
			return "Hd9kQwXyZaBcDeFgHjKmNp", nil
		}
		return "", nil
	}

	cases := []struct {
		name    string
		req     CreateTaskRequest
		want    string
		wantErr string
	}{
		{name: "no heading", req: CreateTaskRequest{Project: "Dkpa9zsHddiXmkYUs51zmH"}},
		{name: "uuid", req: CreateTaskRequest{Heading: "Hd9kQwXyZaBcDeFgHjKmNp"}, want: "Hd9kQwXyZaBcDeFgHjKmNp"},
		{name: "title", req: CreateTaskRequest{Project: "Dkpa9zsHddiXmkYUs51zmH", Heading: " backlog "}, want: "Hd9kQwXyZaBcDeFgHjKmNp"},
		{name: "unknown title", req: CreateTaskRequest{Project: "Dkpa9zsHddiXmkYUs51zmH", Heading: "Later"}, wantErr: "not found"},
		{name: "title without project", req: CreateTaskRequest{Heading: "Backlog"}, wantErr: "needs project"},
		{name: "with parent task", req: CreateTaskRequest{ParentTask: "Dkpa9zsHddiXmkYUs51zmH", Heading: "Backlog"}, wantErr: "parent_task"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveHeading(tc.req)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error with %q, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
