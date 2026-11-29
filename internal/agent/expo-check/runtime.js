(() => {
  const marker = document.currentScript.previousElementSibling;

  // 只记录首个未处理的 JavaScript 异常，忽略资源下载失败和普通控制台日志。
  function report(error, fallback) {
    if (marker.content.startsWith('error:')) return;
    const message = String(error?.message || fallback || error);
    marker.content = 'error:' + message.slice(0, Number(marker.dataset.messageLimit));
  }

  window.addEventListener('error', (event) => {
    if (event instanceof ErrorEvent) report(event.error, event.message);
  });
  window.addEventListener('unhandledrejection', (event) => report(event.reason));
  window.addEventListener('load', () => {
    if (marker.content === 'pending') marker.content = 'ready';
  });
})();
