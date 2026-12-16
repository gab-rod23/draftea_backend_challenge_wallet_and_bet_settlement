package dominio

import (
	"errors"
	"testing"
)

func TestValidarTransaccion(t *testing.T) {
	casos := []struct {
		nombre   string
		asientos []Asiento
		quiero   error
	}{
		{"apuesta de $100", []Asiento{{"juan", -10000}, {"en_juego", 10000}}, nil},
		{"tres asientos que suman cero", []Asiento{{"a", -500}, {"b", 200}, {"c", 300}}, nil},
		{"no suma cero: crearía dinero", []Asiento{{"juan", 10000}, {"en_juego", -9999}}, ErrNoSumaCero},
		{"un solo asiento", []Asiento{{"juan", 0}}, ErrPocosAsientos},
		{"sin asientos", nil, ErrPocosAsientos},
		{"asiento en cero", []Asiento{{"juan", 0}, {"en_juego", 0}}, ErrMontoCero},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if err := ValidarTransaccion(c.asientos); !errors.Is(err, c.quiero) {
				t.Fatalf("quería %v, obtuve %v", c.quiero, err)
			}
		})
	}
}
