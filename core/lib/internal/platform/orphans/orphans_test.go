package orphans

import (
	"strings"
	"testing"
)

func TestFindReturnsOnlyAbsentObjects(t *testing.T) {
	cluster := []Object{{"Deployment", "gitlab-runner"}, {"Deployment", "gitlab-gitlab-runner"}, {"Service", "gitlab-webservice-default"}, {"Service", "gitlab-webservice-default"}}
	desired := []Object{{"Deployment", "gitlab-runner"}, {"Service", "gitlab-webservice-default"}}
	got := Find(cluster, desired)
	if len(got) != 1 || got[0] != (Object{"Deployment", "gitlab-gitlab-runner"}) {
		t.Fatalf("Find = %v", got)
	}
}

func TestFindSortsByKindThenName(t *testing.T) {
	got := Find([]Object{{"Service", "b"}, {"ConfigMap", "z"}, {"Service", "a"}}, nil)
	want := []Object{{"ConfigMap", "z"}, {"Service", "a"}, {"Service", "b"}}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v", got)
		}
	}
}

func TestReportNamesEachObject(t *testing.T) {
	out := Report("gitlab", []Object{{"Deployment", "gitlab-gitlab-runner"}})
	if !strings.Contains(out, "Deployment/gitlab-gitlab-runner") || !strings.Contains(out, "1 orphan object(s)") {
		t.Fatalf("report = %q", out)
	}
	if !strings.Contains(Report("gitlab", nil), "no orphan object") {
		t.Fatal("empty report misses the good news")
	}
}
