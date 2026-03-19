package main

import "testing"

func TestEvalInt(t *testing.T) {
	tests := []struct {
		name    string
		a       int
		op      string
		b       int
		want    int
		wantErr bool
	}{
		{"add", 2, "+", 3, 5, false},
		{"sub", 7, "-", 10, -3, false},
		{"mul", 4, "*", 5, 20, false},
		{"div", 9, "/", 2, 4, false},
		{"pow", 2, "^", 3, 8, false},
		{"pow_zero_exp", 5, "^", 0, 1, false},
		{"pow_zero_zero", 0, "^", 0, 1, false},
		{"pow_neg_base_odd", -2, "^", 3, -8, false},
		{"pow_neg_base_even", -2, "^", 4, 16, false},
		{"pow_neg_exp", 2, "^", -1, 0, true},
		{"pow_overflow", int(^uint(0) >> 1), "^", 2, 0, true},
		{"div_by_zero", 9, "/", 0, 0, true},
		{"bad_op", 1, "%", 2, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := evalInt(tt.a, tt.op, tt.b)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("got=%d want=%d", got, tt.want)
			}
		})
	}
}
