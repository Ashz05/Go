package main;
import "fmt";


func main(){
	var i = 15.5; 
	var text = "Hello, World!";

	fmt.Printf("%v\n",i);
	fmt.Printf("%#v\n",i);
	fmt.Printf("%v%%\n",i);
	fmt.Printf("%T\n",i);

	fmt.Printf("%#v",text);
	fmt.Printf("%T\n",text);
}