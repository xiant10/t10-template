// Workbench in a real browser, for make smoke: smoke.py runs it in Playwright's image through
// hooks/smoke.py. It prints one JSON line per check, {name, ok, detail}, and nothing else on stdout.
//
// Signs in as a person does (Workbench's redirect to auth-server's sign-in page, the form, back to
// Workbench), opens the tenant's home, then Work groups' New work group from a template, through to
// its Teammates step, which must offer an agent rather than "no agent that can be a teammate". It
// cancels there, so it creates nothing. Every page must load without a JavaScript error.
const { chromium } = require("playwright-core");

const { WORKBENCH, ADMIN, PASSWORD, TENANT } = process.env;
const say = (name, ok, detail = "") => console.log(JSON.stringify({ name, ok: !!ok, detail: String(detail).slice(-400) }));

(async () => {
  const browser = await chromium.launch();
  const page = await browser.newPage({ viewport: { width: 1400, height: 900 } });
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  // Before sign-in, Workbench asks who's signed in and gets a 401: that one is expected.
  page.on("console", (m) => m.type() === "error" && !/status of 401/.test(m.text()) && errors.push(m.text()));
  const step = async (name, fn) => {
    try {
      const detail = await fn();
      say(name, true, detail);
      return true;
    } catch (e) {
      say(name, false, `${e.message.split("\n")[0]} at ${page.url()}`);
      return false;
    }
  };

  const home = `${WORKBENCH}/t/${encodeURIComponent(TENANT)}/`;
  const ok =
    (await step("a browser signs in to Workbench", async () => {
      await page.goto(WORKBENCH + "/", { waitUntil: "networkidle" });
      await page.fill("input[name=name]", ADMIN);
      await page.fill("input[name=password]", PASSWORD);
      await page.getByRole("button", { name: "Sign in", exact: true }).click();
      await page.waitForURL((u) => u.href.startsWith(WORKBENCH + "/t/"), { timeout: 20000 });
    })) &&
    (await step("Workbench draws the tenant's home", async () => {
      await page.goto(home, { waitUntil: "networkidle" });
      await page.getByRole("link", { name: "Work groups" }).first().waitFor({ timeout: 15000 });
    })) &&
    (await step("New work group reaches Teammates and offers an agent", async () => {
      // Each action says what it was doing and what the page showed, should it time out.
      const doing = async (what, fn) => {
        try {
          await fn();
        } catch (e) {
          const shown = (await page.locator("main, [role=dialog]").last().innerText().catch(() => "")).replace(/\s+/g, " ").slice(0, 300);
          throw new Error(`${what}: ${e.message.split("\n")[0]}; the page shows: ${shown}`);
        }
      };
      await page.goto(home + "work-groups", { waitUntil: "networkidle" });
      const wizard = page.locator(".team-wizard");
      await doing("opening From a template", () => page.getByRole("button", { name: "From a template" }).click({ timeout: 15000 }));
      await doing("picking Software delivery", () => wizard.getByRole("radio", { name: /^Software delivery/ }).click({ timeout: 15000 }));
      await doing("naming it", () => wizard.getByPlaceholder("Such as Payments").fill("Smoke check", { timeout: 15000 }));
      await doing("going on to Teammates", async () => {
        await wizard.getByRole("button", { name: /^Next/ }).click({ timeout: 15000 });
        await wizard.locator('li[aria-current=step]:has-text("Teammates")').waitFor({ timeout: 10000 });
      });
      await page.waitForLoadState("networkidle");
      const none = wizard.getByText("no agent that can be a teammate");
      const offered = wizard.locator(".team-wizard-body").getByText(/^In t10\./).first();
      await offered.or(none).first().waitFor({ timeout: 15000 });
      if (await none.count()) throw new Error("it says this tenant has no agent that can be a teammate");
      const text = (await offered.innerText()).split(".")[0];
      await wizard.getByRole("button", { name: /^Back/ }).click();
      await page.keyboard.press("Escape");
      return text;
    }));
  if (ok) say("Workbench's pages raise no JavaScript error", errors.length === 0, errors.join(" | "));
  await browser.close();
})().catch((e) => {
  say("Workbench in a browser", false, e.stack || e);
});
