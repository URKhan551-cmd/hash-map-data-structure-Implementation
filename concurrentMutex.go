// Concurrency: what happens when multiple execution contexts access the same map?
// This is particularly important because you are learning both Node.js and Go.
// The two languages have different concurrency models, but the underlying problem is similar:
// What happens when multiple execution contexts access shared mutable state?
// 7.1 The dangerous scenario
// Suppose two operations modify the same HashMap.
// Shared HashMap
//      |
//      +---- Goroutine A: Set("apple", "red")
//      |
//      +---- Goroutine B: Delete("banana")


// If these operations modify the bucket array, linked-list pointers or size counter concurrently, they may interfere with each other.

// Possible consequences:
// - Lost updates.
// - Incorrect size.
// - Broken linked-list connections.
// - Reads observing inconsistent state.
// - Data races.
// Let's look at a more specific example.

// Suppose a bucket contains:
// A → B → C
// Goroutine A deletes B.   It needs to perform:  A.next = C
// At the same time, another goroutine might be traversing or modifying that chain.

// Without synchronization, the program has no safe coordination for these operations.


// // GO protect hashMap with mutex
// we can add READ and WRITE  mutex
import "sync"
type HashMap struct {
  mu         sync.RWMutex
  buckets    []*Node
  capacity   int
  loadFactor float64
  size       int
}

// READ
func (h *HashMap) Get(key string) (string, bool) {
  h.mu.RLock()
  defer h.mu.RUnlock()

  // hash key
  // calculate bucket index
  // traverse chain
  // return result
}

// WRITE
func (h *HashMap) Set(key, value string) {
  h.mu.Lock()
  defer h.muUnlock()

  // find existing key
  // update if present
  // itherwise insert
  // resize if required.
}

// DELETE
func (h *HashMap) Delete(key string) bool {
  h.mu.Lock()
  defer h.mu.Unlock()

  // find and unlink the node
  // update the soize
  // return whether deletion occureed.
}

// What is the difference between RLock() and Lock()?
// Lock	Purpose
// RLock()	Shared read lock
// RUnlock()	Release read lock
// Lock()	Exclusive write lock
// Unlock()	Release write lock

// Multiple goroutines can hold read locks simultaneously.
// But an exclusive write lock prevents other readers and writers from entering the protected critical section.

// Why must resizing happen under the write lock?
// Consider:
// Old buckets: capacity 16
// New buckets: capacity 32
// During resizing, we are migrating entries.
// If another goroutine reads the map halfway through migration, it may inspect a partially updated structure.

// Our simplest safe design is:
func (h *HashMap) Set(key, value string) {
    h.mu.Lock()
    defer h.mu.Unlock()

    // Complete insertion and any resize
    // before releasing the lock.
}
// The resize must finish before another operation accesses the map.
// This is a basic example of maintaining an invariant under synchronization.


// Does JavaScript need a mutex?
// Ordinary synchronous JavaScript running in one event-loop thread does not have two JavaScript callbacks executing simultaneously on that same thread.

// A synchronous call such as:
// map.set("apple", "red");

// runs to completion before another callback executes on that event loop.

// But JavaScript can have multiple workers.

// For example:
// - Node.js worker threads.
// - Web Workers.
// - Shared memory through SharedArrayBuffer and Atomics.
// Each worker normally has its own JavaScript execution context. A regular JavaScript Map is not automatically a shared concurrent map across workers.
// If you introduce shared mutable memory or a shared data structure implemented over shared memory, synchronization becomes necessary.
// Do not conclude that JavaScript never has concurrency problems. It has different concurrency boundaries and synchronization requirements.

