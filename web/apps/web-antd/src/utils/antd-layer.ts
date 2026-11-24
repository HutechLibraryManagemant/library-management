/**
 * Ant Design Vue 4 chèn style (thẻ <style data-css-hash>) ngoài mọi @layer, nên thắng mọi
 * utility của Tailwind (vốn nằm trong @layer utilities): `class="mt-4"` trên Card/Tag/Button
 * bị reset `margin: 0` của antd ghi đè. Hàm này bọc style của antd vào `@layer ant` — layer
 * Vben đã khai báo thấp hơn utilities (internal/tailwind-config/src/theme.css) — để class
 * Tailwind đặt trên component antd có hiệu lực như bình thường.
 */
/** style của antd (cssinjs) và của bộ icon (`.anticon { color: inherit }`, nếu không bọc sẽ đè màu icon của Alert, Result, message) */
const SELECTOR = 'style[data-css-hash], style[vc-icon-key]';
/**
 * antd chèn style lên đầu <head>, trước câu khai báo thứ tự layer của Vben; nếu chỉ bọc
 * `@layer ant{}` thì layer ant xuất hiện trước nên bị xếp thấp nhất (thua cả preflight).
 * Vì vậy lặp lại đúng câu khai báo thứ tự của Vben ở đầu mỗi style.
 */
const ORDER = '@layer properties, theme, base, ant, antd, el, td, components, utilities;';
const PREFIX = `${ORDER}@layer ant{`;

function wrap(el: HTMLStyleElement) {
  const css = el.textContent ?? '';
  if (css && !css.startsWith(PREFIX)) {
    el.textContent = `${PREFIX}${css}}`;
  }
}

export function layerAntdStyles() {
  for (const el of document.querySelectorAll<HTMLStyleElement>(SELECTOR)) wrap(el);

  new MutationObserver((records) => {
    for (const record of records) {
      const nodes = record.type === 'childList' ? [...record.addedNodes, record.target] : [record.target];
      for (const node of nodes) {
        const el = node instanceof HTMLStyleElement ? node : node.parentElement;
        if (el instanceof HTMLStyleElement && el.matches(SELECTOR)) wrap(el);
      }
    }
  }).observe(document.head, { characterData: true, childList: true, subtree: true });
}
