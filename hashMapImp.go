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

func newHashMap (capacity int) *HashMap {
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
  
}

func main(){
  
}
