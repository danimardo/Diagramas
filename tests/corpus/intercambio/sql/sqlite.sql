-- Corpus de 011 · SQLite. Sin datos reales. Nunca se ejecuta.
CREATE TABLE clientes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  correo TEXT NOT NULL UNIQUE,
  nombre TEXT DEFAULT 'sin; nombre'
);

CREATE TABLE IF NOT EXISTS "lineas pedido" (
  pedido_id INTEGER NOT NULL REFERENCES pedidos(id),
  producto_id INTEGER NOT NULL,
  cantidad INTEGER NOT NULL CHECK (cantidad > 0),
  PRIMARY KEY (pedido_id, producto_id)
) WITHOUT ROWID;

CREATE TABLE pedidos (
  id INTEGER PRIMARY KEY,
  cliente_id INTEGER NOT NULL,
  FOREIGN KEY (cliente_id) REFERENCES clientes (id)
);

CREATE UNIQUE INDEX pedidos_cliente_idx ON pedidos (cliente_id);

ALTER TABLE pedidos ADD COLUMN nota TEXT;

CREATE TRIGGER tocar AFTER INSERT ON pedidos BEGIN
  UPDATE pedidos SET nota = 'x;y' WHERE id = NEW.id;
END;

INSERT INTO clientes (correo) VALUES ('a@ejemplo.invalid');

CREATE TABLE roto (id INTEGER PRIMARY KEY,, );
