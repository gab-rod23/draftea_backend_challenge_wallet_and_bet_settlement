// Package billetera implementa el caso de uso Aplicar de la historia H1.3:
// mover dinero en una transacción de la partición, con idempotencia.
package billetera

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/gab-rod23/draftea-billetera/internal/billetera/dominio"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Operacion es el tipo de movimiento que pide el cliente.
type Operacion string

const (
	OpDeposito Operacion = "DEPOSITO" // casa (depósitos en tránsito) → usuario
	OpApuesta  Operacion = "APUESTA"  // usuario → casa (apuestas en juego)
)

// Rechazo de negocio: se guarda y se repite igual ante un reintento.
const RechazoSaldoInsuficiente = "SALDO_INSUFICIENTE"

var ErrPedidoInvalido = errors.New("pedido inválido")

// Pedido es lo que llega de otro módulo. Clave es la clave de idempotencia,
// por ejemplo "apuesta:{usuario}:{código de la app}".
type Pedido struct {
	Clave      string
	UsuarioID  string
	Operacion  Operacion
	Monto      int64 // centavos, siempre positivo
	Referencia string
}

// Respuesta es lo que se devuelve y se guarda junto a la clave.
type Respuesta struct {
	TransaccionID string `json:"transaccion_id,omitempty"`
	Saldo         int64  `json:"saldo"`
	Version       int64  `json:"version"`
	Rechazo       string `json:"rechazo,omitempty"`
}

// Billetera mueve dinero en una partición.
type Billetera struct {
	pool    *pgxpool.Pool
	timeout time.Duration
	// antesDeConfirmar permite a los tests provocar una caída justo antes del COMMIT.
	antesDeConfirmar func(ctx context.Context, tx pgx.Tx) error
}

func Nueva(pool *pgxpool.Pool) *Billetera {
	return &Billetera{pool: pool, timeout: 5 * time.Second}
}

// CrearCuenta abre la cuenta de un usuario con saldo cero.
func (b *Billetera) CrearCuenta(ctx context.Context, usuarioID string) error {
	_, err := b.pool.Exec(ctx,
		`INSERT INTO cuentas (usuario_id, tipo, saldo, version) VALUES ($1, 'USUARIO', 0, 0)`, usuarioID)
	return err
}

