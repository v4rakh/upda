package auth

import "testing"

func TestStaticUserPasswordValidator(t *testing.T) {
	v := NewStaticUserPasswordValidator(map[string]string{"alice": "secret"})

	t.Run("typed-nil pointer", func(t *testing.T) {
		// the assertion succeeds for a typed-nil, so without the nil check this dereferences and panics
		var credentials *UserCredentials

		if v.Validate(credentials) {
			t.Error("Validate() = true, want false")
		}
	})

	t.Run("unknown type", func(t *testing.T) {
		if v.Validate("alice") {
			t.Error("Validate() = true, want false")
		}
	})

	t.Run("unknown user", func(t *testing.T) {
		if v.Validate(&UserCredentials{Username: "bob", Password: "secret"}) {
			t.Error("Validate() = true, want false")
		}
	})

	t.Run("wrong password", func(t *testing.T) {
		if v.Validate(&UserCredentials{Username: "alice", Password: "wrong"}) {
			t.Error("Validate() = true, want false")
		}
	})

	t.Run("valid credentials", func(t *testing.T) {
		if !v.Validate(&UserCredentials{Username: "alice", Password: "secret"}) {
			t.Error("Validate() = false, want true")
		}
	})
}

func TestStaticUserPasswordValidatorIsPermitted(t *testing.T) {
	v := NewStaticUserPasswordValidator(map[string]string{"alice": "secret"})

	tests := []struct {
		name     string
		username string
		want     bool
	}{
		{name: "configured user", username: "alice", want: true},
		{name: "unknown user", username: "bob"},
		{name: "blank username", username: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v.IsPermitted(tt.username); got != tt.want {
				t.Errorf("IsPermitted(%q) = %v, want %v", tt.username, got, tt.want)
			}
		})
	}
}
