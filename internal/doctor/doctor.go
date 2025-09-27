package doctor

import (
	"container/list"
	"fmt"
	"math/rand"
	"time"
)

type Doctor struct {
	DoctorQueue list.List
	Ticket      int
}

func (dq *Doctor) Add() {
	dq.Ticket++
	dq.DoctorQueue.PushBack(dq.Ticket)
}

func (dq *Doctor) Consultation() {
	if dq.DoctorQueue.Len() == 0 {
		fmt.Println("Don't have pacients to call. Queue empty.")
		return
	}

	current := dq.DoctorQueue.Front()

	fmt.Printf("Pacient %v in consultation", current.Value)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	ms := r.Intn(2000) + 1000
	time.Sleep(time.Duration(ms) * time.Millisecond)
	fmt.Printf("End of consultation for patient %v", current.Value)

	dq.DoctorQueue.Remove(current)
}
