data "external_schema" "gorm" {
  program = [
    "go",
    "run",
    "-mod=mod",
    "ariga.io/atlas-provider-gorm",
    "load",
    "--path", "./models",    // Edit, Address a file
    "--dialect", "postgres", // Choice: postgres | sqlite | sqlserver | mysql
  ]
}
env "gorm" {
  src = data.external_schema.gorm.url
  url = "postgres://devuser:devpass@localhost:5432/demo?search_path=public&sslmode=disable"
  dev = "docker://postgres/16/dev?search_path=public"

  migration {
    dir = "file://migrations"
  }

  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}