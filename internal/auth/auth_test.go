package auth

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAuth(t *testing.T) {
	tests := map[string]struct {
		input string
		want  bool
	}{
		"simple":    {input: "12345678", want: true},
		"hard_pass": {input: "73DhyfE_543%^fhyw!2", want: true},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			hash, err := HashPassword(tc.input)
			if err != nil {
				t.Fatalf("error hashing pass")
			}
			got, err := CheckPasswordHash(tc.input, hash)
			if err != nil {
				t.Fatalf("error checking pass")
			}

			if !reflect.DeepEqual(tc.want, got) {
				t.Fatalf("expected: %v, got: %v", tc.want, got)
			}
		})
	}
}


func TestJWT(t *testing.T) {
	tests := map[string]struct {
		makeTokenSecret string
		valTokenSecret string
		expiresIn time.Duration
		want bool
	} {
		"simple": {makeTokenSecret: "secretKey", valTokenSecret: "secretKey", expiresIn: time.Second, want: true},
		"diferent_secrets": {makeTokenSecret: "secretKey", valTokenSecret: "notSecretKey", expiresIn: time.Second, want: false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			id := uuid.New()
			singedToken, err := MakeJWT(id, tc.makeTokenSecret, tc.expiresIn)
			if err != nil {
				t.Fatalf("error singing token")
			}

			extractedID, err := ValidateJWT(singedToken, tc.valTokenSecret)
			if err != nil {
				t.Fatalf("error validating token")
			}

			got := id == extractedID

			if !reflect.DeepEqual(tc.want, got) {
				t.Fatalf("expected: %v, got: %v", tc.want, got)
			}
		})
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := map[string]struct {
		input http.Header
		want string
	} {
		"simple": {input: http.Header{"Authorization": []string{"Bearer token"}}, want: "token"},
		"without_prefix": {input: http.Header{"Authorization": []string{"without prefix token"}}, want: ""},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := GetBearerToken(tc.input)
			if err != nil {
				t.Logf("error getting the header %s", err.Error())
			}

			if !reflect.DeepEqual(tc.want, got) {
				t.Fatalf("expected: %v, got: %v", tc.want, got)
			}
		})
	}
}
