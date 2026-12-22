-- Corpus de 011 · MySQL. Sin datos reales. Nunca se ejecuta.
CREATE TABLE `clientes` (
  `id` int NOT NULL AUTO_INCREMENT,
  `correo` varchar(255) NOT NULL COMMENT 'correo; único',
  PRIMARY KEY (`id`),
  UNIQUE KEY `correo_uq` (`correo`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `pedidos` (
  `id` int NOT NULL AUTO_INCREMENT,
  `cliente_id` int NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB;

ALTER TABLE `pedidos` ADD CONSTRAINT `pedidos_fk` FOREIGN KEY (`cliente_id`) REFERENCES `clientes` (`id`);

# comentario de almohadilla con ;
INSERT INTO `clientes` (`correo`) VALUES ("a\"; b@ejemplo.invalid");

CREATE TABLE `roto` (`id` int PRIMARY KEY,, );
