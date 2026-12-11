import { useContext, useEffect, useLayoutEffect } from 'react';
import { Link } from 'react-router-dom';
import Slider from 'react-slick';
import { productContext } from '../../contexts/ProductContext';
import SmartImage from '../SmartImage/SmartImage';

export default function CategoriesSlider() {
  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  const settings = {
    dots: true,
    infinite: false,
    speed: 500,
    slidesToShow: 5,
    slidesToScroll: 4,
    initialSlide: 0,
    responsive: [
      {
        breakpoint: 1024,
        settings: {
          slidesToShow: 3,
          slidesToScroll: 3,
          infinite: true,
          dots: true,
        },
      },
      {
        breakpoint: 640,
        settings: {
          slidesToShow: 2,
          slidesToScroll: 2,
        },
      },
    ],
  };

  const { categories, getCategories } = useContext(productContext);

  useEffect(() => {
    getCategories();
  }, []);

  return (
    <section className="mb-12">
      <div className="mb-4 flex items-center justify-between">
        <h3 className="text-xl font-bold tracking-tight text-slate-900">
          Shop Popular <span className="text-emerald-600">Categories</span>
        </h3>
        <Link to="/categories" className="text-sm font-semibold text-emerald-600 hover:text-emerald-700">
          View all →
        </Link>
      </div>

      {categories ? (
        <Slider {...settings} className="-mx-2">
          {categories.map((category: any, i: number) => (
            <div className="px-2 pb-2" key={category.id ?? i}>
              <Link
                to={`/categoryproducts/${category.id}`}
                className="group block overflow-hidden rounded-2xl border border-slate-200 bg-white p-2.5 shadow-2xs transition hover:-translate-y-0.5 hover:border-emerald-300 hover:shadow-md"
              >
                <div className="aspect-4/3 overflow-hidden rounded-xl bg-slate-100">
                  <SmartImage
                    className="h-full w-full object-cover transition duration-300 group-hover:scale-105"
                    src={category.img_path}
                    alt={category.name || ''}
                  />
                </div>
                <h4 className="mt-2.5 truncate text-center text-sm font-semibold text-slate-800 group-hover:text-emerald-700">
                  {category.name}
                </h4>
              </Link>
            </div>
          ))}
        </Slider>
      ) : (
        <div className="flex h-48 items-center justify-center text-3xl text-emerald-600">
          <i className="fas fa-spinner fa-spin" />
        </div>
      )}
    </section>
  );
}
