// 005 RF-155 · Cosas que tienen explicación: las claves «ayuda.<id>.texto».
import type { ClaveTexto } from "../../shared/i18n/index.svelte";

type Quitar<C> = C extends `ayuda.${infer Id}.texto` ? Id : never;
export type IdAyuda = Quitar<ClaveTexto>;
