// Package ejemplos guarda el documento pequeño con el que puede empezar cada
// lenguaje (002, RF-020d): una plantilla por tipo y las palabras de cada idioma.
package ejemplos

import (
	"embed"
	"strings"
)

//go:embed plantillas/*.txt
var plantillas embed.FS

// Texto devuelve el ejemplo de un tipo de documento en un idioma, o false si
// no hay ninguno.
func Texto(tipo, idioma string) (string, bool) {
	p, ok := palabras[idioma]
	if !ok {
		return "", false
	}
	b, err := plantillas.ReadFile("plantillas/" + tipo + ".txt")
	if err != nil {
		return "", false
	}
	pares := make([]string, 0, 2*len(p))
	for k, v := range p {
		pares = append(pares, "{{"+k+"}}", v)
	}
	return strings.NewReplacer(pares...).Replace(string(b)), true
}

var palabras = map[string]map[string]string{
	"es": {
		"ayuda":      "Cambia este texto y el dibujo cambia contigo.",
		"clientes":   "clientes",
		"cliente":    "cliente",
		"nombre":     "nombre",
		"correo":     "correo",
		"pedidos":    "pedidos",
		"pedido":     "pedido",
		"fecha":      "fecha",
		"productos":  "productos",
		"producto":   "producto",
		"precio":     "precio",
		"lineas":     "lineas_pedido",
		"cantidad":   "cantidad",
		"recibido":   "Pedido recibido",
		"revisar":    "Revisar el pedido",
		"hay":        "¿Hay existencias?",
		"si":         "sí",
		"no":         "no",
		"enviar":     "Enviar el pedido",
		"avisar":     "Avisar al cliente",
		"terminado":  "Pedido enviado",
		"agotado":    "Sin existencias",
		"Cliente":    "Cliente",
		"Tienda":     "Tienda",
		"Almacen":    "Almacén",
		"Atencion":   "Atención al cliente",
		"hacer":      "Hacer un pedido",
		"reservado":  "Producto reservado",
		"confirmado": "Pedido confirmado",
	},
	"en": {
		"ayuda":      "Change this text and the drawing changes with you.",
		"clientes":   "customers",
		"cliente":    "customer",
		"nombre":     "name",
		"correo":     "email",
		"pedidos":    "orders",
		"pedido":     "order",
		"fecha":      "ordered_on",
		"productos":  "products",
		"producto":   "product",
		"precio":     "price",
		"lineas":     "order_lines",
		"cantidad":   "quantity",
		"recibido":   "Order received",
		"revisar":    "Review the order",
		"hay":        "In stock?",
		"si":         "yes",
		"no":         "no",
		"enviar":     "Ship the order",
		"avisar":     "Tell the customer",
		"terminado":  "Order shipped",
		"agotado":    "Out of stock",
		"Cliente":    "Customer",
		"Tienda":     "Shop",
		"Almacen":    "Warehouse",
		"Atencion":   "Customer service",
		"hacer":      "Place an order",
		"reservado":  "Product reserved",
		"confirmado": "Order confirmed",
	},
	"pt": {
		"ayuda":      "Altere este texto e o desenho muda consigo.",
		"clientes":   "clientes",
		"cliente":    "cliente",
		"nombre":     "nome",
		"correo":     "email",
		"pedidos":    "encomendas",
		"pedido":     "encomenda",
		"fecha":      "data_encomenda",
		"productos":  "produtos",
		"producto":   "produto",
		"precio":     "preco",
		"lineas":     "linhas_encomenda",
		"cantidad":   "quantidade",
		"recibido":   "Encomenda recebida",
		"revisar":    "Rever a encomenda",
		"hay":        "Há stock?",
		"si":         "sim",
		"no":         "não",
		"enviar":     "Enviar a encomenda",
		"avisar":     "Avisar o cliente",
		"terminado":  "Encomenda enviada",
		"agotado":    "Sem stock",
		"Cliente":    "Cliente",
		"Tienda":     "Loja",
		"Almacen":    "Armazém",
		"Atencion":   "Apoio ao cliente",
		"hacer":      "Fazer uma encomenda",
		"reservado":  "Produto reservado",
		"confirmado": "Encomenda confirmada",
	},
	"fr": {
		"ayuda":      "Modifiez ce texte et le dessin change avec vous.",
		"clientes":   "clients",
		"cliente":    "client",
		"nombre":     "nom",
		"correo":     "courriel",
		"pedidos":    "commandes",
		"pedido":     "commande",
		"fecha":      "date_commande",
		"productos":  "produits",
		"producto":   "produit",
		"precio":     "prix",
		"lineas":     "lignes_commande",
		"cantidad":   "quantite",
		"recibido":   "Commande reçue",
		"revisar":    "Vérifier la commande",
		"hay":        "En stock ?",
		"si":         "oui",
		"no":         "non",
		"enviar":     "Expédier la commande",
		"avisar":     "Prévenir le client",
		"terminado":  "Commande expédiée",
		"agotado":    "Rupture de stock",
		"Cliente":    "Client",
		"Tienda":     "Boutique",
		"Almacen":    "Entrepôt",
		"Atencion":   "Service client",
		"hacer":      "Passer une commande",
		"reservado":  "Produit réservé",
		"confirmado": "Commande confirmée",
	},
}
