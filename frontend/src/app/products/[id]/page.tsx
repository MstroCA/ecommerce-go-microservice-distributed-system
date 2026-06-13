'use client'
import { useState, useEffect } from 'react'
import { useParams } from 'next/navigation'
import Image from 'next/image'
import { ShoppingCartIcon, StarIcon as StarSolid } from '@heroicons/react/24/solid'
import { ArrowLeftIcon, CheckIcon } from '@heroicons/react/24/outline'
import Link from 'next/link'
import toast from 'react-hot-toast'
import { productsApi, type Product } from '@/lib/api'
import { useCartStore } from '@/store/cart'
import LoadingSpinner from '@/components/ui/LoadingSpinner'

export default function ProductDetailPage() {
  const { id } = useParams<{ id: string }>()
  const [product, setProduct] = useState<Product | null>(null)
  const [loading, setLoading] = useState(true)
  const [quantity, setQuantity] = useState(1)
  const [selectedImage, setSelectedImage] = useState(0)
  const [added, setAdded] = useState(false)
  const addItem = useCartStore((s) => s.addItem)

  useEffect(() => {
    productsApi.get(id).then((res) => {
      setProduct(res.data.data)
    }).catch(() => {}).finally(() => setLoading(false))
  }, [id])

  const handleAddToCart = () => {
    if (!product) return
    addItem(product, quantity)
    toast.success('Added to cart!')
    setAdded(true)
    setTimeout(() => setAdded(false), 2000)
  }

  if (loading) return (
    <div className="flex justify-center items-center min-h-[60vh]">
      <LoadingSpinner size="lg" />
    </div>
  )

  if (!product) return (
    <div className="text-center py-24">
      <p className="text-slate-500">Product not found.</p>
      <Link href="/products" className="text-brand-600 font-medium mt-4 inline-block hover:underline">Back to products</Link>
    </div>
  )

  const images = product.image_urls?.length
    ? product.image_urls
    : [`https://via.placeholder.com/600x500?text=${encodeURIComponent(product.name)}`]

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <Link href="/products" className="inline-flex items-center gap-2 text-sm text-slate-500 hover:text-slate-800 mb-8">
        <ArrowLeftIcon className="w-4 h-4" />
        Back to products
      </Link>

      <div className="grid md:grid-cols-2 gap-12">
        {/* Images */}
        <div>
          <div className="relative aspect-square rounded-2xl overflow-hidden bg-slate-50">
            <Image src={images[selectedImage]} alt={product.name} fill className="object-cover" unoptimized />
          </div>
          {images.length > 1 && (
            <div className="flex gap-3 mt-4">
              {images.map((img, i) => (
                <button key={i} onClick={() => setSelectedImage(i)}
                  className={`relative w-16 h-16 rounded-xl overflow-hidden border-2 transition-colors ${i === selectedImage ? 'border-brand-500' : 'border-slate-200'}`}
                >
                  <Image src={img} alt="" fill className="object-cover" unoptimized />
                </button>
              ))}
            </div>
          )}
        </div>

        {/* Details */}
        <div>
          <div className="flex items-center gap-2 mb-3">
            {product.tags?.map((tag) => (
              <span key={tag} className="px-2 py-0.5 rounded-full bg-brand-50 text-brand-600 text-xs font-medium">{tag}</span>
            ))}
          </div>
          <h1 className="text-3xl font-bold text-slate-900 mb-4">{product.name}</h1>

          <div className="flex items-center gap-3 mb-6">
            <div className="flex">
              {[1, 2, 3, 4, 5].map((s) => (
                <StarSolid key={s} className={`w-4 h-4 ${s <= 4 ? 'text-amber-400' : 'text-slate-200'}`} />
              ))}
            </div>
            <span className="text-sm text-slate-500">4.0 (128 reviews)</span>
          </div>

          <div className="text-4xl font-extrabold text-slate-900 mb-6">
            ${product.price.toFixed(2)}
          </div>

          <p className="text-slate-600 leading-relaxed mb-8">{product.description}</p>

          <div className="flex items-center gap-2 mb-4 text-sm">
            <span className={`inline-flex items-center gap-1 font-medium ${product.stock_quantity > 0 ? 'text-emerald-600' : 'text-red-500'}`}>
              {product.stock_quantity > 0 ? (
                <><CheckIcon className="w-4 h-4" /> In Stock ({product.stock_quantity} available)</>
              ) : 'Out of Stock'}
            </span>
          </div>

          {product.stock_quantity > 0 && (
            <div className="flex items-center gap-4 mb-6">
              <div className="flex items-center border border-slate-200 rounded-xl overflow-hidden">
                <button onClick={() => setQuantity((q) => Math.max(1, q - 1))} className="px-3 py-2 hover:bg-slate-50 transition-colors">−</button>
                <span className="px-4 py-2 font-medium text-sm">{quantity}</span>
                <button onClick={() => setQuantity((q) => Math.min(product.stock_quantity, q + 1))} className="px-3 py-2 hover:bg-slate-50 transition-colors">+</button>
              </div>
            </div>
          )}

          <div className="flex gap-4">
            <button
              onClick={handleAddToCart}
              disabled={product.stock_quantity === 0}
              className={`flex-1 btn-primary py-4 gap-2 ${added ? 'bg-emerald-600 hover:bg-emerald-600' : ''}`}
            >
              {added ? (
                <><CheckIcon className="w-5 h-5" /> Added to Cart</>
              ) : (
                <><ShoppingCartIcon className="w-5 h-5" /> Add to Cart</>
              )}
            </button>
            <Link href="/cart" className="btn-secondary py-4 px-6">Buy Now</Link>
          </div>
        </div>
      </div>
    </div>
  )
}
