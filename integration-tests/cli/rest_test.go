package cli

import (
	"slices"
	"testing"
)

func TestKVRest(t *testing.T) {
	bob := makeBobAndHisAgent(t)
	merklePoke(t)
	parentPath := "/" + fsRandomString(t, 8)
	b := bob.agent
	b.runCmd(t, nil, "kv", "mkdir", "-p", parentPath)

	var paths []string

	for range 8 {
		dat := fsRandomString(t, 0)
		name := fsRandomString(t, 24)
		path := parentPath + "/" + name
		paths = append(paths, path)
		b.runCmd(t, nil, "kv", "put", path, dat)
	}

	slices.Sort(paths)

}
