package reparacion

type Reparto struct {
	citasPorInicio map[int64]Cita
}

type SinHuecoError struct {
	Llamada Llamada
}

func (e SinHuecoError) Error() string {
	return "no hay hueco libre para dar cita a la llamada"
}
