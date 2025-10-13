# Local dev URLs
- Frontend: http://localhost:3000 (Network URL will show; use your LAN IP)
- Backend:  http://localhost:8081 (reachable via http://<LAN_IP>:8081)

# Terminal 1: Start Google Cloud Emulators
docker-compose -f docker-compose.local.yml up firestore-emulator storage-emulator

# Terminal 2: Start Backend
cd backend
go run main.go

# Terminal 3: Start Frontend  
cd frontend
npm install
npm run dev


#generate barcode
curl -X POST 'http://localhost:8081/api/barcode/generate-with-qr' -H 'Content-Type: application/json' --data '{}'


## Recommended Dev Setup (LAN + Mobile)

1) Find your LAN IP (macOS):

   ipconfig getifaddr en0  # or en1/wifi

2) Ensure backend QR and images point to your LAN:

- Edit env.local (root) and set:
  - FRONTEND_BASE_URL=http://<LAN_IP>:3000  # QR opens your LAN URL
  - PORT=8081
  - STORAGE_EMULATOR_PUBLIC_HOST=http://<LAN_IP>:4443  # Preview/download images load on phone
- Restart the backend after changes (`go run main.go`).

3) Frontend API calls in dev use Vite proxy automatically:

- No IP needed. We proxy `/api` ➜ `http://localhost:8081` in vite.config.js.
- Start frontend with `npm run dev` and open the Network URL (e.g. http://<LAN_IP>:3000) on your phone.

4) Verify connectivity from your phone:

- Backend health: http://<LAN_IP>:8081/health should return JSON.
- Frontend: http://<LAN_IP>:3000 should load the app.

5) Generate a QR and open Designer on phone:

- Create a code: `curl -s -X POST http://localhost:8081/api/barcode/generate-with-qr -H 'Content-Type: application/json' --data '{}'`
- Show QR page in browser: `http://localhost:8081/api/barcode/display/<CODE>`
- Scan with your phone; it should open `http://<LAN_IP>:3000/design/<CODE>`.

Notes:
- If the QR opens `localhost`, update FRONTEND_BASE_URL in env.local to your LAN IP and restart backend.
- The frontend now uses the Vite proxy in dev, so calls from your phone to `/api` route through the dev server to the backend on 8081.
