import { test, expect } from "@playwright/test";
import { e2eSecurityAnswer, e2eSecurityQuestion } from "../helpers/auth-fixtures";
import { loadCredentials } from "../helpers/credentials";
import { setSecurityQACollectionEnabled } from "../helpers/feature-flags";
import { loginAsSuperuser, loginAsTeacher } from "../helpers/login";
import { logout } from "../helpers/logout";
import { expectPageLoads } from "../helpers/nav";
import { restoreE2ETeacherPassword } from "../helpers/restore-teacher";
import { completeSecurityQABlockingModal } from "../helpers/security-qa";

const creds = loadCredentials();

test.describe.configure({ mode: "serial" });

test.afterAll(async ({ browser }) => {
	restoreE2ETeacherPassword();
	const page = await browser.newPage();
	try {
		await loginAsSuperuser(page, creds);
		await setSecurityQACollectionEnabled(page, false);
	} finally {
		await page.close();
	}
});

test("guides security Q&A page loads", async ({ page }) => {
	await loginAsTeacher(page, creds);
	await expectPageLoads(page, "guides/security-qa", "Security question and answer");
});

test("feature flag request-all shows blocking modal", async ({ page }) => {
	await loginAsSuperuser(page, creds);
	await setSecurityQACollectionEnabled(page, true);
	await page.getByRole("button", { name: "Request from all teachers" }).click();
	await expect(page.locator("#successBanner")).toContainText(/security question/i, {
		timeout: 15_000,
	});

	await logout(page);
	await loginAsTeacher(page, creds);
	await completeSecurityQABlockingModal(page, e2eSecurityQuestion, e2eSecurityAnswer);
	await expect(page.getByRole("heading", { name: "Quick actions" })).toBeVisible();
});
