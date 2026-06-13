'use client'
import Image from 'next/image'
import Link from 'next/link'
import { TrashIcon, ShoppingBagIcon } from '@heroicons/react/24/outline'
import { useCartStore } from '@/store/cart'

export default function CartPage() {
  const { items, removeItem, updateQuantity, total, count } = useCartStore()

  if (items.length === 0) {
    return (
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-24 text-center">
        <ShoppingBagIcon className="w-16 h-16 text-slate-300 mx-auto mb-6" />
        <h2 className="text-2xl font-bold text-slate-900 mb-2">Your cart is empty</h2>
        <p className="text-slate-500 mb-8">Add some products to get started.</p>
        <Link href="/products" className="btn-primary">Browse Products</Link>
      </div>
    )
  }

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-slate-900 mb-8">Shopping Cart ({count()} items)</h1>

      <div className="grid lg:grid-cols-3 gap-8">
        {/* Items */}
        <div className="lg:col-span-2 space-y-4">
          {items.map(({ product, quantity }) => {
            const image = product.image_urls?.[0] || `https://via.placeholder.com/80x80?text=${encodeURIComponent(product.name)}`
            return (
              <div key={product.id} className="card flex gap-4">
                <div className="relative w-20 h-20 rounded-xl overflow-hidden bg-slate-50 flex-shrink-0">
                  <Image src={image} alt={product.name} fill className="object-cover" unoptimized />
                </div>
                <div className="flex-1 min-w-0">
                  <Link href={`/products/${product.id}`} className="font-semibold text-slate-900 hover:text-brand-600 transition-colors line-clamp-1">
                    {product.name}
                  </Link>
                  <p className="text-sm text-slate-500 mt-0.5">${product.price.toFixed(2)} each</p>
                  <div className="flex items-center gap-3 mt-3">
                    <div className="flex items-center border border-slate-200 rounded-lg overflow-hidden text-sm">
                      <button onClick={() => updateQuantity(product.id, quantity - 1)} className="px-2 py-1 hover:bg-slate-50">−</button>
                      <span className="px-3 py-1 font-medium">{quantity}</span>
                      <button onClick={() => updateQuantity(product.id, quantity + 1)} className="px-2 py-1 hover:bg-slate-50">+</button>
                    </div>
                    <button onClick={() => removeItem(product.id)} className="p-1.5 rounded-lg text-red-400 hover:text-red-600 hover:bg-red-50 transition-colors">
                      <TrashIcon className="w-4 h-4" />
                    </button>
                  </div>
                </div>
                <div className="text-right font-bold text-slate-900 flex-shrink-0">
                  ${(product.price * quantity).toFixed(2)}
                </div>
              </div>
            )
          })}
        </div>

        {/* Summary */}
        <div>
          <div className="card sticky top-24">
            <h2 className="text-lg font-bold text-slate-900 mb-6">Order Summary</h2>
            <div className="space-y-3 text-sm">
              <div className="flex justify-between text-slate-600">
                <span>Subtotal ({count()} items)</span>
                <span>${total().toFixed(2)}</span>
              </div>
              <div className="flex justify-between text-slate-600">
                <span>Shipping</span>
                <span className={total() >= 50 ? 'text-emerald-600 font-medium' : ''}>{total() >= 50 ? 'Free' : '$5.99'}</span>
              </div>
              {total() < 50 && (
                <p className="text-xs text-slate-400">Add ${(50 - total()).toFixed(2)} more for free shipping</p>
              )}
              <div className="border-t border-slate-100 pt-3 flex justify-between font-bold text-base text-slate-900">
                <span>Total</span>
                <span>${(total() + (total() >= 50 ? 0 : 5.99)).toFixed(2)}</span>
              </div>
            </div>
            <Link href="/checkout" className="btn-primary w-full mt-6 py-4">
              Proceed to Checkout
            </Link>
            <Link href="/products" className="btn-secondary w-full mt-3 py-3 text-sm">
              Continue Shopping
            </Link>
          </div>
        </div>
      </div>
    </div>
  )
}
