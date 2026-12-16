// Package dominio tiene las reglas del dinero sin base de datos.
package dominio

import "errors"

var (
	ErrPocosAsientos = errors.New("una transacción necesita al menos dos asientos")
	ErrMontoCero     = errors.New("un asiento no puede ser de monto cero")
	ErrNoSumaCero    = errors.New("los asientos de una transacción deben sumar cero")
)

// Asiento es una línea de la partida doble: positivo entra a la cuenta, negativo sale.
type Asiento struct {
	CuentaID string
	Monto    int64 // centavos
}

// ValidarTransaccion aplica la regla 2: cada transacción contable suma cero.
func ValidarTransaccion(asientos []Asiento) error {
	if len(asientos) < 2 {
		return ErrPocosAsientos
	}
	var suma int64
	for _, a := range asientos {
		if a.Monto == 0 {
			return ErrMontoCero
		}
		suma += a.Monto
	}
	if suma != 0 {
		return ErrNoSumaCero
	}
	return nil
}
