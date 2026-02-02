// L1.25 — своя функция Sleep.
package main

import (
	"fmt"
	"time"
)

// Sleep блокирует выполнение текущей горутины на duration.
// Реализовано через таймер и канал, без использования time.Sleep.
func Sleep(d time.Duration) {
	<-time.NewTimer(d).C
}

func main() {
	start := time.Now()
	fmt.Println("before:", start.Format(time.RFC3339Nano))

	Sleep(1200 * time.Millisecond)

	end := time.Now()
	fmt.Println("after :", end.Format(time.RFC3339Nano))
	fmt.Println("elapsed:", end.Sub(start))
}
