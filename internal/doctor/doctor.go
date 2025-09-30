package doctor

import (
	"fmt"
	"math/rand"
	"time"
)

type Doctor struct{}

func (dq *Doctor) Consultation(pacient string) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	ms := r.Intn(2000) + 1000
	time.Sleep(time.Duration(ms) * time.Millisecond)

	fmt.Printf("End of consultation for patient %s doctor\n", pacient)
}
