package reparacion

import "time"

const DuracionMaximaCita = 3 * time.Hour

type Cita struct {
	llamada Llamada
	inicio  time.Time
	fin     time.Time
}
