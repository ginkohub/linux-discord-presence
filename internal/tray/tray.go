package tray

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/ginkohub/linux-discord-presence/internal/config"
	"github.com/godbus/dbus/v5"
)

const (
	sniPath  = dbus.ObjectPath("/StatusNotifierItem")
	menuPath = dbus.ObjectPath("/MenuBar")

	sniIface  = "org.kde.StatusNotifierItem"
	menuIface = "com.canonical.dbusmenu"
	propIface = "org.freedesktop.DBus.Properties"

	menuStatus = 1
	menuSep    = 2
	menuPause  = 3
	menuConfig = 4
	menuQuit   = 5
	menuClear  = 6
	menuFreeze = 7
)

type iconPixmap struct {
	Width  int32
	Height int32
	Data   []byte
}

type toolTip struct {
	IconName   string
	IconPixmap []iconPixmap
	Title      string
	Subtitle   string
}

type menuNode struct {
	ID         int32
	Properties map[string]dbus.Variant
	Children   []dbus.Variant
}

type groupProperty struct {
	ID         int32
	Properties map[string]dbus.Variant
}

// Tray is a StatusNotifierItem plus a DBusMenu. It is implemented directly on
// D-Bus so the program stays a static binary without GTK.
type Tray struct {
	conn       *dbus.Conn
	busName    string
	configPath string
	cancel     context.CancelFunc

	mu       sync.Mutex
	paused   bool
	cleared  bool
	frozen   bool
	clearAsk bool
	activity string
	revision uint32
	pixmaps  []iconPixmap
}

func New(configPath string, cancel context.CancelFunc) (*Tray, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}

	t := &Tray{
		conn:       conn,
		configPath: configPath,
		cancel:     cancel,
		pixmaps:    trayPixmaps(),
	}

	name := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid())
	reply, err := conn.RequestName(name, dbus.NameFlagDoNotQueue)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		name = conn.Names()[0]
	}
	t.busName = name

	exports := []struct {
		path  dbus.ObjectPath
		iface string
	}{
		{sniPath, sniIface},
		{sniPath, propIface},
		{menuPath, menuIface},
		{menuPath, propIface},
	}
	for _, ex := range exports {
		if err := conn.Export(t, ex.path, ex.iface); err != nil {
			conn.Close()
			return nil, fmt.Errorf("export %s on %s: %w", ex.iface, ex.path, err)
		}
	}

	watcher := conn.Object("org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher")
	if err := watcher.Call("org.kde.StatusNotifierWatcher.RegisterStatusNotifierItem", 0, name).Err; err != nil {
		conn.Close()
		return nil, fmt.Errorf("register with StatusNotifierWatcher: %w", err)
	}
	return t, nil
}

func (t *Tray) Close() {
	t.mu.Lock()
	name := t.busName
	t.busName = ""
	t.mu.Unlock()
	if name == "" {
		return
	}
	_, _ = t.conn.ReleaseName(name)
	t.conn.Close()
}

// Paused reports whether the user disabled presence from the tray menu.
func (t *Tray) Paused() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.paused
}

// Frozen reports whether presence should keep the activity it had when the
// user froze it, ignoring window changes.
func (t *Tray) Frozen() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.frozen
}

// TakeClear reports a pending "Clear presence" click. The request is consumed
// so one click clears once.
func (t *Tray) TakeClear() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	asked := t.clearAsk
	t.clearAsk = false
	return asked
}

// SetActivity updates the status line shown in the menu and tooltip.
func (t *Tray) SetActivity(text string) {
	t.mu.Lock()
	if text != "" {
		t.cleared = false
	}
	if t.activity == text {
		t.mu.Unlock()
		return
	}
	t.activity = text
	t.revision++
	revision := t.revision
	t.mu.Unlock()

	t.emit(menuPath, menuIface+".LayoutUpdated", revision, int32(0))
	t.emit(sniPath, sniIface+".NewToolTip")
}

func (t *Tray) emit(path dbus.ObjectPath, name string, args ...any) {
	if err := t.conn.Emit(path, name, args...); err != nil {
		log.Printf("tray: %v", err)
	}
}

func (t *Tray) togglePause() {
	t.mu.Lock()
	t.paused = !t.paused
	t.revision++
	revision := t.revision
	paused := t.paused
	t.mu.Unlock()

	t.emit(menuPath, menuIface+".LayoutUpdated", revision, int32(0))
	t.emit(sniPath, sniIface+".NewToolTip")
	state := "active"
	if paused {
		state = "paused"
	}
	log.Printf("presence %s from tray", state)
}

func (t *Tray) toggleFreeze() {
	t.mu.Lock()
	t.frozen = !t.frozen
	t.revision++
	revision := t.revision
	frozen := t.frozen
	t.mu.Unlock()

	t.emit(menuPath, menuIface+".LayoutUpdated", revision, int32(0))
	t.emit(sniPath, sniIface+".NewToolTip")
	state := "unfrozen"
	if frozen {
		state = "frozen"
	}
	log.Printf("presence %s from tray", state)
}

