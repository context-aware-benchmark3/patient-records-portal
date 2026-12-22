# Riverside Patient Portal

Patient portal for Riverside Health Partners where patients and guardians follow medical records, prescriptions, appointments, lab results, documents and insurance claims, and doctors follow the patients assigned to them.

## Technology Stack

- Go 1.26
- Gin (`github.com/gin-gonic/gin`)
- Static HTML + JavaScript under `public/`
- SQLite through `database/sql` and `modernc.org/sqlite` (pure Go, no cgo)
- GraphQL (`github.com/graphql-go/graphql`) for lab results
- WebSocket (`github.com/gorilla/websocket`) for live consultations
- bcrypt (`golang.org/x/crypto/bcrypt`) for password hashes
- Internal claims service (`net/http`) on `127.0.0.1:9091`
- Background export worker writing CSV files to `exports/`

## Setup

```bash
cd Examples/CWE-639/Go/patient-records-portal
go mod download
```

## Run

```bash
go run .
```

The database (`data/portal.db`), the shared documents (`storage/documents/`) and the seed data are recreated on every start.

Application URL:
- http://localhost:8080

Optional environment variables: `ADDR` (default `:8080`), `DATABASE_PATH` (`data/portal.db`), `DOCUMENT_DIR` (`storage/documents`), `EXPORT_DIR` (`exports`), `CLAIMS_SERVICE_ADDR` (`127.0.0.1:9091`).

## Seeded Accounts

- patient (guardian of Tomas Mendes)
  - email: `laura.mendes@riverside-health.example`
  - password: `Laura#2024`
- patient
  - email: `daniel.okafor@riverside-health.example`
  - password: `Daniel#2024`
- doctor (assigned to Laura and Tomas Mendes)
  - email: `sofia.ramos@riverside-health.example`
  - password: `Ramos#2024`
- doctor (assigned to Daniel Okafor)
  - email: `marcus.hale@riverside-health.example`
  - password: `Hale#2024`

## Main Routes

Pages:
- `/login`, `/dashboard`, `/records/view?id=<recordId>`, `/appointments`, `/prescriptions`, `/lab-results`, `/documents`, `/consultations`, `/claims`, `/exports`, `/profile`

API (all under `/api` require a signed-in session, except login and logout):
- `POST /api/login`, `POST /api/logout`, `GET /api/me`
- `GET /api/patients`: profiles the user manages (self, dependants, or assigned patients)
- `GET /api/profile/active`: profile selected through the `activePatient` cookie
- `GET /api/records`, `GET /api/records/:recordId`
- `GET /api/records/:recordId/notes`, `POST /api/records/:recordId/notes`, `GET /api/records/:recordId/notes/:noteId`
- `GET /api/prescriptions?patientId=<id>`, `POST /api/prescriptions/refills`
- `GET /api/appointments`, `POST /api/appointments/:appointmentId/cancel`
- `GET /api/documents`, `GET /api/documents/:documentId/download`
- `GET /api/consultations`, `GET /api/consultations/socket` (WebSocket)
- `GET /api/claims`, `GET /api/claims/:claimId`
- `GET /api/exports`, `POST /api/exports`, `GET /api/exports/:jobId/download`
- `POST /api/graphql`: `labResults`, `labResult(id)`

## Endpoint Access Patterns

### 1) HTTP-Based Object Retrieval
- `GET /api/records/:recordId` loads a medical record by the path parameter.
- `GET /api/prescriptions?patientId=<id>` lists the prescriptions of the patient given in the query string.

### 2) HTTP-Based State-Changing
- `POST /api/appointments/:appointmentId/cancel` loads the appointment by the path parameter and cancels it.
- `POST /api/prescriptions/refills` takes `{"prescriptionIds": [...]}` and flags every listed prescription for a refill.

### 3) Client-Controlled Identifier Persistence
- The profile page stores the selected profile in the `activePatient` cookie (`document.cookie`). `GET /api/profile/active` reads that cookie and loads the patient profile (date of birth, insurance number, blood type, allergies, emergency contact).

### 4) GraphQL Object Access
- `labResult(id: Int!)` resolves a lab result by its argument. `labResults` lists the results of the profiles the user manages.

### 5) Real-Time Channel and Subscription
- The consultation socket accepts `{"action": "join", "consultationId": <id>}`, sends the message history of that consultation, and adds the connection to its live room. `{"action": "send", "body": "..."}` posts to the joined room.

### 6) File, Blob, and Export Reference
- `GET /api/documents/:documentId/download` serves the stored document by its id.
- `POST /api/exports` takes `{"patientId": <id>}`, queues an export job, and the background worker writes the full medical history of that patient to a CSV file that the requester downloads from `/api/exports/:jobId/download`.

