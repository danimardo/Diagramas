// Adaptador de 013: único punto que importa los bindings de conexiones.
// Valida con Zod cada respuesta y cada evento; el secreto solo sale hacia Go.
import { ConexionesService } from "../../bindings/diagramas/services";
import { ConexionAviso, ConexionEstado } from "../../bindings/events";
import * as c from "../shared/contratos-conexiones";
import type { PuertosConexiones } from "../shared/puertos-conexiones";
import { llamar, oir } from "./wails-espacio";

// Los opcionales sin valor no viajan: el contrato de Go los trata como ausentes.
const aDTO = (x: c.Conexion) => JSON.parse(JSON.stringify(x)) as Parameters<typeof ConexionesService.Guardar>[0];

export function crearPuertosConexionesWails(): PuertosConexiones {
  return {
    listar: (ambito, proyectoId) => llamar(ConexionesService.Listar(ambito, proyectoId), c.conexionDTO.array().nullable().transform((v) => v ?? [])),
    guardar: (x) => llamar(ConexionesService.Guardar(aDTO(x)), c.guardadoDTO),
    borrar: (id) => llamar(ConexionesService.Borrar(id), null),
    categorias: () => llamar(ConexionesService.Categorias(), c.categoriaDTO.array().nullable().transform((v) => v ?? [])),
    borrarCategoria: (id) => llamar(ConexionesService.BorrarCategoria(id), null),
    guardarCategoria: (x) => llamar(ConexionesService.GuardarCategoria(JSON.parse(JSON.stringify(x)) as Parameters<typeof ConexionesService.GuardarCategoria>[0]), c.categoriaDTO),
    estados: (proyectoId) => llamar(ConexionesService.Estados(proyectoId), c.estadoEventoDTO.array().nullable().transform((v) => v ?? [])),
    comprobarAhora: (proyectoId, id) => llamar(ConexionesService.ComprobarAhora(proyectoId, id), c.comprobacionAhoraDTO),
    probarReutilizando: (id) => llamar(ConexionesService.ProbarReutilizando(id), c.infoServidorDTO),
    probar: (id) => llamar(ConexionesService.Probar(id), c.infoServidorDTO),
    credenciales: (id, secreto, guardar) => llamar(ConexionesService.Credenciales(id, secreto, guardar), null),
    olvidar: (id) => llamar(ConexionesService.Olvidar(id), null),
    autorizacion: (proyectoId, id) => llamar(ConexionesService.Autorizacion(proyectoId, id), c.autorizacionDTO),
    autorizar: (proyectoId, id, horarios, zona) => llamar(ConexionesService.Autorizar(proyectoId, id, horarios, zona), c.autorizacionDTO),
    suspender: (proyectoId, id, hasta) => llamar(ConexionesService.Suspender(proyectoId, id, hasta), c.autorizacionDTO),
    actividad: (id) => llamar(ConexionesService.Actividad({ conexionId: id }), c.lecturaDTO.array().nullable().transform((v) => v ?? [])),
    alEstado: (cb) => oir(ConexionEstado, c.estadoEventoDTO, cb),
    alAviso: (cb) => oir(ConexionAviso, c.avisoEventoDTO, cb),
  };
}
