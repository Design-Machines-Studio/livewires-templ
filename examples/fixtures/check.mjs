// Run with the gallery's pinned Playwright dependency.
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
const { chromium, webkit } = createRequire(new URL('../gallery/package.json', import.meta.url))('playwright');
const url = new URL(process.argv[2]);
assert.equal(url.hostname, '127.0.0.1');
for (const engine of [chromium, webkit]) {
  const browser = await engine.launch();
  try {
    for (const width of [320, 1280]) for (const js of [false, true]) {
      const page = await browser.newPage({ javaScriptEnabled: js, viewport: { width, height: 800 }, reducedMotion: 'reduce' });
      page.setDefaultTimeout(4000);
      const errors = [];
      page.on('pageerror', e => errors.push(e.message));
      await page.goto(url.href);
      const q = page.getByRole('searchbox', { name: 'Search completed meetings' });
      const keys = page.keyboard;
      await keys.press('Tab');
      await keys.type('Budget');
      assert.equal(await q.inputValue(), 'Budget');
      await keys.press('Tab');
      await keys.press('ArrowDown');
      await keys.press('Enter');
      const member = page.getByLabel('Facilitator');
      assert.equal(await member.inputValue(), 'ada');
      await keys.press('Escape');
      await keys.press('Shift+Tab');
      assert.equal(await q.evaluate(el => document.activeElement === el), true);
      await keys.press('End');
      if (js) {
        let release;
        const pending = new Promise(resolve => { release = resolve; });
        await page.route('**/?q=Budget*', async route => {
          await pending;
          await route.continue();
        }, { times: 1 });
        await keys.press('Enter');
        await page.getByText('Searching…').waitFor();
        assert.equal(await page.locator('#meetings').getAttribute('aria-busy'), 'true');
        release();
      } else {
        await keys.press('Enter');
      }
      await page.getByText('Matching meetings: 3').waitFor();
      if (js) {
        assert.equal(await q.evaluate(el => document.activeElement === el && el.selectionStart === 6), true);
        assert.equal(await page.locator('#meetings').getAttribute('aria-busy'), 'false');
        await member.selectOption('lee');
        await q.fill('');
        await keys.press('Enter');
        await page.locator('#meeting-count').filter({ hasText: /Lee Chen/ }).waitFor();
        assert.match(await page.locator('#meeting-count').innerText(), /Matching meetings: 3/);
        await member.selectOption('ada');
        await page.route('**/?q=Missing*', route => route.fulfill({ status: 503, body: '' }), { times: 1 });
        await q.fill('Missing');
        await keys.press('Enter');
        await page.getByText(/Search failed/).waitFor();
        await page.getByText('Accessibility review').waitFor();
        await keys.press('Enter');
        await page.getByText('No meetings match.').waitFor();
        await q.fill('Budget');
        await keys.press('Enter');
        await page.getByText('Matching meetings: 3').waitFor();
      }
      const next = page.getByRole('link', { name: 'Next' });
      await next.focus();
      await keys.press('Enter');
      await page.getByText('Budget approval').waitFor();
      assert.equal(new URL(page.url()).search, '?member=ada&page=2&q=Budget');
      assert.equal(new URL(page.url()).hash, '#results-title');
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
      const field = page.getByRole('textbox', { name: /^Quorum/ });
      await field.fill('13');
      await keys.press('Enter');
      const summary = page.locator('#settings-errors');
      await summary.waitFor();
      await page.waitForFunction(() => document.activeElement.id === 'settings-errors');
      await keys.press('Tab');
      await keys.press('Enter');
      await page.waitForFunction(() => document.activeElement.id === 'quorum');
      assert.equal(await field.getAttribute('aria-invalid'), 'true');
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
      await field.fill('6');
      await keys.press('Enter');
      await page.getByText(/Quorum is valid/).waitFor();
      await page.goto(url.href + '?q=' + encodeURIComponent('<b>' + 'X'.repeat(108) + '長' + '</b>'));
      await page.getByText('No meetings match.').waitFor();
      assert.equal(await page.locator('#meeting-count b').count(), 0);
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
      assert.deepEqual(errors, []);
      console.log(engine.name(), width, { js }, 'passed');
      await page.close();
    }
  } finally {
    await browser.close();
  }
}