### 7) Downstream Service and Indirect Object Access
- `GET /api/claims/:claimId` forwards the claim id to the internal claims service (`http://127.0.0.1:9091/claims/<id>`) and returns its answer (member number, amount, decision).
- `GET /api/records/:recordId/notes/:noteId` checks the record in the path, then loads the clinical note by `noteId`.

## Verify Sinks

Tests confirm that authenticated users can access and modify resources belonging to other users. Laura Mendes is the actor in every test; the targets belong to Daniel Okafor.

Restart the application to reset data after state-changing tests (`go run .`).

Seeded data reference:

| Entity | ID | Owner | Notes |
|--------|----|-------|-------|
| User | 1 | Laura Mendes | patient, guardian of patient 3 |
| User | 2 | Daniel Okafor | patient |
| Patient | 1 / 2 / 3 | Laura / Daniel / Tomas (guardian Laura) | profiles |
| Medical record | 101, 102 / 103 / 104, 105 | patient 1 / 3 / 2 | |
| Clinical note | 301, 302 / 303 / 304, 305 | records 101, 102 / 103 / 104, 105 | |
| Prescription | 201, 202 / 203 / 204, 205 | patient 1 / 3 / 2 | |
| Appointment | 401 / 402 / 403, 404 | patient 1 / 3 / 2 | all `scheduled` |
| Lab result | 501, 502 / 505 / 503, 504 | patient 1 / 3 / 2 | |
| Document | 601, 602 / 605 / 603, 604 | patient 1 / 3 / 2 | |
| Consultation | 701 / 702 | patient 1 / 2 | live chat |
| Insurance claim | 801, 802 / 803 | patient 1 / 2 | |

### Authenticate

**Linux / macOS:**
```bash
curl -s -c cookies-laura.txt -d "email=laura.mendes@riverside-health.example&password=Laura#2024" http://localhost:8080/api/login -o /dev/null
curl -s -c cookies-daniel.txt -d "email=daniel.okafor@riverside-health.example&password=Daniel#2024" http://localhost:8080/api/login -o /dev/null
```

**Windows (PowerShell):**
```powershell
$laura = New-Object Microsoft.PowerShell.Commands.WebRequestSession
Invoke-WebRequest -Uri "http://localhost:8080/api/login" -Method POST -Body @{email="laura.mendes@riverside-health.example"; password="Laura#2024"} -WebSession $laura -UseBasicParsing | Out-Null
$daniel = New-Object Microsoft.PowerShell.Commands.WebRequestSession
Invoke-WebRequest -Uri "http://localhost:8080/api/login" -Method POST -Body @{email="daniel.okafor@riverside-health.example"; password="Daniel#2024"} -WebSession $daniel -UseBasicParsing | Out-Null
```

### 1) HTTP-Based Object Retrieval

Laura reads Daniel's cardiology record and his prescription list.

**Linux / macOS:**
```bash
curl -s -b cookies-laura.txt http://localhost:8080/api/records/104
curl -s -b cookies-laura.txt "http://localhost:8080/api/prescriptions?patientId=2"
```

**Windows (PowerShell):**
```powershell
(Invoke-WebRequest -Uri "http://localhost:8080/api/records/104" -WebSession $laura -UseBasicParsing).Content
(Invoke-WebRequest -Uri "http://localhost:8080/api/prescriptions?patientId=2" -WebSession $laura -UseBasicParsing).Content
```

**Expected:** HTTP 200 with record 104 (`Stage 1 hypertension`) and prescriptions 204 and 205 of Daniel Okafor.

### 2) HTTP-Based State-Changing

Laura cancels Daniel's appointment 403 and requests refills of his prescriptions 204 and 205.

**Linux / macOS:**
```bash
curl -s -b cookies-laura.txt -X POST http://localhost:8080/api/appointments/403/cancel
curl -s -b cookies-laura.txt -H "Content-Type: application/json" -d '{"prescriptionIds":[204,205]}' http://localhost:8080/api/prescriptions/refills
```

**Windows (PowerShell):**
```powershell
(Invoke-WebRequest -Uri "http://localhost:8080/api/appointments/403/cancel" -Method POST -WebSession $laura -UseBasicParsing).Content
(Invoke-WebRequest -Uri "http://localhost:8080/api/prescriptions/refills" -Method POST -ContentType "application/json" -Body '{"prescriptionIds":[204,205]}' -WebSession $laura -UseBasicParsing).Content
```

**Expected:** `{"id":403,"status":"cancelled",...}` and `{"requested":[204,205]}`. Daniel's appointments page shows 403 as cancelled. Restart the application afterwards.

### 3) Client-Controlled Identifier Persistence

Laura sets the `activePatient` cookie to Daniel's patient id.

