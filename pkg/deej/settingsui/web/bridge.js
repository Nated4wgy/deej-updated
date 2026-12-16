let rpcID = 0;
const pending = new Map();
function native(method, params = null) {
  return new Promise((resolve, reject) => {
    const id = ++rpcID;
    const message = JSON.stringify({ id, method, params });
    if (message.length > 250000 && new TextEncoder().encode(message).length > 1048576) {
      reject(new Error('Settings exceed 1 MiB. Remove unused profiles or targets before saving.'));
      return;
    }
    const timeout = setTimeout(
      () => {
        pending.delete(id);
        reject(new Error('Deej did not respond. Please reopen the window.'));
      },
      method.startsWith('browse_') ? 300000 : 10000,
    );
    pending.set(id, { resolve, reject, timeout });
    window.chrome.webview.postMessage(message);
  });
}
window.deejReceive = (response) => {
  const item = pending.get(response.id);
  if (!item) return;
  clearTimeout(item.timeout);
  pending.delete(response.id);
  if (response.error) item.reject(new Error(response.error));
  else item.resolve(response.result);
};

export { native };
