package checks

import (
	"reflect"
	"testing"
)

// TestShardListsEveryBatsFileOnce checks that the four shards of a four file
// suite list every file once, in the sorted order of the files.
func TestShardListsEveryBatsFileOnce(t *testing.T) {
	files := []string{"manage/test/a.bats", "manage/test/b.bats", "manage/test/c.bats"}
	var all []string
	for index := 1; index <= 4; index++ {
		shard, err := Shard(files, index, 4)
		if err != nil {
			t.Fatalf("shard %d: %v", index, err)
		}
		all = append(all, shard...)
	}
	want := []string{"manage/test/a.bats", "manage/test/b.bats", "manage/test/c.bats"}
	if !reflect.DeepEqual(all, want) {
		t.Fatalf("shards = %v, want %v", all, want)
	}
}

// TestShardKeepsAShardStable checks that the same shard is returned twice.
func TestShardKeepsAShardStable(t *testing.T) {
	first, err := Shard([]string{"manage/test/a.bats", "manage/test/b.bats"}, 2, 2)
	if err != nil {
		t.Fatalf("shard: %v", err)
	}
	second, err := Shard([]string{"manage/test/a.bats", "manage/test/b.bats"}, 2, 2)
	if err != nil {
		t.Fatalf("shard: %v", err)
	}
	if !reflect.DeepEqual(first, second) || len(first) != 1 {
		t.Fatalf("shards = %v, %v, want equal singletons", first, second)
	}
}

// TestShardRefusesBadArguments checks the refusal of the former script.
func TestShardRefusesBadArguments(t *testing.T) {
	for _, args := range [][2]int{{0, 4}, {5, 4}, {2, 0}} {
		if _, err := Shard([]string{"manage/test/a.bats"}, args[0], args[1]); err == nil {
			t.Fatalf("shard %d of %d: want refusal", args[0], args[1])
		}
	}
}
