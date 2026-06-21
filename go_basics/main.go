package main

//every file in GO is called package, and only one package can be main

import (
	"fmt" // fmt stands for formatting
)


// func main(){
// 	fmt.Println("Lo fer sikh lyi go lang", "Peeka chu");
	
// 	var age int = 25
// 	// var name string  ---> value will be "" or false or 0, depending on variable type, no undefined chaos
	
// 	height:=6.66   // syntax in which type is inferred 
	
// 	// common data types --->  string | int | float | boolean
// 	fmt.Printf("here comes the var values in string AGE:%d and HIEGHT:%f ", age, height)   // formatted string
// 	fmt.Println("")



// 	// conditionals

// 	if age >= 18 {
// 		fmt.Println("Adult")
// 	} else {
// 		fmt.Println("Minor")
// 	}


// 	// FOR LOOP
// 	for i:= 0 ; i < 5 ; i++{
// 		fmt.Println(i)
// 	}
	
// 	counter := 0
	
// 	for counter < 5 {             // as we have no WHILE loop this snippet is equivalent of WHILE LOOP
// 		fmt.Println(counter)
// 		counter++
// 	}


// 	// infinite loop
// 	// for{
// 	// 	fmt.Println("Goes on Forever!!")   --> need to comment it out as code after it cannot be reached
// 	// }


// 	//functions

	
// 	fmt.Println(addx(10, 100))

// 	result, err := divide(10, 10)

// 	if err != nil {
// 		fmt.Println("Some thing wrong happened")
// 		return
// 	}

// 	fmt.Println("we reached the result", result)


// 	whale := Animal{
// 		Habitat: "Ocean",
// 	}

// 	whale.printHabitat(69)










// 	//pointers

// 	fruit := "apple"
// 	ptr := &fruit
// 	fmt.Println()
// 	fmt.Println(fruit, &fruit)  // &fruit contains memory address of fruit 
// 	fmt.Println(*ptr)  // DEREFERENCING : *ptr means value stored at ptr 
// }


// func addx(a int, b int) int {
// 	return a + b
// }

// func divide(a,b int) (int, error){
// 	if b==0 {
// 		return 0, fmt.Errorf("Denominator is ZERO");    // go can return multiple return values/ error is an interface
// 	} else {
// 		return a/b, nil
// 	}
// }


// type Animal struct {
// 	Habitat string
// }

// // receiver equivalent of 'this' and 'self'
// func (a Animal) printHabitat(age int){   // no return type needed as we just printing
// 	fmt.Printf("The habitat for animal is %s and its age is %d", a.Habitat, age)
// 	a.Habitat = "land"
// }	

// // original object changed, in above method copy was changed
// func (a *Animal) changeHabitat(age int){   // no return type needed as we just printing
// 	fmt.Printf("The habitat for animal is %s and its age is %d", a.Habitat, age)
// 	a.Habitat = "land"
// }	




func main(){

	height := 183

	fmt.Printf("My Height is %d\n",height)


	fmt.Print("Abhijeet")
	fmt.Print("Abhijeet")
}