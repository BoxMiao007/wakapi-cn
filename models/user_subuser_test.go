package models

import "testing"

func TestUser_DisplayName(t *testing.T) {
	mainUser := &User{ID: "alice"}
	if got := mainUser.DisplayName(); got != "alice" {
		t.Fatalf("main user display name = %q, want %q", got, "alice")
	}

	subUser := &User{ID: "uuid-1", ParentID: "alice", Nickname: "编程统计"}
	if got := subUser.DisplayName(); got != "编程统计" {
		t.Fatalf("sub-user display name = %q, want %q", got, "编程统计")
	}

	// a sub-user without nickname falls back to its id
	subNoNick := &User{ID: "uuid-2", ParentID: "alice"}
	if got := subNoNick.DisplayName(); got != "uuid-2" {
		t.Fatalf("sub-user without nickname display name = %q, want %q", got, "uuid-2")
	}

	var nilUser *User
	if got := nilUser.DisplayName(); got != "" {
		t.Fatalf("nil user display name = %q, want empty", got)
	}
}

func TestUser_IsSubUser(t *testing.T) {
	if (&User{ID: "alice"}).IsSubUser() {
		t.Fatal("top-level user must not be a sub-user")
	}
	if !(&User{ID: "uuid-1", ParentID: "alice"}).IsSubUser() {
		t.Fatal("user with parent id must be a sub-user")
	}
	var nilUser *User
	if nilUser.IsSubUser() {
		t.Fatal("nil user must not be a sub-user")
	}
}
