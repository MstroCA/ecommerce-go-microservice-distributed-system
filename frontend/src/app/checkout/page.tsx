'use client'
import { useState } from 'react'
import { useRouter } from 'next/navigation'
import Link from 'next/link'
import toast from 'react-hot-toast'
import { LockClosedIcon } from '@heroicons/react/24/solid'
import { useCartStore } from '@/store/cart'
import { useAuthStore } from '@/store/auth'
import { ordersApi } from '@/lib/api'
import LoadingSpinner from '@/components/ui/LoadingSpinner'

export default function CheckoutPage() {
  const router = useRouter()
  const { items, total, clear } = useCartStore()
  const { isAuthenticated } = useAuthStore()
  const [loading, setLoading] = useState(false)
  const [form, setForm] = useState({
    full_name: '', street: '', city: '', state: '', postal_code: '', country: 'US', phone: '',
  })

  const set = (key: string) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setForm((f) => ({ ...f, [key]: e.target.value }))

  const shipping = total() >= 50 ? 0 : 5.99
  const grandTotal = total() + shipping

  const handlePlaceOrder = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!isAuthenticated) {
      toast.error('Please log in to place an order')
      router.push('/login')
      return
    }
    if (items.length === 0) {
      toast.error('Your cart is empty')
      return
    }
    setLoading(true)
    try {
      await ordersApi.create({
        items: items.map((i) => ({
          product_id: i.product.id,
          name: i.product.name,
          sku: i.product.id,
          price: i.product.price,
          quantity: i.quantity,
        })),
        shipping_address: {
          full_name: form.full_name,
          street: form.street,
          city: form.city,
          state: form.state,
          postal_code: form.postal_code,
          country: form.country,
          phone: form.phone,
        },
      })
      clear()
      toast.success('Order placed successfully!')
      router.push('/dashboard')
    } catch {
      toast.error('Failed to place order. Please try again.')
    } finally {
      setLoading(false)
    }
  }

  if (items.length === 0) {
    return (
      <div className="text-center py-24">
        <p className="text-slate-500">Your cart is empty.</p>
        <Link href="/products" className="btn-primary mt-4 inline-flex">Shop Now</Link>
      </div>
    )
  }

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-slate-900 mb-8">Checkout</h1>

      <div className="grid lg:grid-cols-5 gap-8">
        {/* Form */}
        <form onSubmit={handlePlaceOrder} className="lg:col-span-3 space-y-6">
          <div className="card">
            <h2 className="text-lg font-bold text-slate-900 mb-5">Shipping Address</h2>
            <div className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-slate-700 mb-1.5">Full Name</label>
                <input required className="input" placeholder="John Doe" value={form.full_name} onChange={set('full_name')} />
              </div>
              <div>
                <label className="block text-sm font-medium text-slate-700 mb-1.5">Street Address</label>
                <input required className="input" placeholder="123 Main St" value={form.street} onChange={set('street')} />
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-slate-700 mb-1.5">City</label>
                  <input required className="input" placeholder="New York" value={form.city} onChange={set('city')} />
                </div>
                <div>
                  <label className="block text-sm font-medium text-slate-700 mb-1.5">State</label>
                  <input className="input" placeholder="NY" value={form.state} onChange={set('state')} />
                </div>
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-slate-700 mb-1.5">ZIP Code</label>
                  <input required className="input" placeholder="10001" value={form.postal_code} onChange={set('postal_code')} />
                </div>
                <div>
                  <label className="block text-sm font-medium text-slate-700 mb-1.5">Country</label>
                  <input required className="input" placeholder="US" value={form.country} onChange={set('country')} />
                </div>
              </div>
              <div>
                <label className="block text-sm font-medium text-slate-700 mb-1.5">Phone</label>
                <input className="input" placeholder="+1 555 000 0000" value={form.phone} onChange={set('phone')} />
              </div>
            </div>
          </div>

          <div className="card">
            <h2 className="text-lg font-bold text-slate-900 mb-5">Payment</h2>
            <div className="p-4 rounded-xl bg-slate-50 border border-slate-200 text-sm text-slate-500 text-center">
              Payment gateway integration coming soon. Orders will be placed immediately for demo.
            </div>
          </div>

          <button type="submit" disabled={loading} className="btn-primary w-full py-4 text-base">
            {loading ? (
              <LoadingSpinner size="sm" className="border-white border-t-white/30" />
            ) : (
              <><LockClosedIcon className="w-4 h-4" /> Place Order — ${grandTotal.toFixed(2)}</>
            )}
          </button>
        </form>

        {/* Summary */}
        <div className="lg:col-span-2">
          <div className="card sticky top-24">
            <h2 className="text-lg font-bold text-slate-900 mb-5">Order Summary</h2>
            <div className="space-y-3 mb-5">
              {items.map(({ product, quantity }) => (
                <div key={product.id} className="flex justify-between text-sm">
                  <span className="text-slate-600 line-clamp-1 flex-1 pr-2">{product.name} × {quantity}</span>
                  <span className="font-medium text-slate-900 flex-shrink-0">${(product.price * quantity).toFixed(2)}</span>
                </div>
              ))}
            </div>
            <div className="border-t border-slate-100 pt-4 space-y-2 text-sm">
              <div className="flex justify-between text-slate-600">
                <span>Subtotal</span><span>${total().toFixed(2)}</span>
              </div>
              <div className="flex justify-between text-slate-600">
                <span>Shipping</span>
                <span className={shipping === 0 ? 'text-emerald-600 font-medium' : ''}>{shipping === 0 ? 'Free' : `$${shipping.toFixed(2)}`}</span>
              </div>
              <div className="flex justify-between font-bold text-base text-slate-900 pt-2 border-t border-slate-100">
                <span>Total</span><span>${grandTotal.toFixed(2)}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
