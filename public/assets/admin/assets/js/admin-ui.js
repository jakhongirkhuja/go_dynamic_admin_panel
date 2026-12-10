/* Bootstrap 4 needs its scroll lock and focus trap restored after a stacked dialog closes. */
(function ($) {
    'use strict';

    $(document).on('show.bs.modal', '.modal', function (event) {
        if (event.target !== this) return;
        var depth = $('.modal.show').not(this).length;
        this.style.zIndex = String(1050 + depth * 20);
        this._adminModalTrigger = document.activeElement;
    });

    $(document).on('shown.bs.modal', '.modal', function (event) {
        if (event.target !== this) return;
        var backdrop = $('.modal-backdrop').not('[data-admin-modal]').last();
        backdrop.attr('data-admin-modal', this.id).css('z-index', Number(this.style.zIndex) - 10);
    });

    $(document).on('hidden.bs.modal', '.modal', function (event) {
        if (event.target !== this) return;
        this.style.zIndex = '';
        var remaining = $('.modal.show').last();
        if (!remaining.length) return;
        $('body').addClass('modal-open');
        var instance = remaining.data('bs.modal');
        if (instance) instance._enforceFocus();
        var trigger = this._adminModalTrigger;
        if (trigger && remaining[0].contains(trigger)) trigger.focus();
        else remaining.trigger('focus');
    });
})(jQuery);
