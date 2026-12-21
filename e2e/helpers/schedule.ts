import { expect, Page } from "@playwright/test";
import { loadCredentials } from "./credentials";
import { todayPHT } from "./dates";

const calendarMonthNames = [
	"January",
	"February",
	"March",
	"April",
	"May",
	"June",
	"July",
	"August",
	"September",
	"October",
	"November",
	"December",
];

function parseCalMonthLabel(label: string): { year: number; month: number } {
	const parts = label.trim().split(/\s+/);
	const year = parseInt(parts[parts.length - 1], 10);
	const month = calendarMonthNames.indexOf(parts[0]) + 1;
	return { year, month };
}

function scheduleDayCell(page: Page, isoDate: string) {
	return page.locator(`#scheduleCalendar .fc-daygrid-day[data-date="${isoDate}"]`);
}

function scheduleMonthTitle(page: Page) {
	return page.locator("#scheduleCalendar .fc-toolbar-title");
}

/** Schedule calendar only renders the visible month; jump prev/next until isoDate is on screen. */
async function ensureScheduleCalendarShowsDate(page: Page, isoDate: string) {
	await switchScheduleCalendarView(page, "Month");
	const [targetYear, targetMonth] = isoDate.split("-").map((v) => parseInt(v, 10));
	const dayCell = scheduleDayCell(page, isoDate);
	const monthLabel = scheduleMonthTitle(page);
	for (let i = 0; i < 24; i++) {
		if (await dayCell.isVisible()) {
			return;
		}
		const text = (await monthLabel.textContent())?.trim() ?? "";
		const { year, month } = parseCalMonthLabel(text);
		const nav =
			targetYear > year || (targetYear === year && targetMonth > month)
				? page.locator("#scheduleCalendar .fc-next-button")
				: page.locator("#scheduleCalendar .fc-prev-button");
		await Promise.all([
			page.waitForResponse((r) => r.url().includes("/api/scheduled-classes") && r.ok()),
			nav.click(),
		]);
	}
	await expect(dayCell).toBeVisible({ timeout: 15_000 });
}

const scheduleViewButtons = {
	Month: "#scheduleCalendar .fc-dayGridMonth-button",
	Week: "#scheduleCalendar .fc-timeGridWeek-button",
	List: "#scheduleCalendar .fc-listWeek-button",
} as const;

export type ScheduleCalendarView = keyof typeof scheduleViewButtons;

export async function switchScheduleCalendarView(page: Page, view: ScheduleCalendarView) {
	await expect(page.locator("#calendarLoading")).toBeHidden({ timeout: 20_000 });
	const btn = page.locator(scheduleViewButtons[view]);
	if ((await btn.getAttribute("aria-pressed")) === "true") {
		await expect(page.locator("#scheduleCalendar .fc-view")).toBeVisible({ timeout: 15_000 });
		return;
	}
	const apiWait = page
		.waitForResponse((r) => r.url().includes("/api/scheduled-classes") && r.ok(), {
			timeout: 25_000,
		})
		.catch(() => undefined);
	await btn.click();
	await apiWait;
	await expect(btn).toHaveAttribute("aria-pressed", "true", { timeout: 15_000 });
	await expect(page.locator("#calendarLoading")).toBeHidden({ timeout: 25_000 });
	await expect(page.locator("#scheduleCalendar .fc-view")).toBeVisible({ timeout: 15_000 });
}

export async function expectScheduleCalendarLoaded(page: Page) {
	await expect(page.locator("#calendarLoading")).toBeHidden({ timeout: 20_000 });
	await expect(page.locator("#scheduleCalendar .fc-view")).toBeVisible({ timeout: 15_000 });
}

/** Month view must show visible day numbers; today uses the Zion-green pill inside `.fc-daygrid-day-number`. */
export async function expectScheduleMonthShowsTodayDayNumber(page: Page) {
	await switchScheduleCalendarView(page, "Month");
	const dayNum = String(parseInt(todayPHT().split("-")[2], 10));
	const todayNumber = page.locator("#scheduleCalendar .fc-daygrid-day-number", {
		hasText: new RegExp(`^${dayNum}$`),
	});
	await expect(todayNumber.first()).toBeVisible({ timeout: 15_000 });
	const box = await todayNumber.first().boundingBox();
	expect(box && box.width > 0 && box.height > 0).toBeTruthy();
	await expect(todayNumber.first().locator(".schedule-fc-today-pill")).toBeVisible();
}

