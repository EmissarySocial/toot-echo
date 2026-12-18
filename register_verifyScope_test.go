package tootecho

import "testing"

// TestVerifyScope covers a scope by its own name or its real parent, and never by a bare "admin"
func TestVerifyScope(t *testing.T) {

	cases := []struct {
		present  []string
		required string
		allowed  bool
	}{
		{[]string{"read"}, "read:accounts", true},
		{[]string{"write"}, "write:statuses", true},
		{[]string{"read:accounts"}, "read:accounts", true},
		{[]string{"read"}, "write:statuses", false},
		{[]string{"admin:read"}, "admin:read:accounts", true},
		{[]string{"admin:write"}, "admin:write:reports", true},
		{[]string{"admin:read"}, "admin:write:accounts", false},
		{[]string{"admin"}, "admin:read:accounts", false},
		{[]string{"admin"}, "admin:write", false},
		{[]string{"read"}, "admin:read:accounts", false},
		{nil, "", true},
		{nil, "*", true},
	}

	for _, each := range cases {
		if got := verifyScope(each.present, each.required); got != each.allowed {
			t.Errorf("verifyScope(%v, %q) = %v, want %v", each.present, each.required, got, each.allowed)
		}
	}
}
