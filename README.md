# Go Maps

Code examples from **Go Tutorial for Beginners #10 - Maps**

## Contents

- `map_basics.go` - Creating, accessing, adding, and updating maps
- `map_exists.go` - The comma-ok idiom for safe access
- `map_delete_iterate.go` - Deleting keys and iterating
- `map_make.go` - Make function and maps with struct values

## Running the Examples

```bash
go run map_basics.go
go run map_exists.go
go run map_delete_iterate.go
go run map_make.go
```

## Key Concepts

### Create a Map
```go
ages := map[string]int{
    "Alice": 25,
    "Bob":   30,
}
```

### Access and Update
```go
fmt.Println(ages["Alice"]) // 25
ages["Carol"] = 28         // add
ages["Alice"] = 26         // update
```

### Comma-Ok Idiom
```go
// Check if key exists
age, exists := ages["Dave"]
if exists {
    fmt.Println(age)
} else {
    fmt.Println("Not found")
}
```

### Delete and Iterate
```go
delete(ages, "Bob")

for name, age := range ages {
    fmt.Printf("%s: %d\n", name, age)
}
```

### Make Empty Map
```go
scores := make(map[string]int)
scores["Math"] = 95
```

### Maps with Structs
```go
type Person struct {
    Name string
    Age  int
}

people := map[string]Person{
    "alice": {Name: "Alice", Age: 25},
}
```

## Watch the Tutorial

[Go Tutorial for Beginners #10 - Maps](https://youtube.com/@CelesteAI)

## License

MIT
