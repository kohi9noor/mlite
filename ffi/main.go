package main

/*
int add(int a, int b);
*/
import "C"

import "fmt"

func main() {
	result := C.add(10, 20)
	fmt.Println(result)
}
