import React from 'react';
import ReactDOM from 'react-dom/client';
import "bootstrap/dist/css/bootstrap.min.css" ; 
import "bootstrap/dist/js/bootstrap.bundle.js" ; 
import "@fortawesome/fontawesome-free/css/all.min.css" ;
import "slick-carousel/slick/slick.css";
import "slick-carousel/slick/slick-theme.css";
import "./index.css" ;
import App from './App';

const rootElement = document.getElementById('root');
if (!rootElement) {
  throw new Error('Root element was not found');
}
const root = ReactDOM.createRoot(rootElement);
root.render(
    <App />
);


