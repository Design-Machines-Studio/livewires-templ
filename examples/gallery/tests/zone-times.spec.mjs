import { test, expect } from '@playwright/test';

const url = '/examples/zone-times';
const ready = page => expect(page.locator('#zone-table input').first()).toBeEnabled();
const geometry = root => root.evaluate(el => {
  const top = el.getBoundingClientRect().y;
  return JSON.stringify([...el.querySelectorAll('tbody th, td, .day-bar')].map(cell => {
    const box = cell.getBoundingClientRect();
    return [box.x, box.width, box.y - top, box.height].map(Math.round);
  }));
});

for (const width of [320, 390, 500, 520, 760, 1280]) {
  test(`zone times ${width}px`, async ({ page }, info) => {
    const errors = [];
    page.on('pageerror', e => errors.push(e.message));
    page.on('console', m => { if (m.type() === 'error') errors.push(m.text()); });
    // 9:14 AM in Makassar.
    await page.clock.install({ time: new Date('2026-12-22T01:14:00Z') });
    await page.setViewportSize({ width, height: 900 });
    await page.goto(url);
    await ready(page);

    const summary = page.locator('#zone-summary');
    const readOnly = await page.locator('#read-only .now').getAttribute('style');
    await expect(summary.locator('.time')).toHaveText('9:44 PM');
    await expect(summary.locator('.day')).toHaveText('Monday · Yesterday');
    const now = summary.getByRole('button', { name: 'Now' });
    await expect(now).toBeHidden();

    // Dragging the last bar moves every clock and no cell.
    const table = page.locator('#zone-table');
    // Stacked rows give the place the full row, like the other cells.
    if (width <= 500) {
      const [row, place] = await table.locator('tbody tr').first().evaluate(tr => [tr.clientWidth, tr.querySelector('th').offsetWidth]);
      expect(place).toBe(row);
    }
    const last = table.locator('input').last();
    await last.evaluate(el => el.scrollIntoView({ block: 'center', behavior: 'instant' }));
    const before = await geometry(table);
    const box = await last.boundingBox();
    expect(box.height).toBeGreaterThanOrEqual(24);
    expect(box.width).toBeGreaterThan(100);
    const y = box.y + box.height / 2;
    await page.mouse.move(box.x + 2, y);
    await page.mouse.down();
    for (let i = 1; i <= 12; i++) {
      await page.mouse.move(box.x + box.width * i / 12.5, y);
      expect(await geometry(table)).toBe(before);
    }
    expect(Number(await last.inputValue())).toBeGreaterThan(1300);
    await page.mouse.move(box.x + box.width / 2, y);
    await page.mouse.up();
    await last.press('ArrowRight');
    const value = Number(await last.inputValue());
    expect(Math.abs(value - 735)).toBeLessThanOrEqual(15);
    for (const input of await page.locator('input[type=range]').all()) expect(await input.inputValue()).toBe(String(value));
    const handle = await table.locator('.now').last().boundingBox();
    expect(Math.abs(handle.x + handle.width / 2 - box.x - box.width * value / 1440)).toBeLessThanOrEqual(2);
    await expect(last).toHaveAttribute('aria-valuetext', /^12:\d\d PM\. Their time 12:\d\d PM$/);
    await expect(now).toBeVisible();
    await page.screenshot({ path: info.outputPath(`zone-times-${width}.png`), fullPage: true });

    // Now returns to the present and puts focus back on the slider.
    await now.click();
    await expect(summary.locator('.zone-viewer-time strong')).toHaveText('9:14 AM');
    await expect(now).toBeHidden();
    await expect(summary.locator('input')).toBeFocused();

    // One tab stop per table, and clocks cross the viewer's midnight.
    expect(await table.locator('input').evaluateAll(all => all.map(el => el.tabIndex))).toEqual([0, -1, -1, -1, -1]);
    await page.clock.fastForward('14:46:15');
    await expect(summary.locator('.zone-viewer-time strong')).toHaveText('12:00 AM');
    await expect(summary.locator('.day')).toHaveText('Tuesday · Yesterday');

    await expect(page.locator('#read-only input')).toHaveCount(0);
    expect(await page.locator('#read-only .now').getAttribute('style')).toBe(readOnly);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    expect(errors).toEqual([]);
  });
}

// Each case is a jump across, or on, a day when Toronto's clocks change.
for (const [name, start, value, expected] of [
  ['spring forward, to the end', '2026-03-08T05:30:00Z', 1425, '11:45 PM'],
  ['spring forward, to the start', '2026-03-09T03:00:00Z', 0, '12:00 AM'],
  ['spring forward, to noon', '2026-03-08T05:30:00Z', 720, '12:00 PM'],
  ['fall back, to the end', '2026-11-01T04:30:00Z', 1425, '11:45 PM'],
]) {
  test(`zone times clock change: ${name}`, async ({ page }) => {
    await page.clock.install({ time: new Date(start) });
    await page.goto(url);
    await ready(page);
    const summary = page.locator('#zone-summary');
    // The page's viewer is in Makassar; a patch for another viewer must win.
    await summary.locator('.zone-times').evaluate(el => el.setAttribute('data-signals', '{_zoneViewer: "America/Toronto"}'));
    const input = summary.locator('input');
    await expect(input).toHaveAttribute('aria-valuetext', /, now\. /);
    await input.evaluate((el, v) => { el.value = v; el.dispatchEvent(new Event('input', { bubbles: true })); }, value);
    await expect(summary.locator('.zone-viewer-time strong')).toHaveText(expected);
    await expect(input).toHaveValue(String(value));
  });
}

test('zone times arrow keys pass a skipped hour', async ({ page }) => {
  await page.clock.install({ time: new Date('2026-03-08T06:30:00Z') });
  await page.goto(url);
  await ready(page);
  const summary = page.locator('#zone-summary');
  await summary.locator('.zone-times').evaluate(el => el.setAttribute('data-signals', '{_zoneViewer: "America/Toronto"}'));
  const time = summary.locator('.zone-viewer-time strong');
  await expect(time).toHaveText('1:30 AM');
  await summary.locator('input').press('ArrowRight');
  await summary.locator('input').press('ArrowRight');
  await expect(time).toHaveText('3:00 AM');
  await summary.locator('input').press('ArrowRight');
  await expect(time).toHaveText('3:15 AM');
});

test('zone times without JavaScript', async ({ browser }) => {
  const context = await browser.newContext({ javaScriptEnabled: false });
  const page = await context.newPage();
  await page.goto(url);
  await expect(page.locator('#zone-table .time').first()).toHaveText(/^\d{1,2}:\d\d [AP]M$/);
  for (const input of await page.locator('input[type=range]').all()) await expect(input).toBeDisabled();
  await expect(page.getByRole('button', { name: 'Now' })).toHaveCount(0);
  await context.close();
});
