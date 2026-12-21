import fs from "fs";
import path from "path";
import { test } from "@playwright/test";
import { loadCredentials } from "../helpers/credentials";
import { addDaysPHT, todayPHT } from "../helpers/dates";
import { loginAsTeacher } from "../helpers/login";
import {
	expectScheduleCalendarLoaded,
	openScheduleDay,
} from "../helpers/schedule";
import { clickRepeatCalendarDate } from "../helpers/wizard";

const creds = loadCredentials();
const artifactsDir = "/opt/cursor/artifacts";

test.describe.configure({ mode: "serial" });

test.beforeAll(() => {
	fs.mkdirSync(artifactsDir, { recursive: true });
});

test.beforeEach(async ({ page }) => {
	await loginAsTeacher(page, creds);
});

test("capture QA screenshots", async ({ page, browser }) => {
	await page.goto("schedule");
	await expectScheduleCalendarLoaded(page);
	await page.screenshot({
		path: path.join(artifactsDir, "schedule-desktop-loaded.png"),
		fullPage: true,
	});

	const day = addDaysPHT(todayPHT(), 12);
	await openScheduleDay(page, day);
	await page.screenshot({
		path: path.join(artifactsDir, "schedule-day-modal.png"),
		fullPage: true,
	});
	await page.keyboard.press("Escape");

	const mobileContext = await browser.newContext({ viewport: { width: 390, height: 844 } });
	const mobilePage = await mobileContext.newPage();
	await loginAsTeacher(mobilePage, creds);
	await mobilePage.goto("schedule");
	await expectScheduleCalendarLoaded(mobilePage);
	await mobilePage.screenshot({
		path: path.join(artifactsDir, "schedule-mobile.png"),
		fullPage: true,
	});
	await mobileContext.close();

	const d1 = addDaysPHT(todayPHT(), 10);
	const d2 = addDaysPHT(todayPHT(), 11);
	await page.goto("schedule/repeat");
	await page.locator("#student").selectOption({ label: creds.studentName });
	await clickRepeatCalendarDate(page, d1);
	await clickRepeatCalendarDate(page, d2);
	await page.screenshot({
		path: path.join(artifactsDir, "schedule-repeat-selected.png"),
		fullPage: true,
	});

	const future1 = addDaysPHT(todayPHT(), 18);
	const future2 = addDaysPHT(todayPHT(), 19);
	await page.goto("schedule/repeat");
	await page.locator("#student").selectOption({ label: creds.studentName });
	await clickRepeatCalendarDate(page, future1);
	await clickRepeatCalendarDate(page, future2);
	await page.locator("#start_time").fill("14:00");
	await page.locator("#end_time").fill("15:00");
	await page.locator("#currency").selectOption("PHP");
	await page.locator("#rate").fill("500");
	await page.getByRole("button", { name: "Review Dates" }).click();
	await page.locator("#repeatConfirmBtn").click();
	await page.locator("#successBanner").waitFor({ timeout: 20_000 });

	await page.goto("schedule/series");
	await page.getByRole("button", { name: "Edit" }).first().click();
	await page.getByRole("heading", { name: "Edit Scheduled Class" }).waitFor({ timeout: 20_000 });
	await page.locator("[data-schedule-repeat-calendar] .fc-toolbar-title").waitFor({ timeout: 15_000 });
	await page.screenshot({
		path: path.join(artifactsDir, "edit-series-modal-calendar.png"),
		fullPage: true,
	});
});