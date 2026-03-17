export function OrderPage() {
  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-8">Checkout</h1>
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <div>
          <div className="card mb-6">
            <div className="card-header">
              <h2 className="card-title">Order Details</h2>
            </div>
            <div className="card-content">
              <p>Order details will be displayed here</p>
            </div>
          </div>
          
          <div className="card">
            <div className="card-header">
              <h2 className="card-title">Customer Information</h2>
            </div>
            <div className="card-content">
              <form className="space-y-4">
                <div>
                  <label className="block text-sm font-medium mb-1">Phone Number</label>
                  <input type="tel" className="input" placeholder="(555) 123-4567" />
                </div>
                <div>
                  <label className="block text-sm font-medium mb-1">Special Instructions</label>
                  <textarea className="input" rows={3} placeholder="Any special requests?"></textarea>
                </div>
              </form>
            </div>
          </div>
        </div>
        
        <div>
          <div className="card">
            <div className="card-header">
              <h2 className="card-title">Payment</h2>
            </div>
            <div className="card-content">
              <div className="space-y-4">
                <div>
                  <label className="block text-sm font-medium mb-1">Total</label>
                  <div className="text-2xl font-bold">$0.00</div>
                </div>
                <button className="btn-primary w-full">
                  Place Order
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}