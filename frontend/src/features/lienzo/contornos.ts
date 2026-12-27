// 009 RF-115a · Trazados, en un cuadro de 100 × 100 que se estira, de las
// formas que no son un rectángulo.
const poligono = (p: string) => [`M${p}Z`];

export const CONTORNOS: Readonly<Record<string, readonly string[]>> = {
  rombo: poligono("50,1 99,50 50,99 1,50"),
  hexagono: poligono("12,1 88,1 99,50 88,99 12,99 1,50"),
  paralelogramo: poligono("15,1 99,1 85,99 1,99"),
  "paralelogramo-inv": poligono("1,1 85,1 99,99 15,99"),
  trapecio: poligono("15,1 85,1 99,99 1,99"),
  "trapecio-inv": poligono("1,1 99,1 85,99 15,99"),
  bandera: poligono("1,1 99,1 99,99 1,99 14,50"),
  subrutina: ["M1,1H99V99H1Z", "M7,1V99", "M93,1V99"],
  cilindro: ["M1,12C1,-2 99,-2 99,12V88C99,102 1,102 1,88Z", "M1,12C1,26 99,26 99,12"],
};
