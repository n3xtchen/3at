import Slider from 'react-slick';

import slider1 from '../../assets/img/slider-image-1.jpeg';
import slider2 from '../../assets/img/slider-image-2.jpeg';
import slider3 from '../../assets/img/slider-image-3.jpeg';
import slider4 from '../../assets/img/grocery-banner-2.jpeg';
import slider5 from '../../assets/img/grocery-banner.png';
import slider6 from '../../assets/img/slider-2.jpeg';

const slides = [
  { src: slider1, alt: '3AT Bistro featured dishes' },
  { src: slider2, alt: '3AT Bistro seasonal specials' },
  { src: slider3, alt: '3AT Bistro daily favorites' },
  { src: slider4, alt: '3AT Bistro combo banner' },
  { src: slider5, alt: '3AT Bistro fresh kitchen' },
  { src: slider6, alt: '3AT Bistro special deals' },
];

export default function MainSlider() {
  const settings = {
    dots: true,
    infinite: true,
    speed: 500,
    slidesToShow: 1,
    slidesToScroll: 1,
    autoplay: true,
    autoplaySpeed: 2800,
    arrows: false,
  };

  return (
    <section className="mb-10 overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-xs">
      <Slider {...settings}>
        {slides.map((slide, idx) => (
          <div key={idx} className="h-56 sm:h-72 md:h-96">
            <img
              className="h-full w-full object-cover object-center"
              src={slide.src}
              alt={slide.alt}
            />
          </div>
        ))}
      </Slider>
    </section>
  );
}
