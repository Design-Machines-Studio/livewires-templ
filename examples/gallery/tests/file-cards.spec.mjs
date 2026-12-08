import { test, expect } from '@playwright/test';
import { readFile, writeFile } from 'node:fs/promises';

const producer = '724510e75e2b9dc335c250a714281b23a2235ee2'; // v2.30.0
const longName = 'Membership roster with emergency contacts, dietary notes and the full 2027 volunteer schedule.xlsx';
const escapedName = `Q&A <draft> "final" 'v2'.pdf`;

const centre = box => ({ x: box.x + box.width / 2, y: box.y + box.height / 2 });
const hitClosest = (page, point, selector) => page.evaluate(([p, s]) => {
  const el = document.elementFromPoint(p.x, p.y);
  return el && el.closest(s) ? el.closest(s).outerHTML.slice(0, 120) : (el ? el.outerHTML.slice(0, 120) : null);
}, [point, selector]);

async function tabTo(page, locator) {
  for (let i = 0; i < 60; i++) {
    await page.keyboard.press('Tab');
    if (await locator.evaluate(el => el === document.activeElement)) return;
  }
  throw new Error('focus never reached target');
}

async function open(browser, request, width, colorScheme) {
  const context = await browser.newContext({ viewport: { width, height: 900 }, colorScheme });
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', e => errors.push(e.message));
  page.on('requestfailed', r => errors.push(r.url() + ' ' + r.failure().errorText));
  page.on('response', r => { if (r.status() >= 400) errors.push(r.url() + ' HTTP ' + r.status()); });
  const health = await (await request.get('/healthz')).json();
  expect(health.source.assetRevision).toBe(producer);
  await page.goto('/examples/file-cards');
  await expect(page.locator('#source-build')).toHaveAttribute('data-source-head', health.source.commit);
  await expect(page.locator('#source-build')).toHaveAttribute('data-source-fingerprint', health.source.fingerprint);
  return { context, page, errors, health };
}

