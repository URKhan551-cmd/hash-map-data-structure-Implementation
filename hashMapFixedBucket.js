// set()  insert or update
// get()  retrieve the entry
// has() is it there or not look after
// delete() remove entry

class Node {
  constructor (key, value){
    this.key = key;
    this.value = value;
    this.next = null;
  }
}

class HashMap {
  constructor ( capacity = 16 ){
    if(!Number.isInteger(capacity) || capacity <= 0){
      throw new RangeError("Capacity must be a positive integer");
    }

    this.buckets = new Array(capacity).fill(null);
    this.capacity = capacity;
    this._size = 0;
  }


  // here we convert the string key into 32bit hash  method()
  hash(key){
    if(typeof key !== "string"){
      throw new TypeError("Keys must be string");
    }

    const bytes = new TextEncoder().encode(key);

    let hashCode = 0;

    for(const byte of bytes){
      hashCode = (Math.imul(hashCode, 31) + byte) >>> 0;
    }

    return hashCode;
  }


  // getIndex method convert a hash into valid bucket index
  getIndex(key){
    return this.hash(key) % this.capacity;
  }

  // insert a new entry to an existing one 
  set(key, value){
    const index = this.getIndex(key);
    let current = this.buckets[index];

    // search the bucket for an existing key
    while(current !== null){
      if(current.key === key){
        current.value = value;
        return;
      }

      current = current.next;
    }

    // no existing key: insert a new node at the end 
    const newNode = new Node(key, value);

    newNode.next = this.buckets[index];
    this.buckets[index] = newNode;
    this._size++;
  }


  // get value by key
  get(key){
    const index = this.getIndex(key);
    let current = this.buckets[index];

    while(current !== null){
      if(current.key === key){
        return current.value;
      }

      current = current.next;
    }

    return undefined;
  }

  // determine whetehr a key exists
  has(key){
    const index = this.getIndex(key);
    let current = this.buckets[index];

    while(current !== null){
      if(current.key === key){
        return true;
      }
      current = current.next;
    }
    return false;
  }


  // remove a node without breaking the Linked list
  delete(key){
    const index = this.getIndex(key);
    let current = this.buckets[index];
    let previous = null;

    while(current !== null){
      if(current.key === key){
        if(previous === null){
          this.buckets[index] = current.next;
        } else {
          previous.next = current.next;
        }

        this._size--;
        return true;
      }

      previous = current;
      current = current.next;
    }
    return false;
    
  }

  get size() {
    return this._size;
  }

  // keys() resopnsible to return every key
  keys(){
    const result = [];

    for(let i=0; i < this.buckets.length; i++){
      let current = this.buckets[i];

      while(current !== null){
        result.push(current.key);
        current = current.next;
      }
      
    }

    return result;
  }



//   values() extract values.
  values(){
   const result = [];

    for(let i=0; i<this.buckets.length; i++){
      let current = this.buckets[i];

      while(current !== null){
        result.push(current.value);
        current = current.next;
      }
    }

    return result;
  }

  // entries() key and values bith in return
  entries(){
    const result = [];
    for(let i=0; i< this.buckets.length; i++){
      let current = this.buckets[i];

      while(current !== null ){
        result.push([current.key, current.value]);

        current = current.next;
      }
    }

    return result;
  }


  // clear()  we want to remove every entry
  // straghtforward approach  s to create fresh bucket aray.
  
  clear(){
    this.buckets = Array(this.capacity).fill(null);
    this._size = 0;
  }
  

  
}

// constructor is here for allocating an Buclet Array
// buckets is an actual storage structure
// capacity stores the nu,bers of available buckets whicbh is 16 here
// size is actually count the nu,ber of key value pairs not buckets


// AT BUCKET 0(nodes) -> all shares one bucket
// Umair
// uzair
// kahnn
// currentSize capacity = 1
// all three entries occupy the same bucket we can still retrieve each independently because we compare original keys

// CORRECTNESS REQUIREMENT OF SEPERATE CHAINING.

const map = new HashMap(1);

map.set("Umair", "Engineer");
map.set("kahnn", "developer");
map.set("Uzair", "designer");

console.log(map.size);  // 3

console.log(map.get("Umair"));  // engineer
console.log(map.get("kahnn"));  // develoepr
console.log(map.get("Uzair")); // Designer

console.log(map.has("Umair"));  // true
map.set("Umair", "Architect");

console.log(map.size);  // 3
console.log(map.get("Ali"));  // Architect

map.delete("Umair"); 

console.log(map.size);  // 2

console.log(map.has("Umair"));  // false




const map2 = new HashMap(4, 0.75);
map2.set("apple", "red");
map2.set("banana", "yellow");
map2.set("grape", "purple");

console.log(map2.size); // 3
console.log(map2.capacity) // 4

map2.set("orange", "orange");

console.log(map2.size);  // 4
console.log(map2.capacity); // 8

console.log(map.get("apple"));
console.log(map.get("orange"));


map2.set("apple", "green");

console.log(map2.size);   // 4
console.log(map2.get("apple"));  // green

map2.delete("banana");

console.log(map2.size);    // 3
console.log(map2.has("banana")); // false

// Q/A
// A HashMap has capacity 16 and load factor 0.8. At what size does it resize?
// 13 entries
// 16 × 0.8 = 12.8. The implementation resizes when size is greater than 12.8, so the 13th new entry triggers it.


// 2. Why must we rehash entries after capacity changes from 16 to 32?
// Because the modulo divisor changes the bucket indexes
// The hash code can stay identical, but hash(key) % 16 can differ from hash(key) % 32.


// 3. Why save current.next before changing current.next during migration?
// To preserve access to the remaining old chain
// Changing current.next while moving a node can otherwise break the old chain and lose access to nodes that still need migration.


// 4. A resize moves 1,000 entries. Does that mean every insertion costs O(n)?
// No, an individual triggering insertion can be O(n), but amortized insertion is O(1)
// Geometric growth means expensive migrations are spread across many insertions.

//   We replace all bucket-head references with null.

// In a normal JavaScript program, nodes that are no longer reachable can eventually be reclaimed by the garbage collector, provided nothing else references them.
// Important: clear() does not necessarily erase the node data immediately from physical memory. JavaScript garbage collection manages reclamation.
// Also, clear() preserves the existing capacity. We are emptying the map, not shrinking it.




map2.set("name", "Umair");
map2.set("language", "JavaScript");
map2.set("backend", "Go");

console.log(map2.keys());

console.log(map2.values());

console.log(map2.entries());

map2.clear();

console.log(map2.size); // 0
console.log(map2.keys()); // []
console.log(map2.values()); // []


// The keys array does not automatically receive "database".
// Why?
// Because it is a snapshot of the keys at the moment keys() was called.

// The returned array is separate from the bucket array and linked-list nodes.
// This distinction becomes important when designing collection APIs:
// - Snapshot: returns a copy of the data at a particular moment.
// - Live iterator: reads from the underlying collection as iteration progresses.
// - View: exposes a collection through another interface without necessarily copying all its contents.
// Our implementation uses snapshots because they are simple and predictable.

