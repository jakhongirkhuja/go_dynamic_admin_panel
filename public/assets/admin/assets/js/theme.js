(function () {
    var button = document.getElementById('theme-toggle');
    if (!button) return;
    var body = document.body;
    var login = body.classList.contains('login-page');

    function isDark() {
        return body.classList.contains(login ? 'login-dark' : 'dark-layout');
    }

    function paint() {
        var icon = button.querySelector('i');
        if (login) {
            icon.className = 'fa ' + (isDark() ? 'fa-sun-o' : 'fa-moon-o');
        } else {
            icon.className = 'ficon feather ' + (isDark() ? 'icon-sun' : 'icon-moon');
        }
        button.title = isDark() ? button.getAttribute('data-light') : button.getAttribute('data-dark');
    }

    button.addEventListener('click', function (e) {
        e.preventDefault();
        var dark = !isDark();
        if (login) {
            body.classList.toggle('login-dark', dark);
        } else {
            body.classList.toggle('dark-layout', dark);
            body.classList.toggle('semi-dark-layout', !dark);
            body.setAttribute('data-layout', dark ? 'dark-layout' : 'semi-dark-layout');
        }
        document.cookie = 'admin_theme=' + (dark ? 'dark' : 'light') + '; Path=/; Max-Age=31536000; SameSite=Lax';
        paint();
    });

    paint();
})();
