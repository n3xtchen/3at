import React, { useState  , useEffect, useLayoutEffect, useContext} from 'react'
import { useParams } from 'react-router-dom';
import Slider from "react-slick";
import { cartContext } from '../../contexts/CartContext';
import {productContext} from '../../contexts/ProductContext';
import toast from 'react-hot-toast';
import SmartImage from '../../components/SmartImage/SmartImage';

export default function ProductDetails() {
  let {addToCart} = useContext(cartContext);
  const [isLoading, setIsLoading] = useState(false)
  let settings = {
    dots: true,
    infinite: true,
    speed: 500,
    slidesToShow: 1,
    slidesToScroll: 1 
  };

  async function addProduct(productId: number){
    setIsLoading(true);
      let response =  await addToCart(productId, 1);
      if (response?.status >= 200 && response.status < 300) {
        setIsLoading(false);
        toast.success('Added to cart')
      } else {
        toast.error('加入购物车失败');
        setIsLoading(false);
      }
  }

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, [])

  const {productInfo, getProductDetails} = useContext(productContext); 
  let {id} = useParams();

  useEffect(() => {
    getProductDetails(id)
    console.log(productInfo)
  },[])

  return <>
    {productInfo?<div className = "row p-5">
      <div className="col-lg-4  col-md-5 col-sm-6 col-12">
        {productInfo?.images?<Slider {...settings}>
          {productInfo.images.map((image: string, i: number)=>
            <div className='product-detail-img-box' key={i}>
              <SmartImage src={image} alt={productInfo.title || ''} className='product-detail-img p-3' />
            </div>
          )}
          </Slider>:<div className='w-100 h-100 d-flex justify-content-center align-items-center text-main fa-3x'><i className='fas fa-spinner fa-spin'></i></div>}
      </div>
      <div className="col-lg-8  col-md-7 col-sm-6 col-12 d-flex align-items-center px-5 mt-lg-0 mt-md-0 mt-sm-0 mt-5 ">
        <div>
          <h2>{productInfo.title}</h2>
          <p>{productInfo.description}</p>
          <div className='d-flex justify-content-between'>
            <span className='text-muted'>{productInfo.price} EGP</span>
            <span><i className='fas fa-star rating-color'></i>
              {productInfo.ratingsAverage}
            </span>
          </div>
         {isLoading? <button className='btn bg-main text-white w-100 my-2'><i className='fas fa-spinner fa-spin'></i> </button>: <button onClick={()=>addProduct(productInfo.id)} className='btn bg-main text-white w-100 my-2'>Add to Cart + </button>}
        </div>
      </div>
    </div>:<div className='w-100 vh-100 d-flex justify-content-center align-items-center text-main fa-3x'><i className='fas fa-spinner fa-spin'></i></div>}
  </>
  
}
