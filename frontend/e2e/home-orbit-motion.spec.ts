import { expect, test } from '@playwright/test';

test('首页内外轨道按参考稿反向旋转', async ({ page }, testInfo) => {
  await page.emulateMedia({ reducedMotion: 'no-preference' });
  await page.goto('/');

  const backdrop = page.getByTestId('home-artistic-backdrop');
  const outer = backdrop.locator('.home-guide__ring--outer');
  const inner = backdrop.locator('.home-guide__ring--inner');
  await expect(outer).toHaveCSS('animation-duration', '80s');
  await expect(inner).toHaveCSS('animation-duration', '120s');
  await expect(outer).toHaveCSS('animation-direction', 'normal');
  await expect(inner).toHaveCSS('animation-direction', 'reverse');

  const orbits = backdrop.locator('.home-guide__ring');
  const renderFrame = (time: number) => orbits.evaluateAll((rings, time) => rings.map((ring) => {
    const [animation] = ring.getAnimations();
    animation.pause();
    animation.currentTime = time;
    // 用动画时间定位截图，避免缓慢转动受测试执行速度影响。
    return new DOMMatrixReadOnly(getComputedStyle(ring).transform).b;
  }), time);

  const resting = await renderFrame(0);
  for (const value of resting) expect(value).toBeCloseTo(0);
  await page.screenshot({ path: testInfo.outputPath('orbit-start.png') });

  const moving = await renderFrame(5_000);
  expect(moving[0]).toBeGreaterThan(0);
  expect(moving[1]).toBeLessThan(0);
  await page.screenshot({ path: testInfo.outputPath('orbit-in-motion.png') });
});

test('系统开启减少动态效果时，轨道保持静止', async ({ page }, testInfo) => {
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.goto('/');

  const backdrop = page.getByTestId('home-artistic-backdrop');
  for (const ring of await backdrop.locator('.home-guide__ring').all()) {
    await expect(ring).toHaveCSS('animation-name', 'none');
  }
  await expect(backdrop.locator('.home-guide__ring')).toHaveCount(2);
  await page.screenshot({ path: testInfo.outputPath('reduced-motion.png') });
});
