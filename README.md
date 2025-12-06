# Quick Start

## 1. Initialize Go Module

Create a new Go module for your project:

```
go mod init gorm-demo
```

## 2. Install Dependencies

### GORM + PostgreSQL Driver

Core ORM + database driver:

```
go get gorm.io/gorm
go get gorm.io/driver/postgres
```

### Atlas GORM Provider

Required when using Atlas with GORM models:

```
go get -u ariga.io/atlas-provider-gorm
```

### GORM Gen (query builder)

Library for generating type‑safe queries:

```
go get gorm.io/gen@latest
```

### GORM CLI for Atlas Schema Generation

This is **not GORM Gen** — it only generates the schema for Atlas:

```
go install gorm.io/cli/gorm@latest
```

---

## 3. Generate GORM Gen Queries

Creates the `query/` package based on your models:

```
go run gen.go
```

---

## 4. Run the Application

Starts your local app, connects to PostgreSQL, and executes your logic:

```
go run main.go
```

---

## 5. Clean Dependencies (recommended)

After adding Atlas or updating packages, always run:

```
go mod tidy
```

This keeps imports clean and resolves version mismatches.

---

# References

- Atlas + GORM (standalone mode)  
  https://atlasgo.io/guides/orms/gorm/standalone

- GORM Model Definition  
  https://gorm.io/docs/models.html

- GORM Gen Query Documentation  
  https://gorm.io/gen/query.html

- GORM Relations  
  https://gorm.io/docs/belongs_to.html
