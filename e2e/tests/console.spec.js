import { expect, test } from '@playwright/test';

const views = [
  ['overview', '总览'],
  ['inbounds', '入口'],
  ['egress', '出口编排'],
  ['routes', '路由'],
  ['subscriptions', '订阅'],
  ['rulesets', '规则集'],
  ['observability', '观测'],
  ['logs', '日志'],
  ['terminal', '终端'],
  ['settings', '设置'],
];

test('all console views render without page errors or overflow', async ({ page }) => {
  const pageErrors = [];
  page.on('pageerror', (error) => pageErrors.push(error.message));

  for (const [view, label] of views) {
    await page.goto(`/#${view}`);
    await expect(page.locator('.app-shell')).toBeVisible();
    await expect(page.locator('#current-view-label')).toHaveText(label);
    await expect(page.locator('#app .page')).toBeVisible();
    const overflow = await page.evaluate(() => ({
      document: document.documentElement.scrollWidth - document.documentElement.clientWidth,
      body: document.body.scrollWidth - document.body.clientWidth,
    }));
    expect(overflow.document, `${view} document overflow`).toBeLessThanOrEqual(1);
    expect(overflow.body, `${view} body overflow`).toBeLessThanOrEqual(1);
  }

  expect(pageErrors).toEqual([]);
});

test('strategy group editor keeps its actions visible in a short viewport', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.setViewportSize({ width: 1280, height: 480 });
  await page.goto('/#egress');
  await expect(page.locator('.app-shell')).toBeVisible();
  await page.locator('[data-action="egress-tab"][data-tab="groups"]').click();
  await page.locator('[data-action="edit-group"]').first().click();

  const dialog = page.getByRole('dialog', { name: '编辑策略组' });
  await expect(dialog).toBeVisible();
  const layout = await dialog.evaluate((element) => {
    const modalRect = element.getBoundingClientRect();
    const body = element.querySelector('.modal-body');
    const bodyStyle = getComputedStyle(body);
    const footer = element.querySelector('.modal-footer');
    const footerTop = footer.getBoundingClientRect().top;
    const footerBottom = footer.getBoundingClientRect().bottom;
    body.scrollTop = body.scrollHeight;
    return {
      viewportHeight: window.innerHeight,
      modalTop: modalRect.top,
      modalBottom: modalRect.bottom,
      modalClientHeight: element.clientHeight,
      modalScrollHeight: element.scrollHeight,
      bodyOverflowY: bodyStyle.overflowY,
      bodyClientHeight: body.clientHeight,
      bodyScrollHeight: body.scrollHeight,
      bodyScrollTop: body.scrollTop,
      footerTop,
      footerBottom,
      footerTopAfterScroll: footer.getBoundingClientRect().top,
    };
  });

  expect(layout.modalTop).toBeGreaterThanOrEqual(20);
  expect(layout.modalBottom).toBeLessThanOrEqual(layout.viewportHeight - 20);
  expect(layout.modalScrollHeight).toBeLessThanOrEqual(layout.modalClientHeight + 1);
  expect(layout.footerBottom).toBeLessThanOrEqual(layout.modalBottom + 1);
  expect(layout.bodyOverflowY).toBe('auto');
  expect(layout.bodyScrollHeight).toBeGreaterThan(layout.bodyClientHeight);
  expect(layout.bodyScrollTop).toBeGreaterThan(0);
  expect(layout.footerTopAfterScroll).toBeCloseTo(layout.footerTop, 1);
});

