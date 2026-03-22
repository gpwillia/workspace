export function ProfilePage() {
  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-8">My Profile</h1>
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div className="lg:col-span-2">
          <div className="card mb-6">
            <div className="card-header">
              <h2 className="card-title">Personal Information</h2>
            </div>
            <div className="card-content">
              <form className="space-y-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium mb-1">First Name</label>
                    <input type="text" className="input" placeholder="John" />
                  </div>
                  <div>
                    <label className="block text-sm font-medium mb-1">Last Name</label>
                    <input type="text" className="input" placeholder="Doe" />
                  </div>
                </div>
                <div>
                  <label className="block text-sm font-medium mb-1">Email</label>
                  <input type="email" className="input" placeholder="john.doe@example.com" />
                </div>
                <div>
                  <label className="block text-sm font-medium mb-1">Phone</label>
                  <input type="tel" className="input" placeholder="(555) 123-4567" />
                  <p className="text-sm text-gray-600 mt-1">
                    Adding your phone number will enable SMS notifications if any of your inspection trailers have issues.
                  </p>
                </div>
                <button type="submit" className="btn-primary">
                  Save Changes
                </button>
              </form>
            </div>
          </div>
        </div>
        
        <div>
          <div className="card">
            <div className="card-header">
              <h3 className="card-title">Account Actions</h3>
            </div>
            <div className="card-content space-y-3">
              <button className="btn-secondary w-full">Notification Settings</button>
              <button className="btn-secondary w-full">Order History</button>
              <button className="btn bg-red-600 text-white hover:bg-red-700 w-full">
                Sign Out
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}