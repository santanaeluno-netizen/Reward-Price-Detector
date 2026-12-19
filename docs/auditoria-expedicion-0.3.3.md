# Auditoría de Expedición · 0.3.3

**Reward Price Detector · by Exile Forge · Santana**

19 de diciembre de 2026 · Windows x64 · textos en inglés

La auditoría comenzó con la [versión 0.3.2](https://github.com/santanaeluno-netizen/Reward-Price-Detector/tree/342208d3436339ab6a5396189649c4bd908788fa). Se separaron las pruebas de reconocimiento y las de valoración. El lector trabaja sobre una sola imagen por atajo. Solo los nombres completos, las cantidades y los niveles coincidentes entre dos lecturas pueden producir un valor.

## Fallos reproducidos

1. Un borde oscuro a pocos píxeles del nombre hacía que el detector descartase la fila o incluyera parte del marco en el texto. Ocurrió con *Vorana’s Saga* y *Greater Exalted Orb*. La nueva comprobación busca la franja de papel y la sombra vertical también por encima y por debajo de los caracteres. La prueba de sufijos compartidos protege los nombres terminados en *Alloy*.
2. Algunos trazos pequeños desaparecían al ampliar la imagen y la última letra de *Alloy* se confundía con una «w». Se realzan los trazos dentro del recorte local antes de ampliar, con otra escala si las lecturas discrepan. El límite de altura admite letras más altas como las de *Thrud’s Might* a 3840.
3. *Skill: Skyfall*, *Skill Level 20: Detonate Living*, *Support: Healing Runes* y *Uncut Support Gem* son formatos diferentes. Los dos primeros se tratan como habilidades y solo el segundo muestra un nivel. El programa exige el nombre y el nivel para valorar una habilidad. No presupone nivel 20.
4. Si falta el multiplicador de un objeto apilable o se corta el nivel entre paréntesis, aparece **?**. *Random Currency* y *Verisium Pile* indican por qué no tienen total fijo. Las recompensas de únicos mantienen su [máximo de referencia](unicos.md).

## Comparación con etiquetas independientes

Se usaron 28 imágenes de paneles del [conjunto en inglés de RuneHelper](https://github.com/Denzeriko/RuneHelper/tree/bcf86c062c1e053ea7c62c36d022be797d118c9a/tests/data/en), con 96 nombres normalizados y 113 combinaciones distintas de texto y cantidad. Se pasó cada recorte a tamaño nativo como área seleccionada. Las etiquetas se consultaron al comparar la salida, sin suministrarlas al lector. Un acierto exige la fila correcta, el nombre, la presencia y el valor del multiplicador y el nivel, cuando aparece. Se normalizan mayúsculas, espacios y signos tipográficos.

| Grupo de resolución del conjunto | Paneles | Filas completas | Aciertos 0.3.2 | Aciertos 0.3.3 | Precios directos 0.3.3 | Máximos 0.3.3 | Sin precio 0.3.3 |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1280 | 7 | 66 | 46 | 66 | 44 | 11 | 11 |
| 1920 | 9 | 83 | 39 | 83 | 63 | 11 | 9 |
| 2560 | 8 | 69 | 0 | 69 | 57 | 11 | 1 |
| 3840 | 4 | 38 | 0 | 38 | 37 | 0 | 1 |
| **Total** | **28** | **256** | **85** | **256** | **201** | **33** | **22** |

La 0.3.2 encontró 122 filas y acertó en 85. Entre los aciertos hubo 65 precios directos, 15 máximos y 5 sin precio. La 0.3.3 acertó las 256 en orden. Los recortes estrechos exponen especialmente el fallo del margen. Estos paneles se usaron para depurar el lector y el resultado solo describe esta muestra. Una escena completa, otro idioma, la interfaz escalada, la compresión o un cursor sobre las letras pueden producir otros resultados.

Se emplearon las 24 categorías consultadas a poe.ninja en *Conquerors of Wraeclast* el 19 de diciembre. Las cifras de cobertura corresponden a esa consulta. El máximo de un único representa una posibilidad del catálogo, nunca una recompensa garantizada. Las 22 filas sin cotización exacta incluyen cuatro recompensas de monedas aleatorias y 18 habilidades o soportes. Una referencia de mercado es agregada y no acredita una venta. El lector no emplea precios de otra liga.

## Otras imágenes de juego

Se comprobaron por separado 59 filas legibles en diez imágenes o fotogramas. Se leyó solo el texto del juego, ignorando los importes de otras herramientas y las filas cuyo nombre quedaba fuera del encuadre. Se usó primero la localización automática y luego la selección de la lista. Las dos pasadas dieron las mismas 59 identidades y cantidades. Se obtuvieron 57 precios. *Uncut Support Gem* no indicaba nivel y *Aldur’s Saga* carecía de cotización exacta en los datos consultados. Hay contenido repetido entre imágenes y conjuntos.

| Fuente pública | Filas | Qué se comprobó |
|---|---:|---|
| [RuneHelper, fotograma 8](https://github.com/Denzeriko/RuneHelper/blob/bcf86c062c1e053ea7c62c36d022be797d118c9a/assets/howto.gif) y [panel de moneda](https://github.com/Denzeriko/RuneHelper/blob/bcf86c062c1e053ea7c62c36d022be797d118c9a/assets/screenshot.jpg) | 8 | Sagas, orbes y cantidades distintas del mismo orbe |
| [Aldur Appraiser, fotograma 35](https://github.com/T0nd3/aldur-appraiser/blob/1ce831aba9d2175521e2f6041f62cc25827d17f0/docs/demo.gif) | 3 | Dos materiales y una gema sin nivel visible |
| [ExpeditionWiz](https://github.com/imbermuda/expeditionWiz/blob/8c9d2bcf1bd39e525547e04fe722d4296af1bd57/assets/screenshot.png) | 10 | Aleaciones con nombre repetido al final |
| [RPG Site](https://images.rpgsite.net/image/da49c9a1/169334/original/path-of-exile-2_20260509_return-of-the-ancients-update-28.png), [Mobalytics](https://cdn.mobalytics.gg/uploads/images/poe-2/Remnant_Selection.png) y [nota comunitaria](https://assets.st-note.com/img/1779235751-1AThjx3gmBM8YKoQ9Uudv25D.png?width=1200) | 12 | Orbes Greater, nombres debajo de las runas y barra de desplazamiento |
| [RuneshapePriceChecker](https://github.com/Barragek0/RuneshapePriceChecker/blob/35bfe368b226ea5571fd214e6350b70a85196788/img/example.png) y dos capturas de [PathOfExpedition2](https://github.com/iulicafarafrica/PathOfExpedition2/tree/ed04e8a6f6d202de9c6846ba9cac58bdc5ccc3e5) | 26 | Tres imágenes reservadas para comprobar otras runas, Flux y orbes |

## Prueba generada

Se contrastaron las recetas de [PoE2DB](https://poe2db.tw/us/Runeshape_Combinations) con la [guía de TH.GL](https://pathofexile2.th.gl/guides/all-runeshape-combinations) y el formato de las capturas. Para la prueba se construyeron 324 etiquetas distintas, incluidas las cantidades. Se antepuso el multiplicador y se separaron habilidades, soportes, gemas sin tallar y categorías de únicos. Se siguió el texto que se ve en pantalla para *3x Greater Exalted Orb*. Las filas sintéticas usan la tipografía de la aplicación, fondo uniforme, símbolos de prueba y dos alturas. La forma exacta de cada receta no se ha visto individualmente en partida.

| Familia de prueba | Filas | Con precio directo | Máximos | Sin precio |
|---|---:|---:|---:|---:|
| Aleaciones | 14 | 14 | 0 | 0 |
| Monedas y materiales | 95 | 82 | 0 | 13 |
| Gemas y soportes | 58 | 4 | 0 | 54 |
| Runas | 133 | 124 | 0 | 9 |
| Únicos aleatorios | 24 | 0 | 24 | 0 |
| **Total** | **324** | **224** | **24** | **76** |

En estas filas generadas, las lecturas correctas pasaron de 297 a 324. Esta cifra no mide la precisión en una partida. La comprobación del mercado exige una correspondencia individual. Una gema sin tallar con precio nunca sustituye una habilidad.

## Reproducción

Después de [compilar](desarrollo.md), descarga aparte la revisión enlazada de RuneHelper. Usa su carpeta de datos en inglés, sin instalar ni ejecutar su aplicación. En PowerShell, desde este repositorio, ajusta la ruta al lugar de la descarga.

```powershell
$env:RPD_EXPEDITION_CORPUS = "C:\Pruebas\RuneHelper\tests\data\en"
go test -count=1 -v -run '^TestExpeditionPublicPanels$' .
```

La prueba exige los 28 paneles y las 256 filas en orden. Sin una carpeta de mercado se evalúa solo el reconocimiento. Para medir la cobertura de precios en la liga predeterminada, define también `RITUAL_MARKET_DIR` con una carpeta de caché local. Los precios se consultan a poe.ninja y pueden cambiar.

La compilación ordinaria incluye una prueba sintética de margen estrecho, filas de dos alturas y niveles, además de pruebas de identificadores y multiplicadores incompletos. Las capturas externas y privadas quedan fuera del repositorio y del ejecutable.
