package checks

import "errors"

// Shard returns the bats files of one CI shard: file i of the sorted list goes
// to shard ((i - 1) % total) + 1, as the former shard.sh did, so a shard is
// stable from one call to the next and the shards stay about the same size.
func Shard(files []string, index, total int) ([]string, error) {
	if total < 1 || index < 1 || index > total {
		return nil, errors.New("usage: bash manage/test/shard.sh <index> <total> (1 <= index <= total)")
	}
	var out []string
	for position, file := range files {
		if position%total == index-1 {
			out = append(out, file)
		}
	}
	return out, nil
}
