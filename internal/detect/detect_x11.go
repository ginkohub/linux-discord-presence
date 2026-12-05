package detect

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	"github.com/ginkohub/linux-discord-presence/internal/activity"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// x11Detector reads EWMH properties directly over the X11 protocol, so it does
// not depend on xprop, xdotool or wmctrl.
type x11Detector struct {
	conn  *xgb.Conn
	root  xproto.Window
	atoms map[string]xproto.Atom
}

func newX11Detector() (*x11Detector, error) {
	d := &x11Detector{atoms: map[string]xproto.Atom{}}
	if err := d.connect(); err != nil {
		return nil, err
	}
	return d, nil
}

func (d *x11Detector) connect() error {
	conn, err := xgb.NewConn()
	if err != nil {
		return fmt.Errorf("connect to X11: %w", err)
	}
	d.conn = conn
	d.root = xproto.Setup(conn).DefaultScreen(conn).Root
	return nil
}

func (d *x11Detector) Name() string { return "x11 (_NET_ACTIVE_WINDOW)" }

func (d *x11Detector) reset() {
	if d.conn != nil {
		d.conn.Close()
		d.conn = nil
	}
	// Atom IDs belong to the X server, so drop them with the connection.
	d.atoms = map[string]xproto.Atom{}
}

func (d *x11Detector) atom(name string) xproto.Atom {
	if a, ok := d.atoms[name]; ok {
		return a
	}
	reply, err := xproto.InternAtom(d.conn, true, uint16(len(name)), name).Reply()
	if err != nil {
		return 0
	}
	d.atoms[name] = reply.Atom
	return reply.Atom
}

// property returns the raw value. Missing properties yield nil without error.
func (d *x11Detector) property(win xproto.Window, name string, words uint32) []byte {
	atom := d.atom(name)
	if atom == 0 {
		return nil
	}
	reply, err := xproto.GetProperty(d.conn, false, win, atom, xproto.GetPropertyTypeAny, 0, words).Reply()
	if err != nil || reply.Format == 0 {
		return nil
	}
	return reply.Value
}

func (d *x11Detector) Active() (activity.Window, error) {
	if d.conn == nil {
		if err := d.connect(); err != nil {
			return activity.Window{}, err
		}
	}

	// Only a failure here means the X connection itself is in trouble. Most
	// other lookups can fail because the focused window just disappeared.
	data, err := d.rootProperty()
	if err != nil {
		d.reset()
		return activity.Window{}, err
	}
	if len(data) < 4 {
		return activity.Window{}, ErrNoWindow
	}
	wid := xproto.Window(binary.LittleEndian.Uint32(data))
	if wid == 0 {
		return activity.Window{}, ErrNoWindow
	}

	title := string(d.property(wid, "_NET_WM_NAME", 1024))
	if title == "" {
		title = string(d.property(wid, "WM_NAME", 1024))
	}

	app := ""
	if rawClass := d.property(wid, "WM_CLASS", 256); len(rawClass) > 0 {
		parts := strings.Split(string(rawClass), "\x00")
		for i := len(parts) - 1; i >= 0; i-- {
			if p := strings.TrimSpace(parts[i]); p != "" {
				app = p
				break
			}
		}
	}

	pid := 0
	if rawPID := d.property(wid, "_NET_WM_PID", 1); len(rawPID) >= 4 {
		pid = int(binary.LittleEndian.Uint32(rawPID))
	}

	if app == "" && title == "" {
		return activity.Window{}, ErrNoWindow
	}
	return activity.Window{App: app, Title: title, PID: pid}, nil
}

func (d *x11Detector) rootProperty() ([]byte, error) {
	atom := d.atom("_NET_ACTIVE_WINDOW")
	if atom == 0 {
		return nil, errors.New("this window manager does not advertise _NET_ACTIVE_WINDOW")
	}
	reply, err := xproto.GetProperty(d.conn, false, d.root, atom, xproto.GetPropertyTypeAny, 0, 1).Reply()
	if err != nil {
		return nil, fmt.Errorf("read _NET_ACTIVE_WINDOW: %w", err)
	}
	if reply.Format == 0 {
		return nil, nil
	}
	return reply.Value, nil
}
