# Reward Price Detector · by Exile Forge

Developed by **Santana** for the Path of Exile 2 community. Free, portable and unsigned. The interface is in Spanish and item names are in English.

1. Download [RewardPriceDetector-Windows-x64.zip](https://github.com/santanaeluno-netizen/Reward-Price-Detector/releases/latest/download/RewardPriceDetector-Windows-x64.zip). Extract it and open **RewardPriceDetector.exe**.
2. Select your league and wait for **Precios listos**. Minimize the app. Use windowed or borderless mode.
3. **Calibrate each mechanic before the first scan.** Click **Calibrar** for help. In the game, use **Ctrl + Alt + 1** then **Ctrl + Alt + 2** for the upper-left and lower-right corners of the Ritual grid. Use **Ctrl + Alt + 3** then **Ctrl + Alt + 4** for Expedition. Include the first rune, the final row and the light margin after the last letter. Both regions are saved separately. Repeat these shortcuts after moving the panel or changing resolution.
4. Open Ritual Favours. Move your mouse away from the rewards and press **Ctrl + Alt + R**. Press it again after a reroll.
5. If possible, scan the board in color before spending Tribute. A second scan of the same board within 90 seconds can use the earlier colors to distinguish some dim Omens. The **~** marker identifies those prices. **Ctrl + Alt + X** clears the overlay and the saved hint.
6. **Restablecer** restores automatic detection.

## Check a missing Ritual item

After scanning the grid, hover over a reward to open its English tooltip. Press **Ctrl + Alt + T** and hold the cursor still for about half a second. You can also press the shortcut first and point to the item within 12 seconds. The app reads one screenshot per key press. Two local OCR passes must agree on a catalog name. The selected cell and the item's price appear in place of the full board overlay. This works even when the initial scan found the grid but no items.

Press **Ctrl + Alt + T** again for another tooltip. Repeat the board scan after 90 seconds, a reroll, a window change or **Ctrl + Alt + X**.

## Expedition

Keep the Runeshape Combinations list visible in English. Move your cursor away and press **Ctrl + Alt + E** after each change. Read the item name, stack total and unit price beside the corresponding row. For manual calibration, point at the top left of the list and press **Ctrl + Alt + 3**, then point at the lower right and press **Ctrl + Alt + 4**. Include runes and names, excluding the title. The detector corrects small right-edge errors in the same screenshot and requires two matching readings, including stack size. A **…** indicates that the market feed is still loading.

The reader checks both dim and bright parchment in a single frame and can recover new rows outside a short calibration. **Máx.** shows the highest eligible market reference in the app's partial catalog for that item slot. **Sin confirmar** marks a higher-priced candidate with uncertain drop restrictions, excluded from the main reference. **Máx. global** covers equipment across all slots when the recipe specifies no slot. The game rolls the reward. The overlay cannot verify the recipe's full drop pool, predict the result or calculate expected profit. [Catalog and methodology in Spanish](unicos.md).

Include the whole list when calibrating, including names below the rune tiles. The reader checks the parchment edge and sharpens small text locally. A skill with no visible level, random currency and a Verisium pile with no visible amount each have a specific message. [Expedition test results in Spanish](auditoria-expedicion-0.3.3.md).

Named skills require the exact name and level from the same league. poe.ninja lacks individual prices for many Expedition gems. The app shows **s/d** in that case. Prices for uncut gems and upgrade materials are never substituted. The English OCR engine runs locally and is included in the executable.

## Reading the results

**?** means the identity needs review. **s/d** means no usable price was found. A missing label is not an indication of value. The overlay uses aggregate prices from poe.ninja for ordinary uniques and per-unit exchange prices for Omens. Check item rolls, variants and quantities in the game before spending Tribute.

The app processes one screen capture locally per manual scan. No screenshots or inventory details are uploaded. At launch it checks GitHub for a newer stable release. If using 0.2.0 or earlier, close the old copy and extract the ZIP once. As of 0.3.0, click **Actualizar app** or **Instalar v…** and confirm the download. The updater verifies the ZIP against the SHA-256 published on GitHub, checks the executable, restarts the application and keeps settings. It keeps the previous executable as `RewardPriceDetector.exe.anterior` and attempts to restore it on startup failure. Keep the original EXE name and use a writable folder. **Actualizar precios** refreshes market data. **GitHub** opens [Releases](https://github.com/santanaeluno-netizen/Reward-Price-Detector/releases/latest).

This product isn't affiliated with or endorsed by Grinding Gear Games in any way.
