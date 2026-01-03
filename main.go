// package main

// import "fmt"

// type Person struct{
// 	Name string
// 	Age int
// }

// func main(){
// p:=new(Person)

// p.Name="sawad"
// p.Age=20
// fmt.Println(*p)
// }

package main

import "fmt"

type Counter struct {
	Value int
}

func main() {
	c := new(Counter)     
	nums := make([]int, 3) 

	c.Value = 5
	nums[0] = 10

	fmt.Println(c.Value) 
	fmt.Println(nums)    
}
