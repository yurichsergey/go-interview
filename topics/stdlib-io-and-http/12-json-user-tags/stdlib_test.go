package exercise

import "testing"

func TestEncodeUser(t *testing.T) {
	b, err := EncodeUser(User{Name: "ann", Age: 30})
	if err != nil {
		t.Fatalf("EncodeUser() error = %v", err)
	}
	// Email is empty, so omitempty leaves it out.
	if got, want := string(b), `{"name":"ann","age":30}`; got != want {
		t.Errorf("EncodeUser() = %s, want %s", got, want)
	}
}

func TestEncodeUserKeepsEmail(t *testing.T) {
	b, err := EncodeUser(User{Name: "bo", Email: "bo@example.com", Age: 5})
	if err != nil {
		t.Fatalf("EncodeUser() error = %v", err)
	}
	if got, want := string(b), `{"name":"bo","email":"bo@example.com","age":5}`; got != want {
		t.Errorf("EncodeUser() = %s, want %s", got, want)
	}
}

func TestDecodeUser(t *testing.T) {
	u, err := DecodeUser([]byte(`{"name":"cy","email":"cy@x.io","age":41}`))
	if err != nil {
		t.Fatalf("DecodeUser() error = %v", err)
	}
	if u != (User{Name: "cy", Email: "cy@x.io", Age: 41}) {
		t.Errorf("DecodeUser() = %+v, want Name cy, Email cy@x.io, Age 41", u)
	}
}

func TestDecodeUserBadJSON(t *testing.T) {
	if _, err := DecodeUser([]byte(`{"name":`)); err == nil {
		t.Error("DecodeUser of broken JSON returned nil error")
	}
}
