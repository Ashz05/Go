
## Constant Rules

* Constant names follow the same naming rules as variables
* Constant names are usually written in uppercase letters (for easy identification and differentiation from variables)
* Constants can be declared both inside and outside of a function

---

## Constant Types

There are two types of constants:

* Typed constants
* Untyped constants

## Typed Constants & Untyped Constatns 

Typed constants are declared with a defined type:
untyped constants are declared without a defined type: 

### Example

```Go
package main
import "fmt"  
const A int = 1 //typed constants 
const B = 1 //untuped constatns 
func main() {
	fmt.Println(A);
  	fmt.Println(B);
}
```
