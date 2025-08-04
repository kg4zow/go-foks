package cli

import (
	"bytes"
	"fmt"
	"io"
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
	req, err := http.NewRequest("GET", fmt.Sprintf("http://localhost:%d/v0/-/%s/", info.Port, parentPath), nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", tok))
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var byt bytes.Buffer
	_, err = io.Copy(&byt, resp.Body)
	require.NoError(t, err)
	fmt.Printf("XXXXXX %s\n", string(byt.Bytes()))
}
