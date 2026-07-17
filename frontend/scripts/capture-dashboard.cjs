const { chromium } = require('playwright');
const path = require('path');
const fs = require('fs');

const BASE_URL = process.env.REPORT_CAPTURE_BASE_URL || 'http://localhost:3000';
const jwt = process.argv[2];

(async () => {
  console.log("REPORT_CAPTURE_BASE_URL:", BASE_URL);

  const screenshotDir = path.join(__dirname, '..', 'screenshots');
  fs.mkdirSync(screenshotDir, { recursive: true });

    try{
  const browser = await chromium.launch({
    headless: true
  });

  const page = await browser.newPage({
    viewport: {
      width: 1400,
      height: 2000
    }
  });

  await page.addInitScript((token) => {
    localStorage.setItem(
        'agronexus.access_token',
        token.replace('Bearer ', '')
    );
    }, jwt);
    console.log("JWT RECEIVED:");
    console.log(jwt);
 await page.goto(BASE_URL, {
  waitUntil: "networkidle",
});

console.log("After first goto:", await page.url());

await page.reload({
  waitUntil: "networkidle",
});

console.log("After reload:", await page.url());

await page.goto(`${BASE_URL}/dashboard/gis`, {
  waitUntil: "networkidle",
});

console.log("After dashboard goto:", await page.url());

await page.waitForTimeout(5000);

console.log("Final URL:", await page.url());

console.log("Access token in browser:");
console.log(
  await page.evaluate(() =>
    localStorage.getItem("agronexus.access_token")
  )
);
  const screenshotPath = path.join(
    __dirname,
    '..',
    'screenshots',
    'dashboard.png'
  );
console.log("Taking screenshot...");
console.log(screenshotPath);
  await page.screenshot({
    path: screenshotPath,
    fullPage: true
  });
console.log("Screenshot saved.");
  await browser.close();
}catch (error) {
    console.error("PLAYWRIGHT ERROR:");
    console.error(error);
    process.exit(1);
  }

})();