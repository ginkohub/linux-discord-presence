package discord

import (
	"bufio"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/ginkohub/linux-discord-presence/internal/activity"
)

// Discord RPC opcodes over the local IPC socket.
const (
	opHandshake = 0
	opFrame     = 1
	opClose     = 2
	opPing      = 3
	opPong      = 4
)

// Client is a minimal client for Discord's local RPC socket. The first
// connectable socket wins. Discord, PTB, Canary and Vesktop all expose the same
// protocol.
type Client struct {
	clientID string
	Socket   string
	conn     net.Conn
	br       *bufio.Reader
	bw       *bufio.Writer
}

func Connect(clientID, explicitSocket string) (*Client, error) {
	paths := []string{explicitSocket}
	if explicitSocket == "" {
		paths = discoverSockets()
	}
	if len(paths) == 0 {
		return nil, errors.New("no Discord IPC socket found (is the Discord client running?)")
	}

	var errs []error
	for _, path := range paths {
		r, err := dialDiscord(clientID, path)
		if err == nil {
			return r, nil
		}
		errs = append(errs, err)
	}
	if len(errs) == 1 {
		return nil, errs[0]
	}
	return nil, fmt.Errorf("%w (and %d more socket(s))", errs[0], len(errs)-1)
}

func dialDiscord(clientID, path string) (*Client, error) {
	conn, err := net.DialTimeout("unix", path, 2*time.Second)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	r := &Client{
		clientID: clientID,
		Socket:   path,
		conn:     conn,
		br:       bufio.NewReader(conn),
		bw:       bufio.NewWriter(conn),
	}
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	if err := r.handshake(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	_ = conn.SetDeadline(time.Time{})
	return r, nil
}

func (r *Client) handshake() error {
	if err := r.writeFrame(opHandshake, map[string]any{"v": 1, "client_id": r.clientID}); err != nil {
		return err
	}
	for {
		op, payload, err := r.readFrame()
		if err != nil {
			return err
		}
		switch op {
		case opPing:
			if err := r.writeFrame(opPong, json.RawMessage(payload)); err != nil {
				return err
			}
		case opClose:
			return fmt.Errorf("Discord closed the connection: %s", rpcErrorMessage(payload))
		case opFrame:
			var frame struct {
				Cmd  string          `json:"cmd"`
				Evt  string          `json:"evt"`
				Data json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(payload, &frame); err != nil {
				return fmt.Errorf("bad Discord frame: %w", err)
			}
			switch frame.Evt {
			case "READY":
				return nil
			case "ERROR":
				return fmt.Errorf("Discord rejected the activity: %s", rpcErrorMessage(frame.Data))
			}
		}
	}
}

func rpcErrorMessage(payload []byte) string {
	var e struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(payload, &e); err != nil {
		return string(payload)
	}
	if e.Message == "" {
		e.Message = "unknown error"
	}
	return fmt.Sprintf("%s (code %d)", e.Message, e.Code)
}

// SetActivity publishes the presence. A nil activity clears it. Discord answers
// with the stored activity or an error, so wait for that reply to surface
// rejections instead of leaving them unread on the socket.
func (r *Client) SetActivity(act *activity.Activity) error {
	args := struct {
		PID      int                `json:"pid"`
		Activity *activity.Activity `json:"activity"`
	}{PID: os.Getpid(), Activity: act}

	msg := struct {
		Cmd   string `json:"cmd"`
		Args  any    `json:"args"`
		Nonce string `json:"nonce"`
	}{Cmd: "SET_ACTIVITY", Args: args, Nonce: newNonce()}
	if err := r.writeFrame(opFrame, msg); err != nil {
		return err
	}
	return r.readReply()
}

// readReply consumes Discord's answer to SET_ACTIVITY. A client that never
// replies is treated as accepting the update.
func (r *Client) readReply() error {
	_ = r.conn.SetReadDeadline(time.Now().Add(time.Second))
	defer r.conn.SetReadDeadline(time.Time{})
	for {
		op, payload, err := r.readFrame()
		if err != nil {
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				return nil
			}
			return err
		}
		switch op {
		case opPing:
			if err := r.writeFrame(opPong, json.RawMessage(payload)); err != nil {
				return err
			}
		case opClose:
			return fmt.Errorf("Discord closed the connection: %s", rpcErrorMessage(payload))
		case opFrame:
			var frame struct {
				Evt  string          `json:"evt"`
				Data json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(payload, &frame); err != nil {
				return nil
			}
			if frame.Evt == "ERROR" {
				return fmt.Errorf("Discord rejected the activity: %s", rpcErrorMessage(frame.Data))
			}
			return nil
		}
	}
}

func (r *Client) Close() {
	if r.conn != nil {
		_ = r.conn.Close()
		r.conn = nil
	}
}

func (r *Client) writeFrame(op int32, v any) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var header [8]byte
	binary.LittleEndian.PutUint32(header[0:4], uint32(op))
	binary.LittleEndian.PutUint32(header[4:8], uint32(len(payload)))
	if _, err := r.bw.Write(header[:]); err != nil {
		return err
	}
	if _, err := r.bw.Write(payload); err != nil {
		return err
	}
	return r.bw.Flush()
}

func (r *Client) readFrame() (int32, []byte, error) {
	var header [8]byte
	if _, err := io.ReadFull(r.br, header[:]); err != nil {
		return 0, nil, err
	}
	op := int32(binary.LittleEndian.Uint32(header[0:4]))
	size := binary.LittleEndian.Uint32(header[4:8])
	if size > 1<<20 {
		return 0, nil, fmt.Errorf("Discord frame too large: %d bytes", size)
	}
	payload := make([]byte, size)
	if _, err := io.ReadFull(r.br, payload); err != nil {
		return 0, nil, err
	}
	return op, payload, nil
}

func newNonce() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

// discoverSockets lists Discord IPC sockets from native, Flatpak, Snap and
// Vesktop installations.
func discoverSockets() []string {
	if p := os.Getenv("DISCORD_IPC_PATH"); p != "" {
		return []string{p}
	}

	seen := map[string]bool{}
	var paths []string
	add := func(pattern string) {
		matches, _ := filepath.Glob(pattern)
		sort.Strings(matches)
		for _, m := range matches {
			if !seen[m] {
				seen[m] = true
				paths = append(paths, m)
			}
		}
	}

	if rt := os.Getenv("XDG_RUNTIME_DIR"); rt != "" {
		add(filepath.Join(rt, "discord-ipc-*"))
		add(filepath.Join(rt, "app", "*", "discord-ipc-*"))
		add(filepath.Join(rt, "snap.*", "discord-ipc-*"))
	}
	add("/tmp/discord-ipc-*")
	if tmp := os.Getenv("TMPDIR"); tmp != "" {
		add(filepath.Join(tmp, "discord-ipc-*"))
	}
	return paths
}
