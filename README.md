## Quick Start

### Initial Go Module

Creates go.mod; defines your module path

```
go mod init gorm-demo
```

### Get GORM and driver packages

install core GORM and PostgreSQL driver

```
go get gorm.io/gorm
go get -u ariga.io/atlas-provider-gorm
go get gorm.io/driver/postgres
go get gorm.io/gen@latest


```

install gorm cli to generate schema for Atlas (Atlas schema tool)

```
go install gorm.io/cli/gorm@latest
```

### Generate Query

```
go run gen.go
```

### Run the application

starts locally; connects DB and prints data

```
go run main.go
```

### Run tidy for dependencies

clean /resolves module imports properly
Run after define/use atlas

```
Run tidy for dependencies
```

## References

- [Atlas auto migration with gorm standalone mode](https://atlasgo.io/guides/orms/gorm/standalone)
- [Gorm Define Model](https://gorm.io/docs/models.html)
- [Gorm Gen Query](https://gorm.io/gen/query.html)
- [Gorm Relation](https://gorm.io/docs/belongs_to.html)
