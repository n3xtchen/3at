import React, { useContext, useEffect, useLayoutEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { cartContext } from '../../Context/CartContext/CartContext'

export default function OrderDetails() {

    const [order, setOrder] = useState<any | null>(null)
    let {getUserOrders} =  useContext(cartContext)
    let { index } = useParams()
   async function getOrders(){
    
  let id = localStorage.getItem("id")
   let {data} = await getUserOrders(id);
   setOrder(data[Number(index ?? 0)])
   }

   useEffect(()=>{
    getOrders();
   },[])

   useLayoutEffect(()=>{
    document.documentElement.scrollTop = 0;
  },[])
  return  <>
  {order?
  <div className='mt-5 order-details'>
    <h2>Order Deatails </h2>
    <h3 className='h6 text-main'>Total Order Price : {order.amount}</h3>
    {order.status === 2 ? <span className='bg-main text-center text-white py-2 btn'>Paid</span> : <span className='bg-main text-center text-white py-2 btn'>Unpaid</span>}
   
      {order.items.map((product: any, i: number)=><div key={i} className='row justify-content-around my-2 px-0 py-4 cart-item align-items-center py-2 border-bottom'>
   <div className="col-lg-10 col-md-8 col-6 d-flex align-items-center  ">
   <div className='cart-img mx-2 d-flex align-items-center justify-content-center bg-light'>
     <i className='fa-solid fa-box text-main'></i>
   </div>
    <div >
      <h6>{product.product_name}</h6>
      <h6 className='text-main'>price : {product.price}</h6>
  
    </div>
 
   </div>
   <div className='col-lg-2 col-md-4 col-6'>
   <h6 className='text-main h5 '>count : {product.quantity}</h6>
     
    </div>
 


    </div>)}
  </div>:<div className='w-100 vh-100 d-flex justify-content-center align-items-center text-main fa-3x'><i className='fas fa-spinner fa-spin'></i></div>
  
  
  
  
  
  }
  </>
}
