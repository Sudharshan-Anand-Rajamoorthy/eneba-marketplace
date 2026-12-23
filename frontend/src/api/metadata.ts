import { useEffect, useState } from 'react'
import { cover, igdb, type Game } from '../api/igdb'

const cache = new Map<string, Promise<Game | undefined>>()
const normalize = (name: string) => name.toLowerCase().replace(/[^a-z0-9]/g, '')
export function useGameMetadata(name: string) {
 const [game, setGame] = useState<Game>()
 useEffect(() => {
  setGame(undefined)
  if (!name) return
  let request = cache.get(name)
  if (!request) {
   request = igdb.games(new URLSearchParams({ q: name })).then(data => data.items.find(item => normalize(item.name) === normalize(name))).catch(() => { cache.delete(name); return undefined })
   cache.set(name, request)
  }
  let active = true
  request.then(result => { if (active) setGame(result) })
  return () => { active = false }
 }, [name])
 return { image: game ? cover(game) : '', summary: game?.summary }
}
