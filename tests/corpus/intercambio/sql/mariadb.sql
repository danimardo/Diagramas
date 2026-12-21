-- Corpus de 011 · MariaDB (se analiza como MySQL, con aviso). Nunca se ejecuta.
CREATE OR REPLACE TABLE `clientes` (
  `id` int NOT NULL AUTO_INCREMENT,
  `correo` varchar(255) NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=Aria;

CREATE SEQUENCE `pedidos_seq` START WITH 1 INCREMENT BY 1;

DELIMITER //
CREATE PROCEDURE `limpiar`()
BEGIN
  DELETE FROM `clientes` WHERE `id` < 0;
END //
DELIMITER ;

INSERT INTO `clientes` (`correo`) VALUES ('a@ejemplo.invalid');
