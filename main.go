package main

import (
	"machine"
	"time"
)

func main() {
	led := machine.LED
	config := machine.PinConfig{
		Mode: machine.PinOutput,
	}
	led.Configure(config)

	count := 0

	for {
		led.Low()
		time.Sleep(time.Millisecond * 500)

		led.High()
		time.Sleep(time.Millisecond * 500)

		println(count, ": Hello, World")
		count++
	}
}