export async function scheduleClassOnDay(
	page: Page,
	isoDate: string,
	studentName: string,
	start: string,
	end: string,
) {
	await gotoSchedule(page);
	await ensureScheduleCalendarShowsDate(page, isoDate);
	const dayCell = scheduleDayCell(page, isoDate);
	await dayCell.click();
	await expect(page.locator("#scheduleModal")).toBeVisible({ timeout: 15_000 });
	const studentField = page.locator('#scheduleModalForm [name="student"]');
	await studentField.selectOption({ label: studentName });
	await page.locator("#start_time").fill(start);
	await page.locator("#end_time").fill(end);
	await page.locator("#currency").selectOption("PHP");
	await page.locator("#rate").fill("500");
	await Promise.all([
		page.waitForResponse(
			(r) => r.url().includes("/schedule") && r.request().method() === "POST" && r.ok(),
		),
		page.locator("#modalSubmitBtn").click(),
	]);
	await expect(page.locator("#successBanner")).toContainText(/scheduled/i, { timeout: 20_000 });
	await page.keyboard.press("Escape");
	await expect(page.locator("#scheduleModal")).toBeHidden();
	await expect(page.locator("#calendarLoading")).toBeHidden({ timeout: 20_000 });
}

export async function gotoSchedule(page: Page) {
	await page.goto("schedule");
	await expect(page.getByRole("heading", { name: "Class Schedule" })).toBeVisible();
	await expectScheduleCalendarLoaded(page);
}

export async function expectCalendarMonthChanges(page: Page) {
	await gotoSchedule(page);
	await switchScheduleCalendarView(page, "Month");
	const label = scheduleMonthTitle(page);
	const before = (await label.textContent())?.trim() ?? "";
	await page.locator("#scheduleCalendar .fc-next-button").click();
	await expect(label).not.toHaveText(before, { timeout: 15_000 });
	const afterNext = (await label.textContent())?.trim() ?? "";
	await page.locator("#scheduleCalendar .fc-prev-button").click();
	await expect(label).not.toHaveText(afterNext, { timeout: 15_000 });
}

export async function openScheduleDay(page: Page, isoDate: string) {
	await gotoSchedule(page);
	await ensureScheduleCalendarShowsDate(page, isoDate);
	const dayCell = scheduleDayCell(page, isoDate);
	await dayCell.click();
	await expect(page.locator("#scheduleModal")).toBeVisible({ timeout: 20_000 });
	await page
		.waitForResponse((r) => r.url().includes("/schedule/partials/day-timeline") && r.ok(), {
			timeout: 20_000,
		})
		.catch(() => {});
}

function viewClassButton(page: Page, studentName: string) {
	return page.getByRole("button", {
		name: new RegExp(`View class for ${studentName}`),
	});
}

export async function scheduleRowForStudent(page: Page, studentName: string, isoDate: string) {
	await openScheduleDay(page, isoDate);
	await expect(viewClassButton(page, studentName)).toBeVisible({ timeout: 20_000 });
	return viewClassButton(page, studentName);
}

export async function openScheduledClassView(page: Page, studentName: string, isoDate: string) {
	await openScheduleDay(page, isoDate);
	await viewClassButton(page, studentName).click();
	await expect(page.locator("#classViewModalHost .modal-dialog")).toBeVisible({ timeout: 15_000 });
	return page.locator("#classViewModalHost");
}

export async function clickScheduleAction(
	page: Page,
	studentName: string,
	isoDate: string,
	action: string,
) {
	const host = await openScheduledClassView(page, studentName, isoDate);
	await host.getByRole("button", { name: action }).click();
}

export async function openOverdueScheduledClass(page: Page) {
	const creds = loadCredentials();
	const isoDate = creds.overdueScheduledDate;
	if (!isoDate) {
		throw new Error("overdueScheduledDate missing from e2e credentials");
	}
	const studentName = creds.siblingStudentName ?? creds.studentName;
	return openScheduledClassView(page, studentName, isoDate);
}

export async function rescheduleViaEditModal(
	page: Page,
	studentName: string,
	oldDate: string,
	newDate: string,
	newRate?: string,
) {
	await clickScheduleAction(page, studentName, oldDate, "Edit");
	await expect(page.getByRole("heading", { name: "Edit Scheduled Class" })).toBeVisible();
	const dateInput = page.locator("#editScheduledClassForm #date");
	await dateInput.fill(newDate);
	if (newRate) {
		await page.locator("#editScheduledClassForm #rate").fill(newRate);
	}
	await page.locator("#editScheduledClassSubmitBtn").click();
}