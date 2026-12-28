package main

import "fmt"

type Log struct{ lines []string }

func (l *Log) Add(s string) { l.lines = append(l.lines, s) }

type Service struct {
	*Log
	name string
}

func main() {
	s := Service{Log: &Log{}, name: "api"}
	s.Add("start")

	s2 := s
	s2.Add("stop")

	fmt.Println(len(s.lines), s.lines)
}
