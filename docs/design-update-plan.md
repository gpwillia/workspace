# Food Trailer Inspection System - Design Update Plan

## Current Issues to Fix

### 1. Trailer Number Format
- **Current**: Dropdown with names ("Taco Haven", "BBQ Express")  
- **Required**: Numeric input field (e.g., "27560")
- **Implementation**: Change from select dropdown to number input

### 2. Temperature Reading Section  
- **Current**: Single readings with wrong labels (Fridge/Freezer/Hot Holding)
- **Required**: Compartment-based with "Setpoint" and "Actual Reading" labels
- **Max Compartments**: 2 compartments maximum
- **Implementation**: Dynamic compartment sections

### 3. Violations Section → Gas Reading
- **Current**: "Violations Observed" checkbox list
- **Required**: "Gas Reading" with dropdown (Full, 3/4, 1/2, 1/4, Empty)  
- **Implementation**: Replace entire violations section

### 4. Photo System
- **Current**: Basic file upload
- **Required**: Camera integration with upload fallback
- **Implementation**: Camera API integration + file upload option

### 5. Trailer Input
- **Current**: "Food Trailer" dropdown selection
- **Required**: "Trailer" as direct numeric input field
- **Implementation**: Replace dropdown with input field

### 6. Location Capture
- **Current**: Manual text input "Current Location"
- **Required**: GPS coordinates capture with maps integration
- **Implementation**: Geolocation API + fallback to Area/Slot inputs

## Database Schema Updates Required

### Current Schema Issues:
- Inspection table focused on food trailer business instead of field inspection
- Missing gas level tracking  
- Missing compartment-based temperature readings
- Missing GPS coordinate fields

### Required Schema Changes:

```sql
-- Update trailers table structure
ALTER TABLE trailers 
ADD COLUMN area VARCHAR(50),
ADD COLUMN slot_number INT,
ADD COLUMN gas_level VARCHAR(20), -- 'Full', '3/4', '1/2', '1/4', 'Empty'
ADD COLUMN gps_latitude DECIMAL(10, 8),
ADD COLUMN gps_longitude DECIMAL(11, 8),
ADD COLUMN maps_link VARCHAR(500);

-- Update temperature_readings for compartments
ALTER TABLE temperature_readings
ADD COLUMN compartment_number INT NOT NULL DEFAULT 1, -- 1 or 2
ADD COLUMN setpoint_temp DECIMAL(5, 2),
ADD COLUMN actual_temp DECIMAL(5, 2);

-- Remove food-truck specific columns
ALTER TABLE trailers 
DROP COLUMN IF EXISTS name,
DROP COLUMN IF EXISTS cuisine,
DROP COLUMN IF EXISTS description;
```

## Frontend Component Updates

### 1. New Inspection Form Components

#### A. Trailer Number Input
```jsx
<div>
  <label>Trailer Number</label>
  <input 
    type="number" 
    placeholder="27560"
    className="text-lg font-mono"
  />
</div>
```

#### B. Location Capture Component  
```jsx
<div>
  <label>Current Location</label>
  <button onClick={captureGPS} className="btn-primary">
    📍 Capture GPS Location  
  </button>
  {/* Fallback fields */}
  <div className="grid grid-cols-2 gap-4">
    <input placeholder="Area (PAD, MP, etc.)" />
    <input type="number" placeholder="Slot Number" />
  </div>
</div>
```

#### C. Temperature Compartments
```jsx
<div>
  <h3>Temperature Readings</h3>
  {compartments.map((comp, index) => (
    <div key={index} className="border p-4 rounded">
      <h4>Compartment {index + 1}</h4>
      <div className="grid grid-cols-2 gap-4">
        <div>
          <label>Setpoint (°F)</label>
          <input type="number" step="0.1" />
        </div>
        <div>
          <label>Actual Reading (°F)</label>
          <input type="number" step="0.1" />
        </div>
      </div>
    </div>
  ))}
  
  {compartments.length < 2 && (
    <button onClick={addCompartment} className="btn-secondary">
      + Add Compartment
    </button>
  )}
</div>
```

#### D. Gas Reading Section
```jsx
<div>
  <label>Gas Reading</label>
  <select>
    <option value="Full">Full</option>
    <option value="3/4">3/4</option>
    <option value="1/2">1/2</option>
    <option value="1/4">1/4</option>
    <option value="Empty">Empty</option>
  </select>
</div>
```

#### E. Camera Integration
```jsx
<div>
  <label>Photo</label>
  <button onClick={openCamera} className="btn-primary">
    📷 Take Photo
  </button>
  <input type="file" accept="image/*" className="mt-2" />
</div>
```

### 2. Alert Generation Logic Updates

```jsx
// Update alert rules based on inspection system
const generateAlerts = (trailerData) => {
  const alerts = [];
  
  // Temperature variance alert (≥ 10 degrees difference)
  trailerData.compartments.forEach((comp, index) => {
    const variance = Math.abs(comp.setpoint - comp.actual);
    if (variance >= 10) {
      alerts.push({
        type: 'temperature_variance',
        severity: 'high',
        message: `Compartment ${index + 1}: ${variance}°F temperature variance`,
        compartment: index + 1
      });
    }
  });
  
  // Low gas alert
  if (trailerData.gasLevel === '1/4' || trailerData.gasLevel === 'Empty') {
    alerts.push({
      type: 'low_gas',
      severity: 'medium',
      message: `Gas level is ${trailerData.gasLevel}`
    });
  }
  
  return alerts;
};
```

## Implementation Order

### Phase 1: Core Form Updates (Priority 1)
1. ✅ Replace trailer dropdown with numeric input
2. ✅ Update temperature section with compartments  
3. ✅ Replace violations with gas reading
4. ✅ Add GPS location capture

### Phase 2: Enhanced Functionality (Priority 2)  
1. ✅ Camera integration for photos
2. ✅ Update alert generation logic
3. ✅ Update database schema
4. ✅ Test complete inspection workflow  

### Phase 3: Polish & Testing (Priority 3)
1. ✅ Mobile responsiveness testing
2. ✅ GPS fallback handling
3. ✅ Photo upload optimization
4. ✅ Complete integration testing

## Files to Update

### Frontend Files:
- `/src/pages/NewInspectionPage.tsx` - Complete redesign
- `/src/pages/InspectionDashboard.tsx` - Update stats/alerts
- `/src/pages/InspectionDetailPage.tsx` - Update display format
- `/src/services/api.ts` - Update API interfaces

### Backend Files:
- `/internal/models/models.go` - Update data structures
- `/internal/handlers/inspection_handler.go` - Update validation
- `/internal/services/alert_service.go` - Update alert logic
- `/setup_inspection_db.sql` - Database schema updates

## Testing Strategy

1. **Form Validation**: Test numeric trailer input, temperature ranges
2. **GPS Integration**: Test location capture with permission handling  
3. **Camera Integration**: Test photo capture on mobile devices
4. **Alert Generation**: Test temperature variance and gas level alerts
5. **Offline Capability**: Test draft saving when network unavailable

This plan ensures the inspection system matches the field inspection workflow described in the architecture documents.