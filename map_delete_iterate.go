package main

import "fmt"

func main() {
  fruits := map[string]int{
    "apple":  5,
    "banana": 3,
    "orange": 8,
    "grape":  12,
  }
  fmt.Println("Original map:", fruits)

  // Delete a key
  delete(fruits, "banana")
  fmt.Println("After deleting banana:", fruits)

  // Delete non-existent key (no error)
  delete(fruits, "mango")
  fmt.Println("After deleting mango (didn't exist):", fruits)

  fmt.Println("\nIterating over map:")
  for fruit, count := range fruits {
    fmt.Printf("  %s: %d\n", fruit, count)
  }

  fmt.Println("\nIteration order may vary each run!")
  for fruit := range fruits {
    fmt.Println("  -", fruit)
  }
}
