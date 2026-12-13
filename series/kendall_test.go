// SPDX-FileCopyrightText: 2026 Woodstock K.K.
//
// SPDX-License-Identifier: AGPL-3.0-only

package series

import (
	"math"
	"testing"
)

func buildQueue(vals []float64) *Queue {
	q := NewQueue(len(vals))
	for _, v := range vals {
		q.Update(v)
	}
	return q
}

func TestKendallTauB(t *testing.T) {
	cases := []struct {
		name string
		a, b []float64
		want float64
	}{
		{"identical with ties", []float64{1, 1, 2, 2}, []float64{1, 1, 2, 2}, 1.0},
		{"all tied", []float64{5, 5, 5, 5}, []float64{5, 5, 5, 5}, 0.0},
		{"anti correlated no ties", []float64{1, 2, 3, 4}, []float64{4, 3, 2, 1}, -1.0},
		{"correlated no ties", []float64{1, 2, 3, 4}, []float64{1, 2, 3, 4}, 1.0},
		{"mixed ties", []float64{1, 2, 2, 3}, []float64{1, 2, 3, 3}, 0.8},
		{"partial ties a", []float64{1, 1, 1, 2}, []float64{1, 2, 3, 4}, math.Sqrt(0.5)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Kendall(buildQueue(tc.a), buildQueue(tc.b), len(tc.a))
			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("Kendall(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}
