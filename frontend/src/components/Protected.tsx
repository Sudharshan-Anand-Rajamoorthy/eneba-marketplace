import { Navigate, useLocation } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { StateMessage } from './StateMessage'
export function Protected({children}:{children:React.ReactNode}) {
 const {user,loading,error}=useAuth(); const location=useLocation()
 if(loading) return <main className="mx-auto w-full max-w-7xl flex-1 p-8"><StateMessage>Checking your account…</StateMessage></main>
 if(error) return <main className="mx-auto w-full max-w-7xl flex-1 p-8"><StateMessage error>{error}</StateMessage></main>
 if(!user) return <Navigate to="/login" replace state={{from:location.pathname}} />
 return children
}
