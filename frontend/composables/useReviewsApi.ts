import type { RatingResponse, ApiError } from '~/types'
import { apiCall } from '~/utils/api'

export const useReviewsApi = () => {
  /**
   * Забанить отзыв
   */
  const banRating = async (ratingId: number): Promise<void> => {
    try {
      await apiCall(`/ratings/${ratingId}/ban`, {
        method: 'POST',
      })
    }
    catch (error) {
      console.error('Error banning rating:', error)
      throw error
    }
  }

  /**
   * Разбанить отзыв
   */
  const unbanRating = async (ratingId: number): Promise<void> => {
    try {
      await apiCall(`/ratings/${ratingId}/unban`, {
        method: 'POST',
      })
    }
    catch (error) {
      console.error('Error unbanning rating:', error)
      throw error
    }
  }

  /**
   * Обработка ошибок API
   */
  const handleApiError = (error: unknown): string => {
    if (error && typeof error === 'object' && 'data' in error) {
      const apiError = (error as { data: ApiError }).data
      return apiError.message || 'Произошла ошибка'
    }

    if (error && typeof error === 'object' && 'message' in error) {
      return (error as { message: string }).message
    }

    return 'Произошла неизвестная ошибка'
  }

  return {
    banRating,
    unbanRating,
    handleApiError,
  }
}
