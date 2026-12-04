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

// BenchmarkGetCmp measures Get on a map searched with a comparison function
// (New rather than NewOrdered, whose search does not call through cmp).
func BenchmarkGetCmp(b *testing.B) {
	const n = 10_000
	p := rand.New(rand.NewPCG(1, 2)).Perm(n)
	for _, degree := range []int{aug.DefaultDegree, 64} {
		m := aug.New[int, int, struct{}](cmp.Compare[int], nil, aug.WithDegree(degree))
		for _, k := range p {
			m.Upsert(k, k)
		}
		b.Run(fmt.Sprintf("degree=%d/n=%d", degree, n), func(b *testing.B) {
			i := 0
			for b.Loop() {
				m.Get(p[i%n])
				i++
			}
		})
	}
}
