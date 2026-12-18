// Show or hide the password
function togglePassword() {
    var input = document.getElementById('password');
    var icon = document.getElementById('eye-icon');
    if (input.type === 'password') {
        input.type = 'text';
        icon.className = 'fa fa-eye-slash';
    } else {
        input.type = 'password';
        icon.className = 'fa fa-eye';
    }
}

// Reload the captcha image
document.addEventListener('DOMContentLoaded', function () {
    var button = document.getElementById('reload');
    if (!button) return;
    button.addEventListener('click', function () {
        fetch('/admin/login/captcha', { credentials: 'same-origin', headers: { 'Accept': 'application/json' } })
            .then(function (r) { if (!r.ok) throw new Error('failed'); return r.json(); })
            .then(function (data) {
                document.querySelector('.captcha-image').innerHTML = data.captcha;
                document.getElementById('captcha').value = '';
            })
            .catch(function () { window.alert(button.getAttribute('data-error')); });
    });
});
