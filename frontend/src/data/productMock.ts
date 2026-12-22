export interface SellerMeta {
  rating: string
  label: string
  salesNote: string
}

export interface LocalReview {
  id: string
  author: string
  gameplay: number
  story: number
  graphics: number
  soundtrack: number
  comment: string
  createdAt: string
}

const PAYMENT_BADGES = [
  { name: 'Visa', bg: 'bg-white text-[#1434CB]' },
  { name: 'Mastercard', bg: 'bg-white text-[#EB001B]' },
  { name: 'PayPal', bg: 'bg-white text-[#003087]' },
  { name: 'Apple Pay', bg: 'bg-black text-white' },
  { name: 'G Pay', bg: 'bg-white text-[#3c4043]' },
  { name: 'Revolut', bg: 'bg-white text-black' },
]

export { PAYMENT_BADGES }

export function getSellerMeta(sellerId: number): SellerMeta {
  const ratings = ['9.70', '9.45', '9.82', '9.30', '9.60', '9.55']
  const rating = ratings[Math.abs(sellerId) % ratings.length]
  return {
    rating,
    label: Number(rating) >= 9.6 ? 'Excellent' : 'Very good',
    salesNote: 'Simulated seller rating',
  }
}

export function getDemoCashbackPercent(discountPercent: number): number {
  if (discountPercent >= 35) return 12
  if (discountPercent >= 25) return 10
  return 8
}

export function parseGenres(raw?: string): string[] {
  if (!raw) return []
  try {
    const parsed = JSON.parse(raw)
    return Array.isArray(parsed) ? parsed.filter((g): g is string => typeof g === 'string' && g.trim().length > 0) : []
  } catch {
    return []
  }
}

export function getActivationSteps(platform: string): { launcher: string; steps: string[] } {
  const p = platform.toLowerCase()
  if (p.includes('playstation')) {
    return {
      launcher: 'PlayStation Store',
      steps: [
        'Sign in to your PlayStation Network account on console or web.',
        'Open PlayStation Store and select Redeem Codes.',
        'Enter the digital key code and confirm activation.',
        'Download the game from your Game Library.',
      ],
    }
  }
  if (p.includes('xbox')) {
    return {
      launcher: 'Xbox Live / Microsoft Store',
      steps: [
        'Sign in to your Microsoft account on Xbox or microsoft.com/redeem.',
        'Open the Microsoft Store and choose Redeem.',
        'Enter the 25-character code carefully and confirm.',
        'Find the title under My games & apps.',
      ],
    }
  }
  if (p.includes('switch') || p.includes('nintendo')) {
    return {
      launcher: 'Nintendo eShop',
      steps: [
        'Open Nintendo eShop from your Switch HOME Menu.',
        'Select the account you want to redeem the key on.',
        'Choose Enter Code on the left menu.',
        'Type the code and confirm to begin downloading.',
      ],
    }
  }
  return {
    launcher: p.includes('steam') ? 'Steam' : 'PC Game Launcher',
    steps: [
      'Launch the desktop client and sign in to your account.',
      'Open the Games menu and choose Activate a Product.',
      'Enter the digital key and accept the activation prompt.',
      'Install and launch the title from your Library.',
    ],
  }
}

export function loadWishlistCount(productId: number): { liked: boolean; count: number } {
  const baseCount = 40 + ((productId * 17) % 190)
  try {
    const raw = localStorage.getItem('gamespace-wishlist')
    const ids = raw ? (JSON.parse(raw) as number[]) : []
    const liked = Array.isArray(ids) && ids.includes(productId)
    return { liked, count: liked ? baseCount + 1 : baseCount }
  } catch {
    return { liked: false, count: baseCount }
  }
}

export function toggleWishlist(productId: number): { liked: boolean; count: number } {
  const baseCount = 40 + ((productId * 17) % 190)
  try {
    const raw = localStorage.getItem('gamespace-wishlist')
    const parsed = raw ? (JSON.parse(raw) as number[]) : []
    const ids = Array.isArray(parsed) ? parsed : []
    const exists = ids.includes(productId)
    const next = exists ? ids.filter(id => id !== productId) : [...ids, productId]
    localStorage.setItem('gamespace-wishlist', JSON.stringify(next))
    return { liked: !exists, count: !exists ? baseCount + 1 : baseCount }
  } catch {
    return { liked: false, count: baseCount }
  }
}

export function loadLocalReviews(productId: number): LocalReview[] {
  try {
    const raw = localStorage.getItem(`gamespace-reviews-${productId}`)
    const parsed = raw ? (JSON.parse(raw) as LocalReview[]) : []
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

export function saveLocalReview(productId: number, review: LocalReview): LocalReview[] {
  const current = loadLocalReviews(productId)
  const next = [review, ...current]
  try {
    localStorage.setItem(`gamespace-reviews-${productId}`, JSON.stringify(next))
  } catch {
    // Ignore storage quota errors
  }
  return next
}
