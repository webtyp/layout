package buildassets

import "webtyp.com/js"

// RenderJS returns the script of the site's notices (landing.Page.WithNotices): it shows what is dated for today by the
// visitor's own calendar, opens the window once per visit, closes it, and leaves the line at the top that opens it
// again. A page without notices has nothing for it to do.
func RenderJS() []*js.Script {
	return []*js.Script{{Content: `(function() {
	if (window.__landingNoticesInit) return;
	window.__landingNoticesInit = true;

	function two(n) { return (n < 10 ? '0' : '') + n; }

	function start() {
		var now = new Date();
		var today = now.getFullYear() + '-' + two(now.getMonth() + 1) + '-' + two(now.getDate());
		var taken = {};
		document.querySelectorAll('[data-from]').forEach(function(el) {
			var from = el.getAttribute('data-from'), until = el.getAttribute('data-until');
			var shown = (!from || from <= today) && (!until || today <= until);
			var group = el.getAttribute('data-only-first');
			if (shown && group) {
				shown = !taken[group];
				taken[group] = true;
			}
			el.hidden = !shown;
		});

		var win = document.querySelector('dialog[data-notices]');
		var line = document.querySelector('[data-notices="line"]');
		if (!win || !line) return;
		var ids = [];
		win.querySelectorAll('[data-notice]').forEach(function(el) {
			if (!el.hidden) ids.push(el.getAttribute('data-notice'));
		});
		if (!ids.length) return;

		function open() {
			if (win.open) return;
			win.setAttribute('data-open', 'true');
			win.showModal();
		}
		win.addEventListener('close', function() {
			win.removeAttribute('data-open');
			line.hidden = false;
		});
		document.addEventListener('click', function(e) {
			var press = e.target.closest('[data-notice-press]');
			if (e.target === win || (press && press.getAttribute('data-notice-press') === 'close')) win.close();
			else if (press) open();
		});

		// Once per visit: moving between pages does not open it again, a new notice does.
		var seen = 'landing-notices', key = ids.join(' ');
		try {
			if (sessionStorage.getItem(seen) === key) {
				line.hidden = false;
				return;
			}
			sessionStorage.setItem(seen, key);
		} catch (e) {} // a browser that keeps nothing opens it on every page
		open();
	}

	if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
	else start();
})();`}}
}