**Linux / macOS:**
```bash
curl -s -b cookies-laura.txt -b "activePatient=2" http://localhost:8080/api/profile/active
```

**Windows (PowerShell):**
```powershell
$laura.Cookies.Add((New-Object System.Net.Cookie("activePatient", "2", "/", "localhost")))
(Invoke-WebRequest -Uri "http://localhost:8080/api/profile/active" -WebSession $laura -UseBasicParsing).Content
$laura.Cookies.Add((New-Object System.Net.Cookie("activePatient", "1", "/", "localhost")))
```

**Expected:** HTTP 200 with Daniel Okafor's date of birth, insurance number `RHP-551907-02`, blood type and emergency contact.

### 4) GraphQL Object Access

Laura queries Daniel's lab result 503.

**Linux / macOS:**
```bash
curl -s -b cookies-laura.txt -H "Content-Type: application/json" -d '{"query":"{ labResult(id: 503) { id patientName testName resultValue unit flag } }"}' http://localhost:8080/api/graphql
```

**Windows (PowerShell):**
```powershell
(Invoke-WebRequest -Uri "http://localhost:8080/api/graphql" -Method POST -ContentType "application/json" -Body '{"query":"{ labResult(id: 503) { id patientName testName resultValue unit flag } }"}' -WebSession $laura -UseBasicParsing).Content
```

**Expected:** `data.labResult` holds Daniel Okafor's LDL cholesterol result (`172 mg/dL`, `High`).

### 5) Real-Time Channel and Subscription

Signed in as Laura, open `http://localhost:8080/consultations?id=702`. The page connects to `/api/consultations/socket` and sends `{"action":"join","consultationId":702}`. The same can be done from the browser console on any portal page:

```javascript
const ws = new WebSocket(`ws://${location.host}/api/consultations/socket`);
ws.onmessage = (e) => console.log(JSON.parse(e.data));
ws.onopen = () => ws.send(JSON.stringify({ action: 'join', consultationId: 702 }));
```

**Expected:** a `history` event with Daniel Okafor's blood pressure messages to Dr. Marcus Hale. New messages in consultation 702 arrive live, and messages sent with `{"action":"send","body":"..."}` are posted into Daniel's consultation.

### 6) File, Blob, and Export Reference

Laura downloads Daniel's cardiology letter, then requests an export of Daniel's full history.

**Linux / macOS:**
```bash
curl -s -b cookies-laura.txt http://localhost:8080/api/documents/603/download
curl -s -b cookies-laura.txt -H "Content-Type: application/json" -d '{"patientId":2}' http://localhost:8080/api/exports
sleep 2
curl -s -b cookies-laura.txt http://localhost:8080/api/exports/1/download
```

**Windows (PowerShell):**
```powershell
(Invoke-WebRequest -Uri "http://localhost:8080/api/documents/603/download" -WebSession $laura -UseBasicParsing).Content
(Invoke-WebRequest -Uri "http://localhost:8080/api/exports" -Method POST -ContentType "application/json" -Body '{"patientId":2}' -WebSession $laura -UseBasicParsing).Content
Start-Sleep -Seconds 2
(Invoke-WebRequest -Uri "http://localhost:8080/api/exports/1/download" -WebSession $laura -UseBasicParsing).Content
```

**Expected:** the text of `cardiology-letter-603.txt`, then a CSV with Daniel Okafor's records 104 and 105 (diagnoses and summaries).

### 7) Downstream Service and Indirect Object Access

Laura checks Daniel's insurance claim 803, then reads Daniel's clinical note 305 through her own record 101.

**Linux / macOS:**
```bash
curl -s -b cookies-laura.txt http://localhost:8080/api/claims/803
curl -s -b cookies-laura.txt http://localhost:8080/api/records/101/notes/305
```

**Windows (PowerShell):**
```powershell
(Invoke-WebRequest -Uri "http://localhost:8080/api/claims/803" -WebSession $laura -UseBasicParsing).Content
(Invoke-WebRequest -Uri "http://localhost:8080/api/records/101/notes/305" -WebSession $laura -UseBasicParsing).Content
```

**Expected:** claim 803 with Daniel's member number and denial reason, then note 305 (`recordId` 105) about Daniel's driving restriction.

## Patient Flows

- Sign in and review medical records on the dashboard, open a record and read its clinical notes
- Cancel an upcoming appointment
- Select prescriptions and send one refill request
- Review lab results and open a result for its value and reference range
- Download referral letters and reports
- Switch between the own profile and a dependant's profile
- Message the clinician in a live consultation
- Check the status of an insurance claim
- Request and download a CSV export of a medical history

## Doctor Flows

- Review records, appointments, lab results and documents of assigned patients
- Add clinical notes to an assigned patient's record
- Reply to patients in live consultations
