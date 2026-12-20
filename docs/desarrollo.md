# Desarrollo y publicación

**Reward Price Detector · by Exile Forge · Santana**

El código usa Go y la interfaz nativa de Windows. El catálogo de reconocimiento (firmas.gz) se incorpora al ejecutable y contiene descriptores numéricos. Los recursos de Windows se generan a partir de Ritual.ico y Ritual.manifest.

## Compilar

Usa Go con la versión indicada en go.mod y Python 3.10 o posterior. Desde la raíz del proyecto ejecuta el siguiente comando con acceso a internet para descargar las dependencias.

```sh
python3 scripts/build.py
```

En Windows también funciona `py -3 scripts/build.py`. El script verifica las dependencias, genera los recursos con rsrc v0.10.2, ejecuta las pruebas locales y compila para Windows x64. A continuación comprueba el formato PE, el catálogo incrustado y la integridad del archivo ZIP. El resultado se guarda en dist junto a SHA256SUMS.txt.

El proceso descarga eng.traineddata de tessdata_fast 4.1.0 y comprueba su SHA-256 antes de incrustarlo. El modelo y el motor Tesseract se ejecutan localmente. La carpeta internal/stdlibcompat aporta una implementación mínima de las funciones de errores y de prueba que importa el adaptador de OCR, mediante la biblioteca estándar de Go. Ejecuta el script de compilación antes del primer go test para disponer del modelo.

## Probar

```sh
go test -count=1 ./...
go test -race -count=1 ./...
```

El detector de condiciones de carrera requiere un compilador de C compatible. Las pruebas de escritorio de Windows se complementan con una prueba manual en el juego. En modo ventana, comprueba la lectura, el ocultamiento, el ajuste de cuadrícula, los avisos de nueva versión y que los clics atraviesen el panel.

Las pruebas externas son opcionales. Nunca incluyas capturas de jugadores, cachés del mercado, datos de cuenta o claves en un commit.

