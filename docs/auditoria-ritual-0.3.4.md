# Revisión de calibración y Ritual · 0.3.4

**Reward Price Detector · by Exile Forge · Santana**
20 de diciembre de 2026

## Qué se corrigió

La versión 0.3.3 guardaba las dos selecciones manuales en campos independientes. Se podía perder su uso al cambiar de tamaño o confundir un error de lectura con la necesidad de calibrar. Las lecturas automáticas no dejaban una posición guardada. El atajo de ficha exigía una lectura de Ritual de los últimos 90 segundos en la misma ventana. Otra mecánica o un cambio de foco invalidaba ese requisito.

Ahora la primera lectura correcta guarda cada región por separado. La app lee los ajustes anteriores en la misma carpeta de Windows. Comprueba las líneas y los adornos del tablero en la imagen actual antes de recurrir a la posición guardada. Un cambio de resolución con proporciones muy distintas requiere que el tablero se reconozca de nuevo. Expedición vuelve a buscar el pergamino en la misma captura si falla la selección guardada. Una medición pasajera o fallida deja intactos los ajustes. El usuario puede marcar nuevas esquinas o restablecer solo una de las dos zonas.

El atajo de ficha admite un área guardada o la detección en la captura solicitada. Si una ficha tapa las referencias visuales en el primer uso, conviene pulsar el atajo del tablero con el panel despejado. El límite de 90 segundos sigue protegiendo la referencia de color de una lectura anterior. El lector exige dos coincidencias exactas del nombre y rechaza los títulos incompatibles. Para los títulos naranjas con adornos prueba un segundo filtro de color.

## Resultados acotados a las muestras

| Prueba | 0.3.3 | 0.3.4 |
|---|---:|---:|
| Cuadrículas localizadas en cinco ejemplos públicos con el encabezado visible | 1/5 | 5/5 |
| Títulos de seis imágenes a cuatro escalas | 21/24 | 24/24 |
| Únicos identificados en siete tableros reconstruidos con descriptores de capturas | 151/157 | 156/157 |
| Omens en esos siete tableros | 11/17 | 11/17 |
| Únicos en controles de catálogo a color, casilla de 35 px | 508/527 | 508/527 |
| Únicos en controles de catálogo oscurecidos, casilla de 35 px | 496/527 | 500/527 |
| Omens de catálogo a color, casilla de 35 px | 39/39 | 39/39 |
| Omens de catálogo oscurecidos, casilla de 35 px | 18/39 | 23/39 |

Los controles de catálogo se generan con los mismos dibujos de referencia que dieron origen al índice. Miden el efecto de oscurecer y redimensionar. En la prueba de 35 px se conservaron 16 Omens dudosos para comprobar por nombre y ninguno de los 757 controles ajenos a la selección recibió otra identidad. Los siete tableros usan recortes reconstruidos a partir de descriptores externos y validan también la posición y el tamaño. Hubo cero nombres incorrectos en esos tableros. Los recuentos incluyen abstenciones y solo miden detección. Una identificación correcta puede carecer de cotización.

En una sexta captura pública, la ficha tapaba el encabezado y el localizador automático se abstuvo en ambas versiones. La app puede usar una calibración previa. Los controles de título usan coordenadas conocidas de prueba y comprueban el OCR independientemente del localizador. Dos de las imágenes son recortes de una ficha de único y otra muestra el intercambio. La prueba de lectura por nombre sin ficha abierta se mantuvo negativa en cuatro pantallas de Ritual.

## Alternancia y regresiones

- Se probaron ajustes del formato anterior, guardado en ambos órdenes, carga desde disco, dimensiones proporcionales y borrado independiente.
- Se intercalaron capturas de Ritual a color, Expedición con nueve filas, Ritual oscurecido, Expedición con cinco filas, Ritual a color y Expedición con siete filas. Se guardaron y recargaron los ajustes entre pasos. Ritual localizó diez objetos por captura, incluido un Omen marcado para revisar en gris. El cambio de altura de 723 a 703 px mantuvo la alineación.
- Se comprobó una selección antigua lejos del pergamino y se recuperaron las cinco filas en el mismo fotograma. También se verificó el orden, cantidad y nivel de [256 filas de Expedición en 28 paneles](auditoria-expedicion-0.3.3.md).
- Los ensayos del atajo cubren el vencimiento de la lectura anterior, otra ventana, movimiento del cursor, cancelación y una captura por pulsación. Windows dispone de una prueba aparte del registro y liberación del atajo, sin enviar teclas al juego.
- Las capturas y las pruebas con imágenes externas se procesan localmente. Estas pruebas no cubren una partida en directo ni todas las configuraciones de pantalla.

## Reproducción

Las pruebas normales se ejecutan con `go test -count=1 ./...`. Para reproducir las comparaciones, usa el mismo código de prueba adicional con ambos motores. En 0.3.3 se esperan diferencias con los objetivos de la versión nueva. Consulta [desarrollo](desarrollo.md) para los requisitos de compilación y las variables de entorno.

- `RPD_ICON_STRESS` y `RITUAL_VALIDATION` apuntan a la carpeta [catalog de poe2pricer](https://github.com/saxe78/poe2pricer/tree/50bcf453437593559852b8c7d138438cb2745c80/data/catalog).
- `RPD_RITUAL_SAMPLES` apunta a una carpeta de imágenes externas. Para las pruebas locales se decodificaron a PNG sin cambiar las dimensiones. Las coordenadas del puntero y las posiciones esperadas se encuentran en ritual_samples_test.go. Las escalas de lectura son 100, 80, 125 y 68 por ciento. La última imagen documenta el límite del localizador.

| Archivo local | Imagen de referencia |
|---|---|
| resurgence.png | [Omen of Resurgence](https://staticg.sportskeeda.com/editor/2024/12/918d6-17351469902327-1920.jpg) |
| sinistral.png | [Omen of Sinistral Exaltation](https://www.4fansites.de/bilder/news/path-of-exile-2-ritual-altar-belohnungen-omen-m.jpg) |
| belt.png | [Headhunter](https://staticg.sportskeeda.com/editor/2025/01/43a51-17372973451202-1920.jpg) |
| whittling.png | [Omen of Whittling](https://images.squarespace-cdn.com/content/v1/6694c7917c956c53964034d9/19b96273-ec70-48d6-9e9e-ab1a199a39b2/Screenshot%2B2024-12-20%2B022007.png) |
| amulet.png | [Astramentis](https://img.ssegold.com/images/items/202512180222085144160.png) |
| exchange.png | [Omen of Whittling en intercambio](https://files.mmopixel.com/tinymce/fb291c26-5a90-407f-8b0e-f65a7ec38597.png) |
| arrows.png | [Tablero con flechas](https://cdn.mobalytics.gg/assets/poe-2/images/guides/ritual-guide/ritual-favours.png) |
| favours.png | [Tablero con objetos en dos columnas](https://image.u4n.com/article/202606/C5hDqOzVpNzFAnE4N3JJe7QbxVU3BMJKa7N1auzb.webp) |
| reroll.png | [Tablero con botón de renovación](https://conquestcapped.com/guides/image/catalog/poe_custom/poe_ritual_window_reroll.png) |
| covered.png | [Panel con encabezado tapado](https://staticg.sportskeeda.com/editor/2024/12/b9d45-17352057557788-1920.jpg) |

Las imágenes externas pertenecen a sus titulares y pueden dejar de estar disponibles. Los archivos de prueba, las capturas privadas y la caché de precios quedan fuera del paquete.
