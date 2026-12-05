package discord

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ginkohub/linux-discord-presence/internal/activity"
)

func writeTestFrame(t *testing.T, w io.Writer, op int32, v any) {
	t.Helper()
	payload, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var header [8]byte
	binary.LittleEndian.PutUint32(header[0:4], uint32(op))
	binary.LittleEndian.PutUint32(header[4:8], uint32(len(payload)))
	if _, err := w.Write(header[:]); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(payload); err != nil {
		t.Fatal(err)
	}
}

func readTestFrame(t *testing.T, r io.Reader) (int32, []byte) {
	t.Helper()
	var header [8]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		t.Fatal(err)
	}
	op := int32(binary.LittleEndian.Uint32(header[0:4]))
	size := binary.LittleEndian.Uint32(header[4:8])
	payload := make([]byte, size)
	if _, err := io.ReadFull(r, payload); err != nil {
		t.Fatal(err)
	}
	return op, payload
}

func TestDiscordRPC(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "discord-ipc-0")
	ln, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	done := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()

		// Handshake.
		op, payload := readTestFrame(t, conn)
		if op != opHandshake || !strings.Contains(string(payload), `"client_id":"test-id"`) {
			done <- fmt.Errorf("bad handshake: %s", payload)
			return
		}

		// Discord pings while we wait for READY, and the client must answer.
		writeTestFrame(t, conn, opPing, map[string]any{"ping": true})
		if op, payload = readTestFrame(t, conn); op != opPong {
			done <- fmt.Errorf("expected pong, got op %d: %s", op, payload)
			return
		}

		writeTestFrame(t, conn, opFrame, map[string]any{
			"cmd": "DISPATCH", "evt": "READY", "data": map[string]any{"v": 1},
		})

		// SET_ACTIVITY with a presence.
		_, payload = readTestFrame(t, conn)
		var set struct {
			Cmd  string `json:"cmd"`
			Args struct {
				PID      int                `json:"pid"`
				Activity *activity.Activity `json:"activity"`
			} `json:"args"`
			Nonce string `json:"nonce"`
		}
		if err := json.Unmarshal(payload, &set); err != nil {
			done <- err
			return
		}
		if set.Cmd != "SET_ACTIVITY" || set.Args.Activity == nil ||
			set.Args.Activity.Details != "Firefox" || set.Args.Activity.State != "Docs" ||
			set.Args.PID == 0 || set.Nonce == "" {
			done <- fmt.Errorf("bad set activity: %s", payload)
			return
		}
		writeTestFrame(t, conn, opFrame, map[string]any{"cmd": "SET_ACTIVITY", "evt": nil})

		// Clearing sends a null activity.
		_, payload = readTestFrame(t, conn)
		if !strings.Contains(string(payload), `"activity":null`) {
			done <- fmt.Errorf("expected null activity, got %s", payload)
			return
		}
		writeTestFrame(t, conn, opFrame, map[string]any{"cmd": "SET_ACTIVITY", "evt": nil})
		done <- nil
	}()

	r, err := dialDiscord("test-id", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	act := &activity.Activity{Details: "Firefox", State: "Docs"}
	if err := r.SetActivity(act); err != nil {
		t.Fatal(err)
	}
	if err := r.SetActivity(nil); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("mock Discord server timed out")
	}
}

func TestDiscordRejectsInvalidClient(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "discord-ipc-0")
	ln, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		readTestFrame(t, conn)
		writeTestFrame(t, conn, opClose, map[string]any{"code": 4000, "message": "Invalid Client ID"})
	}()

	_, err = dialDiscord("bad", socket)
	if err == nil || !strings.Contains(err.Error(), "Invalid Client ID") {
		t.Fatalf("expected a clear error, got %v", err)
	}
}

func TestSetActivitySurfacesError(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "discord-ipc-0")
	ln, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		readTestFrame(t, conn)
		writeTestFrame(t, conn, opFrame, map[string]any{
			"cmd": "DISPATCH", "evt": "READY", "data": map[string]any{"v": 1},
		})
		readTestFrame(t, conn)
		writeTestFrame(t, conn, opFrame, map[string]any{
			"cmd":  "SET_ACTIVITY",
			"evt":  "ERROR",
			"data": map[string]any{"code": 4000, "message": "Invalid Activity"},
		})
	}()

	r, err := dialDiscord("test-id", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	err = r.SetActivity(&activity.Activity{Details: "Firefox"})
	if err == nil || !strings.Contains(err.Error(), "Invalid Activity") {
		t.Fatalf("expected the Discord error, got %v", err)
	}
}
