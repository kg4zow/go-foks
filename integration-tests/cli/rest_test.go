package cli

import (
	"fmt"
	"slices"
	"testing"

	"github.com/foks-proj/go-foks/proto/lcl"
)

func TestKVRest(t *testing.T) {
	bob := makeBobAndHisAgent(t)
	merklePoke(t)
	parentPath := "/" + fsRandomString(t, 8)
	b := bob.agent
	b.runCmd(t, nil, "kv", "mkdir", "-p", parentPath)

	var paths []string

	for range 21 {
		dat := fsRandomString(t, 0)
		name := fsRandomString(t, 24)
		path := parentPath + "/" + name
		paths = append(paths, path)
		b.runCmd(t, nil, "kv", "put", path, dat)
	}

	slices.Sort(paths)

	tok := fsRandomString(t, 16)

	var info lcl.KVRestListenInfo
	b.runCmdToJSON(t, &info, "kv", "rest", "start", "--port", "0", "--auth-token", tok)

	fmt.Printf("info ---> XXXX %+v\n", info)

}
