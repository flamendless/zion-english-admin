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
			'#scheduleCalendar.fc table.fc-scrollgrid,' +
			'#scheduleCalendar.fc .fc-scrollgrid-sync-table,' +
			'.schedule-fullcalendar.fc table.fc-scrollgrid,' +
			'.schedule-fullcalendar.fc .fc-scrollgrid-sync-table,' +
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
			'table.fc-scrollgrid, table.fc-scrollgrid-sync-table, .fc-col-header, .fc-daygrid-body, .fc-scrollgrid-section-body table'
		).forEach(function (node) {
			node.style.width = '100%';
		});
	}

	function updateCalendarSize(calendar, rootEl) {
		if (!calendar || typeof calendar.updateSize !== 'function') return;
		requestAnimationFrame(function () {
			calendar.updateSize();
			stretchCalendarTables(rootEl || calendar.el);
			requestAnimationFrame(function () {
				calendar.updateSize();
				stretchCalendarTables(rootEl || calendar.el);
			});
		});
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

	function dayCellClassesSchedule(isoDate, ctx) {
		var classes = ['calendar-day'];
		var count = (ctx.recordsByDate[isoDate] || []).length;
		var todayStr = ctx.todayStr;
		var active = ctx.activeDate;

		if (count > 0) {
			classes.push('has-scheduled');
		} else {
			classes.push('is-vacant');
		}
		if (isoDate === todayStr) {
			classes.push('is-today');
		}
		if (isoDate < todayStr) {
			classes.push('is-past');
		}
		if (isoDate === active) {
			classes.push('is-active');
		}
		return classes;
	}

	function sharedCalendarOptions(overrides) {
		return Object.assign({
			timeZone: TIMEZONE,
			height: 'auto',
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

		var recordsByDate = {};
		var activeDate = options.activeDate || '';
		var calendar = null;
		var loadGeneration = 0;
		var SCHEDULE_DAY_STATE_CLASSES = [
			'calendar-day',
			'has-scheduled',
			'is-vacant',
			'is-today',
			'is-past',
			'is-active',
			'is-disabled',
		];

		function todayStr() {
			if (options.todayStr) return options.todayStr;
			return formatIsoDate(new Date(), TIMEZONE);
		}

		function ctx() {
			return {
				recordsByDate: recordsByDate,
				todayStr: todayStr(),
				activeDate: activeDate,
			};
		}

		function setLoading(active) {
			if (options.setLoading) options.setLoading(active);
		}

		function paintScheduleDayCells() {
			if (!calendar) return;
			var c = ctx();
			el.querySelectorAll('.fc-daygrid-day[data-date]').forEach(function (dayEl) {
				var iso = dayEl.getAttribute('data-date');
				if (!iso) return;
				var classes =
					options.canLoadCalendar && !options.canLoadCalendar()
						? ['calendar-day', 'is-disabled']
						: dayCellClassesSchedule(iso, c);
				SCHEDULE_DAY_STATE_CLASSES.forEach(function (name) {
					dayEl.classList.remove(name);
				});
				classes.forEach(function (name) {
					dayEl.classList.add(name);
				});

				var top = dayEl.querySelector('.fc-daygrid-day-top');
				if (!top) return;
				var parts = parseDateParts(iso);
				var count = (c.recordsByDate[iso] || []).length;
				top.innerHTML = '';
				var inner = document.createElement('div');
				inner.className = 'calendar-day-inner';
				var num = document.createElement('span');
				num.className = 'calendar-day-num';
				num.textContent = parts ? String(parts.d) : iso.slice(-2);
				inner.appendChild(num);
				if (count > 0) {
					var badge = document.createElement('span');
					badge.className = 'badge-count badge-count--primary';
					badge.textContent = String(count);
					inner.appendChild(badge);
				}
				top.appendChild(inner);
			});
		}

		function refreshDayCells() {
			paintScheduleDayCells();
		}

		async function loadRange(startIso, endIso) {
			if (options.canLoadCalendar && !options.canLoadCalendar()) {
				recordsByDate = {};
				setLoading(false);
				refreshDayCells();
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
				recordsByDate = {};
				(data.records || []).forEach(function (record) {
					var key = record.scheduledDate;
					if (!recordsByDate[key]) recordsByDate[key] = [];
					recordsByDate[key].push(record);
				});
			} catch (err) {
				if (gen !== loadGeneration) return;
				console.error(err);
				if (options.onLoadError) options.onLoadError(err);
				recordsByDate = {};
			} finally {
				setLoading(false);
			}
			if (gen === loadGeneration) {
				refreshDayCells();
			}
		}

		calendar = new FullCalendar.Calendar(el, sharedCalendarOptions({
			initialView: 'dayGridMonth',
			dayMaxEvents: false,
			navLinks: false,
			dateClick: function (info) {
				if (options.canLoadCalendar && !options.canLoadCalendar()) return;
				var iso = formatIsoDate(info.date, TIMEZONE);
				activeDate = iso;
				refreshDayCells();
				if (options.onDateClick) options.onDateClick(iso, info.dayEl);
			},
			datesSet: function (info) {
				pinZionFcTheme();
				updateCalendarSize(calendar, el);
				requestAnimationFrame(function () {
					paintScheduleDayCells();
				});
				var startIso = formatIsoDate(info.start, TIMEZONE);
				var endDate = new Date(info.end);
				endDate.setDate(endDate.getDate() - 1);
				var endIso = formatIsoDate(endDate, TIMEZONE);
				loadRange(startIso, endIso);
			},
		}));

		calendar.render();
		pinZionFcTheme();
		updateCalendarSize(calendar, el);
		paintScheduleDayCells();
		if (typeof ResizeObserver !== 'undefined') {
			var ro = new ResizeObserver(function () {
				updateCalendarSize(calendar, el);
			});
			ro.observe(el);
		}
		window.addEventListener('resize', function () {
			updateCalendarSize(calendar, el);
		});

		return {
			calendar: calendar,
			refresh: function () {
				var view = calendar.view;
				if (!view) return Promise.resolve();
				var startIso = formatIsoDate(view.activeStart, TIMEZONE);
				var endDate = new Date(view.activeEnd);
				endDate.setDate(endDate.getDate() - 1);
				var endIso = formatIsoDate(endDate, TIMEZONE);
				return loadRange(startIso, endIso);
			},
			setActiveDate: function (iso) {
				activeDate = iso || '';
				refreshDayCells();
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