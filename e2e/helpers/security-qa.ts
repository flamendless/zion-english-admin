import { expect, Page } from "@playwright/test";
import { e2eSecurityAnswer, e2eSecurityQuestion } from "./auth-fixtures";

const registrationFieldIds = {
	public: {
		question: "publicRegSecurityQuestion",
		answer: "publicRegSecurityAnswer",
		confirm: "publicRegSecurityConfirm",
	},
	admin: {
		question: "adminRegSecurityQuestion",
		answer: "adminRegSecurityAnswer",
		confirm: "adminRegSecurityConfirm",
	},
} as const;

export async function fillRegistrationSecurityQA(
	page: Page,
	variant: keyof typeof registrationFieldIds = "public",
	question = e2eSecurityQuestion,
	answer = e2eSecurityAnswer,
) {
	const ids = registrationFieldIds[variant];
	await page.locator(`#${ids.question}`).fill(question);
	await page.locator(`#${ids.answer}`).fill(answer);
	await page.locator(`#${ids.confirm}`).fill(answer);
}

export async function completeForgotPasswordSecurityStep(page: Page, answer: string) {
	await expect(page.locator(".forgot-security-challenge")).toBeVisible({ timeout: 15_000 });
	await page.locator("#forgotSecurityAnswer").fill(answer);
	await Promise.all([
		page.waitForURL("**/auth/forgot-password/reset**", { timeout: 30_000 }),
		page.getByRole("button", { name: "Verify and continue" }).click(),
	]);
}

export const e2eProfileSecurityQuestion = "What is your E2E profile recovery question?";
export const e2eProfileSecurityAnswer = "profile1a";

export async function updateProfileSecurityQA(
	page: Page,
	currentPassword: string,
	question = e2eProfileSecurityQuestion,
	answer = e2eProfileSecurityAnswer,
) {
	await page.getByRole("tab", { name: "Security" }).click();
	await page.locator("#profileSecurityCurrentPassword").fill(currentPassword);
	await page.locator("#profileSecurityQuestion").fill(question);
	await page.locator("#profileSecurityAnswer").fill(answer);
	await page.locator("#profileSecurityConfirm").fill(answer);
	await page.getByRole("button", { name: "Update security question and answer" }).click();
}

export async function completeSecurityQABlockingModal(
	page: Page,
	question = e2eSecurityQuestion,
	answer = e2eSecurityAnswer,
) {
	await expect(page.locator("#securityQABlockingModal")).toBeVisible({ timeout: 15_000 });
	await page.locator("#securityQABlockingQuestion").fill(question);
	await page.locator("#securityQABlockingAnswer").fill(answer);
	await page.locator("#securityQABlockingConfirm").fill(answer);
	await Promise.all([
		page.waitForURL("**/dashboard**", { timeout: 30_000 }),
		page.getByRole("button", { name: "Save and continue" }).click(),
	]);
}