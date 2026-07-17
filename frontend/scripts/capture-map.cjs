const { chromium } = require('playwright');
const path = require('path');
const fs = require('fs');

const BASE_URL = process.env.REPORT_CAPTURE_BASE_URL || 'http://localhost:3000';

(async () => {
  console.log("REPORT_CAPTURE_BASE_URL:", BASE_URL);

  const screenshotDir = path.join(__dirname, '..', 'screenshots');
  fs.mkdirSync(screenshotDir, { recursive: true });

  const browser = await chromium.launch({
    headless: true
  });

  const page = await browser.newPage({
    viewport: {
      width: 1200,
      height: 800
    }
  });
/*
page.on("response", async (response) => {
    if (response.url().includes("/api/gis/fields")) {
        console.log("FIELDS API:", response.status(), response.url());

        try {
            const body = await response.json();
            console.log("FIELDS JSON:", JSON.stringify(body, null, 2));
        } catch (err) {
            console.log("Could not parse JSON");
            console.log(await response.text());
        }
    }
});

page.on("request", (request) => {
    if (request.url().includes("/api/gis/fields")) {
        console.log("REQUEST HEADERS:");
        console.log(request.headers());
    }
});

page.on("console", msg => {
    console.log("BROWSER:", msg.text());
});
*/

const jwt = process.argv[2];

const district = encodeURIComponent(process.argv[3] || "");
const crop = encodeURIComponent(process.argv[4] || "");
const farmer = encodeURIComponent(process.argv[5] || "");

const url =
  `${BASE_URL}/dashboard/report-map?district=${district}&crop=${crop}&farmer=${farmer}`;
  
await page.addInitScript((token) => {
    localStorage.setItem(
        "agronexus.access_token",
        token.replace("Bearer ", "")
    );
}, jwt);

console.log("JWT RECEIVED:");
console.log(jwt);

await page.goto(BASE_URL, {
    waitUntil: "networkidle",
});

await page.reload();

await page.goto(url, {
    waitUntil: "networkidle",
});
/*
const apiResponse = await page.evaluate(async () => {
    const token = localStorage.getItem("agronexus.access_token");

    const res = await fetch("/api/gis/fields", {
        headers: {
            Authorization: `Bearer ${token}`,
        },
    });

    return {
        status: res.status,
        text: await res.text(),
    };
});
*/
// console.log("MANUAL FETCH STATUS:", apiResponse.status);
// console.log("MANUAL FETCH BODY:");
//console.log(apiResponse.text);

console.log("URL:", page.url());

await page.waitForFunction(() => {
    const rows = document.querySelectorAll("tbody tr");
    return rows.length > 0;
}, { timeout: 15000 });
console.log(
    "Rows:",
    await page.$$eval("tbody tr", rows => rows.length)
);

await page.waitForTimeout(1000);
/*
const text = await page.textContent("body");
console.log(text);
*/
console.log("Final URL:", page.url());
/*
await page.screenshot({
    path: path.join(__dirname, "..", "screenshots", "debug.png"),
    fullPage: true,
});
*/
await page.waitForTimeout(3000);
  const screenshotPath = path.join(
  __dirname,
  '..',
  'screenshots',
  'filtered-report.png'
);

/*
await page.screenshot({
  path: screenshotPath,
  fullPage: true
});
*/
const map = page.locator(".leaflet-container");

  await map.screenshot({
    path: screenshotPath,
  });

  await browser.close();

})().catch(err => {
  console.error("capture-map.cjs failed:", err.message);
  process.exit(1);
});