(function () {
    'use strict';
    const form = document.getElementById('menu-settings-form');
    if (!form) return;
    const wrapper = document.getElementById('fields-wrapper');
    const template = document.getElementById('setting-template');
    const removed = [];
    const undoButton = document.getElementById('undo-remove');
    let nextIndex = Math.max(-1, ...Array.from(wrapper.children, field => Number(field.dataset.fieldIndex))) + 1;

    function refresh() {
        const count = wrapper.children.length;
        document.getElementById('field-count').textContent = String(count);
        document.getElementById('fields-empty').hidden = count > 0;
        document.getElementById('save-settings').disabled = count === 0;
        document.getElementById('field-removal').hidden = undoButton ? removed.length === 0 : true;
    }

    document.querySelectorAll('[data-add-field]').forEach(button => {
        button.addEventListener('click', () => {
            wrapper.insertAdjacentHTML('beforeend', template.innerHTML.replace(/__INDEX__/g, nextIndex++));
            const field = wrapper.lastElementChild;
            applyType(field);
            const orders = Array.from(wrapper.querySelectorAll('input[type="number"]'), input => Number(input.value) || 0);
            field.querySelector('input[type="number"]').value = Math.max(0, ...orders) + 1;
            refresh();
            const first = field.querySelector('[data-field-label]');
            if (first) first.focus();
        });
    });

    wrapper.addEventListener('click', event => {
        const button = event.target.closest('.remove-field');
        if (!button) return;
        const field = button.closest('.field-item');
        const focusTarget = field.nextElementSibling || field.previousElementSibling;
        if (button.dataset.deleteUrl) {
            const next = field.nextElementSibling;
            field.remove();
            fetch(button.dataset.deleteUrl, { credentials: 'same-origin' })
                .then(response => response.json().then(data => { if (!response.ok || !data.status) throw new Error('Delete failed'); }))
                .catch(() => {
                    wrapper.insertBefore(field, next && next.parentNode === wrapper ? next : null);
                    refresh();
                    button.focus();
                    window.alert('Could not remove the field. Please try again.');
                });
        } else {
            removed.push({ field, next: field.nextElementSibling });
            field.remove();
        }
        refresh();
        (focusTarget ? focusTarget.querySelector('[data-field-label]') : document.querySelector('[data-add-field]')).focus();
    });

    if (undoButton) undoButton.addEventListener('click', () => {
        const entry = removed.pop();
        if (!entry) return;
        wrapper.insertBefore(entry.field, entry.next && entry.next.parentNode === wrapper ? entry.next : null);
        refresh();
        entry.field.querySelector('[data-field-label]').focus();
    });

    // show only the extra panel that belongs to the selected type (e.g. the relation panel)
    function applyType(field) {
        const select = field.querySelector('[data-field-type]');
        if (!select) return;
        field.querySelectorAll('[data-type-panel]').forEach(panel => {
            panel.hidden = panel.dataset.typePanel !== select.value;
        });
    }

    wrapper.addEventListener('change', event => {
        if (!event.target.matches('[data-field-type]')) return;
        applyType(event.target.closest('.field-item'));
    });
    Array.from(wrapper.children).forEach(applyType);


    wrapper.addEventListener('input', event => {
        if (event.target.matches('[data-field-label]')) {
            const title = event.target.closest('.field-item').querySelector('[data-field-title]');
            if (title) title.textContent =
                event.target.value.trim() || template.content.querySelector('[data-field-title]').textContent;
        }
        if (event.target.matches('[data-field-key]')) {
            event.target.value = event.target.value.replace(/[^a-zA-Z0-9_]/g, '_');
        }
    });
    // Section relations use the existing menu/content endpoint. Each field keeps its own selection.
    function loadRelation(radio) {
        const field = radio.closest('.field-item');
        const select = field.querySelector('.relation-select');
        if (!select || !form.dataset.relationUrl) return;
        const selected = select.dataset.selected;
        const url = form.dataset.relationUrl.replace('__TYPE__', encodeURIComponent(radio.value)) +
            '?current_id=' + encodeURIComponent(form.dataset.currentId);
        fetch(url, { credentials: 'same-origin' })
            .then(response => response.json())
            .then(items => {
                select.replaceChildren();
                items.forEach(item => {
                    const option = document.createElement('option');
                    option.value = radio.value === 'menu' ? item.slug : (item.category ?? item.id ?? '');
                    option.textContent = radio.value === 'menu' ? item.title : (item.category ?? item.title ?? '');
                    select.appendChild(option);
                });
                if (selected) select.value = selected;
            })
            .catch(() => {});
    }
    wrapper.addEventListener('change', event => {
        if (event.target.matches('.relation-radio')) {
            event.target.closest('.field-item').querySelector('.relation-select').dataset.selected = '';
            loadRelation(event.target);
        }
    });
    wrapper.querySelectorAll('.relation-radio:checked').forEach(loadRelation);
    refresh();
})();