// Aplicar ejecuta el pedido una sola vez, aunque llegue repetido o en paralelo.
func (b *Billetera) Aplicar(ctx context.Context, p Pedido) (Respuesta, error) {
	if p.Clave == "" || p.UsuarioID == "" || p.Monto <= 0 ||
		(p.Operacion != OpDeposito && p.Operacion != OpApuesta) {
		return Respuesta{}, ErrPedidoInvalido
	}
	ctx, cancelar := context.WithTimeout(ctx, b.timeout)
	defer cancelar()

	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return Respuesta{}, err
	}
	// Si algo falla, se deshace todo. Después de un COMMIT no hace nada, por eso se ignora su error.
	defer func() { _ = tx.Rollback(ctx) }()

	// 1. Bloquear la cuenta del usuario: serializa todo lo que toca su saldo.
	var cuentaID string
	var saldo, version int64
	err = tx.QueryRow(ctx,
		`SELECT id, saldo, version FROM cuentas
		 WHERE usuario_id = $1 AND tipo = 'USUARIO' AND moneda = 'MXN' FOR UPDATE`,
		p.UsuarioID).Scan(&cuentaID, &saldo, &version)
	if err != nil {
		return Respuesta{}, fmt.Errorf("cuenta del usuario: %w", err)
	}

	// 2. ¿Ya se respondió este pedido? Se pregunta DESPUÉS del bloqueo: si dos copias
	//    llegan juntas, la segunda espera a que la primera confirme y encuentra su
	//    respuesta. Preguntando antes, las dos veían "no existe" y la segunda chocaba
	//    con la clave única: el dinero quedaba bien, pero el reintento recibía un error.
	if r, ok, err := respuestaGuardada(ctx, tx, p.Clave); err != nil || ok {
		return r, err
	}

	// 3. Validar y armar los asientos.
	var tipoCasa string
	var deltaUsuario int64
	switch p.Operacion {
	case OpApuesta:
		if saldo < p.Monto {
			r := Respuesta{Saldo: saldo, Version: version, Rechazo: RechazoSaldoInsuficiente}
			return r, guardarYConfirmar(ctx, tx, b, p.Clave, r)
		}
		tipoCasa, deltaUsuario = "APUESTAS_EN_JUEGO", -p.Monto
	case OpDeposito:
		tipoCasa, deltaUsuario = "DEPOSITOS_EN_TRANSITO", p.Monto
	}
	var cuentaCasa string
	if err := tx.QueryRow(ctx,
		`SELECT id FROM cuentas WHERE tipo = $1 AND moneda = 'MXN'`, tipoCasa).Scan(&cuentaCasa); err != nil {
		return Respuesta{}, fmt.Errorf("cuenta de la casa: %w", err)
	}
	asientos := []dominio.Asiento{{CuentaID: cuentaID, Monto: deltaUsuario}, {CuentaID: cuentaCasa, Monto: -deltaUsuario}}
	if err := dominio.ValidarTransaccion(asientos); err != nil {
		return Respuesta{}, err
	}

	// 4. Insertar movimientos y actualizar la copia del saldo. La cuenta de la casa
	//    no se actualiza (regla 8): su saldo se calcula sumando movimientos.
	var transaccionID string
	if err := tx.QueryRow(ctx, `SELECT gen_random_uuid()::text`).Scan(&transaccionID); err != nil {
		return Respuesta{}, err
	}
	for _, a := range asientos {
		if _, err := tx.Exec(ctx,
			`INSERT INTO movimientos (transaccion_id, cuenta_id, monto, tipo, referencia) VALUES ($1, $2, $3, $4, $5)`,
			transaccionID, a.CuentaID, a.Monto, string(p.Operacion), p.Referencia); err != nil {
			return Respuesta{}, err
		}
	}
	saldo += deltaUsuario
	version++
	if _, err := tx.Exec(ctx, `UPDATE cuentas SET saldo = $1, version = $2 WHERE id = $3`,
		saldo, version, cuentaID); err != nil {
		return Respuesta{}, err
	}

	// 5. Evento en la bandeja de salida, en la misma transacción (regla 6).
	carga, _ := json.Marshal(map[string]any{
		"usuario_id": p.UsuarioID, "transaccion_id": transaccionID, "operacion": p.Operacion,
		"monto": p.Monto, "saldo": saldo, "secuencia": version,
	})
	if _, err := tx.Exec(ctx,
		`INSERT INTO bandeja_salida (clave_kafka, tipo, carga) VALUES ($1, 'SaldoCambiado', $2)`,
		p.UsuarioID, carga); err != nil {
		return Respuesta{}, err
	}

	// 6. Guardar la clave con la respuesta y confirmar todo junto (regla 4).
	r := Respuesta{TransaccionID: transaccionID, Saldo: saldo, Version: version}
	return r, guardarYConfirmar(ctx, tx, b, p.Clave, r)
}

func respuestaGuardada(ctx context.Context, tx pgx.Tx, clave string) (Respuesta, bool, error) {
	var crudo []byte
	err := tx.QueryRow(ctx, `SELECT respuesta FROM claves_idempotencia WHERE clave = $1`, clave).Scan(&crudo)
	if errors.Is(err, pgx.ErrNoRows) {
		return Respuesta{}, false, nil
	}
	if err != nil {
		return Respuesta{}, false, err
	}
	var r Respuesta
	return r, true, json.Unmarshal(crudo, &r)
}

func guardarYConfirmar(ctx context.Context, tx pgx.Tx, b *Billetera, clave string, r Respuesta) error {
	crudo, _ := json.Marshal(r)
	if _, err := tx.Exec(ctx, `INSERT INTO claves_idempotencia (clave, respuesta) VALUES ($1, $2)`, clave, crudo); err != nil {
		return err
	}
	if b.antesDeConfirmar != nil {
		if err := b.antesDeConfirmar(ctx, tx); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
