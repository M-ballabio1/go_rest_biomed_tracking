# Go Animal Biomedical Sensing API

A REST API to collect biometric and behavioral data of animals.  
Built with **Go**, **Gin**, and **GORM**, using **SQLite** as local database.  

---

## 🚀 Features

- Manage animals (`/animals`)
- Track vital signs (`/vitals`)
- Track behavioral events (`/behavior`)
- Root endpoint `/` provides API info
- Aggregated payload `AnimalData` for combined submissions (optional)
- Local persistence with SQLite
- Ready for deployment on **Docker / Cloud Run**

---

## 📂 Project Structure

```

go\_rest\_biomed\_tracking/
├── cmd/
│   └── server/
│       └── main.go       # Server entrypoint
├── internal/
│   ├── api/
│   │   └── routes.go     # REST endpoints
│   ├── models/
│   │   └── animal\_sensing.go
│   └── storage/
│       └── sqlite.go     # GORM + SQLite DB handling
├── Dockerfile
├── go.mod
└── README.md

````

---

## ⚙️ Local Installation and Build

```bash
# Clone repository
git clone git@github.com:M-ballabio1/go_rest_biomed_tracking.git
cd go_rest_biomed_tracking

# Download dependencies
go mod download

# Run the server
go run ./cmd/server
````

Server listens on `http://localhost:8080/`.

---

## 🐳 Docker / Cloud Run

```bash
# Build Docker image
docker build -t go-rest-biomed .

# Test locally
docker run -p 8080:8080 go-rest-biomed

# Deploy to Google Cloud Run
gcloud run deploy go-rest-biomed \
  --image gcr.io/<YOUR_PROJECT_ID>/go-rest-biomed \
  --platform managed \
  --region <REGION> \
  --allow-unauthenticated
```

---

## 🔗 Main Endpoints

### Root

```
GET /
```

Returns API information and available endpoints.

### Animals

```
POST /animals
GET /animals/:id
```

### Vital Signs

```
POST /vitals
GET /vitals/:id/latest
```

### Behavioral Events

```
POST /behavior
GET /behavior/:id
```

### Aggregated Payload (optional)

```
POST /animaldata
```

Allows submitting animal, vital signs, and behavioral data in one request.

---

## 📄 Curl Examples

```bash
# API info
curl http://localhost:8080/

# Create a new animal
curl -X POST http://localhost:8080/animals \
-H "Content-Type: application/json" \
-d '{"id":"A001","species":"rat","birth_date":"2023-01-01"}'

# Submit vital signs
curl -X POST http://localhost:8080/vitals \
-H "Content-Type: application/json" \
-d '{"animal_id":"A001","heart_rate":72,"spo2":98,"temperature":36.5,"respiration":20}'

# Get latest vital signs
curl http://localhost:8080/vitals/A001/latest

# Submit a behavioral event
curl -X POST http://localhost:8080/behavior \
-H "Content-Type: application/json" \
-d '{"animal_id":"A001","state":"feeding","start_time":"2025-08-29T10:00:00Z"}'

# Get behavioral history
curl http://localhost:8080/behavior/A001
```

---

## 📝 Database

* **SQLite**: persistent in `biomed_animals.db`
* **ORM**: GORM for CRUD and automatic migrations

---

## 📚 Go Documentation

All models and functions are documented in Go style:

```go
// Animal represents a tracked animal
type Animal struct { ... }

// VitalSigns represents biometric parameters
type VitalSigns struct { ... }

// BehaviorEvent represents a behavioral event
type BehaviorEvent struct { ... }

// SaveAnimal saves an animal in the DB
func SaveAnimal(a *Animal) error { ... }
```

---

## ⚡ Notes

* Use `/animaldata` endpoint for sending complete packets from multi-sensor sources.
* Server is cloud-ready, but SQLite is local; for multi-instance deployment consider switching to PostgreSQL or MySQL.