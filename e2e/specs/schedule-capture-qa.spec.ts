import fs from "fs";
import path from "path";
import { expect, test } from "@playwright/test";
import { loadCredentials } from "../helpers/credentials";
import { addDaysPHT, todayPHT } from "../helpers/dates";
import { loginAsTeacher } from "../helpers/login";
import {
	expectScheduleCalendarLoaded,
	gotoSchedule,
	scheduleClassOnDay,
	switchScheduleCalendarView,
} from "../helpers/schedule";
import { clickRepeatCalendarDate } from "../helpers/wizard";

const creds = loadCredentials();
const repoRoot = path.resolve(__dirname, "..", "..");
const artifactsDir = path.join(repoRoot, "e2e", ".artifacts");
const captureEnabled = process.env.E2E_CAPTURE_QA === "1";

test.describe.configure({ mode: "serial", timeout: 120_000 });

test.beforeAll(() => {
	if (!captureEnabled) {
		return;
	}
	fs.mkdirSync(artifactsDir, { recursive: true });
});

test.beforeEach(async ({ page }) => {
	await loginAsTeacher(page, creds);
});

test("capture Forma schedule screenshots", async ({ page, browser }) => {
	test.skip(!captureEnabled, "Set E2E_CAPTURE_QA=1 to run screenshot capture");
	const today = todayPHT();
	const tomorrow = addDaysPHT(today, 1);
	const day2 = addDaysPHT(today, 2);
	const day3 = addDaysPHT(today, 3);

	await scheduleClassOnDay(page, tomorrow, creds.studentName, "09:00", "10:00");
	await scheduleClassOnDay(page, day2, creds.studentName, "14:00", "15:00");
	await scheduleClassOnDay(page, day3, creds.studentName, "11:00", "12:00");

	await gotoSchedule(page);
	await switchScheduleCalendarView(page, "Month");
	await expect(page.locator("#scheduleCalendar .fc-event").first()).toBeVisible({ timeout: 20_000 });
	await expect(page.locator("#scheduleCalendar .fc-next-button")).toHaveCSS(
		"background-color",
		"rgb(255, 255, 255)",
	);
	await page.screenshot({
		path: path.join(artifactsDir, "schedule-month-desktop.png"),
		fullPage: true,
	});

	await switchScheduleCalendarView(page, "Week");
	await expect(page.locator("#scheduleCalendar .fc-timegrid")).toBeVisible();
	await expect(page.locator("#scheduleCalendar .fc-timegrid-event").first()).toBeVisible({
		timeout: 20_000,
	});
	await page.screenshot({
		path: path.join(artifactsDir, "schedule-week-desktop.png"),
		fullPage: true,
	});

	await switchScheduleCalendarView(page, "List");
	await expect(page.locator("#scheduleCalendar .fc-list-event").first()).toBeVisible({
		timeout: 20_000,
	});
	await page.screenshot({
		path: path.join(artifactsDir, "schedule-list-desktop.png"),
		fullPage: true,
	});

	const mobileContext = await browser.newContext({ viewport: { width: 390, height: 844 } });
	const mobilePage = await mobileContext.newPage();
	await loginAsTeacher(mobilePage, creds);
	await mobilePage.goto("schedule");
	await expectScheduleCalendarLoaded(mobilePage);
	await switchScheduleCalendarView(mobilePage, "Month");
	await mobilePage.screenshot({
		path: path.join(artifactsDir, "schedule-month-mobile.png"),
		fullPage: true,
	});
	await switchScheduleCalendarView(mobilePage, "List");
	await mobilePage.screenshot({
		path: path.join(artifactsDir, "schedule-list-mobile.png"),
		fullPage: true,
	});
	await mobileContext.close();

	const d1 = addDaysPHT(today, 10);
	const d2 = addDaysPHT(today, 11);
	await page.goto("schedule/repeat");
	await page.locator("#student").selectOption({ label: creds.studentName });
	await clickRepeatCalendarDate(page, d1);
	await clickRepeatCalendarDate(page, d2);
	await page.locator(".schedule-repeat-fc .fc-daygrid-day.is-selected").first().waitFor();
	await page.screenshot({
		path: path.join(artifactsDir, "schedule-repeat-selected.png"),
		fullPage: true,
	});
});