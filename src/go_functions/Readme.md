
## Create a Function

To create (often referred to as declare) a function, do the following:

* Use the `func` keyword.
* Specify a name for the function, followed by parentheses ().
* Finally, add code that defines what the function should do, inside curly
  braces {}.
  ### Syntax

```Go
func  FunctionName () {
// code to be executed     
}
```


## Call a Function

Functions are not executed immediately. They are "saved for later use", and will be executed when they are called.

In the example below, we create a function named "myMessage()". The opening curly brace ( { ) indicates the beginning of the function code, and the closing curly brace ( } ) indicates the end of the function. The function outputs "I just got executed!". To call the function, just write its name followed by two parentheses ():

### Example

```Go
package main   
import "fmt"

func myMessage() {   
  fmt.Println("I just got executed!")

}
func main() {    
  myMessage() // call the function**   
}
```
