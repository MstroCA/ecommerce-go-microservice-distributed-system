import Link from 'next/link'
import { ArrowRightIcon, ShieldCheckIcon, TruckIcon, CurrencyDollarIcon } from '@heroicons/react/24/outline'

const categories = [
  { name: 'Electronics', icon: '💻', href: '/products?category=electronics' },
  { name: 'Clothing',    icon: '👕', href: '/products?category=clothing' },
  { name: 'Books',       icon: '📚', href: '/products?category=books' },
  { name: 'Home',        icon: '🏠', href: '/products?category=home' },
  { name: 'Sports',      icon: '⚽', href: '/products?category=sports' },
  { name: 'Beauty',      icon: '💄', href: '/products?category=beauty' },
  { name: 'Toys',        icon: '🧸', href: '/products?category=toys' },
  { name: 'Food',        icon: '🍎', href: '/products?category=food' },
]

const features = [
  {
    icon: TruckIcon,
    title: 'Free Shipping',
    description: 'On all orders over $50. Fast and reliable delivery.',
  },
  {
    icon: ShieldCheckIcon,
    title: 'Secure Payments',
    description: 'Your payment information is always protected.',
  },
  {
    icon: CurrencyDollarIcon,
    title: 'Money-Back Guarantee',
    description: '30-day returns, no questions asked.',
  },
]

