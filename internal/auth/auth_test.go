package auth

import (
	"reflect"
	"testing"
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
