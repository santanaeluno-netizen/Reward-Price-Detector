# Cómo leer los máximos de Expedición

Una fila de **2x Orb of Chance** identifica el objeto y la cantidad. La etiqueta muestra el total y el precio por unidad de la liga seleccionada. Una fila de **Unique Helmet** solo identifica una categoría. El juego decide la pieza cuando entrega la recompensa.

| Etiqueta | Qué indica |
|---|---|
| Máx. | El único con el mayor precio agregado válido de la categoría entre las referencias del catálogo. |
| Sin confirmar | Hay un candidato de mayor precio cuya obtención está en duda. Se muestra aparte y queda fuera del máximo principal. |
| Máx. global | Referencia general de equipo para Rare Unique Item y Very Rare Unique Item. La receta no identifica una pieza ni una ranura. |
| Poca oferta | La referencia principal tiene menos de cinco anuncios. |
| s/d | Falta una referencia válida. Puede haber un candidato sin confirmar en la segunda línea. |

**El máximo es orientativo.** No indica el premio que vas a recibir, su probabilidad, una ganancia media ni una venta confirmada. La app desconoce el nivel exacto que generará la receta, las restricciones internas y los pesos de cada resultado. El máximo global puede incluir objetos que no estén disponibles para esa receta. El lector distingue los precios directos de los máximos en el contador.

## Datos y límites

Las 24 etiquetas corresponden a 21 tipos concretos de equipo, joyería en conjunto y dos recetas sin categoría. El lector exige el texto completo en inglés. En joyería se comparan amuletos, anillos y cinturones. En espadas se agrupan las de una y dos manos. Los escudos se comparan entre sí, aparte de focos y carcajes.

En la versión 0.3.2 el [catálogo](../unique_pool.tsv) contiene 299 referencias principales y 7 candidatas de origen incierto. Solo guarda categoría, nombre, base y estado. Es una selección revisable, con cobertura parcial de los objetos nuevos. Las cotizaciones se actualizan desde [poe.ninja](https://poe.ninja/poe2/economy) y pueden cambiar sin actualizar el programa.

1. Se cruzan el nombre y la base exactos con las páginas de armaduras, armas o accesorios de la liga seleccionada. El cálculo aprovecha los datos que ya se consultan para Ritual.
2. Se descartan las variantes especiales, bases modificadas por la forja, objetos corruptos, nombres con varias bases, precios inválidos, datos caducados y entradas sin anuncios. Se excluyen objetos con fuentes específicas conocidas como [Pragmatism](https://hiddenstat.gg/poe2/items/pragmatism) o [The Master's Reach](https://poecaddy.com/patch-notes/0-5-4).
3. Se comparan importes sin redondear en la misma moneda. En un empate se prefiere la pieza con más anuncios y luego se ordena por nombre. El resumen global exige referencias vigentes de los tres grupos de equipo.
4. Cuando hay una candidata dudosa de precio superior, se muestra aparte si hay espacio para el detalle y la referencia principal no tiene poca oferta. Una candidata dudosa nunca sube el máximo de una categoría.

Los precios son agregados por objeto de la liga. Las tiradas concretas pueden tener otro valor. La caché normal dura 30 minutos. Cuando hay problemas de conexión pueden reutilizarse datos marcados como caché durante menos de dos horas.

## Fuentes del catálogo y mantenimiento

- [PoE2DB](https://poe2db.tw/us/Runeshape_Combinations) y [Wikily](https://wikily.gg/path-of-exile-2/expedition/unique-runeshapes) documentan las etiquetas de recompensa. No se dispone de una lista oficial exhaustiva de piezas por receta.
- Los nombres y bases se cotejaron con el mercado y con la [guía de objetos de obtención general de la wiki de PoE 2](https://www.poe2wiki.net/wiki/Guide%3AAnalysis_of_unique_item_tiers). La guía y sus estimaciones comunitarias son anteriores a la versión 1.0 del juego. Esta app no asigna probabilidades a partir de ellas.
- Entre las comprobaciones individuales están [The Vertex](https://www.poe2wiki.net/wiki/The_Vertex), [Leopold’s Applause](https://hiddenstat.gg/poe2/items/leopolds-applause), [Bones of Ullr](https://hiddenstat.gg/poe2/items/bones-of-ullr), [Tabula Rasa](https://www.poe2wiki.net/wiki/Tabula_Rasa) y [Redemption](https://hiddenstat.gg/poe2/items/redemption).
- Hay discrepancias sobre Seven-League Step entre [Exile Nexus](https://exilenexus.com/poe2/uniques/seven-league-step) y [Hiddenstat](https://hiddenstat.gg/poe2/items/seven-league-step). Para The Fallen Formation hay información anterior a su [reintroducción en 1.0](https://poe2dictionary.com/patch-notes/release/683/) y [reportes de una posible restricción](https://www.reddit.com/r/PathOfExile2/comments/1yo89qa/why_are_some_uniques_not_able_to_be_gambled_with/). Ambas piezas quedan como candidatas sin confirmar.

Para mantener el catálogo, revisa los cambios de parche, contrasta la procedencia y usa una fila por identidad normal en unique_pool.tsv. El estado reference permite participar en el máximo. El estado uncertain reserva la referencia secundaria. Omite las piezas exclusivas de jefes o mecánicas verificadas. Comprueba los cambios con las [pruebas del proyecto](desarrollo.md). La tabla se incluye en el ejecutable en cada publicación.
