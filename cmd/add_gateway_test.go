package cmd

import (
	"reflect"
	"testing"
)

func TestNormalizeMethods(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"trims spaces", []string{" credit_card ", "bank_transfer"}, []string{"credit_card", "bank_transfer"}},
		{"drops empty entries", []string{"", " ", "credit_card"}, []string{"credit_card"}},
		{"de-duplicates preserving order", []string{"credit_card", "credit_card", "carrier"}, []string{"credit_card", "carrier"}},
		{"all empty yields empty", []string{"", " ", "  "}, []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeMethods(tc.in)
			if len(got) == 0 && len(tc.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("normalizeMethods(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
