import React, { useEffect, useState } from 'react';
import { DEFAULT_IMAGE_FALLBACK, resolveDemoImageSrc } from '../../utils/imageFallback';

export interface SmartImageProps extends React.ImgHTMLAttributes<HTMLImageElement> {
  fallbackSrc?: string;
}

/**
 * 带演示资源映射与加载失败兜底的响应式图片组件。
 */
export default function SmartImage({
  src,
  fallbackSrc = DEFAULT_IMAGE_FALLBACK,
  onError,
  alt = '',
  loading = 'lazy',
  decoding = 'async',
  referrerPolicy = 'no-referrer',
  ...rest
}: SmartImageProps) {
  const resolvedInitial = resolveDemoImageSrc(src, fallbackSrc);
  const [imgSrc, setImgSrc] = useState<string>(resolvedInitial);

  useEffect(() => {
    setImgSrc(resolveDemoImageSrc(src, fallbackSrc));
  }, [src, fallbackSrc]);

  const handleError = (e: React.SyntheticEvent<HTMLImageElement, Event>) => {
    if (imgSrc !== fallbackSrc) {
      setImgSrc(fallbackSrc);
    }
    onError?.(e);
  };

  return (
    <img
      {...rest}
      src={imgSrc}
      alt={alt}
      loading={loading}
      decoding={decoding}
      referrerPolicy={referrerPolicy}
      onError={handleError}
    />
  );
}
