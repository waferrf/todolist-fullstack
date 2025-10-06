# TodoList App

Une application TodoList full-stack :
- **Frontend** : React (CRA) avec composants TodoList et AddTodo.
- **Backend** : Go avec Gin (API REST CRUD).
- **DB** : PostgreSQL via Docker Compose.

## Lancement Local
1. DB : `docker-compose up -d`
2. Backend : `cd backend && go run main.go`
3. Frontend : `cd frontend && npm start`

## Tech Stack
- React 18+
- Go 1.21 + Gin
- PostgreSQL 15
- Docker

## API Endpoints
- GET /api/todos
- POST /api/todos
- PUT /api/todos/:id
- DELETE /api/todos/:id

Déployez sur Vercel (frontend) + Heroku (backend/DB).