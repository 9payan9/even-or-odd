package main

import "fmt"

func main() {
    var n int
    fmt.Print("please enter number : ")
    fmt.Scan(&n)

    if n%2 == 0 {
        fmt.Println("this is even")
    } else {
        fmt.Println("this is odd")
    }
}
