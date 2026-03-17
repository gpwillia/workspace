export function TrailerDetailPage() {
  return (
    <div className="container mx-auto px-4 py-8">
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Trailer Info */}
        <div className="lg:col-span-2">
          <div className="h-64 bg-gray-200 rounded-lg mb-6"></div>
          <h1 className="text-3xl font-bold mb-4">Taco Paradise</h1>
          <p className="text-gray-600 mb-6">
            Authentic Mexican tacos made with fresh ingredients and traditional recipes.
            Family-owned and operated since 2018.
          </p>
          
          {/* Menu Section */}
          <div className="card">
            <div className="card-header">
              <h2 className="card-title">Menu</h2>
            </div>
            <div className="card-content">
              <div className="space-y-4">
                {[
                  { name: 'Beef Taco', price: 3.50, desc: 'Seasoned ground beef with lettuce, tomato, cheese' },
                  { name: 'Chicken Burrito', price: 8.99, desc: 'Grilled chicken, rice, beans, salsa, cheese' },
                  { name: 'Veggie Quesadilla', price: 6.50, desc: 'Bell peppers, onions, mushrooms, cheese' }
                ].map((item, i) => (
                  <div key={i} className="flex items-center justify-between border-b pb-4">
                    <div className="flex-1">
                      <h3 className="font-semibold">{item.name}</h3>
                      <p className="text-sm text-gray-600">{item.desc}</p>
                    </div>
                    <div className="text-right">
                      <span className="font-semibold">${item.price}</span>
                      <button className="ml-4 btn btn-sm bg-primary-600 text-white hover:bg-primary-700">
                        Add
                      </button>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
        
        {/* Order Summary Sidebar */}
        <div className="lg:col-span-1">
          <div className="card sticky top-8">
            <div className="card-header">
              <h3 className="card-title">Order Summary</h3>
            </div>
            <div className="card-content">
              <p className="text-gray-600 mb-4">Your cart is empty</p>
              <button className="btn-primary w-full" disabled>
                Place Order
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}