import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import SmartImage from './SmartImage';
import {
  DEFAULT_IMAGE_FALLBACK,
  normalizeGoogleDriveUrl,
  resolveDemoImageSrc,
} from '../../utils/imageFallback';

describe('imageFallback & SmartImage', () => {
  it('maps empty or example.com demo URLs to local demo SVG assets', () => {
    expect(resolveDemoImageSrc('')).toBe(DEFAULT_IMAGE_FALLBACK);
    expect(resolveDemoImageSrc(undefined)).toBe(DEFAULT_IMAGE_FALLBACK);
    expect(resolveDemoImageSrc('https://example.com/images/avocado-quinoa-bowl.jpg')).toBe('/images/demo/avocado-quinoa-bowl.svg');
    expect(resolveDemoImageSrc('https://example.com/images/unknown.jpg')).toBe(DEFAULT_IMAGE_FALLBACK);
    expect(resolveDemoImageSrc('/images/demo/butter-croissant.svg')).toBe('/images/demo/butter-croissant.svg');
  });

  it('converts Google Drive share links to embeddable googleusercontent URLs', () => {
    expect(
      normalizeGoogleDriveUrl('https://drive.google.com/file/d/1AbCdEfGhIjK/view?usp=sharing')
    ).toBe('https://lh3.googleusercontent.com/d/1AbCdEfGhIjK');
    expect(
      normalizeGoogleDriveUrl('https://drive.google.com/uc?export=view&id=1XyZ98765')
    ).toBe('https://lh3.googleusercontent.com/d/1XyZ98765');
    expect(
      resolveDemoImageSrc('https://drive.google.com/open?id=1DemoId123')
    ).toBe('https://lh3.googleusercontent.com/d/1DemoId123');
  });

  it('prefixes non-demo relative paths with VITE_IMAGE_BASE_URL when provided', () => {
    expect(
      resolveDemoImageSrc('/images/7.jpg', DEFAULT_IMAGE_FALLBACK, 'https://img.example.com/')
    ).toBe('https://img.example.com/images/7.jpg');
    expect(
      resolveDemoImageSrc('/images/demo/placeholder.svg', DEFAULT_IMAGE_FALLBACK, 'https://img.example.com')
    ).toBe('/images/demo/placeholder.svg');
  });

  it('falls back to fallbackSrc when image loading fails', () => {
    render(<SmartImage src="https://cdn.test/broken.png" alt="Demo Item" />);
    const img = screen.getByRole('img', { name: 'Demo Item' }) as HTMLImageElement;

    expect(img.getAttribute('src')).toBe('https://cdn.test/broken.png');
    fireEvent.error(img);
    expect(img.getAttribute('src')).toBe(DEFAULT_IMAGE_FALLBACK);
  });
});
