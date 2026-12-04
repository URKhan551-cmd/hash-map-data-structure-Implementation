package main

import fmt 

type Node struct {
  key string
  value string
  next *Node
}


type HashMap struct {
  buckets []*Node
  capacity int
  loadFactor float64
  size int
}
// javascript stores object refrences
// Go use pointers to nodes (*Node)
// Go bucket array is a slice of node pointers( []*Node)

func NewHashMap (capacity int) *HashMap {
  if capacity <= 0 {
    capacity = 16
  }

  return &HashMap {
    buckets: make([]*Node, capacity),
    capacity: capaity,
    size: 0,
  }
}

func (m *HashMap) hash(key string) uint32 {
  var hashCode uint32 = 0
  const  prime uint32 = 31

  for i := 0; i< len(key); i++ {
    hashCode = hashCode*prime + uint32(key[i])
  }

  return hashCode
}

func (m *HashMap) getIndex(key string) int {
  return  int(m.hash(key) % uint32(m.capacity))
}


func (m *HashMap) Set(key, value string){
  index := m.getIndex(key)

  current := m.buckets[index]

  for current != nil {
    if current.key == key {
      current.value = value
      return
    }
    current = current.next
  }

  newNode := &Node{
    key: key,
    value: value,
    next: m.buckets[index],
  }

  m.buckets[index] = newNode
  m.size++
  
}



func (m *HashMap) Get(key string) (string, bool) {
  index := m.getIndex(key)

  current := m.buckets[index]

  for current != nil {
    if current.key == key {
      return current.value, true
    }

    current = current.next
  }

  return "", false
}


func (m *HashMap) Has(key string) bool {
  index := m.getIndex(key)

  current :=  m.buckets[index]

  for current != nil {
    if current.key == key {
      return true
    }

    current = current.next
  }
  return false
}

func (m *HashMap) Delete(key string) bool {
  index := m.getIndex(key)

  current := m.buckets[index]

  var previous *Node

  for current != nil {
    if current.key == key {
      if previous == nil {
        m.buckets[index] = current.next
      } else {
        previous.next = current.next
      }

      m.size--
      return true
    }

    previous = current
    current = current.next
  }

  return false
}

func (m *HashMap) Size() int {
  return m.size
}

// keys()
func (h *HashMap) Keys() []string {
  // This creates a slice with- Length: 0   - Capacity: h.size   Why allocate the capacity in advance?
// Because we know how many keys we expect to collect.
// If the map has 100 entries, we can allocate space for 100 strings immediately rather than repeatedly growing the result slice as we append.
// This is a performance optimization, not a correctness requirement.
  result := make([]string, 0, h.size)

  for i := 0; i < h.capacity; i++ {
    current := h.buckets[i]

    for current != nil {
      result = append(result, current.key)
      current = current.next
    }
  } 
  return result
}


// values() 
func (h *HashMap) Values() []string {
  result := make([]string, 0, h.size)

    for i := 0; i < h.capacity; i++ {
        current := h.buckets[i]

        for current != nil {
            result = append(result, current.value)
            current = current.next
        }
    }

    return result
}


// entries()
// First define a type representing one key-value pair:
type Entry struct {
  key string
  value string
}

func (h *HashMap) Entries() []Entry {
  result := make([]Entry, 0, h.size)

    for i := 0; i < h.capacity; i++ {
        current := h.buckets[i]

        for current != nil {
            result = append(result, Entry{
                Key:   current.key,
                Value: current.value,
            })

            current = current.next
        }
    }

    return result
}


// clear()
func (h *HashMap) Clear() {
  h.buckets = make([]*Node, h.capacity)
    h.size = 0
}
// A newly allocated slice of pointers contains zero values.
// The zero value of *Node is nil.
// Therefore, every bucket becomes empty.
// Go's garbage collector can eventually reclaim nodes that are no longer reachable, just as JavaScript's garbage collector can.

func main(){
  hm := NewHashMap(16)

  hm.Set("name", "Umaie")
  hm.Set("Language", "Go")
  hm.Set("role", "Developer")

  fmt.Println("Size:", hm.Size())

  
  value, found := hm.Get("name")

  if found {
    fmt.Println("Found:", value)
  }

  hm.Set("Ali", "Architect")

  value, found = hm.Get("Ali")
  fmt.Println(value, found)
  
  fmt.Println("Exists:", hm.Has("Language"))

  hm.Delete("role")
  fmt.Println("Size:", hm.Size())
}




// []*Node instead of []Node  why??
// our buckets array is buckets []*Node   means each bucket stores a pointer to a node.
// buckets[0] = nil
// buckets[1] = Node A -> Node B
// buckets[2] = nil
// buckets[3] = Node C
// AN empty buckets has nil pointer
// a populated bucket points to its linked list

// in each func we have (m *HashMap) mean this method receive a pointer to existing HashMap
// Set() modify the original structure without a pointer receiver a value would operate on a copy of the struct.



NATIVE MAP OF GO
users := map[string]string{
    "name":     "Umair",
    "language": "Go",
}

for key, value := range users {
    fmt.Println(key, value)
}

// Notice a few differences:
// Feature	Our JavaScript HashMap	Native JS Map	Native Go map
// Insertion order	Not guaranteed	Preserved	Not guaranteed
// Key types	Our implementation uses strings	General key types	Comparable key types
// Collision handling	Separate chaining	Runtime-managed	Runtime-managed
// Resize	We implement it	Runtime-managed	Runtime-managed
// Concurrency	Not inherently safe	Not inherently safe	Not inherently safe

// We are learning the internal mechanics, not trying to replace production collections.

// Native implementations have many additional concerns, including hash distribution, memory layout, allocation behavior and collision resistance.


// This is easy to use, but consider a map with 10 million entries.

// We allocate another array to hold all those keys.

// That creates additional memory pressure.

// An alternative is lazy iteration using a generator:

*iterateKeys() {
  for (let i = 0; i < this.buckets.length; i++) {
    let current = this.buckets[i];

    while (current !== null) {
      yield current.key;
      current = current.next;
    }
  }
}


Usage:
for (const key of map.iterateKeys()) {
  console.log(key);
}


// What changed?
// With yield, we return one key at a time instead of constructing an entire result array.
// This reduces the extra memory requirement from \(O(n)\) to approximately \(O(1)\) iterator state, excluding the consumer's own storage.
// However, this introduces another engineering question:

// What happens if the HashMap changes while the generator is running?

// For example:
// const iterator = map.iterateKeys();

// console.log(iterator.next());

// map.delete("apple");

// console.log(iterator.next());


// Our simple generator does not provide a formal guarantee about mutations during iteration.

Go's equivalent design
Go can also expose an iteration callback:
func (h *HashMap) ForEach(fn func(key, value string)) {
    for i := 0; i < h.capacity; i++ {
        current := h.buckets[i]

        for current != nil {
            fn(current.key, current.value)
            current = current.next
        }
    }
}


Usage:
hashMap.ForEach(func(key, value string) {
    fmt.Println(key, value)
})


// This avoids allocating a slice of every entry.

// But be careful: if the callback modifies the map, it may alter the linked list while traversal is running. A production API needs a documented mutation policy. With concurrency, it also needs an explicit synchronization strategy.

