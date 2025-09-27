package screening

import (
	"container/list"
	"fmt"
	"math/rand"
	"time"

	"github.com/BrendhaCasaro/goroutine-clinic/internal/doctor"
)

type Triage struct {
	TriageQueue list.List
	Ticket      int
}

func (t *Triage) Add() {
	t.Ticket++
	t.TriageQueue.PushBack(t.Ticket)
}

func (t *Triage) Consultation(dq *doctor.Doctor) {
	if t.TriageQueue.Len() == 0 {
		fmt.Println("Don't have pacients to call. Queue empty.")
		return
	}

	current := t.TriageQueue.Front()

	fmt.Printf("Pacient %v in consultation", current.Value)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	ms := r.Intn(2000) + 1000
	time.Sleep(time.Duration(ms) * time.Millisecond)
	fmt.Printf("End of consultation for patient %v", current.Value)

	dq.Add()
	t.TriageQueue.Remove(current)
}
