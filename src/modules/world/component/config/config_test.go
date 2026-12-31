package config

import "testing"

func TestGetParamCommentsReturnsCopy(t *testing.T) {
	c := New()
	c.SetParamComment("key", "original")
	comments := c.GetParamComments()
	comments["key"] = "changed"
	if got := c.GetParamComment("key"); got != "original" {
		t.Fatalf("internal comment changed to %q", got)
	}
	c.SetParamComment("key", "updated")
	if comments["key"] != "changed" {
		t.Fatal("returned comments share the internal map")
	}
}
