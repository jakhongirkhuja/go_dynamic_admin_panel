import { MediaFiles, responseError } from './media-files.js';

const modal = document.getElementById('myModal');
if (modal) initializeMediaModal(modal);

function initializeMediaModal(modal) {
    const config = JSON.parse(modal.querySelector('#media-config').textContent);
    const $ = window.jQuery;
    const list = modal.querySelector('#media_list');
    const fileInput = modal.querySelector('#file');
    const mainInput = modal.querySelector('#main_image_input');
    const orderInput = document.getElementById('image_order');
    const template = modal.querySelector('#media-thumb-template');
    const errorBox = modal.querySelector('#media-error');
    const status = modal.querySelector('#media-status');
    const progress = modal.querySelector('#progress-container');
    const progressBar = modal.querySelector('#progress-bar');
    const progressTrack = progress.querySelector('[role="progressbar"]');
    const csrf = document.querySelector('meta[name="csrf-token"]')?.content
        || modal.closest('form')?.querySelector('[name="_token"]')?.value || '';
    const slug = config.slug || document.getElementById('slug')?.value;
    const nodes = new Map(Array.from(list.children, node => [node.dataset.key, node]));
    const files = new MediaFiles(Array.from(nodes.values(), node => ({
        key: node.dataset.key, id: node.dataset.id, name: node.dataset.name,
        main: node.classList.contains('main'), extension: node.dataset.extension,
    })), config.edit);
    const previewUrls = new Map();
    const dialogs = [document.getElementById('deleteImageModal'), document.getElementById('deleteImageSelectionsModal')];
    let uploading = false;
    let actionBusy = false;
    let deleting = false;
    let orderDirty = false;
    let uploadFinished = false;
    let pendingDelete = [];
    let returnFocus = null;
    let sortable;
    let dragOrder = [];

    function message(key, replacements = {}) {
        return Object.entries(replacements).reduce((text, [name, value]) => text.replaceAll(':' + name, () => String(value)), config.messages[key] || key);
    }
    function report(text) {
        errorBox.textContent = text;
        errorBox.hidden = !text;
    }
    function entryNode(entry) { return nodes.get(entry.key); }
    function blocked() { return uploading || actionBusy; }
    function canSort() { return !blocked() && !files.unsettled && !orderDirty; }
    function selected() { return files.entries.filter(entry => entryNode(entry).querySelector('.selected_images').checked); }
    function setProgress(percent, text) {
        progress.hidden = false;
        const value = Math.max(0, Math.min(100, Math.round(percent)));
        progressBar.style.width = value + '%';
        modal.querySelector('#inside').textContent = value + '%';
        progressTrack.setAttribute('aria-valuenow', String(value));
        modal.querySelector('#media-upload-label').textContent = text;
    }
    function synchronizeForm() {
        if (!config.edit) {
            const transfer = new DataTransfer();
            files.pendingFiles.forEach(file => transfer.items.add(file));
            fileInput.files = transfer.files;
            orderInput.value = JSON.stringify(files.entries.map(entry => entry.name));
        }
        mainInput.value = files.mainValue;
    }
    function refresh() {
        synchronizeForm();
        const selection = selected();
        modal.querySelector('#media-empty').hidden = files.entries.length !== 0;
        modal.querySelector('#media-selection').textContent = message('selected', { selected: selection.length, total: files.entries.length });
        modal.querySelector('#media-add').disabled = actionBusy;
        modal.querySelector('#image-delete').disabled = blocked() || files.entries.length === 0;
        modal.querySelector('#image-delete-btn').disabled = blocked() || selection.length === 0;
        modal.querySelector('#reset').setAttribute('aria-busy', String(blocked()));
        modal.querySelector('#media-order-retry').hidden = !orderDirty || blocked();
        modal.querySelector('#media-order-retry').disabled = blocked();
        for (const entry of files.entries) {
            const node = entryNode(entry);
            const main = files.mainKey === entry.key;
            node.classList.toggle('main', main);
            node.classList.toggle('selected', node.querySelector('.selected_images').checked);
            node.classList.toggle('uploading', entry.status === 'uploading');
            node.dataset.id = entry.id || '';
            const mainButton = node.querySelector('.ajax_set_main');
            mainButton.classList.toggle('btn-info', main);
            mainButton.setAttribute('aria-pressed', String(main));
            mainButton.disabled = blocked() || (config.edit && !entry.id);
            node.querySelector('.btn-delete').disabled = blocked();
            node.querySelector('.move').disabled = !canSort();
            node.querySelector('.selected_images').disabled = blocked();
            node.querySelector('.media-retry').hidden = entry.status !== 'failed';
            node.querySelector('.media-retry').disabled = blocked();
            const fileStatus = node.querySelector('.media-file-status');
            fileStatus.hidden = entry.status === 'saved';
            fileStatus.querySelector('span').textContent = message(entry.status === 'uploading' ? 'uploading' : entry.status, { name: entry.name });
            node.classList.toggle('upload-failed', entry.status === 'failed');
        }
        if (sortable) sortable.option('disabled', !canSort());
        status.textContent = actionBusy ? message('saving') : uploadFinished && !files.unsettled ? message('complete') : '';
    }
    async function request(url, payload, fallback) {
        let response;
        try {
            response = await fetch(url, {
                method: 'POST', credentials: 'same-origin',
                headers: { 'Accept': 'application/json', 'Content-Type': 'application/json', 'X-CSRF-TOKEN': csrf },
                body: JSON.stringify(payload),
            });
        } catch (_) { throw new Error(message('connectionError')); }
        if ([401, 419].includes(response.status)) throw new Error(message('sessionError'));
        const data = await response.json().catch(() => null);
        if (!response.ok || !data || data.success === false || data.status === false) {
            throw new Error(responseError(data, fallback));
        }
        return data;
    }
    function preview(entry) {
        const node = template.content.firstElementChild.cloneNode(true);
        node.dataset.key = entry.key;
        node.dataset.name = entry.name;
        const url = URL.createObjectURL(entry.file);
        previewUrls.set(entry.key, url);
        const link = node.querySelector('.thumbnail');
        link.href = url;
        link.setAttribute('aria-label', entry.name);
        const isImage = (config.types[entry.extension] || []).some(type => type.startsWith('image/'));
        const isVideo = ['mp4', 'webm', 'mov', 'avi'].includes(entry.extension) || entry.file.type.startsWith('video/');
        let media;
        if (isImage || isVideo) {
            media = document.createElement(isVideo ? 'video' : 'img');
            media.src = url;
            if (isVideo) {
                media.controls = true;
                media.preload = 'metadata';
                media.playsInline = true;
                media.setAttribute('aria-label', entry.name);
            } else {
                media.alt = entry.name;
            }
            link.dataset.fancybox = 'admin-uploads';
            link.dataset.type = 'image';
            link.removeAttribute('target');
        } else {
            media = node.querySelector('.media-file-preview');
            media.querySelector('span').textContent = entry.extension.toUpperCase();
        }
        if (isVideo) {
            // Keep native video controls outside links/lightbox handlers.
            const container = document.createElement('div');
            container.className = 'thumbnail';
            container.appendChild(media);
            link.replaceWith(container);
        } else { link.replaceChildren(media); }
        node.querySelector('.media-filename').textContent = entry.name;
        node.querySelector('.media-filename').title = entry.name;
        const check = node.querySelector('.selected_images');
        check.id = 'media-check-' + entry.key;
        check.value = entry.key;
        check.setAttribute('aria-label', entry.name);
        node.querySelector('.check label').htmlFor = check.id;
        nodes.set(entry.key, node);
        list.appendChild(node);
    }
    function addFiles(incoming) {
        report('');
        const result = files.add(incoming, config.types, config.maxBytes,
            config.edit ? {} : { maxTotalBytes: config.requestBytes, maxCount: config.maxCount });
        result.added.forEach(preview);
        if (result.rejected.length) report([...new Set(result.rejected.map(error => message(error.reason, { name: error.name, count: config.maxCount })))].join('\n'));
        if (config.edit) fileInput.value = '';
        refresh();
        drainUploads();
    }
    function upload(entry) {
        return new Promise((resolve, reject) => {
            const xhr = new XMLHttpRequest();
            const form = new FormData();
            form.append('files[]', entry.file);
            form.append('slug', slug);
            form.append('_token', csrf);
            xhr.open('POST', config.uploadUrl);
            xhr.setRequestHeader('Accept', 'application/json');
            xhr.timeout = 300000;
            xhr.upload.addEventListener('progress', event => {
                if (!event.lengthComputable) return;
                const percent = event.loaded / event.total * 100;
                setProgress(percent, message(percent >= 100 ? 'processing' : 'uploading', { name: entry.name }));
            });
            xhr.addEventListener('load', () => {
                let data;
                try { data = JSON.parse(xhr.responseText); } catch (_) { data = null; }
                if ([401, 419].includes(xhr.status)) { reject(new Error(message('sessionError'))); return; }
                if (xhr.status >= 200 && xhr.status < 300 && data?.success === true
                    && Array.isArray(data.data) && data.data.length === 1 && Number.isSafeInteger(Number(data.data[0])) && Number(data.data[0]) > 0) {
                    resolve(String(data.data[0]));
                } else {
                    reject(new Error(responseError(data, message('uploadError', { name: entry.name }))));
                }
            });
            ['error', 'timeout', 'abort'].forEach(event => xhr.addEventListener(event, () => reject(new Error(message('connectionError')))));
            setProgress(0, message('uploading', { name: entry.name }));
            xhr.send(form);
        });
    }
    async function drainUploads() {
        if (!config.edit || uploading || actionBusy || !files.entries.some(entry => entry.status === 'queued')) return;
        uploading = true;
        uploadFinished = false;
        try {
            const result = await files.uploadQueued(upload, entry => {
                if (entry.status === 'saved') {
                    entryNode(entry).querySelector('.selected_images').value = entry.id;
                    orderDirty = true;
                    setProgress(100, message('saved'));
                }
                refresh();
            });
            if (result.failed.length) report(result.failed.map(({ entry, error }) => entry.name + ': ' + error.message).join('\n'));
        } finally {
            uploading = false;
            uploadFinished = true;
            progress.hidden = true;
            refresh();
        }
        if (orderDirty) await persistOrder();
    }
    async function persistOrder(previousOrder = null) {
        if (!config.edit || !files.order.length) { orderDirty = false; refresh(); return; }
        actionBusy = true;
        refresh();
        try {
            await request(config.orderUrl, { slug, order: files.order }, message(previousOrder ? 'orderError' : 'orderPendingError'));
            orderDirty = false;
        } catch (error) {
            if (previousOrder) {
                files.reorder(previousOrder);
                previousOrder.forEach(key => list.appendChild(nodes.get(key)));
            } else { orderDirty = true; }
            report(error.message);
        } finally {
            actionBusy = false;
            refresh();
            drainUploads();
        }
    }
    async function reorder(keys, previousOrder) {
        files.reorder(keys);
        keys.forEach(key => list.appendChild(nodes.get(key)));
        refresh();
        if (config.edit) await persistOrder(previousOrder);
        else report('');
    }
    async function makeMain(entry) {
        if (blocked() || files.mainKey === entry.key) return;
        actionBusy = true;
        report('');
        refresh();
        try {
            if (entry.id) await request(config.mainUrl, { slug, id: entry.id }, message('mainError'));
            files.mainKey = entry.key;
        } catch (error) { report(error.message); }
        finally { actionBusy = false; refresh(); drainUploads(); }
    }
    function remove(keys) {
        for (const entry of files.remove(keys)) {
            entryNode(entry).remove();
            nodes.delete(entry.key);
            if (previewUrls.has(entry.key)) URL.revokeObjectURL(previewUrls.get(entry.key));
            previewUrls.delete(entry.key);
        }
        if (!files.order.length) orderDirty = false;
        refresh();
    }
    function confirmDelete(entries, all = false, trigger = null) {
        if (blocked() || !entries.length) return;
        pendingDelete = entries.map(entry => entry.key);
        returnFocus = trigger;
        const dialog = entries.length === 1 && !all ? dialogs[0] : dialogs[1];
        dialog.querySelector('.modal-body > p').textContent = entries.length === 1 && !all
            ? message('deleteOne', { name: entries[0].name })
            : message(all ? 'deleteAll' : 'deleteSelected', { count: entries.length });
        dialog.querySelector('.media-delete-notice').textContent = message(entries.some(entry => entry.id) ? 'deleteNotice' : 'unsavedNotice');
        dialog.querySelector('.media-error').hidden = true;
        // Bootstrap supports one active modal: close this one before opening its confirmation.
        $(modal).one('hidden.bs.modal', () => $(dialog).modal('show')).modal('hide');
    }
    async function deleteConfirmed(dialog) {
        if (deleting) return;
        const targets = files.entries.filter(entry => pendingDelete.includes(entry.key));
        if (!targets.length) { $(dialog).modal('hide'); return; }
        deleting = true;
        actionBusy = true;
        $(dialog).find('button').prop('disabled', true);
        const error = dialog.querySelector('.media-error');
        error.hidden = true;
        try {
            const real = targets.filter(entry => entry.id);
            if (real.length) {
                const data = await request(config.deleteUrl, { slug, img: real.map(entry => entry.id) }, message('deleteError'));
                const deleted = new Set((data.deleted || []).map(String));
                const confirmed = real.filter(entry => deleted.has(entry.id));
                remove(confirmed.map(entry => entry.key));
                pendingDelete = pendingDelete.filter(key => !confirmed.some(entry => entry.key === key));
                if (confirmed.length !== real.length) throw new Error(message('deleteError'));
            }
            remove(targets.filter(entry => !entry.id).map(entry => entry.key));
            pendingDelete = [];
            report('');
            deleting = false;
            $(dialog).modal('hide');
        } catch (failure) {
            error.textContent = failure.message;
            error.hidden = false;
        } finally {
            deleting = false;
            actionBusy = false;
            $(dialog).find('button').prop('disabled', false);
            refresh();
            drainUploads();
        }
    }

    modal.querySelector('#media-add').addEventListener('click', () => fileInput.click());
    fileInput.addEventListener('change', event => addFiles(Array.from(event.target.files)));
    modal.querySelector('#image-delete').addEventListener('click', event => confirmDelete(files.entries, true, event.currentTarget));
    modal.querySelector('#image-delete-btn').addEventListener('click', event => confirmDelete(selected(), false, event.currentTarget));
    modal.querySelector('#media-order-retry').addEventListener('click', () => { report(''); persistOrder(); });
    const dropZone = modal.querySelector('#dropZone');
    let dragDepth = 0;
    dropZone.addEventListener('dragenter', event => {
        if (!Array.from(event.dataTransfer?.types || []).includes('Files')) return;
        event.preventDefault();
        dragDepth++;
        dropZone.classList.add('dragover');
    });
    dropZone.addEventListener('dragover', event => {
        if (!Array.from(event.dataTransfer?.types || []).includes('Files')) return;
        event.preventDefault();
        event.dataTransfer.dropEffect = actionBusy ? 'none' : 'copy';
    });
    dropZone.addEventListener('dragleave', () => {
        if (--dragDepth <= 0) { dragDepth = 0; dropZone.classList.remove('dragover'); }
    });
    dropZone.addEventListener('drop', event => {
        if (!event.dataTransfer?.files.length) return;
        event.preventDefault();
        dragDepth = 0;
        dropZone.classList.remove('dragover');
        if (!actionBusy) addFiles(Array.from(event.dataTransfer.files));
    });
    list.addEventListener('change', event => { if (event.target.matches('.selected_images')) refresh(); });
    list.addEventListener('click', event => {
        const button = event.target.closest('button');
        const node = event.target.closest('.thumb');
        if (!button || !node || button.disabled) return;
        const entry = files.entries.find(item => item.key === node.dataset.key);
        if (button.matches('.ajax_set_main')) makeMain(entry);
        if (button.matches('.btn-delete')) confirmDelete([entry], false, button);
        if (button.matches('.media-retry')) { entry.status = 'queued'; report(''); refresh(); drainUploads(); }
    });
    list.addEventListener('keydown', event => {
        if (!event.altKey || !event.target.matches('.move') || !canSort()) return;
        const delta = ['ArrowLeft', 'ArrowUp'].includes(event.key) ? -1 : ['ArrowRight', 'ArrowDown'].includes(event.key) ? 1 : 0;
        if (!delta) return;
        event.preventDefault();
        const previous = files.entries.map(entry => entry.key);
        const keys = [...previous];
        const index = keys.indexOf(event.target.closest('.thumb').dataset.key);
        if (index + delta < 0 || index + delta >= keys.length) return;
        [keys[index], keys[index + delta]] = [keys[index + delta], keys[index]];
        const handle = event.target;
        reorder(keys, previous).finally(() => handle.focus());
    });
    for (const dialog of dialogs) {
        dialog.querySelector('.media-confirm-delete').addEventListener('click', () => deleteConfirmed(dialog));
        $(dialog).on('hide.bs.modal', event => { if (deleting) event.preventDefault(); });
        $(dialog).on('hidden.bs.modal', () => {
            $(modal).one('shown.bs.modal', () => { if (returnFocus?.isConnected && !returnFocus.disabled) returnFocus.focus(); }).modal('show');
        });
    }
    modal.closest('form')?.addEventListener('submit', event => {
        if (!blocked() && !(config.edit && files.unsettled) && !orderDirty) return;
        event.preventDefault();
        report(message(orderDirty ? 'orderPendingError' : blocked() ? 'waitChanges' : 'wait'));
        if (!modal.classList.contains('show')) $(modal).modal('show');
    });
    window.addEventListener('beforeunload', event => {
        if (!uploading && !actionBusy && !(config.edit && files.unsettled) && !orderDirty) return;
        event.preventDefault();
        event.returnValue = '';
    });
    function initializeSorting() {
        if (window.Sortable) {
            sortable = new window.Sortable(list, {
                animation: matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 150,
                handle: '.move', ghostClass: 'media-sort-ghost', draggable: '.thumb',
                onStart: () => { dragOrder = files.entries.map(entry => entry.key); },
                onEnd: () => reorder(Array.from(list.children, node => node.dataset.key), dragOrder),
            });
            refresh();
            return;
        }
        // Keep the same drag handle usable when the existing CDN dependency is offline.
        let drag = null;
        list.addEventListener('pointerdown', event => {
            const handle = event.target.closest('.move');
            if (!handle || handle.disabled || !canSort() || event.button !== 0) return;
            drag = { node: handle.closest('.thumb'), handle, keys: files.entries.map(entry => entry.key), pointer: event.pointerId };
            handle.setPointerCapture(event.pointerId);
            drag.node.classList.add('media-sort-ghost');
            event.preventDefault();
        });
        list.addEventListener('pointermove', event => {
            if (!drag || event.pointerId !== drag.pointer) return;
            const area = modal.querySelector('.media-scroll');
            const bounds = area.getBoundingClientRect();
            if (event.clientY < bounds.top + 32) area.scrollTop -= 12;
            if (event.clientY > bounds.bottom - 32) area.scrollTop += 12;
            const target = document.elementFromPoint(event.clientX, event.clientY)?.closest('.thumb');
            if (!target || target === drag.node || target.parentElement !== list) return;
            const rect = target.getBoundingClientRect();
            const before = event.clientY < rect.top + rect.height * .25
                || (event.clientY < rect.bottom - rect.height * .25 && event.clientX < rect.left + rect.width / 2);
            list.insertBefore(drag.node, before ? target : target.nextSibling);
            drag.handle.setPointerCapture(drag.pointer);
        });
        function finishDrag(event) {
            if (!drag || event.pointerId !== drag.pointer) return;
            const current = drag;
            drag = null;
            current.node.classList.remove('media-sort-ghost');
            if (event.type === 'pointercancel') {
                current.keys.forEach(key => list.appendChild(nodes.get(key)));
                return;
            }
            const keys = Array.from(list.children, node => node.dataset.key);
            if (keys.some((key, index) => key !== current.keys[index])) reorder(keys, current.keys).finally(() => current.handle.focus());
        }
        list.addEventListener('pointerup', finishDrag);
        list.addEventListener('pointercancel', finishDrag);
    }
    if (document.readyState === 'complete') initializeSorting();
    else window.addEventListener('load', initializeSorting, { once: true });
    if (window.Fancybox) window.Fancybox.bind('#myModal [data-fancybox="admin-uploads"]', { Thumbs: false });
    refresh();
}
