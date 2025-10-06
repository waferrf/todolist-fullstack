# 📋 TodoList Full-Stack

Une application de gestion de tâches moderne construite avec **React**, **Go**, et **PostgreSQL**.

## 🌟 Fonctionnalités

- ✅ Ajouter des tâches
- ✅ Marquer les tâches comme terminées
- ✅ Supprimer des tâches
- ✅ Interface utilisateur responsive
- ✅ API REST complète
- ✅ Persistance des données avec PostgreSQL

## 🏗️ Architecture

```
Frontend (React) ←→ Backend (Go API) ←→ Base de données (PostgreSQL)
   Port 3000           Port 8080            Port 5432
```

## 🛠️ Technologies Utilisées

### Frontend
- **React** - Framework JavaScript
- **CSS3** - Styles modernes
- **Fetch API** - Communication HTTP

### Backend
- **Go** - Langage de programmation
- **Gin** - Framework web
- **PostgreSQL Driver** - Base de données

### Base de données
- **PostgreSQL** - Base de données relationnelle

### DevOps
- **Docker & Docker Compose** - Conteneurisation
- **Git** - Contrôle de version

## 🚀 Installation et Lancement

### Prérequis
- Docker Desktop
- Go 1.21+
- Node.js 18+
- Git

### 1. Cloner le projet
```bash
git clone https://github.com/waferrf/todolist-fullstack.git
cd todolist-fullstack
```

### 2. Démarrer avec Docker (Recommandé)
```bash
# Démarrer tous les services
docker-compose up -d

# Ou seulement PostgreSQL
docker-compose up -d postgres
```

### 3. Démarrer le Backend
```bash
cd backend
go mod download
go run .
```

### 4. Démarrer le Frontend
```bash
cd frontend
npm install
npm start
```

### 5. Accéder à l'application
- **Interface web** : http://localhost:3000
- **API REST** : http://localhost:8080/api/todos
- **Base de données** : localhost:5432

## 📡 API Endpoints

| Méthode | Endpoint | Description |
|---------|----------|-------------|
| `GET` | `/api/todos` | Récupérer toutes les tâches |
| `POST` | `/api/todos` | Créer une nouvelle tâche |
| `PUT` | `/api/todos/:id` | Modifier une tâche |
| `DELETE` | `/api/todos/:id` | Supprimer une tâche |

### Exemple de requête
```bash
# Créer une nouvelle tâche
curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "Ma nouvelle tâche", "completed": false}'
```

## 📂 Structure du Projet

```
todolist-fullstack/
├── frontend/              # Application React
│   ├── src/
│   │   ├── components/    # Composants React
│   │   ├── App.js         # Composant principal
│   │   └── index.js       # Point d'entrée
│   └── package.json
├── backend/               # API Go
│   ├── handlers/          # Gestionnaires HTTP
│   ├── models/            # Structures de données
│   ├── database/          # Configuration DB
│   └── main.go            # Point d'entrée
├── docker-compose.yml     # Configuration Docker
└── README.md
```

## 🐳 Docker

Le projet inclut une configuration Docker complète :

```yaml
# Démarrer tous les services
docker-compose up -d

# Voir les logs
docker-compose logs -f

# Arrêter les services
docker-compose down
```

## 🔧 Configuration

### Variables d'environnement
Créez un fichier `.env` dans le dossier `backend/` :

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=todouser
DB_PASSWORD=todopassword
DB_NAME=tododb
PORT=8080
```

## 🧪 Tests

```bash
# Tests Go
cd backend
go test ./...

# Tests React
cd frontend
npm test
```

## 📊 Capture d'écran

![TodoList Interface](https://via.placeholder.com/600x400?text=TodoList+Interface)

## 🤝 Contribution

1. Forkez le projet
2. Créez une branche (`git checkout -b feature/nouvelle-fonctionnalite`)
3. Committez vos changements (`git commit -m 'Ajouter nouvelle fonctionnalité'`)
4. Poussez vers la branche (`git push origin feature/nouvelle-fonctionnalite`)
5. Ouvrez une Pull Request

## 📝 Licence

Ce projet est sous licence MIT. Voir le fichier [LICENSE](LICENSE) pour plus de détails.

## 👨‍💻 Auteur

**Wafae** - [waferrf](https://github.com/waferrf)

---

⭐ N'hésitez pas à donner une étoile si ce projet vous a aidé !