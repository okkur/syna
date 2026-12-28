const ModalTemplate = `
<div class="modal fade" tabindex="-1" role="dialog" aria-modal="true" aria-labelledby="syna-modal-title" aria-hidden="true">
  <div class="modal-dialog" role="document">
    <div class="modal-content">
      <div class="modal-header row mx-0">
        <div class="modal-title col px-0">
          <h2 class="title h5 text-dark" id="syna-modal-title"></h2>
          <div class="subtitle h6 text-secondary"></div>
        </div>
        <button type="button" class="close" data-dismiss="modal" aria-label="${(typeof document !== 'undefined' && document.body && document.body.dataset.i18nModalClose) ? document.body.dataset.i18nModalClose.replace(/"/g, '&quot;') : 'Close'}">
          <span aria-hidden="true">&times;</span>
        </button>
      </div>
      <div class="modal-background">
        <img alt="" class="img-fluid modal-background-image hidden">
        <img alt="" class="img-fluid modal-asset-image hidden">
        <div class="modal-asset-icon icon-container pt-4"></div>
      </div>
      <div class="modal-body p-3">
        <div class="badge-container"></div>
        <div class="content"></div>
      </div>
    </div>
  </div>
</div>
`;

export default ModalTemplate;
