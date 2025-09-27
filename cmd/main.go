package main

import (
	"github.com/BrendhaCasaro/goroutine-clinic/internal/doctor"
	"github.com/BrendhaCasaro/goroutine-clinic/internal/triage"
)

func main() {
	dq := doctor.Doctor{}
	t := triage.Triage{}

	ch := make(chan int)
}
