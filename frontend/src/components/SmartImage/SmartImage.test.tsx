import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import SmartImage from './SmartImage';
import { DEFAULT_IMAGE_FALLBACK, resolveDemoImageSrc } from '../../utils/imageFallback';

describe('imageFallback & SmartImage', () => {
  it('maps empty or example.com demo URLs to local demo SVG assets', () => {
    expect(resolveDemoImageSrc('')).toBe(DEFAULT_IMAGE_FALLBACK);
    expect(resolveDemoImageSrc(undefined)).toBe(DEFAULT_IMAGE_FALLBACK);
    expect(resolveDemoImageSrc('https://example.com/images/avocado-quinoa-bowl.jpg')).toBe('/images/demo/avocado-quinoa-bowl.svg');
    expect(resolveDemoImageSrc('https://example.com/images/unknown.jpg')).toBe(DEFAULT_IMAGE_FALLBACK);
    expect(resolveDemoImageSrc('/images/demo/butter-croissant.svg')).toBe('/images/demo/butter-croissant.svg');
  });

  it('falls back to fallbackSrc when image loading fails', () => {
    render(<SmartImage src="https://cdn.test/broken.png" alt="Demo Item" />);
    const img = screen.getByRole('img', { name: 'Demo Item' }) as HTMLImageElement;

    expect(img.getAttribute('src')).toBe('https://cdn.test/broken.png');
    fireEvent.error(img);
    expect(img.getAttribute('src')).toBe(DEFAULT_IMAGE_FALLBACK);
  });
});
