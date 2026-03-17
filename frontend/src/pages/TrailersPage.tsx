export function TrailersPage() {
  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-8">Food Trailers</h1>
      <div className="grid grid-cols-1 lg:grid-cols-4 gap-8">
        {/* Filters Sidebar */}
        <div className="lg:col-span-1">
          <div className="card">
            <div className="card-header">
              <h3 className="card-title text-lg">Filters</h3>
            </div>
            <div className="card-content">
              <div className="space-y-4">
                <div>
                  <label className="block text-sm font-medium mb-2">Cuisine Type</label>
                  <select className="input">
                    <option>All Cuisines</option>
                    <option>Mexican</option>
                    <option>Italian</option>
                    <option>American</option>
                    <option>Asian</option>
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium mb-2">Distance</label>
                  <select className="input">
                    <option>Within 5 miles</option>
                    <option>Within 10 miles</option>
                    <option>Within 25 miles</option>
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium mb-2">Price Range</label>
                  <select className="input">
                    <option>All Prices</option>
                    <option>$ - Budget</option>
                    <option>$$ - Moderate</option>
                    <option>$$$ - Expensive</option>
                  </select>
                </div>
              </div>
            </div>
          </div>
        </div>
        
        {/* Trailers Grid */}
        <div className="lg:col-span-3">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            {/* Sample trailer cards - in real app, this would be fetched from API */}
            {Array.from({ length: 6 }, (_, i) => (
              <div key={i} className="card hover:shadow-lg transition-shadow">
                <div className="h-48 bg-gray-200 rounded-t-lg"></div>
                <div className="card-content">
                  <h3 className="text-xl font-semibold mb-2">Sample Trailer {i + 1}</h3>
                  <p className="text-gray-600 mb-4">Delicious food description here</p>
                  <div className="flex items-center justify-between mb-4">
                    <div className="flex items-center space-x-1">
                      <span className="text-yellow-400">★★★★☆</span>
                      <span className="text-sm">(4.2)</span>
                    </div>
                    <span className="text-sm text-gray-500">0.{i + 1} miles</span>
                  </div>
                  <button className="btn-primary w-full">
                    View Menu
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}