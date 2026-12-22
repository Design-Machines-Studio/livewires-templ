import { test, expect } from '@playwright/test';

const url = '/examples/zone-times';
const ready = page => expect(page.locator('#zone-table input').first()).toBeEnabled();
const geometry = root => root.evaluate(el => {
  const top = el.getBoundingClientRect().y;
  return JSON.stringify([...el.querySelectorAll('td, .day-bar')].map(cell => {
    const box = cell.getBoundingClientRect();
    return [box.x, box.width, box.y - top, box.height].map(Math.round);
  }));
});

for (const width of [320, 390, 760, 1280]) {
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
    const last = table.locator('input').last();
    await last.evaluate(el => el.scrollIntoView({ block: 'center', behavior: 'instant' }));
    const before = await geometry(table);
    const box = await last.boundingBox();
    expect(box.height).toBeGreaterThanOrEqual(24);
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
    await expect(summary.locator('output')).toHaveText('9:14 AM');
    await expect(now).toBeHidden();
    await expect(summary.locator('input')).toBeFocused();

    // One tab stop per table, and clocks cross the viewer's midnight.
    expect(await table.locator('input').evaluateAll(all => all.map(el => el.tabIndex))).toEqual([0, -1, -1, -1, -1]);
    await page.clock.fastForward('14:46:15');
    await expect(summary.locator('output')).toHaveText('12:00 AM');
    await expect(summary.locator('.day')).toHaveText('Tuesday · Yesterday');

    await expect(page.locator('#read-only input')).toHaveCount(0);
    expect(await page.locator('#read-only .now').getAttribute('style')).toBe(readOnly);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    expect(errors).toEqual([]);
  });
}

test('zone times without JavaScript', async ({ browser }) => {
  const context = await browser.newContext({ javaScriptEnabled: false });
  const page = await context.newPage();
  await page.goto(url);
  await expect(page.locator('#zone-table .time').first()).toHaveText(/^\d{1,2}:\d\d [AP]M$/);
  for (const input of await page.locator('input[type=range]').all()) await expect(input).toBeDisabled();
  await expect(page.getByRole('button', { name: 'Now' })).toHaveCount(0);
  await context.close();
});
