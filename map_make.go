package main

import "fmt"

// Person struct for map values
type Person struct {
  Name string
  Age  int
  City string
}

func main() {
  // Create empty map with make
  scores := make(map[string]int)
  fmt.Println("Empty map:", scores)
  fmt.Println("Length:", len(scores))

  // Add values to empty map
  scores["Math"] = 95
  scores["English"] = 88
  fmt.Println("After adding:", scores)

  // make vs literal for empty map
  var nilMap map[string]int
  literalMap := map[string]int{}
  madeMap := make(map[string]int)

  fmt.Println("\nnil vs empty:")
  fmt.Println("nilMap == nil:", nilMap == nil)
  fmt.Println("literalMap == nil:", literalMap == nil)
  fmt.Println("madeMap == nil:", madeMap == nil)

  fmt.Println("\nMap with struct values:")
  people := map[string]Person{
    "alice": {Name: "Alice", Age: 25, City: "NYC"},
    "bob":   {Name: "Bob", Age: 30, City: "LA"},
  }

  for id, person := range people {
    fmt.Printf("  %s: %s, %d, %s\n", id, person.Name, person.Age, person.City)
  }
}
