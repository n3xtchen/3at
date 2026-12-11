export const DEFAULT_IMAGE_FALLBACK = '/images/demo/placeholder.svg';

const DEMO_IMAGE_MAP: Record<string, string> = {
  'https://example.com/images/avocado-quinoa-bowl.jpg': '/images/demo/avocado-quinoa-bowl.svg',
  'https://example.com/images/butter-croissant.jpg': '/images/demo/butter-croissant.svg',
  'https://example.com/images/iced-matcha-latte.jpg': '/images/demo/iced-matcha-latte.svg',
  'https://example.com/images/truffle-pasta.jpg': '/images/demo/truffle-pasta.svg',
  'https://example.com/images/wagyu-burger.jpg': '/images/demo/wagyu-burger.svg',
  'https://example.com/images/berry-juice.jpg': '/images/demo/berry-juice.svg',
};

/**
 * 将空地址或已知无效的 example.com 演示图片地址映射为本地可用的 SVG 资源。
 */
export function resolveDemoImageSrc(src?: string | null, fallback: string = DEFAULT_IMAGE_FALLBACK): string {
  const trimmed = src?.trim();
  if (!trimmed) {
    return fallback;
  }
  if (DEMO_IMAGE_MAP[trimmed]) {
    return DEMO_IMAGE_MAP[trimmed];
  }
  if (/^https?:\/\/example\.com\//i.test(trimmed)) {
    return fallback;
  }
  return trimmed;
}
