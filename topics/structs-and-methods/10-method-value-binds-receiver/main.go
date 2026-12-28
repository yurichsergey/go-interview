package main

import "fmt"

type Temp struct{ C int }

func (t Temp) Show() string { return fmt.Sprintf("%dC", t.C) }
func (t *Temp) Set(c int)   { t.C = c }

func main() {
	t := Temp{C: 10}
	show := t.Show
	set := t.Set
	set(25)
	fmt.Println(show(), t.Show())
}
