-- Billetera de una partición: lo mínimo de specs/esquema-de-datos.md para probar
-- el saldo bajo concurrencia e idempotencia.

CREATE TABLE cuentas (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id UUID,
    tipo       TEXT   NOT NULL CHECK (tipo IN ('USUARIO', 'APUESTAS_EN_JUEGO', 'RESULTADO_CASA',
                                               'DEPOSITOS_EN_TRANSITO', 'RETIROS_EN_PROCESO')),
    moneda     TEXT   NOT NULL DEFAULT 'MXN',
    saldo      BIGINT,           -- nulo en cuentas de la casa: su saldo se calcula sumando
    version    BIGINT,           -- nulo en cuentas de la casa
    CHECK ((tipo = 'USUARIO') = (usuario_id IS NOT NULL AND saldo IS NOT NULL AND version IS NOT NULL))
);
CREATE UNIQUE INDEX cuentas_usuario_moneda ON cuentas (usuario_id, moneda) WHERE tipo = 'USUARIO';
CREATE UNIQUE INDEX cuentas_casa_tipo_moneda ON cuentas (tipo, moneda) WHERE tipo <> 'USUARIO';

INSERT INTO cuentas (tipo) VALUES
    ('APUESTAS_EN_JUEGO'), ('RESULTADO_CASA'), ('DEPOSITOS_EN_TRANSITO'), ('RETIROS_EN_PROCESO');

CREATE TABLE movimientos (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaccion_id UUID        NOT NULL,
    cuenta_id      UUID        NOT NULL REFERENCES cuentas (id),
    monto          BIGINT      NOT NULL CHECK (monto <> 0),
    tipo           TEXT        NOT NULL,
    referencia     TEXT        NOT NULL,
    creado_en      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX movimientos_cuenta ON movimientos (cuenta_id);
CREATE INDEX movimientos_transaccion ON movimientos (transaccion_id);

CREATE TABLE claves_idempotencia (
    clave     TEXT PRIMARY KEY,
    respuesta JSONB       NOT NULL,
    creada_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE bandeja_salida (
    id           BIGSERIAL PRIMARY KEY,
    clave_kafka  TEXT        NOT NULL,
    tipo         TEXT        NOT NULL,
    carga        JSONB       NOT NULL,
    creado_en    TIMESTAMPTZ NOT NULL DEFAULT now(),
    publicado_en TIMESTAMPTZ
);

-- La aplicación usa este rol: los movimientos solo se insertan (regla 2 de las reglas).
DO $$ BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'billetera_app') THEN
        CREATE ROLE billetera_app;
    END IF;
END $$;
GRANT USAGE ON SCHEMA public TO billetera_app;
GRANT SELECT, INSERT, UPDATE ON cuentas TO billetera_app;
GRANT SELECT, INSERT ON movimientos, claves_idempotencia, bandeja_salida TO billetera_app;
GRANT USAGE ON SEQUENCE bandeja_salida_id_seq TO billetera_app;
