package main

import "fmt"

type Logger interface {
	Log(msg string)
}

type ConsoleLogger struct{ prefix string }

func (c ConsoleLogger) Log(msg string) { fmt.Println(c.prefix + msg) }

type Service struct {
	ConsoleLogger
	name string
}

func main() {
	s := Service{ConsoleLogger{"[svc] "}, "api"}

	var l Logger = s // the method is promoted, so Service implements Logger
	l.Log("started " + s.name)

	s.prefix = "[new] "
	l.Log("again") // l holds a copy made before the change
	s.Log("again") // s has the new prefix
}
