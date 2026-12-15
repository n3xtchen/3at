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
 * 将常见 Google Drive 分享链接转换为可直接嵌入 <img> 的直链格式。
 */
export function normalizeGoogleDriveUrl(url: string): string {
  const filePathMatch = url.match(/^https?:\/\/drive\.google\.com\/file\/d\/([^/?#]+)/i);
  if (filePathMatch?.[1]) {
    return `https://lh3.googleusercontent.com/d/${filePathMatch[1]}`;
  }
  const queryIdMatch = url.match(/^https?:\/\/drive\.google\.com\/(?:open|uc)\?[^#]*\bid=([^&#]+)/i);
  if (queryIdMatch?.[1]) {
    return `https://lh3.googleusercontent.com/d/${queryIdMatch[1]}`;
  }
  return url;
}

/**
 * 解析商品/分类图片地址：
 * 1. 空地址或无效 example.com 地址回退为占位图；
 * 2. Google Drive 分享链接自动转换为可嵌入直链；
 * 3. 非 demo 相对路径（如 /images/7.jpg）在配置了 VITE_IMAGE_BASE_URL 时自动拼接图床域名。
 */
export function resolveDemoImageSrc(
  src?: string | null,
  fallback: string = DEFAULT_IMAGE_FALLBACK,
  imageBaseUrl: string = (import.meta.env.VITE_IMAGE_BASE_URL as string | undefined) || ''
): string {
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
  if (/^https?:\/\//i.test(trimmed)) {
    return normalizeGoogleDriveUrl(trimmed);
  }
  const normalizedBase = imageBaseUrl.trim().replace(/\/+$/, '');
  if (normalizedBase && trimmed.startsWith('/') && !trimmed.startsWith('/images/demo/')) {
    return `${normalizedBase}${trimmed}`;
  }
  return trimmed;
}
