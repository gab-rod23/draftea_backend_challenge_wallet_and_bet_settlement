package billetera

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Conciliar corre las verificaciones básicas de H1.5 y devuelve cada diferencia.
// Solo lee: nunca corrige.
func Conciliar(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	verificaciones := []struct {
		nombre, consulta string
	}{
		{"transacción que no suma cero",
			`SELECT transaccion_id::text FROM movimientos GROUP BY transaccion_id HAVING SUM(monto) <> 0`},
		{"saldo distinto de la suma de sus movimientos",
			`SELECT c.id::text FROM cuentas c LEFT JOIN movimientos m ON m.cuenta_id = c.id
			 WHERE c.tipo = 'USUARIO' GROUP BY c.id, c.saldo HAVING c.saldo <> COALESCE(SUM(m.monto), 0)`},
		{"versión distinta de la cantidad de transacciones",
			`SELECT c.id::text FROM cuentas c LEFT JOIN movimientos m ON m.cuenta_id = c.id
			 WHERE c.tipo = 'USUARIO' GROUP BY c.id, c.version HAVING c.version <> COUNT(DISTINCT m.transaccion_id)`},
		{"transacción sin su evento en la bandeja",
			`SELECT t::text FROM (SELECT DISTINCT transaccion_id AS t FROM movimientos) x
			 WHERE NOT EXISTS (SELECT 1 FROM bandeja_salida b WHERE b.carga->>'transaccion_id' = x.t::text)`},
		{"evento sin su transacción",
			`SELECT b.id::text FROM bandeja_salida b
			 WHERE NOT EXISTS (SELECT 1 FROM movimientos m WHERE m.transaccion_id::text = b.carga->>'transaccion_id')`},
	}
	var diferencias []string
	for _, v := range verificaciones {
		filas, err := pool.Query(ctx, v.consulta)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", v.nombre, err)
		}
		for filas.Next() {
			var id string
			if err := filas.Scan(&id); err != nil {
				filas.Close()
				return nil, err
			}
			diferencias = append(diferencias, fmt.Sprintf("%s: %s", v.nombre, id))
		}
		filas.Close()
		if err := filas.Err(); err != nil {
			return nil, err
		}
	}
	return diferencias, nil
}
