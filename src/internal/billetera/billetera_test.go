package billetera

// Tests de integración contra PostgreSQL real. Cada test intenta romper el saldo
// y termina con la conciliación: si algo no cuadra, falla.
// Sincronización con canales, nunca con time.Sleep (reglas de trabajo).

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/gab-rod23/draftea-billetera/migraciones"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type entorno struct {
	b     *Billetera
	app   *pgxpool.Pool // conectado con el rol de la aplicación
	admin *pgxpool.Pool
}

// nuevoEntorno deja la base vacía, aplica la migración y abre un pool con el rol de la app.
func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL no definida: correr con docker compose run --rm pruebas")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	sql, err := migraciones.Archivos.ReadFile("001_billetera.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`+string(sql)); err != nil {
		t.Fatal(err)
	}

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 32
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		_, err := c.Exec(ctx, `SET ROLE billetera_app`)
		return err
	}
	app, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)

	e := &entorno{b: Nueva(app), app: app, admin: admin}
	t.Cleanup(func() { e.conciliar(t) }) // todo test termina conciliando
	return e
}

func (e *entorno) conciliar(t *testing.T) {
	t.Helper()
	dif, err := Conciliar(context.Background(), e.admin)
	if err != nil {
		t.Fatalf("conciliación: %v", err)
	}
	if len(dif) > 0 {
		t.Fatalf("la conciliación encontró %d diferencias:\n%s", len(dif), strings.Join(dif, "\n"))
	}
}

func (e *entorno) usuarioConSaldo(t *testing.T, saldo int64) string {
	t.Helper()
	ctx := context.Background()
	var id string
	if err := e.admin.QueryRow(ctx, `SELECT gen_random_uuid()::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := e.b.CrearCuenta(ctx, id); err != nil {
		t.Fatal(err)
	}
	if saldo > 0 {
		if _, err := e.b.Aplicar(ctx, Pedido{Clave: "deposito:inicial-" + id, UsuarioID: id,
			Operacion: OpDeposito, Monto: saldo, Referencia: "inicial"}); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func (e *entorno) saldo(t *testing.T, usuarioID string) int64 {
	t.Helper()
	var s int64
	if err := e.admin.QueryRow(context.Background(),
		`SELECT saldo FROM cuentas WHERE usuario_id = $1`, usuarioID).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func (e *entorno) contar(t *testing.T, consulta string, args ...any) int {
	t.Helper()
	var n int
	if err := e.admin.QueryRow(context.Background(), consulta, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func primerError(errs []error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// enParalelo lanza n funciones que arrancan todas a la vez (barrera con un canal).
func enParalelo(n int, f func(i int)) {
	var wg sync.WaitGroup
	largada := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-largada
			f(i)
		}(i)
	}
	close(largada)
	wg.Wait()
}

// Criterio 2 de H1.3: 50 débitos concurrentes de $10 sobre $100 → exactamente 10.
func TestH1_3_C2_CincuentaDebitosConcurrentes(t *testing.T) {
	e := nuevoEntorno(t)
	usuario := e.usuarioConSaldo(t, 100_00)

	var mu sync.Mutex
	aceptadas, rechazadas := 0, 0
	enParalelo(50, func(i int) {
		r, err := e.b.Aplicar(context.Background(), Pedido{
			Clave: fmt.Sprintf("apuesta:%s:%d", usuario, i), UsuarioID: usuario,
			Operacion: OpApuesta, Monto: 10_00, Referencia: fmt.Sprintf("apuesta-%d", i)})
		mu.Lock()
		defer mu.Unlock()
		switch {
		case err != nil:
			t.Errorf("pedido %d: %v", i, err)
		case r.Rechazo == RechazoSaldoInsuficiente:
			rechazadas++
		default:
			aceptadas++
		}
	})

	if aceptadas != 10 || rechazadas != 40 {
		t.Fatalf("aceptadas=%d rechazadas=%d; quería 10 y 40", aceptadas, rechazadas)
	}
	if s := e.saldo(t, usuario); s != 0 {
		t.Fatalf("saldo final %d; quería 0", s)
	}
}

// Criterio 3 de H1.3: el mismo pedido dos veces, uno después del otro.
func TestH1_3_C3_MismoPedidoEnSerie(t *testing.T) {
	e := nuevoEntorno(t)
	usuario := e.usuarioConSaldo(t, 100_00)
	p := Pedido{Clave: "apuesta:" + usuario + ":abc", UsuarioID: usuario, Operacion: OpApuesta, Monto: 30_00, Referencia: "a1"}

	r1, err := e.b.Aplicar(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := e.b.Aplicar(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if r1 != r2 {
		t.Fatalf("respuestas distintas: %+v y %+v", r1, r2)
	}
	if s := e.saldo(t, usuario); s != 70_00 {
		t.Fatalf("saldo %d; quería 7000 (un solo débito)", s)
	}
}

// El cliente corta por timeout y reintenta mientras el primer pedido sigue en curso:
// llegan iguales al mismo tiempo. Todos deben recibir la misma respuesta y mover dinero una vez.
func TestMismoPedidoAlMismoTiempo(t *testing.T) {
	e := nuevoEntorno(t)
	// Varias rondas: en una sola, el primero puede terminar antes de que lleguen los demás.
	const rondas, n = 30, 20
	for ronda := 0; ronda < rondas; ronda++ {
		usuario := e.usuarioConSaldo(t, 100_00)
		p := Pedido{Clave: fmt.Sprintf("apuesta:%s:%d", usuario, ronda), UsuarioID: usuario,
			Operacion: OpApuesta, Monto: 30_00, Referencia: "a1"}

		respuestas := make([]Respuesta, n)
		errores := make([]error, n)
		enParalelo(n, func(i int) {
			respuestas[i], errores[i] = e.b.Aplicar(context.Background(), p)
		})

		var buena *Respuesta
		for i := 0; i < n; i++ {
			if errores[i] != nil {
				t.Fatalf("ronda %d: un reintento devolvió error en lugar de la respuesta guardada: %v", ronda, errores[i])
			}
			if buena == nil {
				buena = &respuestas[i]
			} else if respuestas[i] != *buena {
				t.Fatalf("ronda %d: respuestas distintas: %+v y %+v", ronda, respuestas[i], *buena)
			}
		}
		if s := e.saldo(t, usuario); s != 70_00 {
			t.Fatalf("ronda %d: saldo %d; quería 7000 (un solo débito)", ronda, s)
		}
	}
}

// Un rechazo también se guarda: reintentarlo devuelve el mismo rechazo sin mover dinero.
func TestRechazoSeRepite(t *testing.T) {
	e := nuevoEntorno(t)
	usuario := e.usuarioConSaldo(t, 5_00)
	p := Pedido{Clave: "apuesta:" + usuario + ":r", UsuarioID: usuario, Operacion: OpApuesta, Monto: 10_00, Referencia: "r"}
	for i := 0; i < 2; i++ {
		r, err := e.b.Aplicar(context.Background(), p)
		if err != nil || r.Rechazo != RechazoSaldoInsuficiente {
			t.Fatalf("intento %d: %+v, %v", i, r, err)
		}
	}
	if n := e.contar(t, `SELECT count(*) FROM movimientos WHERE referencia = 'r'`); n != 0 {
		t.Fatalf("%d movimientos de un pedido rechazado", n)
	}
}

// La conexión se corta justo antes del COMMIT: no queda nada a medias, y el reintento
// con la misma clave se aplica una sola vez.
func TestCaidaAntesDeConfirmar(t *testing.T) {
	e := nuevoEntorno(t)
	usuario := e.usuarioConSaldo(t, 100_00)
	p := Pedido{Clave: "apuesta:" + usuario + ":caida", UsuarioID: usuario, Operacion: OpApuesta, Monto: 40_00, Referencia: "caida"}

	e.b.antesDeConfirmar = func(ctx context.Context, tx pgx.Tx) error {
		var pid int
		if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
			return err
		}
		_, err := e.admin.Exec(ctx, `SELECT pg_terminate_backend($1)`, pid)
		return err
	}
	if _, err := e.b.Aplicar(context.Background(), p); err == nil {
		t.Fatal("quería un error: la conexión se cortó antes de confirmar")
	}
	if s := e.saldo(t, usuario); s != 100_00 {
		t.Fatalf("saldo %d después de la caída; quería 10000 intacto", s)
	}
	if n := e.contar(t, `SELECT count(*) FROM claves_idempotencia WHERE clave = $1`, p.Clave); n != 0 {
		t.Fatal("quedó guardada la clave de un pedido que no se confirmó")
	}

	e.b.antesDeConfirmar = nil
	for i := 0; i < 2; i++ {
		if _, err := e.b.Aplicar(context.Background(), p); err != nil {
			t.Fatalf("reintento %d: %v", i, err)
		}
	}
	if s := e.saldo(t, usuario); s != 60_00 {
		t.Fatalf("saldo %d; quería 6000", s)
	}
}

// Regla 2: el rol de la aplicación no puede modificar ni borrar movimientos.
func TestH1_3_C4_MovimientosSoloSeInsertan(t *testing.T) {
	e := nuevoEntorno(t)
	e.usuarioConSaldo(t, 10_00)
	for _, sql := range []string{`UPDATE movimientos SET monto = monto * 2`, `DELETE FROM movimientos`} {
		_, err := e.app.Exec(context.Background(), sql)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" { // insufficient_privilege
			t.Fatalf("%q: quería permiso denegado, obtuve %v", sql, err)
		}
	}
}

// Mezcla al azar: depósitos y apuestas de varios usuarios, con reintentos repetidos y
// en paralelo. El saldo final de cada usuario debe coincidir con lo aceptado.
func TestMezclaAlAzarConReintentos(t *testing.T) {
	e := nuevoEntorno(t)
	const usuarios, pedidos, reintentos = 4, 200, 3
	ids := make([]string, usuarios)
	for i := range ids {
		ids[i] = e.usuarioConSaldo(t, 50_00)
	}

	azar := rand.New(rand.NewSource(42))
	lista := make([]Pedido, pedidos)
	for i := range lista {
		u := ids[azar.Intn(usuarios)]
		op, monto := OpApuesta, int64(1_00+azar.Intn(20_00))
		if azar.Intn(3) == 0 {
			op = OpDeposito
		}
		lista[i] = Pedido{Clave: fmt.Sprintf("%s:%s:%d", strings.ToLower(string(op)), u, i),
			UsuarioID: u, Operacion: op, Monto: monto, Referencia: fmt.Sprint(i)}
	}

	// Cada pedido se envía 3 veces, todos mezclados y a la vez.
	respuestas := make([]Respuesta, pedidos*reintentos)
	errores := make([]error, pedidos*reintentos)
	enParalelo(pedidos*reintentos, func(i int) {
		respuestas[i], errores[i] = e.b.Aplicar(context.Background(), lista[i%pedidos])
	})
	fallidos := 0
	for _, err := range errores {
		if err != nil {
			fallidos++
		}
	}
	if fallidos > 0 {
		t.Fatalf("%d de %d envíos devolvieron error en lugar de la respuesta (primer error: %v)",
			fallidos, len(errores), primerError(errores))
	}

	esperado := map[string]int64{}
	for _, id := range ids {
		esperado[id] = 50_00
	}
	for i, p := range lista {
		for k := 1; k < reintentos; k++ {
			if respuestas[i+k*pedidos] != respuestas[i] {
				t.Errorf("pedido %d: reintentos con respuestas distintas", i)
			}
		}
		if respuestas[i].Rechazo != "" {
			continue
		}
		if p.Operacion == OpApuesta {
			esperado[p.UsuarioID] -= p.Monto
		} else {
			esperado[p.UsuarioID] += p.Monto
		}
	}
	for _, id := range ids {
		if s := e.saldo(t, id); s != esperado[id] {
			t.Errorf("usuario %s: saldo %d; quería %d", id, s, esperado[id])
		}
		if s := e.saldo(t, id); s < 0 {
			t.Errorf("usuario %s: saldo negativo %d", id, s)
		}
	}
}

// Criterio 2 de H1.5: la conciliación detecta datos alterados a mano y dice cuáles.
func TestH1_5_C2_ConciliacionDetectaDatosAlterados(t *testing.T) {
	e := nuevoEntorno(t)
	usuario := e.usuarioConSaldo(t, 100_00)
	ctx := context.Background()

	// Alguien cambia el saldo sin un movimiento que lo respalde.
	if _, err := e.admin.Exec(ctx, `UPDATE cuentas SET saldo = saldo + 1 WHERE usuario_id = $1`, usuario); err != nil {
		t.Fatal(err)
	}
	// Y alguien inserta un asiento suelto que crea dinero.
	if _, err := e.admin.Exec(ctx,
		`INSERT INTO movimientos (transaccion_id, cuenta_id, monto, tipo, referencia)
		 SELECT gen_random_uuid(), id, 500, 'DEPOSITO', 'suelto' FROM cuentas WHERE tipo = 'RESULTADO_CASA'`); err != nil {
		t.Fatal(err)
	}

	dif, err := Conciliar(ctx, e.admin)
	if err != nil {
		t.Fatal(err)
	}
	texto := strings.Join(dif, "\n")
	for _, quiero := range []string{"saldo distinto de la suma de sus movimientos", "transacción que no suma cero", "transacción sin su evento"} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("la conciliación no detectó %q; reportó:\n%s", quiero, texto)
		}
	}

	// Se deshace lo alterado para que la conciliación final del test dé cero.
	if _, err := e.admin.Exec(ctx, `UPDATE cuentas SET saldo = saldo - 1 WHERE usuario_id = $1;`, usuario); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `DELETE FROM movimientos WHERE referencia = 'suelto'`); err != nil {
		t.Fatal(err)
	}
}

