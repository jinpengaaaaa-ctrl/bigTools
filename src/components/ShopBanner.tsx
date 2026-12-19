import { useEffect, useRef } from 'react';
import { openUrl } from '@tauri-apps/plugin-opener';
import { ActionPromoIcon } from './icons/BigToolsIcons';
import { isReducedMotionEnabled } from '../utils/reducedMotion';
import kitten from '../assets/redesign/shop-kitten.png';

const shopUrl = 'https://wzyp.cn/shop/bigTools';
const duration = 880;
const halo = 64;

/** Each dot returns to the same point on the rounded banner as it reforms. */
function animateBanner(button: HTMLButtonElement, canvas: HTMLCanvasElement) {
  const ctx = canvas.getContext('2d');
  if (!ctx) return;
  const width = button.offsetWidth;
  const height = button.offsetHeight;
  const radius = Math.min(width, height) / 2;
  const outerWidth = width + 2 * halo;
  const outerHeight = height + 2 * halo;
  const scale = Math.min(2, window.devicePixelRatio || 1);
  canvas.width = Math.ceil(outerWidth * scale);
  canvas.height = Math.ceil(outerHeight * scale);
  canvas.style.width = outerWidth + 'px';
  canvas.style.height = outerHeight + 'px';
  ctx.scale(scale, scale);
  const colors = document.documentElement.dataset.theme === 'dark'
    ? ['#6d98e9', '#7982ce', '#4cafa2', '#d99169', '#be8bbb']
    : ['#aad9f7', '#bdd3ff', '#b2ebd6', '#ffcda9', '#f5dfbc', '#f8f1df'];
  const dots: { x: number; y: number; dx: number; dy: number; size: number; color: string }[] = [];
  for (let y = 2; y < height; y += 5) {
    for (let x = 2; x < width; x += 5) {
      const dx = x - Math.max(radius, Math.min(x, width - radius));
      if (dx * dx + (y - radius) ** 2 > radius ** 2) continue;
      const angle = Math.random() * 2 * Math.PI;
      const reach = 12 + Math.random() * (halo - 16);
      dots.push({ x: halo + x, y: halo + y, dx: Math.cos(angle) * reach, dy: Math.sin(angle) * reach,
        size: 1.1 + Math.random() * 1.7, color: colors[Math.floor(Math.random() * colors.length)] });
    }
  }
  const press = button.animate([
    { transform: 'scale(1)', opacity: 1, offset: 0 },
    { transform: 'scale(.966)', opacity: 1, offset: .09 },
    { transform: 'scale(1)', opacity: 0, offset: .20 },
    { opacity: 0, offset: .70 }, { opacity: 1, offset: 1 },
  ], { duration, easing: 'linear' });
  const start = performance.now();
  let frame = 0;
  const draw = (now: number) => {
    const t = (now - start) / duration;
    ctx.clearRect(0, 0, outerWidth, outerHeight);
    if (t >= 1) return;
    if (t > .09) {
      const burst = Math.min(1, (t - .09) / .22);
      const gather = Math.max(0, (t - .31) / .69);
      const distance = (1 - (1 - burst) ** 3) * (1 - gather * gather * (3 - 2 * gather));
      ctx.globalAlpha = Math.min(1, burst * 3, (1 - t) * 4);
      for (const dot of dots) {
        ctx.fillStyle = dot.color;
        ctx.beginPath();
        ctx.arc(dot.x + dot.dx * distance, dot.y + dot.dy * distance, dot.size, 0, 2 * Math.PI);
        ctx.fill();
      }
    }
    frame = requestAnimationFrame(draw);
  };
  frame = requestAnimationFrame(draw);
  return () => {
    cancelAnimationFrame(frame);
    press.cancel();
    ctx.clearRect(0, 0, outerWidth, outerHeight);
  };
}

export function ShopBanner() {
  const canvas = useRef<HTMLCanvasElement>(null);
  const pending = useRef(false);
  const stop = useRef<(() => void) | undefined>(undefined);
  useEffect(() => () => stop.current?.(), []);
  const openShop = async (button: HTMLButtonElement) => {
    if (pending.current) return;
    pending.current = true;
    try {
      if (canvas.current && !isReducedMotionEnabled() && !matchMedia('(prefers-reduced-motion: reduce)').matches) {
        stop.current = animateBanner(button, canvas.current);
        if (stop.current) await new Promise(resolve => window.setTimeout(resolve, duration));
      }
    } finally {
      stop.current?.();
      stop.current = undefined;
      try {
        await openUrl(shopUrl);
      } catch {
        window.open(shopUrl, '_blank', 'noopener,noreferrer');
      } finally {
        pending.current = false;
      }
    }
  };
  return (
    <aside className="global-promo-center bigtools-promo" aria-label="推广">
      <button type="button" className="global-promo-slot" onClick={event => void openShop(event.currentTarget)} aria-describedby="shop-tip">
        <ActionPromoIcon size={19} />
        <span className="global-ad-slot-badge">推广</span>
        <span className="global-promo-text">GPT Plus成品号 | GPT各套餐代充 可续费 | 其他AI产品 需要的可以点击了解下</span>
        <span className="global-ad-slot-action">选购</span>
      </button>
      <span className="shop-tip" role="tooltip" id="shop-tip">
        <img src={kitten} alt="" width="40" height="39" />
        <span>访问链接打不开时可关闭代理（梯子/魔法）后尝试哦</span>
      </span>
      <canvas ref={canvas} aria-hidden="true" className="shop-particles" style={{ top: -halo }} />
    </aside>
  );
}
