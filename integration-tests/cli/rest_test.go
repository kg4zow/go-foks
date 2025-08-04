package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/foks-proj/go-foks/proto/lcl"
	"github.com/stretchr/testify/require"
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

	// make a json request to info.Port on localhost using standard Go http client:
	client := &http.Client{}

	// test pagindated listing, with 12 items per page
	n := 12
	req, err := http.NewRequest("GET", fmt.Sprintf("http://localhost:%d/v0/-/%s/?page_num=%d", info.Port, parentPath, n), nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", tok))
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var list lcl.CliKVListRes
	err = json.NewDecoder(resp.Body).Decode(&list)
	require.NoError(t, err)
	require.Len(t, list.Ents, n)
	require.NotNil(t, list.Nxt)
	fmt.Printf("XXXX %+v\n", *list.Nxt)

}
