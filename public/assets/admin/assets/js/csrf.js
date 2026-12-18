// CSRF protection: every changing request must carry the token of the login (meta csrf-token).
(function () {
    var meta = document.querySelector('meta[name="csrf-token"]');
    var token = meta ? meta.getAttribute('content') : '';
    if (!token) return;

    function sameOrigin(url) {
        try { return new URL(url, window.location.href).origin === window.location.origin; } catch (e) { return false; }
    }
    function changing(method) {
        return ['GET', 'HEAD', 'OPTIONS'].indexOf(String(method || 'GET').toUpperCase()) === -1;
    }

    // fetch
    if (window.fetch) {
        var nativeFetch = window.fetch;
        window.fetch = function (input, init) {
            var url = typeof input === 'string' ? input : (input && input.url);
            var method = (init && init.method) || (input && input.method) || 'GET';
            if (changing(method) && sameOrigin(url)) {
                init = init || {};
                var headers = new Headers(init.headers || (input && input.headers) || {});
                if (!headers.has('X-CSRF-TOKEN')) headers.set('X-CSRF-TOKEN', token);
                init.headers = headers;
            }
            return nativeFetch.call(this, input, init);
        };
    }

    // XMLHttpRequest (also used by jQuery)
    var open = XMLHttpRequest.prototype.open;
    var send = XMLHttpRequest.prototype.send;
    XMLHttpRequest.prototype.open = function (method, url) {
        this._csrfNeeded = changing(method) && sameOrigin(url);
        return open.apply(this, arguments);
    };
    XMLHttpRequest.prototype.send = function () {
        if (this._csrfNeeded) {
            try { this.setRequestHeader('X-CSRF-TOKEN', token); } catch (e) { /* already set */ }
        }
        return send.apply(this, arguments);
    };

    // forms
    function addToken(form) {
        if (!form || (form.method || '').toLowerCase() !== 'post' || form.querySelector('input[name="_token"]')) return;
        var action = form.getAttribute('action');
        if (action && !sameOrigin(action)) return; // never give the token to another site
        var input = document.createElement('input');
        input.type = 'hidden';
        input.name = '_token';
        input.value = token;
        form.appendChild(input);
    }
    document.addEventListener('DOMContentLoaded', function () {
        document.querySelectorAll('form').forEach(addToken);
    });
    document.addEventListener('submit', function (e) { addToken(e.target); }, true);
})();
