package main

import (
	"slices"
	"testing"
)

// The views are read in the order asked for, and one that does not exist,
// the whole figure among them, is refused before anything is drawn.
func TestViewsOf(t *testing.T) {
	views, err := viewsOf("profile, face")
	if err != nil || !slices.Equal(views, []string{"profile", "face"}) {
		t.Errorf("read %v, %v", views, err)
	}

	for _, bad := range []string{"figure", "", "face,body"} {
		if _, err := viewsOf(bad); err == nil {
			t.Errorf("%q is a view", bad)
		}
	}
}
