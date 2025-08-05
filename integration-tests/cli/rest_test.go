package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/foks-proj/go-foks/client/libkv"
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
	data := make(map[string]string)

	for range 21 {
		dat := fsRandomString(t, 0)
		name := fsRandomString(t, 24)
		path := parentPath + "/" + name
		paths = append(paths, path)
		b.runCmd(t, nil, "kv", "put", path, dat)
		data[path] = dat
	}

	slices.Sort(paths)

	tok := fsRandomString(t, 16)

	var info lcl.KVRestListenInfo
	b.runCmdToJSON(t, &info, "kv", "rest", "start", "--port", "0", "--auth-token", tok)

	list := func(n int, nxt *libkv.ListNextJSON) *libkv.ListPageJSON {
		// make a json request to info.Port on localhost using standard Go http client:
		client := &http.Client{}

		qry := fmt.Sprintf("http://localhost:%d/v0/-/%s/?page_entries=%d", info.Port, parentPath, n)
		if nxt != nil {
			require.NotNil(t, nxt.Pagination.Hmac)
			qry += fmt.Sprintf("&page_hmac=%s&page_dir_id=%s", *nxt.Pagination.Hmac, nxt.DirID)
		}
		req, err := http.NewRequest("GET", qry, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", fmt.Sprintf("Basic %s", tok))
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var list libkv.ListPageJSON
		err = json.NewDecoder(resp.Body).Decode(&list)
		require.NoError(t, err)
		return &list
	}

	fetch := func(path string) []byte {
		client := &http.Client{}
		qry := fmt.Sprintf("http://localhost:%d/v0/-/%s", info.Port, path)
		req, err := http.NewRequest("GET", qry, nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", fmt.Sprintf("Basic %s", tok))
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var buf bytes.Buffer
		_, err = buf.ReadFrom(resp.Body)
		require.NoError(t, err)
		return buf.Bytes()
	}

	n := 12
	page := list(n, nil)
	require.NotNil(t, page.Next)
	require.NotNil(t, page.Next.Pagination)
	require.Equal(t, parentPath+"/", page.Parent)
	require.Len(t, page.Entries, n)

	page2 := list(n, page.Next)
	require.Nil(t, page2.Next)
	require.Equal(t, parentPath+"/", page2.Parent)
	require.Len(t, page2.Entries, 9)

	ent := parentPath + "/" + page2.Entries[3].Name
	dat := fetch(ent)
	expected := data[ent]
	require.Equal(t, expected, string(dat))

}
