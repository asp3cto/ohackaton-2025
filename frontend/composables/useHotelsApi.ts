import type { Hotel, HotelCreateRequest, HotelCreateResponse, ApiError, RatingResponse, RatingsSummaryResponse, CreateRatingRequest, CreateRatingResponse } from '~/types'
import { apiCall } from '~/utils/api'

export const useHotelsApi = () => {
  /**
   * Получить список всех отелей
   */
  const getHotels = async (): Promise<Hotel[]> => {
    try {
      return await apiCall<Hotel[]>('/hotels', {
        method: 'GET',
      })
    }
    catch (error) {
      console.error('Error fetching hotels:', error)
      throw error
    }
  }

  /**
   * Получить рейтинги для отеля
   */
  const getHotelRatings = async (hotelId: number): Promise<RatingResponse[]> => {
    try {
      return await apiCall<RatingResponse[]>('/ratings', {
        method: 'GET',
        params: {
          hotel_id: hotelId,
        },
      })
    }
    catch (error) {
      console.error('Error fetching hotel ratings:', error)
      throw error
    }
  }

  /**
   * Получить AI саммаризацию отзывов друзей для отеля
   */
  const getHotelRatingsSummary = async (hotelId: number): Promise<RatingsSummaryResponse | null> => {
    try {
      return await apiCall<RatingsSummaryResponse>('/ratings/summary', {
        method: 'GET',
        params: {
          hotel_id: hotelId,
        },
      })
    }
    catch (error: any) {
      // 204 No Content означает, что недостаточно отзывов друзей
      if (error?.response?.status === 204) {
        return null
      }
      console.error('Error fetching hotel ratings summary:', error)
      throw error
    }
  }

  /**
   * Получить все рейтинги для отеля (включая забаненные) - для админки
   */
  const getAllHotelRatings = async (hotelId: number): Promise<RatingResponse[]> => {
    try {
      // Получаем незабаненные и забаненные отзывы параллельно
      const [unbannedRatings, bannedRatings] = await Promise.all([
        apiCall<RatingResponse[]>('/ratings', {
          method: 'GET',
          params: {
            hotel_id: hotelId,
            banned: false,
          },
        }),
        apiCall<RatingResponse[]>('/ratings', {
          method: 'GET',
          params: {
            hotel_id: hotelId,
            banned: true,
          },
        }),
      ])

      // Объединяем результаты
      return [
        ...unbannedRatings.map(r => ({ ...r, is_banned: false })),
        ...bannedRatings.map(r => ({ ...r, is_banned: true })),
      ]
    }
    catch (error) {
      console.error('Error fetching all hotel ratings:', error)
      throw error
    }
  }

  /**
   * Создать новый рейтинг
   */
  const createRating = async (ratingData: CreateRatingRequest): Promise<CreateRatingResponse> => {
    try {
      return await apiCall<CreateRatingResponse>('/ratings', {
        method: 'POST',
        body: ratingData,
      })
    }
    catch (error) {
      console.error('Error creating rating:', error)
      throw error
    }
  }

  /**
   * Получить отель по ID
   */
  const getHotel = async (hotelId: number): Promise<Hotel> => {
    try {
      return await apiCall<Hotel>(`/hotels/${hotelId}`, {
        method: 'GET',
      })
    }
    catch (error) {
      console.error('Error fetching hotel:', error)
      throw error
    }
  }

  /**
   * Создать новый отель
   */
  const createHotel = async (hotelData: HotelCreateRequest): Promise<HotelCreateResponse> => {
    try {
      return await apiCall<HotelCreateResponse>('/hotels', {
        method: 'POST',
        body: hotelData,
      })
    }
    catch (error) {
      console.error('Error creating hotel:', error)
      throw error
    }
  }

  /**
   * Удалить отель
   */
  const deleteHotel = async (hotelId: number): Promise<void> => {
    try {
      await apiCall(`/hotels/${hotelId}`, {
        method: 'DELETE',
      })
    }
    catch (error) {
      console.error('Error deleting hotel:', error)
      throw error
    }
  }

  /**
   * Получить изображение отеля
   */
  const getHotelImage = async (hotelId: number): Promise<string> => {
    try {
      const config = useRuntimeConfig()
      return `${config.public.apiBase}/hotels/${hotelId}/img`
    }
    catch (error) {
      console.error('Error getting hotel image:', error)
      throw error
    }
  }

  /**
   * Загрузить изображение отеля
   */
  const uploadHotelImage = async (hotelId: number, imageFile: File): Promise<void> => {
    try {
      const formData = new FormData()
      formData.append('image', imageFile)

      await apiCall(`/hotels/${hotelId}/img`, {
        method: 'POST',
        body: formData,
      })
    }
    catch (error) {
      console.error('Error uploading hotel image:', error)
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
    getHotels,
    getHotel,
    createHotel,
    deleteHotel,
    getHotelImage,
    uploadHotelImage,
    handleApiError,
    getHotelRatings,
    getHotelRatingsSummary,
    getAllHotelRatings,
    createRating,
  }
}
