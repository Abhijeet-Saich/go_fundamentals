package main

import ("fmt";"time")


func main(){

	// go printHello()

	go task("A")
	go task("B")

	time.Sleep(2 * time.Second)
	fmt.Println("Main Finished")
	
}

func printHello(){
	fmt.Println("Hello from go routine")
}


func task(plan string){

	for i:=1 ; i <= 5 ; i++ {
		fmt.Println(plan, i)
		time.Sleep(200 * time.Millisecond)
	}
}