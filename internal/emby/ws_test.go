package emby_test

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestWebSocketUserScopeAndRevocation(t *testing.T) {
	e := newTestEnv(t, 0)
	read := func(c *websocket.Conn) string {
		t.Helper()
		_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, data, err := c.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	// A KeepAlive echo is ordered behind all previously queued notifications.
	// This also waits for registration and avoids sleep-based negative tests.
	fence := func(c *websocket.Conn) {
		t.Helper()
		if err := c.WriteMessage(websocket.TextMessage, []byte("KeepAlive")); err != nil {
			t.Fatal(err)
		}
		if msg := read(c); msg != "KeepAlive" {
			t.Fatalf("unexpected event %s", msg)
		}
	}
	connect := func(token string) *websocket.Conn {
		t.Helper()
		conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(e.ts.URL, "http")+"/embywebsocket?api_key="+token, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		fence(conn)
		return conn
	}
	closed := func(c *websocket.Conn) {
		t.Helper()
		_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, data, err := c.ReadMessage()
		if ne, ok := err.(net.Error); err == nil || (ok && ne.Timeout()) {
			t.Fatalf("expected closed connection, got %s err=%v", data, err)
		}
	}
	post := func(path, token, body string, want int) {
		t.Helper()
		resp, data := e.do("POST", path, token, strings.NewReader(body), "application/json")
		if resp.StatusCode != want {
			t.Fatalf("%s: %d %s", path, resp.StatusCode, data)
		}
	}
	alice := connect(e.aliceToken)
	secondToken := e.login("alice", "alicepass")
	second := connect(secondToken)
	bob := connect(e.bobToken)
	post("/Users/"+itoa(e.alice.ID)+"/FavoriteItems/"+e.ipxID, e.aliceToken, "", 200)
	for _, c := range []*websocket.Conn{alice, second} {
		var event struct {
			MessageType string
			Data        struct {
				UserId       string
				UserDataList []struct {
					ItemId     string
					IsFavorite bool
				}
			}
		}
		msg := read(c)
		if err := json.Unmarshal([]byte(msg), &event); err != nil || event.MessageType != "UserDataChanged" || event.Data.UserId != itoa(e.alice.ID) || len(event.Data.UserDataList) != 1 || event.Data.UserDataList[0].ItemId != e.ipxID || !event.Data.UserDataList[0].IsFavorite {
			t.Fatalf("bad event: %s", msg)
		}
	}
	fence(bob)
	post("/Sessions/Logout", e.aliceToken, "", 204)
	closed(alice)
	post("/Collections?Name=Shared", e.adminToken, "", 200)
	for _, c := range []*websocket.Conn{second, bob} {
		if msg := read(c); !strings.Contains(msg, "LibraryChanged") {
			t.Fatalf("missing library event: %s", msg)
		}
	}
	post("/EmbyNext/Admin/Users/"+itoa(e.alice.ID)+"/Password", e.adminToken, `{"Password":"replacement"}`, 204)
	closed(second)
	fence(bob)

	// Out-of-process session revocation must also prevent subsequent delivery.
	if err := e.db.RevokeToken(t.Context(), e.bobToken); err != nil {
		t.Fatal(err)
	}
	post("/Users/"+itoa(e.bob.ID)+"/PlayedItems/"+e.ipxID, e.adminToken, "", 200)
	closed(bob)
}
