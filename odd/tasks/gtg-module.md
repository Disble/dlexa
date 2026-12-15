# GTG module

Objective: add the RAE/ASALE "Glosario de términos gramaticales" (GTG) to dlexa as search provider, command and extracted content.
Branch: `feat/gtg-module` · Delivery: `ask-on-risk` (local commits only, no push) · Test runner: `go test ./...` · Lint: `go tool --modfile=golangci-lint.mod golangci-lint run ./...`
No requests to rae.es during development: fixtures come from files saved by the user.

## Specs

- **S1 Search.** User: "La primera es el buscador, integrado dentro del buscador interno de dlexa. Para que salga como prioridad, debería estar como la misma prioridad del DPD."
  - `dlexa search <consulta>` includes GTG by default; `--source gtg` restricts to it.
  - GTG and DPD candidates share the same rank, so query affinity decides; equal candidates have a deterministic order.
  - Each GTG result suggests `dlexa gtg <término>`. GTG documents (`/gtg/docs/*.pdf`) are not entries.
- **S2 Command.** User: "Segundo, es su propio comando. Para búsqueda directa."
  - `dlexa gtg <término>` opens one entry; `"complemento directo"` and `complemento-directo` are equivalent.
  - A missing entry ends in the shared not-found fallback that suggests `dlexa search`.
- **S3 Extraction.** User: "Y el tercero es extracción de contenido. Y para la extracción de contenido, ya te paso un PDF con la estructura de las entradas".
  - From the PDF: lema with homonym number; difficulty level (★☆☆ básico, ★★☆ intermedio, ★★★ avanzado); Ejs., Sin., Par., Rel., Fam., Esq., Tab., Refs.; main text; numbered senses with their own fields; "Información complementaria"; terms defined inside another entry (bold); redirects ("papel semántico. > función semántica", "par mínimo. V. en fonología").
  - References to GTG entries become `dlexa gtg <término>`; other links keep only their text. Underlined example words are rendered in bold.
- **S4 Constraints.** User: "sigue patrones de diseño, sigue la arquitectura de software planteada, no haga sobreingeniería innecesaria"; "ya no usamos OpenSpec, sino que utilizamos actualmente ODD".
- **Out of scope:** request rate limiting ("estaría para después"), `#fragment` and `--excerpt` for GTG, the web "rueda de términos", higher search concurrency.
- **Assumptions not verified against real pages:** markup of redirects and homonyms, response for a missing term, and the exact key text returned by `/gtg/srv/keys`.

## Tasks

- [x] T1 Fixture from the saved page "oración yuxtapuesta" (S3) · inline · 278c162
- [x] T2 Fetch, parse and normalize GTG entries (S3) · inline · 278c162
- [x] T3 Module, command, help and wiring (S2) · inline · f2d0bc5
- [x] T4 Search provider, ranking and URL-to-command mapping (S1) · inline · 64ffc89
- [x] T5 README, architecture and both `dlexa-user` skill copies (S1-S3) · inline · closing docs commit

Route: inline for every task. Each one depends on the previous, so there are no parallel units.

## Log

- **L1 (2026-12-15, user, verbatim):** "Perfecto. Verás, vas a leerte la arquitectura de software del proyecto y vas a planificar la inclusión de un nuevo módulo. Va a ser el módulo del GTG. también conocido como glosario de términos gramaticales. Vamos a introducir 3 features de este glosario. La primera es el buscador, integrado dentro del buscador interno de dlexa. Para que salga como prioridad, debería estar como la misma prioridad del DPD. Segundo, es su propio comando. Para búsqueda directa. Y el tercero es extracción de contenido. Y para la extracción de contenido, ya te paso un PDF con la estructura de las entradas "GTG_muestra_entradas_web.pdf". El PDF tiene una estructura muy curiosa, así que te lo recomiendo que lo leas más como imágenes. Eso sería. Igual que siempre, sigue patrones de diseño, sigue la arquitectura de software planteada, no haga sobreingeniería innecesaria. Y punto adicional es que ya no usamos nosotros la versión antigua, que ya ni me acuerdo cómo se llama, los OpenSpec, ya no usamos OpenSpec, sino que utilizamos actualmente ODD, así que utiliza ODD."
- **L2 (2026-12-15, user, excerpt):** "otro agente bien tonto se equivocó antes y se puso a hacer peticiones a lo bruto, sin considerar que nos podían bloquear. Pero me metí a una entrada y me descargué la página completa. [...] una vez terminemos esto, podríamos incluir [...] límite de peticiones consecutivas para evitar que nos bloqueen la herramienta por scripts."
- **L3 (2026-12-15, user, excerpt):** "Ahorita lo importante es hacer lo del GTG. [...] Y ya, pues adelante." Implementation authorized with local commits on this branch and no push.
- **L4 (evidence):** the site's own script requests `/gtg/srv/keys?q=` and splits each item as `label|key`, the DPD contract. The site's CSS names the field classes `ejemplos`, `sinonimos`, `paradigma`, `relacionados`, `familialex`, `esquema`, `tabla`, `referencias`, and `div.sense[n]` for senses.
- **L5 (evidence, T1-T2):** RED: undefined GTG symbols, then `¡ **Qué**` spacing. GREEN: focused tests, full suite and lint. DPD output of 21 fixtures (18 rendered, 3 parse errors) is byte-identical to 4c5d21b.
- **L6 (evidence, T3):** RED: undefined command and module symbols. GREEN: the saved entry renders through the production wiring with a stubbed client.
- **L7 (evidence, T4):** RED: tie order, ranking, mapping, normalizer, labels, wiring and `--source`. GREEN: full suite and lint. 120 stubbed searches (markdown/json, default/dpd/search, with 403 and 429) match 4c5d21b except for the added `gtg` source and a GTG provider that still answers when the others fail.
- **L8 (decision, T4):** equal-priority providers used to be ordered by response time. They now keep registration order, so DPD precedes GTG only when both score the same.
- **L9 (lint):** golangci-lint cannot typecheck with the installed Go 1.27 and still prints "0 issues". Run it with `GOTOOLCHAIN=go1.26.1`, the version pinned in `golangci-lint.mod`.
- **L10 (pending):** one manual live check, only when the user asks for it, to confirm the assumptions listed under Specs. Next feature: request rate limiting, planned separately.
