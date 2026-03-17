# Food Trailer Inspection System - Implementation Plan

## Application Overview
**Purpose**: Field inspection system for tracking food trailer temperatures, gas levels, and operational compliance
**Primary User**: Field inspectors conducting trailer inspections
**Core Flow**: Login → Start Inspection → Enter Trailer Data → Save Trailer → Review Alerts → Submit Inspection

## Current Architecture ✅
- **Frontend**: React 18 + TypeScript + Vite + Tailwind CSS (Mobile-First)
- **Backend**: Go + Fiber framework + PostgreSQL + Redis  
- **Infrastructure**: AWS (ECS, RDS, ElastiCache, S3, CloudFront)
- **Development**: Docker Compose (✅ Running)
- **Authentication**: JWT with test credentials (test/ShamrocK!)

## Phase 1: MVP - Operational Reliability (Week 1-2)

### Core Features - "Capture, Validate, Alert, and Persist"

#### 1.1 Authentication System ✅
- **Frontend Components**:
  - Login form with test/ShamrocK! credentials
  - Session management
  - Protected route wrapper
- **Status**: Basic implementation exists

#### 1.2 Inspection Management
- **Frontend Components**:
  - Start Inspection screen
  - Inspection session state management
  - Draft/Submitted status tracking
- **Backend Endpoints**:
  - `POST /api/v1/inspections` - Create inspection
  - `GET /api/v1/inspections/:id` - Get inspection details
  - `PUT /api/v1/inspections/:id/submit` - Submit inspection
- **Database Schema**:
  ```sql
  -- Inspections table
  CREATE TABLE inspections (
      id SERIAL PRIMARY KEY,
      title VARCHAR(255) NOT NULL,
      inspector_id INT REFERENCES users(id),
      status VARCHAR(20) DEFAULT 'draft', -- draft, submitted, reviewed
      created_at TIMESTAMP DEFAULT NOW(),
      submitted_at TIMESTAMP,
      updated_at TIMESTAMP DEFAULT NOW()
  );
  ```

#### 1.3 Main Inspection Workspace (Mobile-First)
- **Frontend Components**:
  - Trailer entry form (large touch targets, fast entry)
  - Alert cards display at top
  - Saved trailers list at bottom
  - Photo capture/upload component
  - GPS location capture
- **Form Fields**:
  - Trailer Number (text input)
  - Area (dropdown: PAD, MP, etc.)
  - Slot Number (number input)
  - Gas Level (dropdown: Full, 3/4, 1/2, 1/4, Empty)
  - Notes (textarea)
  - Photo (capture/upload to S3)
  - Compartment temperatures (setpoint/actual pairs)
  - GPS coordinates (auto-capture)

#### 1.4 Trailer Data Management
- **Backend Endpoints**:
  - `POST /api/v1/inspections/:id/trailers` - Save trailer data
  - `GET /api/v1/inspections/:id/trailers` - List saved trailers
  - `PUT /api/v1/trailers/:id` - Update trailer data
- **Database Schema**:
  ```sql
  -- Trailers table
  CREATE TABLE trailers (
      id SERIAL PRIMARY KEY,
      inspection_id INT REFERENCES inspections(id),
      trailer_number VARCHAR(50) NOT NULL,
      area VARCHAR(50),
      slot_number INT,
      gas_level VARCHAR(20),
      notes TEXT,
      photo_url VARCHAR(500),
      gps_latitude DECIMAL(10, 8),
      gps_longitude DECIMAL(11, 8),
      maps_link VARCHAR(500),
      created_at TIMESTAMP DEFAULT NOW(),
      updated_at TIMESTAMP DEFAULT NOW()
  );
  
  -- Temperature compartments
  CREATE TABLE temperature_readings (
      id SERIAL PRIMARY KEY,
      trailer_id INT REFERENCES trailers(id),
      compartment_number INT NOT NULL,
      setpoint_temp DECIMAL(5, 2),
      actual_temp DECIMAL(5, 2),
      created_at TIMESTAMP DEFAULT NOW()
  );
  ```

#### 1.5 Alert System
- **Alert Generation Rules**:
  - Temperature variance ≥ 10 degrees
  - Gas level ≤ 1/4 (1/4 or Empty)
- **Frontend Components**:
  - Alert cards with severity indicators
  - Navigate button (when GPS available)
  - Persistent display until resolved
- **Backend Logic**:
  - Real-time alert generation on trailer save
  - SMS integration to preset Rover phone
  - Alert status tracking
