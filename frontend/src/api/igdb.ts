export interface Game { id:number; name:string; summary?:string; first_release_date?:number; cover?:{image_id:string}; genres?:{name:string}[]; platforms?:{name:string}[] }
export interface Games { items:Game[]; page:number; has_more:boolean; stale:boolean }
async function request<T>(path:string, signal?:AbortSignal):Promise<T> { const r=await fetch(`/api${path}`,{signal}); if(!r.ok) throw new Error('Game catalogue is temporarily unavailable'); return r.json() as Promise<T> }
export interface Genre { id:number; name:string; slug:string }
export const igdb = { genres:(signal?:AbortSignal)=>request<{items:Genre[]}>("/game-genres",signal), games:(params:URLSearchParams,signal?:AbortSignal)=>request<Games>(`/games?${params}`,signal), detail:(id:string,signal?:AbortSignal)=>request<{game:Game;stale:boolean}>(`/games/${encodeURIComponent(id)}`,signal) }
export function cover(game:Game) { return game.cover?.image_id ? `https://images.igdb.com/igdb/image/upload/t_cover_big/${encodeURIComponent(game.cover.image_id)}.jpg` : '' }
