package main

import "testing"

func TestCheckContextAcceptsOnlyTheDisposableCluster(t *testing.T) {
	if err := checkContext("kind-" + clusterName); err != nil {
		t.Fatalf("disposable cluster refused: %v", err)
	}
	for _, other := range []string{"docker-desktop", "devzone", "kind-other", ""} {
		if err := checkContext(other); err == nil {
			t.Fatalf("context %q accepted", other)
		}
	}
}
