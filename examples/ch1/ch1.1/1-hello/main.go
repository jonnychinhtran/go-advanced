package main

import (
    "fmt"
)

const multiplier = 42

func calc(x int) int {
    return x * multiplier
}

func main() {
    fmt.Println(calc(5))
}
