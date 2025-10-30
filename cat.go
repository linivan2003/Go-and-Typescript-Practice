package main

import "fmt"

type Speaker interface {
	Speak() string
}

type Feline struct {
     Name string
}

type Cat struct {
     Name string
     LivesLeft int
}

func (d Feline) Speak() string {
	return "Mao!"
}

func (d Cat) Speak() string {
	return "Meow!"
}
func (d Cat) Sleep() string {
	return "Zzz..."
}

func greet(s Feline) {
	fmt.Println(s.Speak())
}

func main() {
	cat := Cat{Name: "Whiskers", LivesLeft: 9}
	feline := Feline{Name: "Tiger"}
	
	greet(cat)
	greet(feline)
}

