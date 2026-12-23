// Temas que ofrece la interfaz. «actual» (RF-042) no existe en el motor ni en
// la CLI: se resuelve aquí al tema que tenga el editor en ese momento.
export const TEMAS = ["claro", "oscuro", "actual", "monocromatico"] as const;

export function temaEfectivo(tema: string): string {
  if (tema !== "actual") return tema;
  return document.documentElement.dataset.theme === "dark" ? "oscuro" : "claro";
}
