// Copyright 2026 Matt Joiner.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
// implied. See the License for the specific language governing
// permissions and limitations under the License.

package aug_test

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/ajwerner/btree/aug"
)

// BenchmarkBuild measures building a map with a comparison function from
// empty, with keys inserted in ascending order (every insert lands at the
// end of the rightmost leaf) and in random order.
func BenchmarkBuild(b *testing.B) {
	for _, degree := range []int{aug.DefaultDegree, 64} {
		benchBuild(b, degree)
	}
}

func benchBuild(b *testing.B, degree int) {
	for _, n := range []int{100, 10_000} {
		asc := make([]int, n)
		for i := range asc {
			asc[i] = i
		}
		rnd := rand.New(rand.NewPCG(1, 2)).Perm(n)
		for _, order := range []struct {
			name string
			keys []int
		}{{"Ascending", asc}, {"Random", rnd}} {
			b.Run(fmt.Sprintf("degree=%d/%s/n=%d", degree, order.name, n), func(b *testing.B) {
				for b.Loop() {
					m := aug.New[int, int, struct{}](cmp.Compare[int], nil, aug.WithDegree(degree))
					for _, k := range order.keys {
						m.Upsert(k, k)
					}
				}
			})
		}
	}
}
