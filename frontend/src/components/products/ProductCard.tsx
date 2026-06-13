'use client'
import Image from 'next/image'
import Link from 'next/link'
import { ShoppingCartIcon } from '@heroicons/react/24/outline'
import { StarIcon } from '@heroicons/react/24/solid'
import toast from 'react-hot-toast'
import { useCartStore } from '@/store/cart'
import type { Product } from '@/lib/api'
import clsx from 'clsx'

interface Props {
  product: Product
  className?: string
}

export default function ProductCard({ product, className }: Props) {
  const addItem = useCartStore((s) => s.addItem)

  const handleAddToCart = (e: React.MouseEvent) => {
    e.preventDefault()
    addItem(product)
    toast.success(`${product.name} added to cart`)
  }

  const imageUrl = product.image_urls?.[0] || `https://via.placeholder.com/400x300?text=${encodeURIComponent(product.name)}`

  return (
    <Link
      href={`/products/${product.id}`}
      className={clsx('group block bg-white rounded-2xl border border-slate-100 shadow-sm hover:shadow-md transition-all duration-200 overflow-hidden', className)}
    >
      <div className="relative aspect-[4/3] bg-slate-50 overflow-hidden">
        <Image
          src={imageUrl}
          alt={product.name}
          fill
          className="object-cover group-hover:scale-105 transition-transform duration-300"
          unoptimized
        />
        {product.stock_quantity === 0 && (
          <div className="absolute inset-0 bg-black/40 flex items-center justify-center">
            <span className="text-white font-semibold text-sm bg-black/50 px-3 py-1 rounded-full">Out of Stock</span>
          </div>
        )}
      </div>

      <div className="p-4">
        <p className="text-xs text-brand-600 font-medium uppercase tracking-wide mb-1">
          {product.tags?.[0] || 'General'}
        </p>
        <h3 className="font-semibold text-slate-900 text-sm line-clamp-2 group-hover:text-brand-600 transition-colors">
          {product.name}
        </h3>

        <div className="flex items-center gap-1 mt-2">
          {[1, 2, 3, 4, 5].map((s) => (
            <StarIcon key={s} className={clsx('w-3 h-3', s <= 4 ? 'text-amber-400' : 'text-slate-200')} />
          ))}
          <span className="text-xs text-slate-500 ml-1">(128)</span>
        </div>

        <div className="flex items-center justify-between mt-3">
          <span className="text-lg font-bold text-slate-900">${product.price.toFixed(2)}</span>
          <button
            onClick={handleAddToCart}
            disabled={product.stock_quantity === 0}
            className="p-2 rounded-xl bg-brand-50 text-brand-600 hover:bg-brand-600 hover:text-white transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
          >
            <ShoppingCartIcon className="w-4 h-4" />
          </button>
        </div>
      </div>
    </Link>
  )
}