func TestPedidosInvalidos(t *testing.T) {
	e := nuevoEntorno(t)
	usuario := e.usuarioConSaldo(t, 10_00)
	casos := map[string]Pedido{
		"sin clave":             {UsuarioID: usuario, Operacion: OpApuesta, Monto: 1_00},
		"sin usuario":           {Clave: "k1", Operacion: OpApuesta, Monto: 1_00},
		"monto cero":            {Clave: "k2", UsuarioID: usuario, Operacion: OpApuesta},
		"monto negativo":        {Clave: "k3", UsuarioID: usuario, Operacion: OpDeposito, Monto: -1_00},
		"operación inexistente": {Clave: "k4", UsuarioID: usuario, Operacion: "REGALO", Monto: 1_00},
	}
	for nombre, p := range casos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := e.b.Aplicar(context.Background(), p); !errors.Is(err, ErrPedidoInvalido) {
				t.Fatalf("quería ErrPedidoInvalido, obtuve %v", err)
			}
		})
	}
	if s := e.saldo(t, usuario); s != 10_00 {
		t.Fatalf("un pedido inválido movió dinero: saldo %d", s)
	}
}

func TestCuentaInexistente(t *testing.T) {
	e := nuevoEntorno(t)
	_, err := e.b.Aplicar(context.Background(), Pedido{Clave: "k", UsuarioID: "00000000-0000-0000-0000-000000000001",
		Operacion: OpDeposito, Monto: 1_00, Referencia: "x"})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("quería que fallara por cuenta inexistente, obtuve %v", err)
	}
	if n := e.contar(t, `SELECT count(*) FROM claves_idempotencia`); n != 0 {
		t.Fatal("se guardó la clave de un pedido que falló")
	}
}
