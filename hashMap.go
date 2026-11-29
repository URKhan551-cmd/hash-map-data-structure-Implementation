package main

import fmt

func hashString(input string) uint32{
// unit32 gives us fixed-width unsigned 32 bit arithmetic 
  var hash uint32 = 0

  // same multiplier as js implementation
  const primeNum uint32 = 31

  for i := 0; i< len(input); i++ {
   // convert the curent byte into uint32
    currentByte := uint32(input[i])

    hash = hash * primeNum + currentByte
  }

  return hash
}

func main(){
  fmt.Println(hashString("Khann"))
  fmt.Println(hashString("UMAIR"))
}

// uint32  unsigned integer overflow in GO is defined to wrap around modulo 2^32.
// same as 32-bit arithmetic behaviour. in javascript

