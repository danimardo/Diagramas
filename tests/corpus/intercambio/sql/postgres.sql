-- Corpus de 011 · PostgreSQL. Sin datos reales. Nunca se ejecuta.
CREATE SCHEMA ventas;

CREATE TABLE ventas.clientes (
  id serial PRIMARY KEY,
  correo varchar(255) NOT NULL UNIQUE, -- comentario con ; dentro
  nombre text DEFAULT 'sin; nombre'
);

/* bloque de comentario
   con ; y 'comillas' */
CREATE TABLE ventas.pedidos (
  id bigint GENERATED ALWAYS AS IDENTITY,
  cliente_id integer NOT NULL,
  "estado del pedido" text,
  PRIMARY KEY (id)
);

ALTER TABLE ventas.pedidos
  ADD CONSTRAINT pedidos_cliente_fk FOREIGN KEY (cliente_id) REFERENCES ventas.clientes (id);

CREATE INDEX pedidos_cliente_idx ON ventas.pedidos (cliente_id);

CREATE FUNCTION ventas.tocar() RETURNS trigger AS $$
BEGIN
  NEW.nombre := 'x;y';
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE FUNCTION ventas.otra() RETURNS text AS $cuerpo$ SELECT 'a;b' $cuerpo$ LANGUAGE sql;

INSERT INTO ventas.clientes (correo) VALUES ('a@ejemplo.invalid');
UPDATE ventas.clientes SET nombre = 'b' WHERE id = 1;
DELETE FROM ventas.clientes WHERE id = 2;

CREATE TABLE ventas.roto (id integer PRIMARY KEY,, nombre);
