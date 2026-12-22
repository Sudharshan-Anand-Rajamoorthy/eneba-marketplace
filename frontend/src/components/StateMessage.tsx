export function StateMessage({ children, error = false }: { children: React.ReactNode; error?: boolean }) {
 return <div role={error ? 'alert' : 'status'} className={`rounded border p-6 text-sm ${error ? 'border-red-300/30 bg-red-950/30 text-red-100' : 'border-white/10 bg-[#2b135b] text-[#ded5ef]'}`}>{children}</div>
}