test('node and strategy group editors offer preset and custom test URLs', async ({ page }) => {
  await page.goto('/#egress');
  await expect(page.locator('.app-shell')).toBeVisible();

  const nodePreset = page.locator('[data-setting="node-test-url-preset"]');
  await expect(nodePreset).toBeVisible();
  await expect(nodePreset.locator('option')).toHaveCount(11);
  await expect(nodePreset.locator('option[value="baidu"]')).toHaveCount(0);
  await expect(nodePreset.locator('option[value="chatgpt"]')).toHaveCount(1);
  await expect(page.locator('.node-test-url-value')).toHaveText('https://www.gstatic.com/generate_204');
  await nodePreset.selectOption('youtube');
  await expect(page.locator('.node-test-url-value')).toHaveText('https://www.youtube.com/generate_204');
  await nodePreset.selectOption('cloudflare');
  await expect(page.locator('.node-test-url-value')).toHaveText('https://cp.cloudflare.com/generate_204');
  await nodePreset.selectOption('custom');
  const nodeCustomURL = page.locator('#node-test-url');
  await expect(nodeCustomURL).toBeVisible();
  await nodeCustomURL.fill('https://probe.e2e.invalid/generate_204');
  await expect(nodeCustomURL).toHaveValue('https://probe.e2e.invalid/generate_204');
  expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(1);

  let savedGroup = null;
  await page.route('**/api/v1/groups', async (route) => {
    if (route.request().method() !== 'POST') {
      await route.continue();
      return;
    }
    savedGroup = route.request().postDataJSON();
    await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(savedGroup) });
  });

  await page.locator('[data-action="egress-tab"][data-tab="groups"]').click();
  await page.locator('[data-action="edit-group"]').first().click();
  const dialog = page.getByRole('dialog', { name: '编辑策略组' });
  await expect(dialog).toBeVisible();
  await expect(dialog.locator('#form-group-url-field')).toBeHidden();

  await dialog.locator('#form-group-kind').selectOption('urltest');
  await expect(dialog.locator('#form-group-url-field')).toBeVisible();
  await expect(dialog.locator('#form-group-url-hint')).toHaveText('当前地址：https://www.gstatic.com/generate_204');
  await dialog.locator('#form-group-url-preset').selectOption('apple');
  await expect(dialog.locator('#form-group-url-hint')).toHaveText('当前地址：https://captive.apple.com/hotspot-detect.html');
  await dialog.locator('#form-group-url-preset').selectOption('custom');

  const groupCustomURL = dialog.locator('#form-group-url-custom');
  await expect(groupCustomURL).toBeVisible();
  expect(await dialog.evaluate((element) => element.scrollWidth - element.clientWidth)).toBeLessThanOrEqual(1);
  await dialog.getByRole('button', { name: '保存修改' }).click();
  await expect(page.locator('.toast').filter({ hasText: '请填写自定义测速 URL' })).toBeVisible();
  await expect(dialog).toBeVisible();

  const targetURL = 'https://group-probe.e2e.invalid/generate_204';
  await groupCustomURL.fill(targetURL);
  await dialog.getByRole('button', { name: '保存修改' }).click();
  await expect.poll(() => savedGroup?.url).toBe(targetURL);
});

test('theme choice applies and survives reload', async ({ page }) => {
  await page.goto('/#overview');
  await expect(page.locator('.app-shell')).toBeVisible();
  const root = page.locator('html');
  const initial = await root.getAttribute('data-theme');
  await page.locator('#theme-toggle').click();
  const changed = await root.getAttribute('data-theme');
  expect(changed).not.toBe(initial);

  await page.reload();
  await expect(page.locator('.app-shell')).toBeVisible();
  await expect(root).toHaveAttribute('data-theme', changed);
});

test('administrator avatar renders a shield icon instead of initials', async ({ page }) => {
  await page.goto('/#overview');
  await expect(page.locator('.app-shell')).toBeVisible();

  const avatar = page.getByRole('button', { name: '管理员账户' });
  await expect(avatar).toBeVisible();
  await expect(avatar.locator('svg.icon')).toHaveCount(1);
  await expect(avatar).not.toContainText('LX');
});

