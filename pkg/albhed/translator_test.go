package albhed_test

import (
	"testing"

	"github.com/Shuddown/albhed-translator/pkg/albhed"
)

func TestTranslate(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		from  albhed.Lang
		to    albhed.Lang
		want  string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := albhed.Translate(tt.input, tt.from, tt.to)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("Translate() = %v, want %v", got, tt.want)
			}
		})
	}
}
