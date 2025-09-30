package main

import (
	"fmt"

	"github.com/BrendhaCasaro/goroutine-clinic/internal/doctor"
	"github.com/BrendhaCasaro/goroutine-clinic/internal/triage"
)

func main() {
	triageCh := make(chan string, 10)
	doctorCh := make(chan string, 10)

	t := triage.Triage{}
	d := doctor.Doctor{}

	go func() {
		for pacient := range triageCh {
			go func() {
				t.Consultation(pacient)
				doctorCh <- pacient
			}()
		}
	}()

	go func() {
		for pacient := range doctorCh {
			go func() {
				d.Consultation(pacient)
			}()
		}
	}()

	for {
		fmt.Println("1 - Insira seu nome na fila de atendimento da triagem")
		fmt.Println("2 - Sair")

		var option int
		fmt.Scanln(&option)

		switch option {
		case 1:
			var name string
			fmt.Println("Digite seu nome")
			fmt.Scanln(&name)

			for i := range 10000 {
				triageCh <- fmt.Sprintf("%s %d", name, i)
			}

		case 2:
			close(triageCh)
			close(doctorCh)
			return
		}
	}
}