func (t *Tray) openConfig() {
	opener := exec.Command("xdg-open", t.configPath)
	if err := opener.Start(); err != nil {
		log.Printf("open config: %v", err)
	}
}

// requestClear asks the run loop to drop the current presence. The loop keeps
// it hidden until the focused window changes.
func (t *Tray) requestClear() {
	t.mu.Lock()
	t.clearAsk = true
	t.cleared = true
	t.revision++
	revision := t.revision
	t.mu.Unlock()

	t.emit(menuPath, menuIface+".LayoutUpdated", revision, int32(0))
	t.emit(sniPath, sniIface+".NewToolTip")
	log.Printf("presence cleared from tray")
}

func (t *Tray) quit() {
	go t.cancel()
}

// statusLabel must be called with t.mu held.
func (t *Tray) statusLabel() string {
	if t.paused {
		return "Paused"
	}
	if t.cleared {
		return "Cleared"
	}
	if t.frozen {
		if t.activity == "" {
			return "Frozen"
		}
		return truncateRunes("Frozen: "+t.activity, 64)
	}
	if t.activity == "" {
		return "No active window"
	}
	return truncateRunes(t.activity, 64)
}

// --- StatusNotifierItem ---

func (t *Tray) ContextMenu(x, y int32) *dbus.Error { return nil }
func (t *Tray) SecondaryActivate(x, y int32) *dbus.Error {
	t.openConfig()
	return nil
}
func (t *Tray) Scroll(delta int32, orientation string) *dbus.Error { return nil }

func (t *Tray) Activate(x, y int32) *dbus.Error {
	t.togglePause()
	return nil
}

func (t *Tray) sniProperties() map[string]dbus.Variant {
	t.mu.Lock()
	defer t.mu.Unlock()
	return map[string]dbus.Variant{
		"Category":            dbus.MakeVariant("ApplicationStatus"),
		"Id":                  dbus.MakeVariant(config.AppName),
		"Title":               dbus.MakeVariant("Discord Presence"),
		"Status":              dbus.MakeVariant("Active"),
		"WindowId":            dbus.MakeVariant(uint32(0)),
		"IconName":            dbus.MakeVariant("video-display"),
		"IconPixmap":          dbus.MakeVariant(t.pixmaps),
		"OverlayIconName":     dbus.MakeVariant(""),
		"OverlayIconPixmap":   dbus.MakeVariant([]iconPixmap{}),
		"AttentionIconName":   dbus.MakeVariant(""),
		"AttentionIconPixmap": dbus.MakeVariant([]iconPixmap{}),
		"AttentionMovieName":  dbus.MakeVariant(""),
		"ToolTip": dbus.MakeVariant(toolTip{
			IconName:   "video-display",
			IconPixmap: t.pixmaps,
			Title:      "Discord Presence",
			Subtitle:   t.statusLabel(),
		}),
		"ItemIsMenu": dbus.MakeVariant(false),
		"Menu":       dbus.MakeVariant(menuPath),
	}
}

// --- DBusMenu ---

func (t *Tray) menuProperties() map[string]dbus.Variant {
	return map[string]dbus.Variant{
		"Version":       dbus.MakeVariant(uint32(3)),
		"TextDirection": dbus.MakeVariant("ltr"),
		"Status":        dbus.MakeVariant("normal"),
		"IconThemePath": dbus.MakeVariant([]string{}),
	}
}

func variant(v any) dbus.Variant { return dbus.MakeVariant(v) }

func menuItem(id int32, label string, enabled bool) menuNode {
	return menuNode{
		ID: id,
		Properties: map[string]dbus.Variant{
			"label":   variant(label),
			"enabled": variant(enabled),
			"visible": variant(true),
		},
	}
}

func (t *Tray) menuLocked() menuNode {
	pauseLabel := "Pause presence"
	if t.paused {
		pauseLabel = "Resume presence"
	}
	freezeLabel := "Freeze presence"
	if t.frozen {
		freezeLabel = "Unfreeze presence"
	}
	children := []dbus.Variant{
		variant(menuItem(menuStatus, t.statusLabel(), false)),
		variant(menuNode{
			ID:         menuSep,
			Properties: map[string]dbus.Variant{"type": variant("separator")},
		}),
		variant(menuItem(menuPause, pauseLabel, true)),
		variant(menuItem(menuFreeze, freezeLabel, !t.paused)),
		variant(menuItem(menuClear, "Clear presence", !t.paused)),
		variant(menuItem(menuConfig, "Open config", true)),
		variant(menuItem(menuQuit, "Quit", true)),
	}
	return menuNode{
		ID:         0,
		Properties: map[string]dbus.Variant{"children-display": variant("submenu")},
		Children:   children,
	}
}

