package main

import "testing"

func TestRandomPassword(t *testing.T) {
	seen := map[string]bool{}
	for range 2000 {
		password, err := randomPassword(16)
		if err != nil || len(password) != 16 || seen[password] {
			t.Fatalf("got %q, %v", password, err)
		}
		if first := password[0]; first == '-' || first == '_' || (first >= '0' && first <= '9') {
			t.Fatalf("%q does not start with a letter", password)
		}
		seen[password] = true
	}
	if _, err := randomPassword(0); err == nil {
		t.Error("a password without characters is accepted")
	}
}

func TestRedisArgs(t *testing.T) {
	for password, want := range map[string]string{
		"":     "--port 6380",
		"a$b;": "--port 6380 --requirepass a$b;",
	} {
		if got, err := redisArgs(password, 6380); err != nil || got != want {
			t.Errorf("%q: got %q, %v", password, got, err)
		}
	}
	for _, password := range []string{"a b", `a"b`, "a'b", "a*"} {
		if _, err := redisArgs(password, 6380); err == nil {
			t.Errorf("%q is accepted", password)
		}
	}
}
