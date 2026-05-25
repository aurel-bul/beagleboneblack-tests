package main

import (
	"log"
	"time"

	"github.com/warthog618/go-gpiocdev"
)

func main() {
	ledPin, err := gpiocdev.RequestLine("gpiochip0", 12, gpiocdev.AsOutput(0))
	if err != nil {
		log.Fatalf("Impossible de configurer la pin 12 : %v", err)
	}
	defer ledPin.Close()

	s1Pin, err := gpiocdev.RequestLine("gpiochip0", 15, gpiocdev.AsInput)
	if err != nil {
		log.Fatalf("Impossible de configurer la pin 15 : %v", err)
	}
	defer s1Pin.Close()

	for {
		val, err := s1Pin.Value()
		if err != nil {
			log.Fatalf("C'est cassé: %v", err)
		}

		if val == 1 {
			if err := ledPin.SetValue(1); err != nil {
				log.Fatal(err)
			}
		} else {
			if err := ledPin.SetValue(0); err != nil {
				log.Fatal(err)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
}