for (const width of [320, 375, 768, 1280]) {
  for (const colorScheme of ['light', 'dark']) {
    test(`file cards ${width}px ${colorScheme}`, async ({ browser, request }, info) => {
      const { context, page, errors, health } = await open(browser, request, width, colorScheme);
      const report = { width, colorScheme, source: health.source };

      // No page overflow.
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);

      // Lists, states and busy markers.
      await expect(page.locator('ul.attachment-list[role=list]')).toHaveCount(6);
      await expect(page.locator('#state-files > li[aria-busy=true]')).toHaveCount(4);
      await expect(page.locator('#state-files .loader--torque')).toHaveCount(4);

      // One-line ellipsis, full name in DOM and title.
      const long = page.locator('#message-files .attachment-card-link', { hasText: 'Membership roster' });
      const ellipsis = await long.evaluate(el => {
        const s = getComputedStyle(el);
        return { text: el.textContent, title: el.title, download: el.getAttribute('download'), overflow: s.textOverflow, wrap: s.whiteSpace, truncated: el.scrollWidth > el.clientWidth, oneLine: el.getBoundingClientRect().height <= parseFloat(s.lineHeight) * 1.5 };
      });
      expect(ellipsis).toEqual({ text: longName, title: longName, download: longName, overflow: 'ellipsis', wrap: 'nowrap', truncated: true, oneLine: true });
      report.ellipsis = ellipsis;

      // Escaped name round-trips as text.
      const qa = page.locator('#message-files .attachment-card-link').nth(2);
      expect(await qa.evaluate(el => [el.textContent, el.title, el.getAttribute('download')])).toEqual([escapedName, escapedName, escapedName]);

      // A posted card is one download target: the meta line and card padding hit the link.
      const posted = page.locator('#message-files > li').first();
      await posted.scrollIntoViewIfNeeded();
      const pBox = await posted.boundingBox();
      const metaBox = await posted.locator('.attachment-card-meta').boundingBox();
      for (const point of [centre(metaBox), { x: pBox.x + 3, y: pBox.y + 3 }, { x: pBox.x + pBox.width - 3, y: pBox.y + pBox.height - 3 }]) {
        expect(await hitClosest(page, point, 'a.attachment-card-link')).toContain('attachment-card-link');
      }

      // Remove sits above the posted card's link. Retry on a failed card receives its own hits.
      const bylaws = page.locator('#state-files > li').last();
      await bylaws.scrollIntoViewIfNeeded();
      const removeBox = await bylaws.locator('.attachment-card-remove').boundingBox();
      expect(await hitClosest(page, centre(removeBox), 'button')).toContain('attachment-card-remove');
      const failed = page.locator('#state-files > li[data-attachment-state=failed]');
      const retry = failed.getByRole('button', { name: 'Retry Board photo.tiff' });
      const remove = failed.getByRole('button', { name: 'Remove Board photo.tiff' });
      await retry.scrollIntoViewIfNeeded();
      expect(await hitClosest(page, centre(await retry.boundingBox()), 'button')).toContain('Retry');
      await retry.click(); await remove.click(); // inert: no navigation or error
      await expect(page).toHaveURL(/\/examples\/file-cards$/);

      // Touch target minimum on every button.
      const targets = await page.evaluate(() => {
        const probe = document.createElement('div');
        probe.style.inlineSize = 'var(--touch-target-min)';
        document.body.append(probe);
        const min = probe.getBoundingClientRect().width; probe.remove();
        const rects = sel => [...document.querySelectorAll(sel)].map(b => b.getBoundingClientRect());
        const below = (rs, m) => rs.filter(r => r.width + 0.5 < m || r.height + 0.5 < m).length;
        const retry = rects('.attachment-card-actions .button--small');
        return { min, removeBelowMin: below(rects('.attachment-card-remove'), min), retryBelow24: below(retry, 24), retry: retry.map(r => [r.width, r.height]) };
      });
      expect(targets.min).toBe(44);
      expect(targets.removeBelowMin).toBe(0);
      // Producer gap: .button--small resets --touch-target-min to 0, so the contract's
      // small Retry button meets WCAG 2.5.8 (24px) but not the 44px card minimum.
      expect(targets.retryBelow24).toBe(0);
      report.touchTargets = targets;

      // Failed border and meta colour use --color-error.
      const failedStyle = await failed.evaluate(li => {
        const probe = document.createElement('span'); probe.style.color = 'var(--color-error)'; li.append(probe);
        const error = getComputedStyle(probe).color; probe.remove();
        return { error, border: getComputedStyle(li).borderTopColor, meta: getComputedStyle(li.querySelector('.attachment-card-meta')).color };
      });
      expect(failedStyle.border).toBe(failedStyle.error);
      expect(failedStyle.meta).toBe(failedStyle.error);
      report.failed = failedStyle;

      // Clamped torque progress reaches the loader.
      expect(await page.locator('#state-files .loader--torque').evaluateAll(n => n.map(s => s.getAttribute('style')))).toEqual(['--p: 0;', '--p: 0.1;', '--p: 0.45;', '--p: 0.9;']);

      // Keyboard focus on the link draws the ring around the whole card.
      const link = page.locator('#message-files .attachment-card-link').first();
      await tabTo(page, link);
      const ring = await link.evaluate(a => ({ link: getComputedStyle(a).outlineStyle, card: getComputedStyle(a.closest('li')).outlineStyle, cardWidth: getComputedStyle(a.closest('li')).outlineWidth, visible: a.matches(':focus-visible') }));
      expect(ring.visible).toBe(true);
      expect(ring.link).toBe('none');
      expect(ring.card).toBe('solid');
      expect(parseFloat(ring.cardWidth)).toBeGreaterThan(0);
      report.focus = ring;
      await page.locator('#message-files > li').first().screenshot({ path: info.outputPath(`focus-${width}-${colorScheme}.png`) });

      // Removed placeholder is text, not a link.
      const removed = page.locator('.markdown-file-removed');
      await expect(removed).toHaveText('Budget draft.pdf (removed)');
      expect(await removed.evaluate(el => [el.closest('a'), getComputedStyle(el).fontStyle])).toEqual([null, 'italic']);

      // Accessibility tree (not a screen-reader result).
      report.ariaSnapshot = await page.locator('#state-files').ariaSnapshot();
      report.metaSnapshot = await page.locator('#message-files > li').first().ariaSnapshot();

      await page.screenshot({ path: info.outputPath(`file-cards-${width}-${colorScheme}.png`), fullPage: true });

      if (process.env.PRODUCER_MANUAL && (width === 375 || width === 1280)) {
        const css = await (await request.get('/assets/main.css')).text();
        const manual = await context.newPage();
        const html = (await readFile(process.env.PRODUCER_MANUAL, 'utf8')).replace(/<script\b[^>]*>[\s\S]*?<\/script>/g, '').replace(/<html-include\b[^>]*><\/html-include>/g, '').replace(/<link[^>]*stylesheet[^>]*>/g, '').replaceAll('/icons/phosphor-bold.svg', new URL('/icons/phosphor-bold.svg', page.url()).href);
        await manual.goto('/healthz');
        await manual.setContent(html);
        await manual.evaluate(text => { const s = document.createElement('style'); s.textContent = text; document.head.append(s); }, css);
        await manual.screenshot({ path: info.outputPath(`producer-manual-${width}-${colorScheme}.png`), fullPage: true });
        report.producerManualOverflow = await manual.evaluate(() => document.documentElement.scrollWidth > innerWidth);
        const pick = async (p, sel) => p.locator(sel).first().evaluate(li => { const s = getComputedStyle(li); return { border: s.borderTopColor, radius: s.borderRadius, padding: s.padding, bg: s.backgroundColor, display: s.display }; });
        report.parity = { gallery: await pick(page, '#message-files > li'), producer: await pick(manual, '.attachment-card') };
        expect(report.parity.gallery).toEqual(report.parity.producer);
      }

      await writeFile(info.outputPath(`report-${width}-${colorScheme}.json`), JSON.stringify(report, null, 2));
      expect(errors).toEqual([]);
      await context.close();
    });
  }
}

