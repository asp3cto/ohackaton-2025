// ============================================
// Auth Schemas
// ============================================

export interface AuthRequest {
  access_token: string
}

export interface AuthResponse {
  id: number
  first_name: string
  last_name: string
  avatar_url: string
  is_admin: boolean
}

// ============================================
// Hotel Schemas
// ============================================

export interface HotelResponse {
  id: number
  name: string
  description: string
  location: string
  overall_rating: number
  friends_rating: number
  price_per_night: number
  image_url: string
}

export interface HotelCreateRequest {
  name: string
  description: string
  location: string
  price_per_night: number
  image?: File
}

export interface HotelCreateResponse {
  id: number
}

// ============================================
// Rating Schemas
// ============================================

export interface RatingUserInfo {
  id: number
  vk_id: number
  first_name: string
  last_name: string
  is_friend: boolean
  avatar_url: string
}

export interface RatingResponse {
  id: number
  hotel_id: number
  rating: number
  review_text: string
  created_at: string
  is_banned: boolean
  user: RatingUserInfo
}

export interface CreateRatingRequest {
  hotel_id: number
  rating: number
  review_text: string
}

export interface CreateRatingResponse {
  id: number
}

export interface RatingsSummaryResponse {
  summary: string
}

// ============================================
// Error Schema
// ============================================

export interface Error {
  message: string
}

// ============================================
// Additional Types
// ============================================

export interface NewReviewData {
  hotel_id: number
  rating: number
  review_text: string
}

// ============================================
// Aliases for backward compatibility
// ============================================

export type Hotel = HotelResponse
export type Review = RatingResponse
export type ApiError = Error
