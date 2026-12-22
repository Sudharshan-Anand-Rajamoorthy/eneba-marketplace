import { Route, Routes, useLocation } from 'react-router-dom'
import { Header } from './components/Header'
import { Footer } from './components/Footer'
import { Protected } from './components/Protected'
import { CartProvider } from './context/CartContext'
import { AuthProvider } from './context/AuthContext'
import { Home } from './pages/Home'
import { GamesPage, GamePage } from './pages/Games'
import { Store } from './pages/Store'
import { ProductPage } from './pages/ProductPage'
import { Cart } from './pages/Cart'
import { AuthPage } from './pages/AuthPage'
import { Checkout } from './pages/Checkout'
import { Orders } from './pages/Orders'
import { Placeholder } from './pages/Placeholder'
export default function App() {
 const authScreen = ['/login', '/register'].includes(useLocation().pathname)
 return <AuthProvider><CartProvider><div className="flex min-h-screen flex-col">{!authScreen && <Header />}<Routes><Route path="/" element={<Home />}/><Route path="/games" element={<GamesPage/>}/><Route path="/games/:id" element={<GamePage/>}/><Route path="/store" element={<Store />}/><Route path="/products/:id" element={<ProductPage />}/><Route path="/cart" element={<Cart />}/><Route path="/login" element={<AuthPage mode="login"/>}/><Route path="/register" element={<AuthPage mode="register"/>}/><Route path="/checkout" element={<Protected><Checkout/></Protected>}/><Route path="/orders" element={<Protected><Orders/></Protected>}/><Route path="/orders/:id" element={<Protected><Orders/></Protected>}/><Route path="*" element={<Placeholder/>}/></Routes>{!authScreen && <Footer />}</div></CartProvider></AuthProvider>
}