func (t *Tray) GetLayout(parentID int32, depth int32, names []string) (uint32, menuNode, *dbus.Error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if parentID != 0 {
		node, ok := t.allItemsLocked()[parentID]
		if !ok {
			node = menuNode{ID: parentID, Properties: map[string]dbus.Variant{}}
		}
		node.Children = nil
		return t.revision, node, nil
	}
	return t.revision, t.menuLocked(), nil
}

func (t *Tray) allItemsLocked() map[int32]menuNode {
	root := t.menuLocked()
	items := map[int32]menuNode{0: root}
	for _, child := range root.Children {
		if node, ok := child.Value().(menuNode); ok {
			items[node.ID] = node
		}
	}
	return items
}

func (t *Tray) GetGroupProperties(ids []int32, names []string) ([]groupProperty, *dbus.Error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	items := t.allItemsLocked()
	out := make([]groupProperty, 0, len(items))
	for id, node := range items {
		if len(ids) > 0 && !containsID(ids, id) {
			continue
		}
		out = append(out, groupProperty{ID: id, Properties: node.Properties})
	}
	return out, nil
}

func containsID(ids []int32, id int32) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func (t *Tray) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if node, ok := t.allItemsLocked()[id]; ok {
		if v, ok := node.Properties[name]; ok {
			return v, nil
		}
	}
	return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.InvalidArgs", []any{"unknown menu property"})
}

func (t *Tray) Event(id int32, eventID string, data dbus.Variant, timestamp uint32) *dbus.Error {
	if eventID != "clicked" {
		return nil
	}
	switch id {
	case menuPause:
		t.togglePause()
	case menuClear:
		t.requestClear()
	case menuFreeze:
		t.toggleFreeze()
	case menuConfig:
		t.openConfig()
	case menuQuit:
		t.quit()
	}
	return nil
}

func (t *Tray) EventGroup(events []struct {
	ID        int32
	EventID   string
	Data      dbus.Variant
	Timestamp uint32
}) ([]int32, *dbus.Error) {
	return nil, nil
}

func (t *Tray) AboutToShow(id int32) (bool, *dbus.Error) { return true, nil }

func (t *Tray) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	return nil, nil, nil
}

// --- org.freedesktop.DBus.Properties ---

func (t *Tray) Get(iface string, name string) (dbus.Variant, *dbus.Error) {
	props := t.propertiesFor(iface)
	if props == nil {
		return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownInterface", []any{iface})
	}
	if v, ok := props[name]; ok {
		return v, nil
	}
	return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.InvalidArgs", []any{"unknown property " + name})
}

func (t *Tray) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	props := t.propertiesFor(iface)
	if props == nil {
		return nil, dbus.NewError("org.freedesktop.DBus.Error.UnknownInterface", []any{iface})
	}
	return props, nil
}

func (t *Tray) propertiesFor(iface string) map[string]dbus.Variant {
	switch iface {
	case sniIface:
		return t.sniProperties()
	case menuIface:
		return t.menuProperties()
	default:
		return nil
	}
}

func (t *Tray) Set(iface string, name string, value dbus.Variant) *dbus.Error {
	return dbus.NewError("org.freedesktop.DBus.Error.PropertyReadOnly", []any{name})
}

// --- icon ---

// trayPixmaps draws a small monitor glyph with the Discord blurple background.
func trayPixmaps() []iconPixmap {
	const size = 64
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	bg := color.RGBA{R: 88, G: 101, B: 242, A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	const radius = 14.0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if insideRoundedRect(float64(x)+0.5, float64(y)+0.5, size, radius) {
				img.SetRGBA(x, y, bg)
			}
		}
	}

	// Monitor outline.
	fillRect(img, 14, 20, 50, 43, white)
	fillRect(img, 17, 23, 47, 40, bg)
	// Stand.
	fillRect(img, 29, 43, 35, 49, white)
	fillRect(img, 23, 49, 41, 52, white)

	bounds := img.Bounds()
	data := make([]byte, 0, bounds.Dx()*bounds.Dy()*4)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.RGBAAt(x, y)
			data = append(data, c.A, c.R, c.G, c.B)
		}
	}
	return []iconPixmap{{Width: int32(bounds.Dx()), Height: int32(bounds.Dy()), Data: data}}
}

func insideRoundedRect(x, y, size, radius float64) bool {
	if x < radius && y < radius {
		return math.Hypot(x-radius, y-radius) <= radius
	}
	if x > size-radius && y < radius {
		return math.Hypot(x-(size-radius), y-radius) <= radius
	}
	if x < radius && y > size-radius {
		return math.Hypot(x-radius, y-(size-radius)) <= radius
	}
	if x > size-radius && y > size-radius {
		return math.Hypot(x-(size-radius), y-(size-radius)) <= radius
	}
	return true
}

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return strings.TrimSpace(string(r[:max]))
}
