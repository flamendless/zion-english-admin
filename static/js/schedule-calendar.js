// FullCalendar v6.1.15 (standard bundle) — schedule page + repeat date pickers
(function () {
	'use strict';

	var TIMEZONE = 'Asia/Manila';

	var ZION_FC_THEME_STYLE_ID = 'zion-fc-theme-overrides';

	function pinZionFcTheme() {
		var css =
			'#scheduleCalendar.fc .fc-button-primary,' +
			'.schedule-fullcalendar.fc .fc-button-primary,' +
			'.schedule-repeat-fc.fc .fc-button-primary{' +
			'background-color:var(--color-surface)!important;' +
			'border-color:var(--color-border)!important;' +
			'color:var(--color-foreground)!important;}' +
			'#scheduleCalendar.fc .fc-button-primary:hover,' +
			'#scheduleCalendar.fc .fc-button-primary:focus,' +
			'.schedule-fullcalendar.fc .fc-button-primary:hover,' +
			'.schedule-fullcalendar.fc .fc-button-primary:focus,' +
			'.schedule-repeat-fc.fc .fc-button-primary:hover,' +
			'.schedule-repeat-fc.fc .fc-button-primary:focus{' +
			'background-color:var(--color-muted)!important;' +
			'border-color:var(--color-border)!important;' +
			'color:var(--color-foreground)!important;}' +
			'#scheduleCalendar.fc .fc-button-primary.fc-button-active,' +
			'.schedule-fullcalendar.fc .fc-button-primary.fc-button-active{' +
			'background-color:var(--color-primary-light)!important;' +
			'border-color:var(--color-primary)!important;' +
			'color:var(--color-foreground)!important;' +
			'font-weight:700!important;}' +
			'#scheduleCalendar.fc .fc-timeGridWeek-view table.fc-scrollgrid,' +
			'#scheduleCalendar.fc .fc-timeGridWeek-view .fc-scrollgrid-sync-table{' +
			'width:100%!important;table-layout:fixed!important;}' +
			'#scheduleCalendar.fc .fc-dayGridMonth-view table.fc-scrollgrid,' +
			'#scheduleCalendar.fc .fc-dayGridMonth-view .fc-scrollgrid-sync-table,' +
			'.schedule-fullcalendar.fc .fc-dayGridMonth-view table.fc-scrollgrid,' +
			'.schedule-fullcalendar.fc .fc-dayGridMonth-view .fc-scrollgrid-sync-table,' +
			'.schedule-repeat-fc.fc table.fc-scrollgrid,' +
			'.schedule-repeat-fc.fc .fc-scrollgrid-sync-table{' +
			'width:100%!important;table-layout:fixed!important;}';

		var el = document.getElementById(ZION_FC_THEME_STYLE_ID);
		if (!el) {
			el = document.createElement('style');
			el.id = ZION_FC_THEME_STYLE_ID;
			el.textContent = css;
			document.head.appendChild(el);
			return;
		}
		el.textContent = css;
		document.head.appendChild(el);
	}

	function stretchCalendarTables(root) {
		if (!root || !root.querySelectorAll) return;
		root.querySelectorAll(
			'.fc-dayGridMonth-view table.fc-scrollgrid, .fc-dayGridMonth-view table.fc-scrollgrid-sync-table, .fc-dayGridMonth-view .fc-daygrid-body'
		).forEach(function (node) {
			node.style.width = '100%';
		});
		var weekRoot = root.querySelector('.fc-timeGridWeek-view');
		var weekWidth = weekRoot ? weekRoot.clientWidth : root.clientWidth;
		if (weekWidth > 0) {
			root.querySelectorAll(
				'.fc-timeGridWeek-view table.fc-scrollgrid, .fc-timeGridWeek-view .fc-scrollgrid-sync-table, .fc-timeGridWeek-view .fc-col-header, .fc-timeGridWeek-view .fc-timegrid-body'
			).forEach(function (node) {
				node.style.width = weekWidth + 'px';
				node.style.maxWidth = '100%';
			});
		}
	}

	function updateCalendarSize(calendar, rootEl) {
		if (!calendar || typeof calendar.updateSize !== 'function') return;
		var root = rootEl || calendar.el;
		requestAnimationFrame(function () {
			calendar.updateSize();
			if (
				calendar.view &&
				(calendar.view.type === 'dayGridMonth' || calendar.view.type === 'timeGridWeek')
			) {
				stretchCalendarTables(root);
			}
		});
	}

	function debounce(fn, ms) {
		var timer = null;
		return function () {
			var args = arguments;
			var ctx = this;
			if (timer) clearTimeout(timer);
			timer = setTimeout(function () {
				timer = null;
				fn.apply(ctx, args);
			}, ms);
		};
	}

	function formatIsoDate(date, timeZone) {
		return new Intl.DateTimeFormat('en-CA', {
			timeZone: timeZone || TIMEZONE,
			year: 'numeric',
			month: '2-digit',
			day: '2-digit',
		}).format(date);
	}

	function parseDateParts(dateStr) {
		var parts = (dateStr || '').split('-').map(Number);
		if (parts.length !== 3 || parts.some(function (n) { return Number.isNaN(n); })) {
			return null;
		}
		return { y: parts[0], m: parts[1], d: parts[2] };
	}

	function formatDisplay(dateStr) {
		var p = parseDateParts(dateStr);
		if (!p) return dateStr;
		var dt = new Date(p.y, p.m - 1, p.d);
		return dt.toLocaleDateString(undefined, { weekday: 'short', month: 'short', day: 'numeric' });
	}

	function earliestIsoDate(dates, fallback) {
		var sorted = (dates || []).slice().sort();
		if (sorted.length) return sorted[0];
		return fallback || '';
	}

	function inclusiveEndIso(exclusiveEnd) {
		var d = new Date(exclusiveEnd.getTime());
		d.setDate(d.getDate() - 1);
		return formatIsoDate(d, TIMEZONE);
	}

	function parseTimeHM(value) {
		if (!value) return null;
		var parts = value.split(':').map(Number);
		if (parts.length < 2 || parts.some(function (n) { return Number.isNaN(n); })) return null;
		return { h: parts[0], m: parts[1] };
	}

	function scheduledEndAtMs(record) {
		var p = parseDateParts(record.scheduledDate);
		if (!p) return null;
		var t = parseTimeHM(record.startTime);
		if (t && record.durationMinutes > 0) {
			var start = new Date(p.y, p.m - 1, p.d, t.h, t.m, 0);
			return start.getTime() + record.durationMinutes * 60 * 1000;
		}
		return new Date(p.y, p.m - 1, p.d, 23, 59, 59).getTime();
	}

	function isRecordOverdue(record, graceMinutes) {
		if (record.status !== 'scheduled') return false;
		var endMs = scheduledEndAtMs(record);
		if (endMs == null) return false;
		var grace = Math.max(0, graceMinutes || 0);
		return Date.now() > endMs + grace * 60 * 1000;
	}

	function eventTone(record, graceMinutes) {
		if (record.status === 'cancelled') return 'cancelled';
		if (record.status === 'conducted') return 'conducted';
		if (isRecordOverdue(record, graceMinutes)) return 'overdue';
		return 'scheduled';
	}

	function formatShortTime(hm) {
		if (!hm) return '';
		var parts = hm.split(':');
		var h = parseInt(parts[0], 10);
		var m = parts[1];
		var ap = h >= 12 ? 'p' : 'a';
		var h12 = h % 12 || 12;
		if (m === '00') return String(h12) + ap;
		return h12 + ':' + m + ap;
	}

	function eventIsoDateTime(dateIso, timeHm) {
		var hm = timeHm || '00:00';
		return dateIso + 'T' + hm + ':00';
	}

	function recordToEvent(record, graceMinutes) {
		var tone = eventTone(record, graceMinutes);
		var start = eventIsoDateTime(record.scheduledDate, record.startTime);
		var end = record.endTime
			? eventIsoDateTime(record.scheduledDate, record.endTime)
			: start;
		return {
			id: String(record.id),
			title: record.studentName,
			start: start,
			end: end,
			classNames: ['schedule-fc-event', 'schedule-fc-event--' + tone],
			extendedProps: {
				record: record,
				scheduledDate: record.scheduledDate,
				tone: tone,
			},
		};
	}

	function sharedCalendarOptions(overrides) {
		return Object.assign({
			timeZone: TIMEZONE,
			fixedWeekCount: false,
			buttonText: {
				today: 'Today',
			},
			headerToolbar: overrides.headerToolbar || {
				start: 'prev,today,next',
				center: 'title',
				end: '',
			},
		}, overrides);
	}

	function createScheduleCalendar(el, options) {
		if (!el || typeof FullCalendar === 'undefined') {
			return null;
		}

		var activeDate = options.activeDate || '';
		var calendar = null;
		var loadGeneration = 0;
		var graceMinutes = options.overdueGraceMinutes || 0;
		var activeRangeKey = '';

		function todayStr() {
			if (options.todayStr) return options.todayStr;
			return formatIsoDate(new Date(), TIMEZONE);
		}

		function setLoading(active) {
			if (options.setLoading) options.setLoading(active);
		}

		function applyRecords(records) {
			if (!calendar) return;
			calendar.removeAllEvents();
			(records || []).forEach(function (record) {
				calendar.addEvent(recordToEvent(record, graceMinutes));
			});
		}

		function monthEventContent(arg) {
			var record = arg.event.extendedProps.record;
			var tone = arg.event.extendedProps.tone || 'scheduled';
			var wrap = document.createElement('div');
			wrap.className = 'schedule-fc-month-event';
			var dot = document.createElement('span');
			dot.className = 'schedule-fc-event-dot schedule-fc-event-dot--' + tone;
			dot.setAttribute('aria-hidden', 'true');
			var time = document.createElement('span');
			time.className = 'schedule-fc-event-time';
			time.textContent = formatShortTime(record && record.startTime);
			var title = document.createElement('span');
			title.className = 'schedule-fc-event-title';
			title.textContent = arg.event.title || '';
			wrap.appendChild(dot);
			wrap.appendChild(time);
			wrap.appendChild(title);
			return { domNodes: [wrap] };
		}

		async function loadRange(startIso, endIso) {
			if (options.canLoadCalendar && !options.canLoadCalendar()) {
				applyRecords([]);
				setLoading(false);
				return;
			}
			var params = new URLSearchParams({
				teacherId: options.getTeacherId ? String(options.getTeacherId() || '0') : '0',
				startDate: startIso,
				endDate: endIso,
				page: '1',
				pageSize: '500',
				status: 'scheduled',
			});
			var gen = ++loadGeneration;
			setLoading(true);
			try {
				var url = options.buildURL('/api/scheduled-classes?' + params.toString());
				var response = await fetch(url);
				var data = await response.json();
				if (!response.ok) throw new Error(data.message || 'Failed to load schedule');
				if (gen !== loadGeneration) return;
				applyRecords(data.records || []);
			} catch (err) {
				if (gen !== loadGeneration) return;
				console.error(err);
				if (options.onLoadError) options.onLoadError(err);
				applyRecords([]);
			} finally {
				setLoading(false);
			}
		}

		function openDateFromCalendar(iso, el) {
			if (!iso) return;
			activeDate = iso;
			if (options.onDateClick) options.onDateClick(iso, el);
		}

		calendar = new FullCalendar.Calendar(el, sharedCalendarOptions({
			height: 'auto',
			initialView: 'dayGridMonth',
			navLinks: false,
			headerToolbar: {
				left: 'today prev,next title',
				center: '',
				right: 'timeGridWeek,dayGridMonth,listWeek',
			},
			buttonText: {
				today: 'Today',
				timeGridWeek: 'Week',
				dayGridMonth: 'Month',
				listWeek: 'List',
			},
			views: {
				dayGridMonth: {
					height: 'auto',
					dayMaxEvents: 3,
					moreLinkClick: 'popover',
				},
				timeGridWeek: {
					height: 640,
					slotMinTime: '06:00:00',
					slotMaxTime: '22:00:00',
					scrollTime: '07:00:00',
					allDaySlot: false,
					nowIndicator: true,
				},
				listWeek: {
					height: 'auto',
					listDayFormat: { weekday: 'long', month: 'long', day: 'numeric', year: 'numeric' },
					listDaySideFormat: false,
				},
			},
			dayCellContent: function (arg) {
				if (arg.view.type !== 'dayGridMonth') {
					return true;
				}
				var link = document.createElement('a');
				link.className = 'fc-daygrid-day-number';
				link.href = '#';
				link.setAttribute('aria-label', arg.dayNumberText);
				link.addEventListener('click', function (e) {
					e.preventDefault();
				});
				var iso = formatIsoDate(arg.date, TIMEZONE);
				if (iso === todayStr()) {
					var pill = document.createElement('span');
					pill.className = 'schedule-fc-today-pill';
					pill.textContent = arg.dayNumberText;
					link.appendChild(pill);
				} else {
					link.textContent = arg.dayNumberText;
				}
				return { domNodes: [link] };
			},
			eventContent: function (arg) {
				if (arg.view.type === 'dayGridMonth') {
					return monthEventContent(arg);
				}
				return true;
			},
			eventClick: function (info) {
				info.jsEvent.preventDefault();
				var iso = info.event.extendedProps.scheduledDate || formatIsoDate(info.event.start, TIMEZONE);
				openDateFromCalendar(iso, info.el);
			},
			dateClick: function (info) {
				if (options.canLoadCalendar && !options.canLoadCalendar()) return;
				openDateFromCalendar(formatIsoDate(info.date, TIMEZONE), info.dayEl);
			},
			datesSet: function (info) {
				var startIso = formatIsoDate(info.start, TIMEZONE);
				var endIso = inclusiveEndIso(info.end);
				var rangeKey = startIso + '\0' + endIso;
				pinZionFcTheme();
				requestAnimationFrame(function () {
					updateCalendarSize(calendar, el);
					if (info.view.type === 'timeGridWeek') {
						requestAnimationFrame(function () {
							calendar.updateSize();
							stretchCalendarTables(el);
						});
						setTimeout(function () {
							calendar.updateSize();
							stretchCalendarTables(el);
						}, 150);
					}
				});
				if (rangeKey === activeRangeKey) {
					return;
				}
				activeRangeKey = rangeKey;
				loadRange(startIso, endIso);
			},
		}));

		calendar.render();
		pinZionFcTheme();
		updateCalendarSize(calendar, el);
		if (typeof ResizeObserver !== 'undefined') {
			var onContainerResize = debounce(function () {
				stretchCalendarTables(el);
			}, 120);
			var ro = new ResizeObserver(onContainerResize);
			ro.observe(el);
		}
		window.addEventListener(
			'resize',
			debounce(function () {
				updateCalendarSize(calendar, el);
			}, 120)
		);

		return {
			calendar: calendar,
			refresh: function () {
				var view = calendar.view;
				if (!view) return Promise.resolve();
				activeRangeKey = '';
				return loadRange(formatIsoDate(view.activeStart, TIMEZONE), inclusiveEndIso(view.activeEnd));
			},
			setActiveDate: function (iso) {
				activeDate = iso || '';
			},
			getActiveDate: function () {
				return activeDate;
			},
		};
	}

	function initSchedulePageCalendar(el, options) {
		options = options || {};
		var api = createScheduleCalendar(el, options);
		if (api) {
			el._schedulePageCalendar = api;
			if (api.calendar) {
				window.__zionScheduleCal = api.calendar;
			}
		}
		return api;
	}

	function initScheduleRepeatCalendar(root, overrides) {
		if (!root || root.dataset.scheduleRepeatCalendarInit === 'true') {
			return root && root._scheduleRepeatCalendar ? root._scheduleRepeatCalendar : null;
		}
		if (typeof FullCalendar === 'undefined') return null;

		overrides = overrides || {};
		var todayPHT = overrides.todayPHT || root.dataset.todayPht || '';
		var minDates = parseInt(overrides.minDates || root.dataset.minDates || '2', 10);
		var inputName = overrides.inputName || root.dataset.inputName || 'scheduled_dates';
		var submitMessage = overrides.submitMessage || root.dataset.submitMessage || 'Select at least two future dates, or use Schedule a Class for a single date.';
		var readonly = root.dataset.readonly === 'true' || overrides.readonly === true;

		var fcEl = root.querySelector('[data-cal-fc]');
		if (!fcEl) return null;

		root.dataset.scheduleRepeatCalendarInit = 'true';

		var selectedWrap = root.querySelector('[data-cal-selected]');
		var inputsWrap = root.querySelector('[data-cal-inputs]');
		var form = root.closest('form');
		var selected = new Set();
		var calendar = null;

		var initialRaw = root.dataset.initialDates || '';
		if (initialRaw) {
			initialRaw.split(',').forEach(function (date) {
				date = date.trim();
				if (date) selected.add(date);
			});
		}

		function syncHiddenInputs() {
			if (!inputsWrap) return;
			inputsWrap.innerHTML = '';
			Array.from(selected).sort().forEach(function (date) {
				var input = document.createElement('input');
				input.type = 'hidden';
				input.name = inputName;
				input.value = date;
				inputsWrap.appendChild(input);
			});
		}

		function syncChips() {
			if (!selectedWrap) return;
			selectedWrap.innerHTML = '';
			if (!selected.size) {
				selectedWrap.textContent = 'No dates selected yet.';
				return;
			}
			Array.from(selected).sort().forEach(function (date) {
				var chip = document.createElement('span');
				chip.className = 'schedule-repeat-date-chip';
				chip.textContent = formatDisplay(date);
				selectedWrap.appendChild(chip);
			});
		}

		function syncActiveDateField() {
			if (!form) return;
			var activeInput = form.querySelector('[data-series-active-date]');
			if (!activeInput) return;
			var original = activeInput.getAttribute('data-original-active-date');
			if (!original) {
				original = activeInput.value;
				activeInput.setAttribute('data-original-active-date', original);
			}
			if (selected.has(original)) {
				activeInput.value = original;
				return;
			}
			var initial = (root.dataset.initialDates || '').split(',').map(function (d) {
				return d.trim();
			}).filter(Boolean);
			var added = null;
			Array.from(selected).forEach(function (date) {
				if (initial.indexOf(date) === -1) added = date;
			});
			if (added) activeInput.value = added;
		}

		function syncPickerDayClasses() {
			if (!fcEl) return;
			fcEl.querySelectorAll('.fc-daygrid-day[data-date]').forEach(function (cell) {
				var iso = cell.getAttribute('data-date');
				if (!iso) return;
				cell.classList.add('schedule-repeat-day');
				cell.classList.toggle('is-disabled', iso < todayPHT);
				cell.classList.toggle('is-selected', selected.has(iso));
			});
		}

		function toggleDate(dateStr) {
			if (readonly || dateStr < todayPHT) return;
			if (selected.has(dateStr)) {
				selected.delete(dateStr);
			} else {
				selected.add(dateStr);
			}
			syncHiddenInputs();
			syncChips();
			syncActiveDateField();
			syncPickerDayClasses();
		}

		var initialFocusDate = earliestIsoDate(Array.from(selected), todayPHT) || todayPHT;

		calendar = new FullCalendar.Calendar(fcEl, sharedCalendarOptions({
			height: 'auto',
			initialView: 'dayGridMonth',
			initialDate: initialFocusDate || undefined,
			headerToolbar: {
				start: 'prev,next',
				center: 'title',
				end: '',
			},
			dayCellClassNames: function (arg) {
				var iso = formatIsoDate(arg.date, TIMEZONE);
				var classes = ['schedule-repeat-day'];
				if (iso < todayPHT) {
					classes.push('is-disabled');
				}
				if (selected.has(iso)) {
					classes.push('is-selected');
				}
				return classes;
			},
			dateClick: function (info) {
				if (readonly) return;
				var iso = formatIsoDate(info.date, TIMEZONE);
				toggleDate(iso);
			},
			datesSet: function () {
				syncPickerDayClasses();
				pinZionFcTheme();
				updateCalendarSize(calendar, fcEl);
			},
		}));

		calendar.render();
		pinZionFcTheme();
		updateCalendarSize(calendar, fcEl);
		syncPickerDayClasses();

		if (form) {
			form.addEventListener('submit', function (e) {
				if (readonly) return;
				if (selected.size < minDates) {
					e.preventDefault();
					alert(submitMessage);
				}
			});
		}

		var api = {
			setReadonly: function (flag) {
				readonly = !!flag;
				root.dataset.readonly = readonly ? 'true' : 'false';
				syncPickerDayClasses();
			},
			getSelected: function () {
				return Array.from(selected).sort();
			},
			setSelected: function (dates) {
				selected.clear();
				(dates || []).forEach(function (date) {
					if (date) selected.add(date);
				});
				syncHiddenInputs();
				syncChips();
				syncActiveDateField();
				var focus = earliestIsoDate(Array.from(selected), todayPHT);
				if (focus) {
					calendar.gotoDate(focus);
				}
				syncPickerDayClasses();
			},
			toggleDate: toggleDate,
		};

		root._scheduleRepeatCalendar = api;
		syncHiddenInputs();
		syncChips();
		syncActiveDateField();
		return api;
	}

	function bootScheduleRepeatCalendars() {
		document.querySelectorAll('[data-schedule-repeat-calendar]').forEach(function (root) {
			initScheduleRepeatCalendar(root);
		});
	}

	window.initSchedulePageCalendar = initSchedulePageCalendar;
	window.initScheduleRepeatCalendar = initScheduleRepeatCalendar;
	window.bootScheduleRepeatCalendars = bootScheduleRepeatCalendars;

	if (document.readyState === 'loading') {
		document.addEventListener('DOMContentLoaded', bootScheduleRepeatCalendars);
	} else {
		bootScheduleRepeatCalendars();
	}
})();