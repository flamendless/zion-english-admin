import { expect, Page } from "@playwright/test";

export async function setSecurityQACollectionEnabled(page: Page, enabled: boolean) {
	await page.goto("feature-flags");
	await expect(page.getByRole("heading", { name: "Feature Flags" })).toBeVisible();
	const checkbox = page.locator('input[name="security_qa_collection_enabled"]');
	if (enabled) {
		await checkbox.check();
	} else {
		await checkbox.uncheck();
	}
	await page.locator("#featureFlagsForm").getByRole("button", { name: "Save" }).click();
	await expect(page.locator("#successBanner")).toContainText("Feature flags saved successfully", {
		timeout: 15_000,
	});
}