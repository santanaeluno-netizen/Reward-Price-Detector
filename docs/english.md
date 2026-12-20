# Reward Price Detector · by Exile Forge

Developed by **Santana** for the Path of Exile 2 community. Free, portable and unsigned. The interface is in Spanish and item names are in English.

## Keyboard shortcuts

Select **Cambiar** next to Ritual, press **4** by itself and select **Guardar** to use a single number. The top-row **4**, **Num 4** with Num Lock on and **Ctrl + Alt + 4** are separate shortcuts. Use **Atajos** to change any of the eight actions. Click a row, then press a key on its own or with Ctrl, Alt or Shift. Choose an unused key because the shortcut may also take priority when typing in game chat.

Use **Intercambiar** to swap conflicting actions. Press **Esc** to stop listening or select **Cancelar** to discard edits. **Restaurar originales** followed by **Guardar** restores all original bindings while keeping your saved areas. The examples below use the defaults.

## Getting started

1. Download [RewardPriceDetector-Windows-x64.zip](https://github.com/santanaeluno-netizen/Reward-Price-Detector/releases/latest/download/RewardPriceDetector-Windows-x64.zip). Extract it and open **RewardPriceDetector.exe**.
2. Select your league and wait for **Precios listos**. Minimize the app. Use windowed or borderless mode.
3. Press **Ctrl + Alt + R** for Ritual or **Ctrl + Alt + E** for Expedition. The first successful scan saves each area separately. Existing manual areas carry over from version 0.3.3. Only mark the corners if alignment needs correction. Use **Ctrl + Alt + 1** and **Ctrl + Alt + 2** for the top left and bottom right of the Ritual grid, or **Ctrl + Alt + 3** and **Ctrl + Alt + 4** for the Expedition list. Include the first rune, final row and light margin after the last letter.
4. Open Ritual Favours. Move your mouse away from the rewards and press **Ctrl + Alt + R**. Press it again after a reroll.
5. If possible, scan the board in color before spending Tribute. A second scan of the same board within 90 seconds can use the earlier colors to distinguish some dim Omens. The **~** marker identifies those prices. **Ctrl + Alt + X** clears the overlay and the saved hint.
6. **Restablecer** asks for confirmation before clearing the selected area. Your other area stays saved.

## Check a missing Ritual item

Hover over the reward until its English tooltip opens. Press **Ctrl + Alt + T** and hold the cursor still for about half a second. Two local OCR passes must agree on a catalog name. The app takes one screenshot per key press. If the tooltip blocks the first scan, move the cursor away and press **Ctrl + Alt + R** once to locate the board.

Press **Ctrl + Alt + T** for each additional item. Saved areas remain available after switching windows, using Expedition or restarting the app. Only the color hint expires after 90 seconds. If another program holds the shortcut, release it. The app retries registration every two seconds while the game is active.

## Expedition

Keep the Runeshape Combinations list visible in English. Move your cursor away and press **Ctrl + Alt + E** after each change. Read the item name, stack total and unit price beside the corresponding row. For manual calibration, point at the top left of the list and press **Ctrl + Alt + 3**, then point at the lower right and press **Ctrl + Alt + 4**. Include runes and names, excluding the title. The detector corrects small right-edge errors in the same screenshot and requires two matching readings, including stack size. A **…** indicates that the market feed is still loading.

The reader checks both dim and bright parchment in a single frame and can recover new rows outside a short calibration. **Máx.** shows the highest eligible market reference in the app's partial catalog for that item slot. **Sin confirmar** marks a higher-priced candidate with uncertain drop restrictions, excluded from the main reference. **Máx. global** covers equipment across all slots when the recipe specifies no slot. The game rolls the reward. The overlay cannot verify the recipe's full drop pool, predict the result or calculate expected profit. [Catalog and methodology in Spanish](unicos.md).

Include the whole list when calibrating, including names below the rune tiles. The reader checks the parchment edge and sharpens small text locally. A skill with no visible level, random currency and a Verisium pile with no visible amount each have a specific message. [Expedition test results in Spanish](auditoria-expedicion-0.3.3.md).

Named skills require the exact name and level from the same league. poe.ninja lacks individual prices for many Expedition gems. The app shows **s/d** in that case. Prices for uncut gems and upgrade materials are never substituted. The English OCR engine runs locally and is included in the executable.

## Reading the results

**?** means the identity needs review. **s/d** means no usable price was found. A missing label is not an indication of value. The overlay uses aggregate prices from poe.ninja for ordinary uniques and per-unit exchange prices for Omens. Check item rolls, variants and quantities in the game before spending Tribute.

The app processes one screen capture locally per manual scan. No screenshots or inventory details are uploaded. At launch it checks GitHub for a newer stable release. If using 0.2.0 or earlier, close the old copy and extract the ZIP once. As of 0.3.0, click **Actualizar app** or **Instalar v…** and confirm the download. The updater verifies the ZIP against the SHA-256 published on GitHub, checks the executable, restarts the application and keeps settings. It keeps the previous executable as `RewardPriceDetector.exe.anterior` and attempts to restore it on startup failure. Keep the original EXE name and use a writable folder. **Actualizar precios** refreshes market data. **GitHub** opens [Releases](https://github.com/santanaeluno-netizen/Reward-Price-Detector/releases/latest).

This product isn't affiliated with or endorsed by Grinding Gear Games in any way.