test('long log messages scroll horizontally and copy the full row', async ({ page }) => {
  await page.goto('/#logs');
  await expect(page.getByRole('log', { name: '应用与内核日志' })).toBeVisible();

  const marker = `e2e-log-layout-${Date.now()}`;
  const requestPath = `/api/v1/nodes/${marker}-${'x'.repeat(320)}`;
  await page.evaluate(async (path) => {
    await fetch(path, { headers: { Accept: 'application/json' } });
  }, requestPath);

  const logRow = page.locator('#logs-console .log-line').filter({ hasText: marker });
  await expect(logRow).toHaveCount(1);
  const layout = await logRow.evaluate((row) => {
    const message = row.querySelector('.log-message');
    const consoleElement = row.closest('#logs-console');
    const messageStyle = getComputedStyle(message);
    const lineStyle = getComputedStyle(row);
    consoleElement.scrollLeft = consoleElement.scrollWidth;
    return {
      rowHeight: row.getBoundingClientRect().height,
      messageWhiteSpace: messageStyle.whiteSpace,
      messageOverflow: messageStyle.overflow,
      messageTextOverflow: messageStyle.textOverflow,
      lineWidth: row.getBoundingClientRect().width,
      lineCursor: lineStyle.cursor,
      role: row.getAttribute('role'),
      tabIndex: row.tabIndex,
      consoleClientWidth: consoleElement.clientWidth,
      consoleScrollWidth: consoleElement.scrollWidth,
      consoleHorizontalOverflow: consoleElement.scrollWidth - consoleElement.clientWidth,
      consoleMaxScrollLeft: consoleElement.scrollLeft,
      documentOverflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    };
  });

  expect(layout.rowHeight, 'long log row height').toBeLessThanOrEqual(28);
  expect(layout.messageWhiteSpace).toBe('nowrap');
  expect(layout.messageOverflow).toBe('visible');
  expect(layout.messageTextOverflow).toBe('clip');
  expect(layout.lineWidth).toBeGreaterThan(layout.consoleClientWidth);
  expect(layout.lineCursor).toBe('copy');
  expect(layout.role).toBe('button');
  expect(layout.tabIndex).toBe(0);
  expect(layout.consoleScrollWidth).toBeGreaterThan(layout.consoleClientWidth);
  expect(layout.consoleHorizontalOverflow, 'log console exposes horizontal scrolling').toBeGreaterThan(1);
  expect(layout.consoleMaxScrollLeft, 'log console can scroll to the end').toBeGreaterThan(1);
  expect(layout.documentOverflow).toBeLessThanOrEqual(1);

  await page.evaluate(() => {
    window.__boxdCopiedLog = '';
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: {
        writeText: async (text) => {
          window.__boxdCopiedLog = text;
        },
      },
    });
  });
  await logRow.locator('.log-time').click();
  await expect(page.locator('.toast').filter({ hasText: '日志已复制' })).toBeVisible();
  const copiedLog = await page.evaluate(() => window.__boxdCopiedLog);
  expect(copiedLog).toContain(marker);
  expect(copiedLog).toContain('[APP]');

  await page.evaluate(() => {
    window.__boxdClipboardFallback = '';
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: undefined });
    document.execCommand = (command) => {
      if (command !== 'copy') return false;
      window.__boxdClipboardFallback = document.querySelector('textarea[aria-hidden="true"]')?.value || '';
      return true;
    };
  });
  await logRow.locator('.log-time').click();
  await expect.poll(() => page.evaluate(() => window.__boxdClipboardFallback)).toContain(marker);
});

test('kernel lifecycle controls are only available on the overview page', async ({ page }) => {
  await page.goto('/#overview');
  await expect(page.locator('.app-shell')).toBeVisible();
  await expect(page.locator('.overview-runtime-actions [data-action="start-kernel"], .overview-runtime-actions [data-action="stop-kernel"]')).toHaveCount(1);

  await page.goto('/#settings');
  await expect(page.getByRole('heading', { name: '关于控制面' })).toBeVisible();
  await expect(page.locator('article.settings-card h2')).toHaveText(['访问安全', 'DNS 配置', '关于控制面', '外观']);
  await expect(page.getByRole('region', { name: '内核基本信息' })).toBeVisible();
  await expect(page.getByText('生命周期由总览页统一管理，此处仅展示基本状态')).toBeVisible();
  const aboutCard = page.locator('article.settings-card').filter({ has: page.getByRole('heading', { name: '关于控制面' }) });
  await expect(aboutCard.locator('.card-head .tag')).toContainText('事件流');
  await expect(page.locator('[data-action="start-kernel"], [data-action="stop-kernel"], [data-action="restart-kernel"]')).toHaveCount(0);
});

test('terminal access page renders mixed-inbound proxy commands and copies them', async ({ page }) => {
  await page.goto('/#terminal');
  await expect(page.getByRole('heading', { name: '应用到终端' })).toBeVisible();
  await expect(page.locator('.terminal-tab')).not.toHaveCount(0);
  await page.evaluate(() => {
    window.__boxdCopiedCommand = '';
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: {
        writeText: async (text) => {
          window.__boxdCopiedCommand = text;
        },
      },
    });
  });
  const copyButton = page.locator('[data-action="copy-terminal-command"]').first();
  await expect(copyButton).toBeVisible();
  await copyButton.click();
  await expect(page.locator('.toast').filter({ hasText: '命令已复制' })).toBeVisible();
  const copiedCommand = await page.evaluate(() => window.__boxdCopiedCommand);
  expect(copiedCommand).toContain('http_proxy');
  expect(copiedCommand).toContain('http://');
});

test('mobile navigation opens and switches views', async ({ page }, testInfo) => {
  test.skip(!testInfo.project.name.startsWith('mobile-'), 'mobile viewport only');
  await page.goto('/#overview');
  await expect(page.locator('.app-shell')).toBeVisible();

  await page.getByRole('button', { name: '打开导航' }).click();
  await expect(page.locator('body')).toHaveClass(/sidebar-open/);
  await page.locator('.sidebar button[data-view="subscriptions"]').click();
  await expect(page.locator('#current-view-label')).toHaveText('订阅');
  await expect(page.locator('body')).not.toHaveClass(/sidebar-open/);
});