export default function HomePage() {
  return (
    <div>
      {/* Hero */}
      <section className="relative bg-gradient-to-br from-slate-900 via-brand-900 to-slate-800 text-white overflow-hidden">
        <div className="absolute inset-0 opacity-20">
          <div className="absolute top-20 left-10 w-72 h-72 bg-brand-500 rounded-full blur-3xl" />
          <div className="absolute bottom-10 right-20 w-96 h-96 bg-purple-500 rounded-full blur-3xl" />
        </div>
        <div className="relative max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-24 md:py-32">
          <div className="max-w-2xl">
            <span className="inline-block px-3 py-1 rounded-full bg-brand-500/20 text-brand-300 text-sm font-medium border border-brand-500/30 mb-6">
              Powered by Go Microservices
            </span>
            <h1 className="text-4xl md:text-6xl font-extrabold leading-tight mb-6">
              Shop the Future,<br />
              <span className="text-brand-400">Today.</span>
            </h1>
            <p className="text-slate-300 text-lg mb-8 leading-relaxed">
              Discover thousands of products with lightning-fast delivery, secure payments, and exceptional customer service.
            </p>
            <div className="flex flex-col sm:flex-row gap-4">
              <Link href="/products" className="btn-primary py-4 px-8 text-base">
                Shop Now
                <ArrowRightIcon className="w-4 h-4 ml-2" />
              </Link>
              <Link href="/register" className="btn-secondary py-4 px-8 text-base bg-white/10 border-white/20 text-white hover:bg-white/20">
                Create Account
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* Categories */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
        <div className="flex items-center justify-between mb-8">
          <div>
            <h2 className="text-2xl font-bold text-slate-900">Shop by Category</h2>
            <p className="text-slate-500 text-sm mt-1">Find exactly what you&apos;re looking for</p>
          </div>
          <Link href="/products" className="text-sm font-medium text-brand-600 hover:text-brand-700 flex items-center gap-1">
            View all <ArrowRightIcon className="w-3 h-3" />
          </Link>
        </div>
        <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-4">
          {categories.map((cat) => (
            <Link
              key={cat.name}
              href={cat.href}
              className="flex flex-col items-center gap-2 p-4 rounded-2xl bg-white border border-slate-100 hover:border-brand-200 hover:shadow-md transition-all group"
            >
              <span className="text-3xl group-hover:scale-110 transition-transform">{cat.icon}</span>
              <span className="text-xs font-medium text-slate-600 group-hover:text-brand-600 transition-colors">{cat.name}</span>
            </Link>
          ))}
        </div>
      </section>

      {/* Featured Products Placeholder */}
      <section className="bg-slate-50 py-16">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between mb-8">
            <div>
              <h2 className="text-2xl font-bold text-slate-900">Featured Products</h2>
              <p className="text-slate-500 text-sm mt-1">Handpicked selections for you</p>
            </div>
            <Link href="/products" className="text-sm font-medium text-brand-600 hover:text-brand-700 flex items-center gap-1">
              View all <ArrowRightIcon className="w-3 h-3" />
            </Link>
          </div>
          <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-6">
            {[1, 2, 3, 4].map((i) => (
              <div key={i} className="bg-white rounded-2xl border border-slate-100 overflow-hidden animate-pulse">
                <div className="aspect-[4/3] bg-slate-100" />
                <div className="p-4 space-y-2">
                  <div className="h-3 bg-slate-100 rounded w-1/3" />
                  <div className="h-4 bg-slate-100 rounded w-3/4" />
                  <div className="h-4 bg-slate-100 rounded w-1/2" />
                  <div className="flex justify-between items-center pt-2">
                    <div className="h-5 bg-slate-100 rounded w-16" />
                    <div className="h-8 w-8 bg-slate-100 rounded-xl" />
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Features */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
        <div className="grid md:grid-cols-3 gap-8">
          {features.map((feature) => (
            <div key={feature.title} className="flex gap-4">
              <div className="flex-shrink-0 w-12 h-12 rounded-xl bg-brand-50 flex items-center justify-center">
                <feature.icon className="w-6 h-6 text-brand-600" />
              </div>
              <div>
                <h3 className="font-semibold text-slate-900 mb-1">{feature.title}</h3>
                <p className="text-sm text-slate-500">{feature.description}</p>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* CTA Banner */}
      <section className="bg-brand-600 py-12">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
          <h2 className="text-2xl md:text-3xl font-bold text-white mb-4">
            Ready to start shopping?
          </h2>
          <p className="text-brand-100 mb-8">Join thousands of happy customers and find your perfect product today.</p>
          <Link href="/register" className="inline-flex items-center gap-2 px-8 py-4 rounded-xl bg-white text-brand-700 font-bold text-sm hover:bg-brand-50 transition-colors">
            Get Started — It&apos;s Free
            <ArrowRightIcon className="w-4 h-4" />
          </Link>
        </div>
      </section>

      {/* Footer */}
      <footer className="bg-slate-900 text-slate-400 py-12">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex flex-col md:flex-row justify-between gap-8">
            <div>
              <div className="flex items-center gap-2 mb-4">
                <div className="w-6 h-6 rounded bg-brand-600 flex items-center justify-center">
                  <span className="text-white text-xs font-bold">S</span>
                </div>
                <span className="text-white font-bold">ShopGo</span>
              </div>
              <p className="text-sm max-w-xs">Modern e-commerce platform built with Go microservices, Kafka, and Next.js.</p>
            </div>
            <div className="grid grid-cols-2 md:grid-cols-3 gap-8 text-sm">
              <div>
                <h4 className="text-white font-semibold mb-3">Shop</h4>
                <ul className="space-y-2">
                  <li><Link href="/products" className="hover:text-white transition-colors">All Products</Link></li>
                  <li><Link href="/products?sale=true" className="hover:text-white transition-colors">Sale</Link></li>
                </ul>
              </div>
              <div>
                <h4 className="text-white font-semibold mb-3">Account</h4>
                <ul className="space-y-2">
                  <li><Link href="/login" className="hover:text-white transition-colors">Login</Link></li>
                  <li><Link href="/register" className="hover:text-white transition-colors">Register</Link></li>
                  <li><Link href="/dashboard" className="hover:text-white transition-colors">Dashboard</Link></li>
                </ul>
              </div>
              <div>
                <h4 className="text-white font-semibold mb-3">Support</h4>
                <ul className="space-y-2">
                  <li><span className="hover:text-white transition-colors cursor-pointer">Help Center</span></li>
                  <li><span className="hover:text-white transition-colors cursor-pointer">Contact Us</span></li>
                </ul>
              </div>
            </div>
          </div>
          <div className="border-t border-slate-800 mt-8 pt-8 text-center text-xs">
            <p>© 2024 ShopGo. Built with Go, Kafka, PostgreSQL, Redis & Next.js.</p>
          </div>
        </div>
      </footer>
    </div>
  )
}
