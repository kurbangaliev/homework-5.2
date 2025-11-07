package main

import "fmt"

type Student struct {
	Name   string
	Grades []float64
}

func (s Student) AverageGrade() float64 {
	total := 0.0
	for i := 0; i < len(s.Grades); i++ {
		total += s.Grades[i] / float64(len(s.Grades))
	}
	return total
}

func (s Student) ShowAverageGrade() {
	fmt.Printf("Average Grade of %s = %.2f", s.Name, s.AverageGrade())
}

func main() {
	ivanov := Student{
		Name:   "Ivanov Fedor",
		Grades: []float64{4, 5, 2, 3},
	}

	ivanov.ShowAverageGrade()
}
