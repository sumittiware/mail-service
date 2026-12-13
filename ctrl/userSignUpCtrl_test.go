package ctrl

import (
	"strings"
	"testing"
)

func TestValidate_EmptyEmail(t *testing.T) {
	f := &UserSignUpFlow{
		RequestBody: UserSignUpRequestBody{
			Email:     "",
			Password:  "password123",
			FirstName: "John",
			LastName:  "Doe",
		},
	}
	err := f.validate()
	if err == nil {
		t.Fatal("expected validate to return an error for empty email")
	}
	if !strings.Contains(err.Error(), "email") {
		t.Fatalf("expected error to mention email, got: %v", err)
	}
}

func TestValidate_InvalidEmailFormat(t *testing.T) {
	f := &UserSignUpFlow{
		RequestBody: UserSignUpRequestBody{
			Email:     "not-an-email",
			Password:  "password123",
			FirstName: "John",
			LastName:  "Doe",
		},
	}
	err := f.validate()
	if err == nil {
		t.Fatal("expected validate to return an error for invalid email format")
	}
	if !strings.Contains(err.Error(), "email") {
		t.Fatalf("expected error to mention invalid email address, got: %v", err)
	}
}

func TestValidate_ShortPassword(t *testing.T) {
	f := &UserSignUpFlow{
		RequestBody: UserSignUpRequestBody{
			Email:     "john@example.com",
			Password:  "short12",
			FirstName: "John",
			LastName:  "Doe",
		},
	}
	err := f.validate()
	if err == nil {
		t.Fatal("expected validate to return an error for short password")
	}
	if !strings.Contains(err.Error(), "password") {
		t.Fatalf("expected error to mention minimum password length, got: %v", err)
	}
}

func TestValidate_BlankFirstName(t *testing.T) {
	f := &UserSignUpFlow{
		RequestBody: UserSignUpRequestBody{
			Email:     "john@example.com",
			Password:  "password123",
			FirstName: "   ",
			LastName:  "Doe",
		},
	}
	err := f.validate()
	if err == nil {
		t.Fatal("expected validate to return an error for blank first name")
	}
	if !strings.Contains(err.Error(), "first name") {
		t.Fatalf("expected error to mention first name, got: %v", err)
	}
}

func TestValidate_BlankLastName(t *testing.T) {
	f := &UserSignUpFlow{
		RequestBody: UserSignUpRequestBody{
			Email:     "john@example.com",
			Password:  "password123",
			FirstName: "John",
			LastName:  "  ",
		},
	}
	err := f.validate()
	if err == nil {
		t.Fatal("expected validate to return an error for blank last name")
	}
	if !strings.Contains(err.Error(), "last name") {
		t.Fatalf("expected error to mention last name, got: %v", err)
	}
}

func TestValidate_ValidRequest(t *testing.T) {
	f := &UserSignUpFlow{
		RequestBody: UserSignUpRequestBody{
			Email:     "john@example.com",
			Password:  "password123",
			FirstName: "John",
			LastName:  "Doe",
		},
	}
	err := f.validate()
	if err != nil {
		t.Fatalf("expected validate to return nil for valid request, got: %v", err)
	}
}
