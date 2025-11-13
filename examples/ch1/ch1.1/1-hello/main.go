package main

import (
    "fmt"
    "math"
)

func calc(x int) int {
    return x * 42 // ❌ magic number
}

func main() {
    fmt.Println(calc(5))
}
