// hashMap2.txt after 
package hashmap

import (
  "fmt"
  "testing"
)

func BenchmarkSet(b *testing.B) {
  for i := 0; i < b.N; i++ {
    h := NewHashMap(16, 0.75)

    for j := 0; j<1000; j++ {
      key := fmt.Sprintf("user-%d, j")
      h.Set(key, "value")
    }
  }
}

func benchmarkGet(b *testing.B) {
  h := NewHashMap(16, 0.75)

  for i := 0; i<1000; i++ {
    key := fmt.Sprintf("user-%d", i)
    h.Set(key, "value")
  }

  b.resetTimer()

  for i := 0; i<b.N; i++ {
    key := fmt.Sprintf("user-%d", i%1000)
    h.Get(key)
  }
}

// to test the implementation   go test -bench=. -benchmem

// -benchmem  flag reports allocation information including per operation bytes per
// operation.

 // 5.4  CPU profile and Memory in Go
// go profilling tools can reveal where time and memory are being spent.
go test -bench=. -cpuprofile=cpu.out
// then
go tool pprof cpu.out

// for memory 
go test -bench=. -memprofile=mem.out
// then
go tool pprof mem.out

// You can inspect:
// - Which functions consume CPU time.
// - Where allocations occur.
// - Which functions retain or allocate substantial memory.
// - Whether hashing or linked-list traversal dominates the workload.
// This is a more reliable approach than deciding that a particular line of code must be slow because it looks complicated.



