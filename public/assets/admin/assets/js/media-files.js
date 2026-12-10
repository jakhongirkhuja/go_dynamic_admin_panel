// The picker, drag-and-drop, previews and form submission share this ordered collection.
export class MediaFiles {
    constructor(saved = [], edit = false) {
        this.entries = saved.map(entry => ({ ...entry, id: String(entry.id), status: 'saved', file: null }));
        this.edit = edit;
        this.nextKey = 0;
        this.mainKey = this.entries.find(entry => entry.main)?.key || null;
    }

    add(files, allowedTypes, maxBytes, { maxTotalBytes = Infinity, maxCount = Infinity } = {}) {
        const added = [];
        const rejected = [];
        let totalBytes = this.pendingFiles.reduce((sum, file) => sum + file.size, 0);
        for (const file of files) {
            const extension = file.name.split('.').pop().toLowerCase();
            const signature = [file.name, file.size, file.lastModified].join(':');
            const duplicate = this.entries.some(entry => this.edit
                ? entry.signature === signature
                : entry.name === file.name);
            const reason = !Object.hasOwn(allowedTypes, extension) ? 'format'
                : file.size > maxBytes ? 'size' : duplicate ? 'duplicate'
                    : this.entries.length >= maxCount ? 'count'
                        : totalBytes + file.size > maxTotalBytes ? 'batchSize' : null;
            if (reason) {
                rejected.push({ name: file.name, reason });
                continue;
            }
            const entry = {
                key: 'pending-' + (++this.nextKey), id: null, file, name: file.name,
                signature, extension, status: this.edit ? 'queued' : 'pending',
            };
            this.entries.push(entry);
            added.push(entry);
            totalBytes += file.size;
        }
        return { added, rejected };
    }

    remove(keys) {
        const selected = new Set(keys);
        const removed = this.entries.filter(entry => selected.has(entry.key));
        this.entries = this.entries.filter(entry => !selected.has(entry.key));
        if (selected.has(this.mainKey)) this.mainKey = null;
        return removed;
    }

    reorder(keys) {
        const byKey = new Map(this.entries.map(entry => [entry.key, entry]));
        if (keys.length !== byKey.size || new Set(keys).size !== byKey.size || keys.some(key => !byKey.has(key))) {
            throw new Error('The order must contain every file exactly once.');
        }
        this.entries = keys.map(key => byKey.get(key));
    }

    async uploadQueued(send, changed = () => {}) {
        const result = { saved: [], failed: [] };
        if (this.uploading) return result;
        this.uploading = true;
        try {
            for (let entry; (entry = this.entries.find(item => item.status === 'queued'));) {
                entry.status = 'uploading';
                changed(entry);
                try {
                    const id = await send(entry);
                    if (!Number.isSafeInteger(Number(id)) || Number(id) <= 0) throw new Error('Invalid upload response.');
                    entry.id = String(id);
                    entry.status = 'saved';
                    entry.file = null;
                    result.saved.push(entry);
                } catch (error) {
                    entry.status = 'failed';
                    result.failed.push({ entry, error });
                }
                changed(entry);
            }
        } finally { this.uploading = false; }
        return result;
    }

    get pendingFiles() { return this.entries.filter(entry => entry.file).map(entry => entry.file); }
    get mainValue() {
        const entry = this.entries.find(entry => entry.key === this.mainKey);
        return entry ? String(entry.id || entry.name) : '';
    }
    get unsettled() { return this.entries.some(entry => ['queued', 'uploading', 'failed'].includes(entry.status)); }
    get order() {
        const saved = this.entries.filter(entry => entry.id);
        return saved.map((entry, index) => ({ id: entry.id, sort_order: saved.length - index }));
    }
}

export function responseError(data, fallback) {
    const errors = Object.values(data?.errors || {}).flat();
    return errors.length ? errors.join('\n') : data?.message || fallback;
}
