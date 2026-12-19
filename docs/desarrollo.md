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

- RITUAL_NETWORK=1 habilita TestNetworkOptIn. Consulta las ligas y las 24 categorías de economía de PoE 2 de poe.ninja.
- RITUAL_VALIDATION apunta a la carpeta catalog de [este conjunto de datos](https://github.com/saxe78/poe2pricer/tree/50bcf453437593559852b8c7d138438cb2745c80/data). TestExternalCrops y TestOmenCatalogue comprueban los resultados por posición y las confusiones en gris.
- RITUAL_BOARD apunta a guide/ritual.png del mismo conjunto. RITUAL_QA=1 ejecuta además las pruebas de escala y presentación. RITUAL_CATALOG solo se usa para reconstruir firmas.gz con TestBuildFingerprints, apuntando a la carpeta data. Hazlo en una copia aislada y elimina la variable al terminar.
- RITUAL_COLOR, RITUAL_DIM, RITUAL_LOCAL y RITUAL_SHOWN habilitan pruebas con capturas privadas específicas de desarrollo. Se omiten en la compilación pública. Los controles locales de validación de versiones, caché y pérdida de color no dependen de esas imágenes.

- EXP_SCREEN activa TestExpeditionRealFrame con la captura privada de referencia de 1905 × 1076. Comprueba los diez textos, niveles y cantidades a cinco escalas y con desplazamiento y brillo adicional. RITUAL_MARKET_DIR habilita las consultas y la caché. RITUAL_EXP_PROOF es una ruta opcional de salida local para el diagnóstico. No publiques la imagen.
- TestReaderOnPlainText crea texto de prueba y comprueba el motor real incluido en el binario. TestNamedGemRequiresNameAndLevel usa valores sintéticos solo en pruebas. La aplicación solo muestra las cotizaciones de poe.ninja que coincidan con la recompensa y el nivel.
- El trabajo de Windows en GitHub Actions compila y prueba el lector, extrae el ZIP y comprueba que la ventana abre y responde al cierre. La captura real del juego requiere una comprobación aparte.

## Publicar una actualización

1. Actualiza el código y las pruebas. Para una corrección incrementa el último número de VERSION. Para nuevas funciones incrementa el segundo y reinicia el último a cero.
2. Describe la versión en NOTAS.md y añade una entrada a CHANGELOG.md. Comprueba la compilación local y la experiencia en Windows.
3. Sube el cambio completo a main. El flujo de GitHub Actions verifica el proyecto. En el repositorio original, si el número es posterior a la última versión estable, publica la etiqueta vX.Y.Z y adjunta el ZIP y SHA256SUMS.txt en GitHub Releases. Las solicitudes de incorporación solo ejecutan las comprobaciones.
4. Revisa la ejecución en Actions y la descarga en Releases. Para repetir una publicación interrumpida, usa la ejecución manual del flujo sobre main. Si una versión ya es pública, prepara la siguiente corrección con otro número.

La descarga principal se llama RewardPriceDetector-Windows-x64.zip. El archivo con el nombre histórico RitualPriceDetector-Windows-x64.zip tiene los mismos bytes y mantiene los enlaces anteriores. El programa comprueba la última versión pública al arrancar. Solo muestra un aviso si existe un ZIP de Windows publicado para una versión estable más reciente. Al pulsar el botón se abre una dirección fija del repositorio en el navegador del usuario. El programa no instala ni ejecuta archivos descargados.

El proceso utiliza el token efímero de GitHub Actions con permiso de escritura de contenido limitado a la tarea de publicación. No requiere credenciales del desarrollador dentro del proyecto.
