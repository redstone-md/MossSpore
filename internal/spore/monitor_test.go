package spore

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/redstone-md/moss"
)

// infoFrom asks a monitor over a real Moss node for /info as a caller at
// remote would, and returns the decoded body.
func infoFrom(t *testing.T, remote string) (map[string]any, *moss.Node) {
	t.Helper()
	node, err := moss.NewNode("", nil, moss.Config{IdentityPath: filepath.Join(t.TempDir(), "identity.key")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = node.Stop() })
	request := httptest.NewRequest(http.MethodGet, "/info", nil)
	request.RemoteAddr = remote
	recorder := httptest.NewRecorder()
	NewMonitor(node, "").srv.Handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("/info answered %d", recorder.Code)
	}
	var info map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	return info, node
}

// The monitor port is public on Flux: a caller elsewhere must learn no peer
// address and no full key, or /info lists who uses the mesh.
func TestInfoTellsARemoteCallerNoAddresses(t *testing.T) {
	info, node := infoFrom(t, "203.0.113.7:51000")

	for _, field := range []string{"peers", "peer_details", "known_peers", "advertised_addr", "public_key"} {
		if _, ok := info[field]; ok {
			t.Errorf("/info to a remote caller carries %q", field)
		}
	}
	key := node.PublicKey()
	if info["node_id"] == hex.EncodeToString(key[:]) {
		t.Error("node_id is the full key")
	}
	for _, counter := range []string{"relay_session_count", "relay_route_count", "supernode_ready"} {
		if _, ok := info[counter]; !ok {
			t.Errorf("/info lost the pool dashboard's %q", counter)
		}
	}
}

// The operator on the spore's own host still reads the whole MeshInfo.
func TestInfoTellsTheHostEverything(t *testing.T) {
	for _, remote := range []string{"127.0.0.1:51000", "[::1]:51000"} {
		info, _ := infoFrom(t, remote)
		for _, field := range []string{"peers", "public_key", "relay_session_count"} {
			if _, ok := info[field]; !ok {
				t.Errorf("/info from %s lacks %q", remote, field)
			}
		}
	}
}