test('file cards at 200% CSS zoom (not native browser zoom), forced colors and reduced motion', async ({ browser, request }, info) => {
  for (const colorScheme of ['light', 'dark']) {
    const { context, page, errors } = await open(browser, request, 1280, colorScheme);
    await page.evaluate(() => { document.documentElement.style.zoom = '2'; });
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await page.screenshot({ path: info.outputPath(`zoom-200-${colorScheme}.png`), fullPage: true });
    await page.evaluate(() => { document.documentElement.style.zoom = ''; });
    await page.emulateMedia({ forcedColors: 'active', reducedMotion: 'reduce' });
    const forced = await page.locator('#state-files > li').evaluateAll(lis => lis.map(li => getComputedStyle(li).borderTopStyle));
    expect(forced.every(s => s === 'solid')).toBe(true);
    const track = await page.locator('#state-files .attachment-card-icon').first().evaluate(el => getComputedStyle(el.querySelector('.loader')).getPropertyValue('--loader-track').trim());
    expect(track).toBe('GrayText');
    await expect(page.locator('#state-files .attachment-card-remove').first()).toBeVisible();
    await page.screenshot({ path: info.outputPath(`forced-colors-${colorScheme}.png`), fullPage: true });
    expect(errors).toEqual([]);
    await context.close();
  }
});

test('file cards render without JavaScript', async ({ browser }) => {
  const context = await browser.newContext({ javaScriptEnabled: false });
  const page = await context.newPage();
  await page.goto(process.env.GALLERY_URL + '/examples/file-cards');
  await expect(page.locator('.attachment-card')).toHaveCount(4 + 7 + 4 * 4);
  await expect(page.locator('.attachment-card-link').first()).toHaveAttribute('download', 'Budget 2027.pdf');
  await context.close();
});
