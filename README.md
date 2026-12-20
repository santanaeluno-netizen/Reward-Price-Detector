# Reward Price Detector

![by Exile Forge](https://img.shields.io/badge/by-Exile%20Forge-17232e?labelColor=0c1219&color=e7b958) ![Desarrollador Santana](https://img.shields.io/badge/Desarrollador-Santana-287961) ![Windows x64](https://img.shields.io/badge/Windows-x64-29679c)

**[Descargar para Windows x64 con ejecutable](https://github.com/santanaeluno-netizen/Reward-Price-Detector/releases/latest/download/RewardPriceDetector-Windows-x64.zip)** · [Versiones y cambios](https://github.com/santanaeluno-netizen/Reward-Price-Detector/releases) · [Informar de un problema](https://github.com/santanaeluno-netizen/Reward-Price-Detector/issues/new)

**Reward Price Detector · by Exile Forge** muestra los precios de las recompensas de Ritual y Expedición en *Path of Exile 2*. Es una aplicación gratuita para Windows desarrollada por **Santana**. Las consultas a poe.ninja se hacen por liga, sin claves ni inicio de sesión.

**Para jugar, descarga el ZIP de Windows en Releases.** El botón verde «Code → Download ZIP» descarga el código fuente. Si usabas la versión 0.2.0 o una anterior, cierra esa copia y descarga la nueva una vez. A partir de 0.3.0 puedes instalar las siguientes versiones desde la propia aplicación.

[Download for Windows x64](https://github.com/santanaeluno-netizen/Reward-Price-Detector/releases/latest/download/RewardPriceDetector-Windows-x64.zip) · [English instructions](docs/english.md)

![Ventana de Reward Price Detector](docs/ventana.png)

## Personalizar los atajos

Para usar **4** en Ritual, pulsa **Cambiar** en la fila de Ritual, presiona **4** sin modificadores y haz clic en **Guardar**. Puedes hacer lo mismo con Expedición.

![Ejemplo del editor con la tecla 4 asignada a Ritual](docs/atajos.png)

- Abre **Atajos** para modificar cualquiera de las ocho acciones. Pulsa la fila que quieras editar y después una tecla sola o con **Ctrl**, **Alt** o **Shift**. Puedes editar varias antes de guardar.
- **4**, **Num 4** con Bloq Num activo y **Ctrl + Alt + 4** son atajos distintos. Una tecla asignada puede dejar de servir para jugar o escribir en el chat de PoE 2. Elige una que tengas libre.
- Si dos acciones coinciden, elige otra tecla o pulsa **Intercambiar**. Si Windows rechaza el cambio, libera el atajo o elige otro. **Esc** cancela la selección. **Cancelar** descarta los cambios del editor.
- **Restaurar originales** y **Guardar** recuperan los ocho valores de fábrica. Se mantienen la liga, las áreas de Ritual y Expedición y la duración.

Todos los ejemplos siguientes usan las teclas predeterminadas. Si las cambias, la app mostrará las nuevas asignaciones.

## Primer uso

1. Descarga **RewardPriceDetector-Windows-x64.zip** desde la última versión. Extrae la carpeta completa y ejecuta **RewardPriceDetector.exe**. El ejecutable es portátil y se distribuye sin firma digital.
2. Verifica la liga, espera a que aparezca «Precios listos» y minimiza la ventana.
3. Juega en ventana o sin bordes. Abre el panel de recompensas y aparta el cursor. Mantén el juego en primer plano.
4. **Pulsa Ctrl + Alt + R para Ritual o Ctrl + Alt + E para Expedición.** El primer reconocimiento correcto guarda cada área por separado. Si actualizas desde 0.3.3, se conservan las áreas que ya marcaste.
5. Cambia de mecánica con su atajo. Si una lectura falla, comprueba que el panel esté visible y vuelve a pulsar el atajo. La app conserva las dos áreas al cerrar, cambiar de ventana o usar la otra mecánica.

### Ajuste manual opcional

Si los bordes quedan desplazados, marca las esquinas de la mecánica afectada una sola vez. Puedes hacerlo directamente en el juego.

| Área | Esquina superior izquierda | Esquina inferior derecha |
|---|---|---|
| Expedición | **Ctrl + Alt + 3** antes de la primera runa | **Ctrl + Alt + 4** debajo del último nombre, incluido el margen claro a la derecha |
| Ritual | **Ctrl + Alt + 1** en la primera casilla | **Ctrl + Alt + 2** en la última casilla |

Puedes repetir la calibración directamente con estos atajos aunque el área ya esté guardada. Usa los números de la fila superior del teclado.

| Atajo | Acción |
|---|---|
| **Ctrl + Alt + R** | Lee los iconos de únicos y Omens de Ritual |
| **Ctrl + Alt + T** | Lee el nombre en inglés de una ficha de Ritual bajo el cursor |
| **Ctrl + Alt + E** | Lee los nombres en inglés de Runeshape Combinations en Expedición |
| **Ctrl + Alt + X** | Cancela la lectura u oculta los precios |

Repite la lectura cuando cambien las recompensas. Para cambiar la tecla de una acción, abre **Atajos**.

## Ritual cuando falta una etiqueta

1. Abre los favores de Ritual y señala la recompensa que falta. Cuando aparezca su ficha en inglés, pulsa **Ctrl + Alt + T** y mantén quieto el ratón alrededor de medio segundo.
2. Verás la casilla señalada y una tarjeta con el nombre y la referencia de poe.ninja. Repite **Ctrl + Alt + T** sobre otra recompensa o **Ctrl + Alt + R** para volver al tablero.
3. Si aún no hay un área guardada y la ficha tapa el tablero, aparta el puntero y pulsa **Ctrl + Alt + R** una vez. Si hace falta, marca las esquinas con **Ctrl + Alt + 1** y **Ctrl + Alt + 2**.

**Ctrl + Alt + T** funciona también al volver de Expedición, al cambiar de ventana y al reiniciar. Los 90 segundos solo limitan la ayuda de color. Si otro programa ocupa el atajo, el lector reintenta registrarlo cada dos segundos mientras el juego esté en primer plano.

La app procesa una captura por pulsación. Durante la espera de hasta 12 segundos comprueba la posición del cursor y la ventana activa. **Ctrl + Alt + X** cancela la espera.

El lector coteja el encabezado de la ficha con nombres en inglés de únicos, Omens y otros objetos de intercambio disponibles en el catálogo. Dos lecturas del mismo fotograma deben coincidir. Si no consigue confirmar un nombre, pide otra lectura. Si falta cotización, muestra **s/d**. El precio se refiere al nombre y la liga, sin valorar modificadores individuales.

## Expedición

Pulsa **Ctrl + Alt + E** con la lista visible. Junto a cada fila verás el nombre leído y su valor, cuando esté disponible. En las pilas se muestra el total y el importe por unidad. El lector comprueba que los nombres terminen en un margen libre. Si la selección quedó unos píxeles corta o demasiado ancha, busca el borde de la lista en la misma imagen. Solo acepta un resultado cuando al menos dos lecturas coinciden en el nombre, la cantidad y el nivel.

En mapas de tonos marrones el lector prueba dos niveles de brillo en la misma imagen. Si la lista crece por arriba o por abajo, busca las filas nuevas en el mismo pergamino sin cambiar el área guardada.

En filas con muchas runas el nombre puede aparecer debajo de los símbolos. Incluye ambas líneas al calibrar. Para *Skill: Skyfall* o *Uncut Support Gem* sin nivel visible, el panel indica por qué falta una valoración. *5x Random Currency* y *Verisium Pile* también tienen avisos propios. [Pruebas de lectura y cobertura de mercado](docs/auditoria-expedicion-0.3.3.md).

**Únicos aleatorios.** Para *Unique Helmet*, *Unique Boots*, *Unique Body Armour* y las demás categorías, **Máx.** muestra el nombre y el precio más alto entre las referencias del catálogo. **Sin confirmar** identifica una alternativa de mayor precio cuya obtención es dudosa. Las recetas *Rare Unique Item* y *Very Rare Unique Item* muestran un máximo global de equipo. El resultado es aleatorio y puede estar sujeto a restricciones. [Cómo se calcula y qué objetos cubre](docs/unicos.md).

Para una habilidad como *Repulsion* de nivel 20 se exige una cotización de *Repulsion* del mismo nivel en la liga elegida. Las gemas sin tallar y los materiales de mejora tienen su propia identidad. **No se utilizan como sustitutos.** Los soportes se buscan por el nombre del soporte.

En los datos de [economía de PoE 2 de poe.ninja](https://poe.ninja/docs/api) faltan cotizaciones individuales de muchas habilidades de Expedición. **…** indica que siguen cargándose los precios. **s/d** significa que falta una cotización exacta y vigente. **?** indica que debes comprobar la lectura. Ninguna de esas marcas significa precio cero.

Para calibrar, coloca el puntero en la esquina superior izquierda de la lista y pulsa **Ctrl + Alt + 3**. Haz lo mismo en la esquina inferior derecha con **Ctrl + Alt + 4**. Incluye las runas, los nombres completos y el pequeño margen claro a su derecha. Deja fuera el encabezado y el marco de madera. Aparta el cursor y repite el atajo de Expedición. «Restablecer» reactiva la detección automática solo para esa mecánica.

## Ritual con poco tributo

El lector compara la forma, la luminosidad relativa y el color de los iconos. También puede leer objetos apagados. Haz una lectura a color cuando puedas. Si el mismo tablero se oscurece, repite el atajo en menos de 90 segundos sin cambiar de ventana. El lector comprueba que las posiciones y los objetos sigan coincidiendo antes de aprovechar el color anterior.

| Marca | Significado |
|---|---|
| ex / div | Referencia de poe.ninja para la liga elegida, en Exalted o Divine |
| ~ | La identificación del Omen utilizó el color de la lectura anterior |
| ? | Hay varias identidades posibles. Revisa la ficha del objeto |
| s/d | Recompensa identificada sin precio válido |
| var. | Hay varias bases del mismo nombre. Consulta el intervalo en el panel |

Una casilla sin etiqueta puede contener un objeto valioso. Comprueba las recompensas antes de gastar tributo. La app muestra precios agregados de únicos normales y valores por unidad de los Omens. El dibujo no permite comprobar tiradas, corrupción o cantidades. Los precios pueden diferir de los anuncios individuales y de las ventas.

## Ajuste de la cuadrícula de Ritual

Si los bordes aparecen desplazados, coloca el cursor sobre la esquina exterior superior izquierda de la primera casilla y pulsa **Ctrl + Alt + 1**. Repite en la esquina exterior inferior derecha de la última casilla con **Ctrl + Alt + 2**. Abarca las 12 columnas y 10 filas. «Restablecer» reactiva la detección automática. Hay más detalles en [LEEME.txt](LEEME.txt).

## Actualizaciones y privacidad

Al abrirse, el programa comprueba la última versión estable de este repositorio. Pulsa **Actualizar app** para buscar una actualización o **Instalar v…** si ya hay una disponible. Revisa la versión y confirma la descarga. La aplicación comprueba el ZIP de GitHub, su SHA-256 y el ejecutable, se reinicia y conserva tus ajustes. **GitHub** abre las notas en el navegador.

Mantén el nombre **RewardPriceDetector.exe** y la carpeta extraída en una ubicación con permiso de escritura. Se guarda la copia previa como `RewardPriceDetector.exe.anterior`. Si falla el arranque se intenta restaurarla. La comprobación de integridad no sustituye a una firma digital.

**Actualizar precios** en el panel de precios consulta el mercado con una caché de 30 minutos. Si falla la red, puede usarse la última referencia durante menos de dos horas con un aviso. La hora corresponde a la consulta más antigua del conjunto cargado.

Cada pulsación del atajo procesa una sola captura en memoria. Los píxeles se descartan después del análisis. La ayuda de color mantiene un registro breve de posiciones, nombres y huellas visuales en memoria. El programa consulta categorías y ligas de poe.ninja y la versión pública de GitHub. Solo descarga el paquete de actualización tras tu confirmación. Las capturas y el inventario se quedan en el equipo. Todas las acciones del juego las realiza el jugador.

## Proyecto

- [Pruebas de Ritual, lectura por nombre y calibración](docs/auditoria-ritual-0.3.4.md)
- [Cómo compilar, probar y publicar una versión](docs/desarrollo.md)
- [Historial de cambios](CHANGELOG.md)
- [Créditos y avisos de terceros](AVISOS.txt)
- [Política de herramientas de Grinding Gear Games](https://www.pathofexile.com/developer/docs#policy)

**Reward Price Detector · by Exile Forge · Santana**

This product isn't affiliated with or endorsed by Grinding Gear Games in any way.
