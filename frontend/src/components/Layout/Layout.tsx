import React from 'react'
import Navbar from './../Navbar/Navbar';
import { Outlet } from 'react-router-dom';
import Footer from './../Footer/Footer';
import GuestBanner from './../GuestBanner/GuestBanner';

export default function Layout({userData , deleteUserData , hash}) {
  return <>
<div className='vh-100'>
<Navbar hash = {hash} userData = {userData} deleteUserData = {deleteUserData}/>
  <div className="container-fluid px-1 px-sm-2 px-md-4 px-lg-5 py-5">
    <GuestBanner userData={userData} />
    <Outlet></Outlet>
  </div>
  <Footer/>
</div>
  </>
}