- RPD_ICON_STRESS activa TestCatalogueShadow y RPD_RITUAL_SAMPLES activa TestRitualLayouts y TestTitleScales. Consulta el [conjunto de pruebas de Ritual](auditoria-ritual-0.3.4.md).
- TestSwitchWithSavedFrames usa RITUAL_COLOR, RITUAL_DIM, RPD_ALLOY_SCREEN, RPD_ORB_SCREEN y RPD_UNIQUE_SCREEN. Se comprueba el comportamiento de las dos áreas sin fotografías en TestLearnOnceInBothOrders y TestLegacyCalibrationAndIndependentResets.
- TestShortcutMigration cubre las nueve parejas antiguas de Ritual y Expedición. TestShortcutFour, TestEveryShortcutEditable, TestShortcutConflictAndCancel, TestShortcutReserved y TestShortcutViews comprueban los números, las ocho acciones, el guardado, los conflictos y los tamaños de la ventana.
- TestCustomNumberWindows comprueba con RegisterHotKey el 4 solo y Ctrl + Alt + 4, la liberación y el rechazo de un atajo ya ocupado. Las pruebas de Windows reservan atajos temporalmente en el hilo de pruebas sin simular entradas. Para ejecutarlas en un escritorio de prueba aislado, usa RPD_HOTKEY_TEST=1 y el comando `go test -buildvcs=false -count=1 -v -run 'Test(TitleRegistration|CustomNumber)Windows' .`
- TestTitleRegistrationWindows se ejecuta en GitHub Actions para Windows o con RPD_HOTKEY_TEST=1 en un escritorio de prueba aislado. Registra temporalmente Ctrl + Alt + T, provoca un conflicto y comprueba la recuperación. No inyecta pulsaciones.
- RITUAL_NETWORK=1 habilita TestNetworkOptIn. Consulta las ligas y las 24 categorías de economía de PoE 2 de poe.ninja.
- RITUAL_VALIDATION apunta a la carpeta catalog de [este conjunto de datos](https://github.com/saxe78/poe2pricer/tree/50bcf453437593559852b8c7d138438cb2745c80/data). TestExternalCrops y TestOmenCatalogue comprueban los resultados por posición y las confusiones en gris.
- RITUAL_BOARD apunta a guide/ritual.png del mismo conjunto. RITUAL_QA=1 ejecuta además las pruebas de escala y presentación. RITUAL_CATALOG solo se usa para reconstruir firmas.gz con TestBuildFingerprints, apuntando a la carpeta data. Hazlo en una copia aislada y elimina la variable al terminar.
- RITUAL_COLOR, RITUAL_DIM, RITUAL_LOCAL y RITUAL_SHOWN habilitan pruebas con capturas privadas específicas de desarrollo. Se omiten en la compilación pública. Los controles locales de validación de versiones, caché y pérdida de color no dependen de esas imágenes.

- RPD_EXPEDITION_CORPUS activa TestExpeditionPublicPanels con 28 recortes externos. La prueba exige que coincidan todas las filas en orden, incluido el multiplicador y el nivel. Consulta la [auditoría de Expedición](auditoria-expedicion-0.3.3.md) para obtener la revisión del conjunto y las instrucciones de reproducción.

- EXP_SCREEN activa TestExpeditionRealFrame con la captura privada de referencia de 1905 × 1076. Comprueba los diez textos, niveles y cantidades a cinco escalas y con desplazamiento y brillo adicional. RITUAL_MARKET_DIR habilita las consultas y la caché. RITUAL_EXP_PROOF es una ruta opcional de salida local para el diagnóstico. No publiques la imagen.
- RPD_ORB_SCREEN y RPD_UNIQUE_SCREEN activan TestExpeditionWarmScenes para las capturas privadas de cinco y siete filas. Cada una se prueba a cinco escalas con selección automática y dos calibraciones incompletas. RITUAL_MARKET_DIR activa además la comprobación de precios y máximos. TestExpeditionWarmBackdrop reproduce en público el fondo cálido con texto generado por el propio programa.
- TestUniqueIdentities, TestUniqueMaxima, TestUniqueRanking y TestUniqueUnconfirmedIsSeparate comprueban el [catálogo de únicos](unicos.md), los empates y la separación de fuentes dudosas. TestUniqueMaximaIsolation verifica la liga, antigüedad, categoría y base. TestNetworkOptIn comprueba las 24 etiquetas usando las cotizaciones reales de la liga predeterminada.
- RPD_ALLOY_SCREEN activa TestExpeditionAlloyScreen con una captura privada de 1274 × 720. Repite la lectura en 20 combinaciones de tamaño y calibración. Con RITUAL_MARKET_DIR verifica también las nueve cotizaciones y la pila de dos unidades. Las pruebas públicas generan franjas de texto sin recursos del juego para verificar el corte de sufijos iguales, los multiplicadores y la carga parcial.
- TestReaderOnPlainText crea texto de prueba y comprueba el motor real incluido en el binario. TestNamedGemRequiresNameAndLevel usa valores sintéticos solo en pruebas. La aplicación solo muestra las cotizaciones de poe.ninja que coincidan con la recompensa y el nivel.
- TestRitualTitleExamples usa RPD_TIP_CASES para evaluar seis capturas externas de desarrollo. TestRitualBoardsWithoutTitles comprueba que el tablero sin ficha abierta no produce precios por nombre. Las pruebas locales incluyen el OCR real y la cancelación del modo de espera. El atajo de ficha habilita una captura por petición. El temporizador solo comprueba coordenadas y ventana hasta consumir esa petición.
- RPD_PUBLIC_TEST=1 activa TestPublicReleaseOptIn. Consulta la última publicación y verifica el paquete sin instalarlo ni ejecutarlo.
- En Windows x64, después de compilar, configura RPD_UPGRADE_TEST=1 y ejecuta `go test -count=1 -v -run '^TestWindowsInPlace$' .`. Una copia de prueba reemplaza su propia imagen en una carpeta temporal, revierte un fallo de inicio provocado y arranca el ejecutable del ZIP compilado localmente. GitHub Actions también comprueba que la ventana del paquete abre y responde al cierre. La captura real dentro del juego requiere otra comprobación.

## Publicar una actualización

1. Actualiza el código y las pruebas. Para una corrección incrementa el último número de VERSION. Para nuevas funciones incrementa el segundo y reinicia el último a cero.
2. Describe la versión en NOTAS.md y añade una entrada a CHANGELOG.md. Comprueba la compilación local y la experiencia en Windows.
3. Sube el cambio completo a main. El flujo de GitHub Actions verifica el proyecto. En el repositorio original, si el número es posterior a la última versión estable, publica la etiqueta vX.Y.Z y adjunta el ZIP y SHA256SUMS.txt en GitHub Releases. Las solicitudes de incorporación solo ejecutan las comprobaciones.
4. Revisa la ejecución en Actions y la descarga en Releases. Para repetir una publicación interrumpida, usa la ejecución manual del flujo sobre main. Si una versión ya es pública, prepara la siguiente corrección con otro número.

La descarga principal se llama RewardPriceDetector-Windows-x64.zip. El archivo con el nombre histórico RitualPriceDetector-Windows-x64.zip tiene los mismos bytes y mantiene los enlaces anteriores. El programa comprueba la última versión pública al arrancar. Solo muestra un aviso si existe un ZIP de Windows publicado para una versión estable más reciente. El botón GitHub abre la publicación en el navegador. «Actualizar app» comprueba la publicación y pide confirmación antes de descargar.

El actualizador acepta solo el ZIP de Windows x64 del repositorio original por HTTPS. Comprueba tamaño y SHA-256 contra los metadatos de la publicación, cuatro entradas regulares esperadas, versión, formato PE y módulo de Go. Esta comprobación depende de la integridad del repositorio y de GitHub. El binario sigue sin firma digital. Antes de publicar cambios en el nombre del módulo, la estructura del ZIP o el protocolo de inicio, mantén compatibilidad con el actualizador instalado.

La sustitución usa una carpeta temporal en el mismo volumen. Conserva el ejecutable anterior, evita sobrescribir documentos sin identificar y espera hasta 16 segundos una señal de la nueva ventana mediante un evento local de Windows asociado a la versión. Si falla el intercambio o el inicio, revierte los movimientos en orden inverso. Los ajustes permanecen en la carpeta de datos.

El proceso utiliza el token efímero de GitHub Actions con permiso de escritura de contenido limitado a la tarea de publicación. No requiere credenciales del desarrollador dentro del proyecto.
