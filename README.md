# Todo GraphQL API with Ent and MySQL

A GraphQL API built with Go, Echo, gqlgen, and Ent for managing todos with MySQL database.

## Features

- GraphQL API with Query and Mutation operations
- MySQL database integration with Ent ORM
- Clean Architecture with Repository and Usecase layers
- Structured logging with Zap
- Echo web framework
- GraphQL Playground for testing

## Prerequisites

- Go 1.21+
- MySQL 8.0+
- Docker (optional, for MySQL)

## Setup

### 1. Database Setup

Using Docker:
```bash
docker run --name mysql-todo -e MYSQL_ROOT_PASSWORD=password -e MYSQL_DATABASE=todo_db -p 3306:3306 -d mysql:8.0
```

Or install MySQL locally and create a database:
```sql
CREATE DATABASE todo_db;
```

### 2. Environment Variables

Create a `.env` file or set environment variables:
```bash
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=password
export DB_NAME=todo_db
export SERVER_PORT=:8080
export LOG_LEVEL=debug  # Optional: debug, info, warn, error
```

### 3. Install Dependencies

```bash
go mod tidy
```

### 4. Run Database Migrations

```bash
go run cmd/migrate/main.go
```

### 5. Start the Server

```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

- GraphQL API: `http://localhost:8080/graphql`
- GraphQL Playground: `http://localhost:8080/playground`
- Health Check: `http://localhost:8080/healthz`

## GraphQL Schema

### Queries

- `hello(name: String): String!` - Simple hello query
- `todos(limit: Int, offset: Int): [Todo!]!` - Get all todos with pagination
- `todo(id: ID!): Todo` - Get a specific todo by ID
- `completedTodos(limit: Int, offset: Int): [Todo!]!` - Get completed todos
- `pendingTodos(limit: Int, offset: Int): [Todo!]!` - Get pending todos
- `todoCount: Int!` - Get total number of todos

### Mutations

- `createTodo(title: String!, description: String): Todo!` - Create a new todo
- `updateTodo(id: ID!, title: String, description: String, completed: Boolean): Todo!` - Update a todo
- `deleteTodo(id: ID!): Boolean!` - Delete a todo

### Todo Type

```graphql
type Todo {
  id: ID!
  title: String!
  description: String
  completed: Boolean!
  createdAt: String!
  updatedAt: String!
}
```

## Example Queries

### Create a Todo
```graphql
mutation {
  createTodo(title: "Learn GraphQL", description: "Study GraphQL with Go") {
    id
    title
    description
    completed
    createdAt
  }
}
```

### Get All Todos
```graphql
query {
  todos(limit: 10, offset: 0) {
    id
    title
    description
    completed
    createdAt
    updatedAt
  }
}
```

### Update a Todo
```graphql
mutation {
  updateTodo(id: "1", completed: true) {
    id
    title
    completed
    updatedAt
  }
}
```

### Get Pending Todos
```graphql
query {
  pendingTodos {
    id
    title
    description
    createdAt
  }
}
```

## Project Structure

```
├── cmd/
│   └── migrate/          # Database migration command
├── config/               # Configuration management
├── ent/                  # Ent schema and generated code
├── graph/                # GraphQL schema and resolvers
├── internal/
│   ├── database/         # Database connection
│   ├── repository/       # Repository layer (data access)
│   └── usecase/          # Usecase layer (business logic)
├── main.go              # Application entry point
└── README.md
```

## Architecture

This project follows Clean Architecture principles with the following layers:

- **GraphQL Layer**: Handles HTTP requests and GraphQL operations
- **Usecase Layer**: Contains business logic and validation
- **Repository Layer**: Handles data access and database operations
- **Database Layer**: Manages database connections and migrations

## Development

### Regenerate GraphQL Code
```bash
go run github.com/99designs/gqlgen generate
```

### Regenerate Ent Code
```bash
go generate ./ent
```

### Run Tests
```bash
go test ./...
```
