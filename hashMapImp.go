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
  size int
}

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



