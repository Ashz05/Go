
## Difference Between var and :=

There are some small differences between the `var` var `:=`:

| var                                                                       | :=                                                                                                          |
| ------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| Can be used**inside**and**outside**of functions               | Can only be used**inside**functions                                                                   |
| Variable declaration and value assignment**can be done separately** | Variable declaration and value assignment**cannot be done separately**(must be done in the same line) |


### Example

  Since `:=` is used outside of a function, running the program results in an error.

```Go
package main
import "fmt"
a :=  1  
func main() {
	fmt.Println(a)
}
```


  Result:

        `        ./prog.go:5:1: syntax error: non-declaration statement outside function body      `

**Note:** If you use the `type`
keyword, it is only possible to declare **one type** of variable per line.

## Multi-Word Variable Names

Variable names with more than one word can be difficult to read.

There are several techniques you can use to make them more readable:

## Camel Case

Each word, except the first, starts with a capital letter:

```Go
myVariableName = "John"
```

---

## Pascal Case

Each word starts with a capital letter:

```Go

MyVariableName = "John"
```

---

## Snake Case

Each word is separated by an underscore character:

```Go

my_variable_name = "John" 
```

---

---
