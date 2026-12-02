package main; 
import "fmt";


func variableDeclarationBlock(){
	var(
		a int; 
		b int = 1 ;
		c string = "hello"; 
	)
	var value_a string = fmt.Sprintf("Value of a is: %d",a);
	var value_b string = fmt.Sprintf("Value of b is: %d",b);
	var value_c string = fmt.Sprintf("Value of c is: %v",c);

	fmt.Println(value_a);
	fmt.Println(value_b);
	fmt.Println(value_c);
}
func main(){ 
	var a,b,c,d int = 1,3,5,7;
	fmt.Println(a,b,c,d);

	var w , x  = "Hello", 1; // you can declare only single type if you mentione type explictily or else you mention multiple type to the variables 
	var y, z= 7, "World!"; 

	fmt.Println(w,x);
	fmt.Println(y,z);

	variableDeclarationBlock()
}