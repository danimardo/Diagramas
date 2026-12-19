---
description: Descubrir, aclarar interactivamente y documentar la intención humana (product-intent.md o specs/<NNN>/intent.md) antes de especificar.
---

## Entrada del usuario

```text
$ARGUMENTS
```

## Misión y límites

Tu misión es descubrir, contrastar y dejar aprobada la **intención humana** antes de generar o modificar especificaciones.

- **Prohibido en esta fase:** escribir código de aplicación, instalar dependencias, crear `spec.md`, `plan.md` o `tasks.md`, o inventar respuestas de negocio en nombre del usuario.
- **Archivos destino:**
  - Si se está definiendo la visión global de una aplicación nueva (o aún no existe `.specify/memory/product-intent.md`), el destino es `.specify/memory/product-intent.md` siguiendo `.specify/templates/product-intent-template.md` (si existe).
  - Si ya existe `.specify/memory/product-intent.md` y el encargo corresponde a una funcionalidad concreta, valora primero la proporcionalidad: si es una errata o cambio trivial, indícalo y no crees documento; si requiere intención, usa modalidad **Lite** o **Standard** en `specs/<NNN-funcionalidad>/intent.md` siguiendo `.specify/templates/feature-intent-template.md`.

## Procedimiento obligatorio paso a paso

1. **Inspección de fuentes existentes:**
   - Lee `$ARGUMENTS` y localiza `Historias.md` (o `historias.md`), `.specify/memory/constitution.md`, `.specify/memory/product-intent.md` y las carpetas `specs/` si existen.
   - Distingue siempre entre lo que el usuario escribió, lo que ya está aprobado en otros documentos y lo que falta por aclarar.
2. **Clasificación preliminar de la lluvia de ideas:**
   - Extrae de `Historias.md` o del encargo: problema, motivación, usuarios, objetivos (`OBJ`), posibles exclusiones (`NOBJ`), tecnologías o límites mencionados (separando candidatos a **restricción obligatoria `CON`**, **preferencia negociable `PREF`** y **supuesto pendiente de verificar `ASM`**) y criterios de éxito (`OUT`).
3. **Entrevista interactiva (una pregunta cada vez):**
   - Identifica huecos críticos: ambigüedades de propósito, conflictos previsibles entre prioridades (seguridad, integridad, sencillez, rendimiento, rapidez), tecnologías cuya obligatoriedad no esté clara y alcance tentador que convenga excluir como **no-objetivo**.
   - Formula **una sola pregunta cada vez**, explicando por qué importa con un ejemplo breve, ofreciendo opciones claras y dando tu recomendación justificada. Espera la respuesta antes de pasar a la siguiente.
   - No repitas preguntas que ya tengan respuesta explícita en `Historias.md` o `constitution.md`.
4. **Confirmación de la interpretación con tus propias palabras:**
   - Cuando no queden dudas bloqueantes, resume con tus propias palabras qué has entendido del propósito, las prioridades, los no-objetivos y las restricciones frente a preferencias.
   - Presenta el borrador estructurado del documento de intención y **pide confirmación explícita («OK»)** antes de escribir o actualizar el archivo (recuerda que los documentos de intención están protegidos como archivos de gobierno).
5. **Escritura y siguiente paso:**
   - Solo tras recibir la aprobación explícita del usuario, guarda el archivo con estado `Approved` y la fecha actual.
   - Indica cuál es el siguiente paso natural en el flujo:
     - En arranque de proyecto nuevo: preparar Arquitectura y `.specify/memory/constitution.md` trasladando las restricciones `CON-XXX`.
     - Con la base del proyecto ya lista: ejecutar el refinamiento de requisitos (si aplica) o lanzar `/speckit.specify` combinando esta intención aprobada con los requisitos correspondientes de `Historias.md`.
