# Product Intent — Intención global del producto

## Metadatos

- **Identificador:** PINT-001
- **Proyecto:** [Nombre del proyecto]
- **Versión:** 1.0.0
- **Estado:** Draft | Approved | Superseded
- **Responsable de aprobación:** [Nombre de la persona responsable]
- **Fecha:** [AAAA-MM-DD]
- **Fuentes de origen:** `Historias.md` [hash o referencia inicial]

## 1. Problema que resolvemos

Describe la situación actual, a quién perjudica y qué ocurre si no se resuelve.

## 2. Motivación y propósito

Explica por qué merece la pena construir esta aplicación y qué resultado humano o operativo buscamos.

## 3. Contexto de uso

Describe el entorno real en el que operará la aplicación (tipo de organización, conectividad, dispositivos, volumen esperado y condicionantes del día a día).

## 4. Usuarios y beneficiarios

- **[Rol / perfil 1]:** qué necesita conseguir y qué límite de autoridad tiene.
- **[Rol / perfil 2]:** qué necesita conseguir y qué límite de autoridad tiene.

## 5. Objetivos del producto (`OBJ`)

- **OBJ-001:** [Resultado observable en voz activa].
- **OBJ-002:** [Resultado observable en voz activa].
- **OBJ-003:** [Resultado observable en voz activa].

## 6. Alcance global y no-objetivos (`NOBJ`)

### Dentro del alcance inicial

- [Capacidad principal 1]
- [Capacidad principal 2]

### Fuera del alcance (No-objetivos explícitos)

- **NOBJ-001:** No construiremos [función o complejidad excluida] — *Motivo:* [evitar desvío de alcance].
- **NOBJ-002:** No construiremos [función o complejidad excluida] — *Motivo:* [evitar desvío de alcance].

## 7. Orden de prioridades ante conflictos

Cuando dos cualidades no puedan maximizarse a la vez, cualquier agente o diseño desempatará siguiendo este orden de mayor a menor prioridad:

1. [Ej.: Seguridad y control de permisos]
2. [Ej.: Integridad y exactitud de los datos]
3. [Ej.: Claridad de uso y accesibilidad]
4. [Ej.: Rendimiento percibido]
5. [Ej.: Velocidad de desarrollo]

## 8. Clasificación técnica y operativa desde `Historias.md`

### Restricciones obligatorias (`CON` — pasan a `constitution.md`)

- **CON-001:** [Stack, sistema operativo, idioma, privacidad o límite innegociable].
- **CON-002:** [Límite innegociable].

### Preferencias negociables (`PREF` — se evalúan en Arquitectura y `plan.md`)

- **PREF-001:** [Preferencia deseada y bajo qué condición podría proponerse otra alternativa].

### Supuestos pendientes de verificar (`ASM` — deben comprobarse antes o durante `plan.md`)

- **ASM-001:** [Afirmación aún no verificada y cómo se comprobará].

## 9. Criterios de desempate delegados al agente

> Nota: Esta guía orienta decisiones internas dentro del alcance aprobado. Nunca reduce ni sustituye la aprobación inicial del alcance en el chat ni los 4 grupos de reglas `ask` del arnés (push/publicar, archivos de gobierno, instalar dependencias, destructivo fuera de Git).

- **Autonomía plena dentro del alcance aprobado:** nombres internos, estructura local de módulos, refactorizaciones pequeñas que conserven contratos y selección de algoritmos locales acordes con el orden de prioridades (§7).
- **Autonomía condicionada (documentar justificación en `plan.md` o seguimiento):** descartar una preferencia negociable (`PREF-XXX`) con evidencia técnica clara, o proponer dividir el alcance en funcionalidades.
- **Requiere decisión humana explícita:** modificar objetivos (`OBJ`), incorporar algo listado en no-objetivos (`NOBJ`), alterar restricciones (`CON`), cambiar el modelo de permisos/seguridad, añadir dependencias o servicios externos, o editar este documento (`/speckit.intent.update`).

## 10. Criterios de éxito del producto (`OUT`)

- **OUT-001:** [Señal concreta y método verificable para comprobar que OBJ-001 resuelve el problema real].
- **OUT-002:** [Señal concreta y método verificable para comprobar que OBJ-002 resuelve el problema real].

## 11. Decisiones humanas registradas

| ID | Cuestión aclarada | Decisión aprobada | Alternativas descartadas y motivo | Origen |
| :--- | :--- | :--- | :--- | :--- |
| **DEC-INT-001** | [Pregunta resuelta] | [Elección] | [Por qué se descartó otra opción] | Confirmada por humano / Inferida pendiente |

## 12. Preguntas abiertas y riesgos

| ID | Cuestión o riesgo | Impacto | ¿Bloquea especificar o planificar? |
| :--- | :--- | :--- | :--- |
| **OPEN-001** | [Duda o riesgo] | [Alto / Medio / Bajo] | [Sí / No] |

## 13. Lista de validación antes de aprobar

- [ ] La persona responsable ha confirmado la interpretación expresada con palabras del agente.
- [ ] Los objetivos (`OBJ`) y criterios de éxito (`OUT`) son observables y verificables.
- [ ] Los no-objetivos (`NOBJ`) delimitan claramente qué no debe añadirse.
- [ ] Las restricciones (`CON`), preferencias (`PREF`) y supuestos (`ASM`) están separados sin ambigüedad.
- [ ] No quedan preguntas abiertas bloqueantes sin decisión humana.

## 14. Historial de cambios

| Versión | Fecha | Cambio y motivo | Aprobado por |
| :--- | :--- | :--- | :--- |
| 1.0.0 | [AAAA-MM-DD] | Creación y aprobación inicial a partir de `Historias.md`. | [Nombre] |
