# Historial de cambios

## 0.3.7 · Reward Price Detector

- Expedición identifica el borde del último símbolo cuando queda muy cerca de la cantidad de una recompensa. Corrige filas omitidas, entre ellas las runas Wildness y Summer.
- Mantiene la comprobación del nombre completo y la cantidad antes de asignar un precio de poe.ninja. Conserva las calibraciones y los atajos.
- Añade pruebas de separación a cuatro escalas y comprobaciones contra recortes de dígitos y palabras.

## 0.3.6 · Reward Price Detector

- Estrena ilustraciones para Ritual y Expedición, títulos en Cinzel y marcos de bronce. El arte se incluye en el ejecutable.
- El editor de atajos resalta la acción en curso y los conflictos. Las etiquetas de los objetos mantienen sus posiciones.
- La actualización es visual. Conserva las teclas, las calibraciones y los métodos de reconocimiento y de consulta de precios.

## 0.3.5 · Reward Price Detector

- Asigna una tecla sola o una combinación a cualquiera de las ocho acciones. El botón «Cambiar» abre el editor en la acción elegida.
- Distingue números de la fila superior y del teclado numérico. Permite intercambiar asignaciones y recuperar los atajos originales.
- Conserva los atajos de versiones anteriores y las dos calibraciones. Los avisos, la ayuda y las etiquetas muestran las teclas actuales.
- Comprueba conflictos con Windows al guardar y reintenta los atajos ocupados durante el juego.

## 0.3.4 · Reward Price Detector

- Guarda la primera lectura válida de cada mecánica. Conserva las dos calibraciones previas, permite reiniciar cada una por separado y avisa si falla el guardado.
- Ajusta el tablero de Ritual a la captura actual. Revisa el mismo fotograma de Expedición cuando el área guardada deja de mostrar filas.
- Recupera iconos apagados y armas largas. Admite otra disposición del panel de favores.
- El atajo de ficha usa el área guardada sin exigir un escaneo reciente. Reintenta registrar el atajo si estaba ocupado y aísla mejor los títulos sobre marcos dorados.
- [Resultados y límites de las pruebas](docs/auditoria-ritual-0.3.4.md).

## 0.3.3 · Reward Price Detector

- El lector de Expedición distingue el borde sombreado y la barra de desplazamiento de la última letra del nombre. Recupera filas altas y mejora el texto pequeño.
- Distingue habilidades con nivel y sin él. Explica cuándo faltan el nivel de una gema, la cantidad de Verisium o la identidad de una moneda aleatoria.
- Si se corta el multiplicador de una pila o el final de un nivel entre paréntesis, el lector pide revisar la fila.
- Añade pruebas con paneles anotados en inglés y controles de cantidades. [Mediciones y límites](docs/auditoria-expedicion-0.3.3.md).

## 0.3.2 · Reward Price Detector

- Expedición localiza el pergamino sobre fondos marrones y recupera filas cuando la lista crece fuera del área calibrada.
- Las 24 etiquetas de únicos muestran el máximo orientativo por categoría o una referencia global. Las piezas con dudas de procedencia aparecen aparte. [Criterios y cobertura](docs/unicos.md).
- Se adelanta la carga de gemas sin tallar y equipo. El total de cada pila mantiene la precisión de la cotización antes del redondeo.
- Se añaden pruebas de lectura, límites de calibración, separación de precios, caché y cobertura de categorías.

## 0.3.1 · Reward Price Detector

- Expedición revisa el margen después de la última letra y corrige pequeños errores de selección al leer nombres con el mismo final, como las aleaciones.
- Se mejoró el reconocimiento de cantidades pequeñas. Los multiplicadores dudosos quedan pendientes de revisión.
- La ventana principal muestra una nota antes del primer escaneo y los atajos de calibración de ambas mecánicas.
- Las cotizaciones que todavía se están cargando se distinguen de los nombres sin referencia disponible.

## 0.3.0 · Reward Price Detector

- Ctrl + Alt + T lee el nombre de una ficha de Ritual en inglés tras escanear el tablero. Funciona también si ningún icono recibió una etiqueta.
- Se destaca la casilla señalada y se muestra la referencia de poe.ninja para la liga elegida. Dos lecturas locales de la misma captura deben coincidir.
- «Actualizar app» permite confirmar la descarga de una nueva versión estable, verificarla e instalarla con reinicio y copia de seguridad. «Actualizar precios» mantiene su función independiente.
- Pruebas de nombres, cancelaciones, paquetes inválidos, recuperación y reemplazo del ejecutable en Windows x64.

## 0.2.0 · Reward Price Detector

- Ritual y Expedición en una sola aplicación. Se mantienen las preferencias y los atajos de Ritual.
- Ctrl + Alt + E lee la lista en inglés de Expedición con OCR local. Ctrl + Alt + 3 y 4 permiten definir su zona de lectura.
- Precios de poe.ninja por liga, cantidad, nombre y nivel. Una gema sin coincidencia exacta queda sin precio.
- Prueba de arranque y cierre del ejecutable extraído en Windows antes de publicar.

## 0.1.4 · Ritual Price Detector

- Nueva identidad pública **by Exile Forge**, con **Santana** como desarrollador.
- Botón de GitHub y aviso de nuevas versiones estables de Windows al iniciar.
- Compilación para Windows, pruebas, archivo SHA-256 y proceso de publicación en GitHub Releases.
- Se conservan los atajos, la carpeta de configuración y la lectura de objetos en gris.

## 0.1.3 · Reconocimiento

- Comparación de formas y luminosidad con máscaras para engarces, cantidades y bordes.
- Comprobación adicional de los iconos de una sola casilla y de los Omens que comparten formas.
- Apoyo de una lectura a color anterior durante un máximo de 90 segundos en el mismo tablero.

## 0.1.2 · Omens

- Lectura de Omens y precio por unidad mediante el intercambio de Ritual de poe.ninja.

## 0.1.1 · Cuadrícula

- Ajuste de escala y posición en diferentes resoluciones de pantalla.

## 0.1.0 · Primera versión de Exile Forge Ritual

- Lectura local de únicos mediante un atajo y visualización del precio sobre las recompensas.
