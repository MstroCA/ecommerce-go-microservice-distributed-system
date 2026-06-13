import axios from 'axios'

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'

export const api = axios.create({
  baseURL: `${API_URL}/api/v1`,
  headers: { 'Content-Type': 'application/json' },
})

api.interceptors.request.use((config) => {
  if (typeof window !== 'undefined') {
    const token = localStorage.getItem('access_token')
    if (token) config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401 && typeof window !== 'undefined') {
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
      window.location.href = '/login'
    }
    return Promise.reject(err)
  }
)

export type Product = {
  id: string
  name: string
  description: string
  price: number
  stock_quantity: number
  image_urls: string[]
  category_id: string
  seller_id: string
  status: string
  tags: string[]
  created_at: string
}

export type User = {
  id: string
  first_name: string
  last_name: string
  email: string
  role: string
  status: string
}

export type Order = {
  id: string
  user_id: string
  items: OrderItem[]
  status: string
  payment_status: string
  subtotal: number
  shipping_fee: number
  total_amount: number
  currency: string
  created_at: string
}

export type OrderItem = {
  id: string
  product_id: string
  name: string
  price: number
  quantity: number
  subtotal: number
}

export type CartItem = {
  product: Product
  quantity: number
}

// Auth
export const authApi = {
  register: (data: { first_name: string; last_name: string; email: string; password: string }) =>
    api.post('/auth/register', data),
  login: (data: { email: string; password: string }) =>
    api.post<{ data: { access_token: string; refresh_token: string; user: User } }>('/auth/login', data),
}

// Products
export const productsApi = {
  list: (params?: { page?: number; per_page?: number; search?: string; category_id?: string }) =>
    api.get<{ data: { products: Product[]; total: number } }>('/products', { params }),
  get: (id: string) => api.get<{ data: Product }>(`/products/${id}`),
}

// Orders
export const ordersApi = {
  create: (data: unknown) => api.post<{ data: Order }>('/orders', data),
  myOrders: () => api.get<{ data: { orders: Order[] } }>('/orders/my'),
  get: (id: string) => api.get<{ data: Order }>(`/orders/${id}`),
}

// Users
export const usersApi = {
  me: () => api.get<{ data: User }>('/users/me'),
}
