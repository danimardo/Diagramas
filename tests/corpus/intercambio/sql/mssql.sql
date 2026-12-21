-- Corpus de 011 · SQL Server. Sin datos reales. Nunca se ejecuta.
CREATE TABLE [dbo].[clientes] (
  [id] INT IDENTITY(1,1) NOT NULL,
  [correo] NVARCHAR(255) NOT NULL,
  [nombre ; raro] NVARCHAR(100) NULL,
  CONSTRAINT [PK_clientes] PRIMARY KEY CLUSTERED ([id])
);
GO

CREATE TABLE [dbo].[pedidos] (
  [id] INT NOT NULL PRIMARY KEY,
  [cliente_id] INT NOT NULL
);
GO

ALTER TABLE [dbo].[pedidos] ADD CONSTRAINT [FK_pedidos_clientes]
  FOREIGN KEY ([cliente_id]) REFERENCES [dbo].[clientes] ([id]);
GO

INSERT INTO [dbo].[clientes] ([correo]) VALUES (N'a@ejemplo.invalid');
GO

CREATE TABLE [dbo].[roto] ([id] INT PRIMARY KEY,, );
GO