- **Database Schema**:
  ```sql
  -- Alerts table
  CREATE TABLE alerts (
      id SERIAL PRIMARY KEY,
      trailer_id INT REFERENCES trailers(id),
      alert_type VARCHAR(50) NOT NULL, -- 'high_temp', 'low_gas'
      severity VARCHAR(20) NOT NULL,   -- 'high', 'medium', 'low'
      message TEXT NOT NULL,
      is_resolved BOOLEAN DEFAULT FALSE,
      created_at TIMESTAMP DEFAULT NOW(),
      resolved_at TIMESTAMP
  );
  ```

### 1.6 Photo & GPS Integration
- **S3 Integration**: Photo uploads to AWS S3
- **GPS Capture**: Browser geolocation API
- **Google Maps**: Generate maps links for GPS coordinates
- **Fallback**: Area/Slot when GPS unavailable

### 1.7 Audit Trail
- **Database Schema**:
  ```sql
  -- Audit log
  CREATE TABLE audit_log (
      id SERIAL PRIMARY KEY,
      table_name VARCHAR(50),
      record_id INT,
      action VARCHAR(20), -- 'create', 'update', 'delete'
      old_values JSONB,
      new_values JSONB,
      user_id INT REFERENCES users(id),
      created_at TIMESTAMP DEFAULT NOW()
  );
  ```

## Phase 2: Efficiency & Intelligence (Week 3-4)

### 2.1 AI/OCR Features
- **Image Processing**: Extract temperature readings from photos
- **Confidence Scoring**: Rate OCR accuracy
- **Human Review**: Correction interface before final save
- **Comparison Analytics**: Track OCR vs manual entry accuracy

### 2.2 Enhanced Management
- **Dashboard**: Temperature exceptions, gas trends, submission metrics
- **Reporting**: Historical data analysis
- **Role Expansion**: Admin capabilities beyond single user
- **Search**: Trailer search in saved list

### 2.3 Analytics Integration
- **AWS QuickSight**: Historical reporting
- **Gas Forecasting**: Predict refill needs
- **Location Patterns**: Area/slot utilization analysis

## Phase 3: Predictive Intelligence (Future)

### 3.1 Advanced Features
- **Weather Integration**: Tomorrow.io WBGT data
- **Predictive Maintenance**: Equipment failure prediction
- **Advanced Notifications**: Multi-channel routing
- **Compliance Integration**: Regulatory reporting

### 3.2 Scale & Architecture
- **Multi-site Support**: Multiple inspection locations
- **Service Architecture**: Break monolith into microservices
- **Advanced Observability**: Detailed monitoring and alerting

## Technical Implementation Strategy

### Backend Development Priority
1. **Database Schema**: Create inspection, trailer, alert, audit tables
2. **Core APIs**: Inspection CRUD, trailer management, alert generation
3. **SMS Integration**: Twilio/AWS SNS for Rover alerts
4. **S3 Integration**: Photo upload handling
5. **GPS Processing**: Coordinate validation and maps link generation

### Frontend Development Priority (Mobile-First)
1. **Authentication Flow**: Login with test credentials
2. **Start Inspection**: Simple session creation
3. **Main Workspace**: Form-heavy, touch-friendly interface
4. **Alert Cards**: Real-time alert display
5. **Saved Trailers**: List management with edit capability
6. **Photo Capture**: Camera integration with fallback upload

### UI/UX Requirements
- **Mobile-First**: Optimized for field tablet/phone use
- **Large Touch Targets**: Easy field operation with gloves
- **Fast Form Entry**: Minimal taps, smart defaults
- **Clear Visual Feedback**: Success/error states
- **Offline Capability**: Save drafts locally (Phase 2)

## Immediate Next Steps (Today)

### 1. Start Backend API Development
```bash
cd backend
go run main.go  # Start with existing auth endpoint
```

### 2. Create Database Schema
- Set up PostgreSQL tables
- Add migration scripts
- Seed test data

### 3. Build Core Frontend Screens
- Start inspection screen
- Main trailer entry form
- Alert display components

### 4. Test Integration
- Verify test/ShamrocK! login
- Test trailer data flow
- Validate alert generation

## Success Metrics for Phase 1
- [ ] Inspector can log in with test credentials
- [ ] Inspector can start new inspection
- [ ] Inspector can enter trailer data quickly (< 2 minutes per trailer)
- [ ] System generates alerts for temperature/gas violations
- [ ] Photos upload successfully to S3
- [ ] GPS coordinates captured and maps links generated
- [ ] SMS alerts sent to Rover phone
- [ ] Inspection can be submitted and status tracked
- [ ] Audit trail captures all data changes

Would you like me to start implementing the database schema and core API endpoints now?