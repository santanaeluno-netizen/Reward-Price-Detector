# Reward Price Detector · by Exile Forge

Developed by **Santana** for the Path of Exile 2 community. Free, portable and unsigned. The interface is in Spanish and item names are in English.

1. Download [RewardPriceDetector-Windows-x64.zip](https://github.com/santanaeluno-netizen/Reward-Price-Detector/releases/latest/download/RewardPriceDetector-Windows-x64.zip). Extract it and open **RewardPriceDetector.exe**.
2. Select your league and wait for **Precios listos**. Minimize the app. Use windowed or borderless mode.
3. Open Ritual Favours. Move your mouse away from the rewards and press **Ctrl + Alt + R**. Press it again after a reroll.
4. If possible, scan the board in color before spending Tribute. A second scan of the same board within 90 seconds can use the earlier colors to distinguish some dim Omens. The **~** marker identifies those prices. **Ctrl + Alt + X** clears the overlay and the saved hint.
5. To calibrate, hover over the top left and bottom right grid corners and press **Ctrl + Alt + 1** and **Ctrl + Alt + 2** respectively. **Restablecer** restores automatic detection.

## Check a missing Ritual item

After scanning the grid, hover over a reward to open its English tooltip. Press **Ctrl + Alt + T** and hold the cursor still for about half a second. You can also press the shortcut first and point to the item within 12 seconds. The app reads one screenshot per key press. Two local OCR passes must agree on a catalog name. The selected cell and the item's price appear in place of the full board overlay. This works even when the initial scan found the grid but no items.

Press **Ctrl + Alt + T** again for another tooltip. Repeat the board scan after 90 seconds, a reroll, a window change or **Ctrl + Alt + X**.

## Expedition

Keep the Runeshape Combinations list visible in English. Move your cursor away and press **Ctrl + Alt + E** after each change. Read the item name, stack total and unit price beside the corresponding row. For manual calibration, point at the top left of the list and press **Ctrl + Alt + 3**, then point at the lower right and press **Ctrl + Alt + 4**. Include runes and names, excluding the title. Calibration is independent of Ritual.

Named skills require the exact name and level from the same league. poe.ninja lacks individual prices for many Expedition gems. The app shows **s/d** in that case. Prices for uncut gems and upgrade materials are never substituted. The English OCR engine runs locally and is included in the executable.

## Reading the results

**?** means the identity needs review. **s/d** means no usable price was found. A missing label is not an indication of value. The overlay uses aggregate prices from poe.ninja for ordinary uniques and per-unit exchange prices for Omens. Check item rolls, variants and quantities in the game before spending Tribute.

The app processes one screen capture locally per manual scan. No screenshots or inventory details are uploaded. At launch it checks GitHub for a newer stable release. If using 0.2.0 or earlier, close the old copy and extract the ZIP once. As of 0.3.0, click **Actualizar app** or **Instalar v…** and confirm the download. The updater verifies the ZIP against the SHA-256 published on GitHub, checks the executable, restarts the application and keeps settings. It keeps the previous executable as `RewardPriceDetector.exe.anterior` and attempts to restore it on startup failure. Keep the original EXE name and use a writable folder. **Actualizar precios** refreshes market data. **GitHub** opens [Releases](https://github.com/santanaeluno-netizen/Reward-Price-Detector/releases/latest).

This product isn't affiliated with or endorsed by Grinding Gear Games in any way.
