import { test, expect } from "@playwright/test";
import { loginAsTeacher } from "../helpers/login";
import { loadCredentials } from "../helpers/credentials";

const creds = loadCredentials();

test("dashboard search filters quick action cards", async ({ page }) => {
	await loginAsTeacher(page, creds);
	const search = page.locator("#dashboardSearch");
	await expect(search).toBeVisible();

	const resourcesCard = page.locator(".cards-grid button.card", { hasText: "Resources" });
	await expect(resourcesCard).toBeVisible();

	await search.fill("guides");
	await expect(resourcesCard).toBeVisible({ timeout: 3000 });

	await search.fill("zzzznomatch");
	await expect(resourcesCard).toBeHidden({ timeout: 3000 });

	await search.fill("");
	await expect(resourcesCard).toBeVisible({ timeout: 3000 });
});