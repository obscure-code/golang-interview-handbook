package main

func main() {

}

type User struct {
	Name string
}

func (u User) Greet() string { return "Hi, " + u.Name }
