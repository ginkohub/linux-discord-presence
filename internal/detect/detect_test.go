package detect

import "testing"

func TestFindFocused(t *testing.T) {
	root := swayNode{
		Nodes: []swayNode{
			{Name: "workspace"},
			{Focused: true, Name: "editor", AppID: "code"},
		},
	}
	n := findFocused(&root)
	if n == nil || n.AppID != "code" {
		t.Fatalf("got %+v", n)
	}
}
