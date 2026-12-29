package emby_test

import (
	"net/url"
	"strings"
	"testing"
)

func TestPersonIDsRoundTrip(t *testing.T) {
	e := newTestEnv(t, 0)
	d := e.getJSON("/Items/"+e.ipxID, e.aliceToken, nil)
	pid := d["People"].([]any)[0].(map[string]any)["Id"].(string)
	if !strings.HasPrefix(pid, "p") {
		t.Fatalf("missing person ID prefix: %q", pid)
	}
	for _, id := range []string{pid, strings.TrimPrefix(pid, "p"), "p999999," + pid} {
		result := e.getJSON("/Items", e.aliceToken, url.Values{"PersonIds": {id}})
		got := itemIDs(result)
		if len(got) != 1 || got[0] != e.ipxID || result["TotalRecordCount"] != float64(1) {
			t.Errorf("PersonIds=%s: %v", id, got)
		}
	}
	for _, id := range []string{"p", "pp1", "invalid", "0", "p999999"} {
		result := e.getJSON("/Items", e.aliceToken, url.Values{"PersonIds": {id}})
		if n := result["TotalRecordCount"]; n != float64(0) {
			t.Errorf("PersonIds=%s returned %v movies", id, n)
		}
	}
}
