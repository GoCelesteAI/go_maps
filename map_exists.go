package main

import "fmt"

func main() {
  scores := map[string]int{
    "Math":    95,
    "English": 88,
    "Science": 92,
  }

  // The comma-ok idiom
  score, exists := scores["Math"]
  if exists {
    fmt.Println("Math score:", score)
  } else {
    fmt.Println("Math not found")
  }

  // Check for non-existent key
  score, exists = scores["History"]
  if exists {
    fmt.Println("History score:", score)
  } else {
    fmt.Println("History not found")
  }

  // Why this matters: zero value ambiguity
  grades := map[string]int{
    "Alice": 0,
  }

  fmt.Println("\nZero value ambiguity:")
  fmt.Println("grades[Alice]:", grades["Alice"])
  fmt.Println("grades[Bob]:", grades["Bob"])

  // With comma-ok, we can distinguish
  _, aliceExists := grades["Alice"]
  _, bobExists := grades["Bob"]
  fmt.Println("Alice exists:", aliceExists)
  fmt.Println("Bob exists:", bobExists)
}
