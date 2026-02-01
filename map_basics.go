package main

import "fmt"

func main() {
  // Create a map with initial values
  ages := map[string]int{
    "Alice": 25,
    "Bob":   30,
    "Carol": 28,
  }
  fmt.Println("Ages map:", ages)

  // Access a value by key
  aliceAge := ages["Alice"]
  fmt.Println("Alice's age:", aliceAge)

  // Access non-existent key returns zero value
  eveAge := ages["Eve"]
  fmt.Println("Eve's age (not in map):", eveAge)

  // Add a new key-value pair
  ages["Dave"] = 35
  fmt.Println("After adding Dave:", ages)

  // Update an existing value
  ages["Alice"] = 26
  fmt.Println("After updating Alice:", ages)
}
