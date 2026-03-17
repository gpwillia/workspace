import { Link } from 'react-router-dom'
import { MapPin, Clock, Star } from 'lucide-react'

export function HomePage() {
  return (
    <div>
      {/* Hero Section */}
      <section className="bg-gradient-to-r from-primary-600 to-primary-800 text-white py-20">
        <div className="container mx-auto px-4 text-center">
          <h1 className="text-4xl md:text-6xl font-bold mb-6">
            Find Amazing Food Trailers
          </h1>
          <p className="text-xl md:text-2xl mb-8 text-primary-100">
            Discover local food trailers, explore menus, and order your favorites
          </p>
          <div className="flex flex-col sm:flex-row gap-4 justify-center">
            <Link to="/trailers" className="btn-primary text-lg px-8 py-3 h-auto">
              Find Trailers Near You
            </Link>
            <Link to="/register" className="btn bg-white text-primary-600 hover:bg-gray-100 text-lg px-8 py-3 h-auto">
              Join as Trailer Owner
            </Link>
          </div>
        </div>
      </section>

      {/* Features Section */}
      <section className="py-20">
        <div className="container mx-auto px-4">
          <h2 className="text-3xl md:text-4xl font-bold text-center mb-12">
            Why Choose FoodTrailer?
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
            <div className="text-center">
              <div className="w-16 h-16 bg-primary-100 rounded-full flex items-center justify-center mx-auto mb-6">
                <MapPin className="w-8 h-8 text-primary-600" />
              </div>
              <h3 className="text-xl font-semibold mb-4">Real-Time Locations</h3>
              <p className="text-gray-600">
                Find food trailers near you with live location tracking and updates.
              </p>
            </div>
            
            <div className="text-center">
              <div className="w-16 h-16 bg-primary-100 rounded-full flex items-center justify-center mx-auto mb-6">
                <Clock className="w-8 h-8 text-primary-600" />
              </div>
              <h3 className="text-xl font-semibold mb-4">Quick Ordering</h3>
              <p className="text-gray-600">
                Order ahead and skip the line. Get notified when your food is ready.
              </p>
            </div>
            
            <div className="text-center">
              <div className="w-16 h-16 bg-primary-100 rounded-full flex items-center justify-center mx-auto mb-6">
                <Star className="w-8 h-8 text-primary-600" />
              </div>
              <h3 className="text-xl font-semibold mb-4">Quality Reviews</h3>
              <p className="text-gray-600">
                Read honest reviews from real customers to find the best food.
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Popular Trailers Section */}
      <section className="py-20 bg-gray-50">
        <div className="container mx-auto px-4">
          <h2 className="text-3xl md:text-4xl font-bold text-center mb-12">
            Popular Food Trailers
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
            {/* Sample Trailer Cards */}
            {[1, 2, 3].map((i) => (
              <div key={i} className="card hover:shadow-lg transition-shadow">
                <div className="h-48 bg-gray-200 rounded-t-lg"></div>
                <div className="card-content">
                  <h3 className="text-xl font-semibold mb-2">Taco Paradise</h3>
                  <p className="text-gray-600 mb-4">Authentic Mexican tacos and burritos</p>
                  <div className="flex items-center justify-between">
                    <div className="flex items-center space-x-1">
                      <Star className="w-4 h-4 text-yellow-400 fill-current" />
                      <span className="text-sm font-medium">4.8</span>
                      <span className="text-sm text-gray-500">(124 reviews)</span>
                    </div>
                    <span className="text-sm text-gray-500">0.3 miles</span>
                  </div>
                </div>
              </div>
            ))}
          </div>
          <div className="text-center mt-12">
            <Link to="/trailers" className="btn-primary">
              View All Trailers
            </Link>
          </div>
        </div>
      </section>

      {/* CTA Section */}
      <section className="py-20 bg-primary-600 text-white">
        <div className="container mx-auto px-4 text-center">
          <h2 className="text-3xl md:text-4xl font-bold mb-6">
            Ready to Discover Great Food?
          </h2>
          <p className="text-xl mb-8 text-primary-100">
            Join thousands of food lovers already using FoodTrailer
          </p>
          <Link to="/trailers" className="btn bg-white text-primary-600 hover:bg-gray-100 text-lg px-8 py-3 h-auto">
            Get Started Now
          </Link>
        </div>
      </section>
    </div>
  )
}