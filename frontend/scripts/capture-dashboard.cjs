const { chromium } = require('playwright');
const path = require('path');
const jwt = process.argv[2];
(async () => {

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
        'agrisompo.access_token',
        token.replace('Bearer ', '')
    );
    }, jwt);
    console.log("JWT RECEIVED:");
    console.log(jwt);
 await page.goto("http://frontend:3000", {
  waitUntil: "networkidle",
});

console.log("After first goto:", await page.url());

await page.reload({
  waitUntil: "networkidle",
});

console.log("After reload:", await page.url());

await page.goto("http://frontend:3000/dashboard/gis", {
  waitUntil: "networkidle",
});

console.log("After dashboard goto:", await page.url());

await page.waitForTimeout(5000);

console.log("Final URL:", await page.url());

console.log("Access token in browser:");
console.log(
  await page.evaluate(() =>
    localStorage.getItem("agrisompo.access_token")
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
    console.error(err);
    process.exit(1);
  }

})();