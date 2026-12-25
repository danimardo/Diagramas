/** Bytes en la unidad binaria que mejor se lee, con el formato del idioma. */
export function tamanoLegible(bytes: number, idioma: string): string {
  const unidades = ["byte", "kilobyte", "megabyte", "gigabyte"];
  let valor = bytes;
  let i = 0;
  while (Math.abs(valor) >= 1024 && i < unidades.length - 1) {
    valor /= 1024;
    i++;
  }
  return new Intl.NumberFormat(idioma, { style: "unit", unit: unidades[i]!, unitDisplay: "short", maximumFractionDigits: 1 }).format(valor);
}
