import { test, expect } from "@playwright/test";
import { loginAsTeacher } from "../helpers/login";
import { loadCredentials } from "../helpers/credentials";

const creds = loadCredentials();

test("dashboard search filters quick action cards", async ({ page }) => {
	await loginAsTeacher(page, creds);
	const search = page.locator("#dashboardSearch");
	await expect(search).toBeVisible();

	const guidesCard = page.locator(".cards-grid a.card", { hasText: "Guides" });
	await expect(guidesCard).toBeVisible();

	await search.fill("zzzznomatch");
	await expect(guidesCard).toBeHidden({ timeout: 3000 });

	await search.fill("");
	await expect(guidesCard).toBeVisible({ timeout: 3000 });
});