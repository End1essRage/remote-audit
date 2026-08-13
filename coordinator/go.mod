module github.com/end1essrage/remote-bash-svc/coordinator

go 1.26.5

require (
	github.com/caarlos0/env/v11 v11.4.1
	github.com/end1essrage/remote-bash-svc/agent-binary v0.0.0-00010101000000-000000000000
	github.com/end1essrage/remote-bash-svc/helpers v0.0.0-00010101000000-000000000000
	github.com/end1essrage/remote-bash-svc/templates v0.0.0-00010101000000-000000000000
	github.com/google/uuid v1.6.0
	github.com/pkg/sftp v1.13.11
	github.com/swaggo/swag v1.16.6
	golang.org/x/crypto v0.54.0
	gorm.io/driver/postgres v1.6.2
	gorm.io/gorm v1.31.2
)

require (
	github.com/KyleBanks/depth v1.2.1 // indirect
	github.com/go-chi/chi v1.5.5 // indirect
	github.com/go-chi/chi/v5 v5.3.1 // indirect
	github.com/go-openapi/jsonpointer v0.19.5 // indirect
	github.com/go-openapi/jsonreference v0.20.0 // indirect
	github.com/go-openapi/spec v0.20.6 // indirect
	github.com/go-openapi/swag v0.19.15 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.10.0 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/josharian/intern v1.0.0 // indirect
	github.com/kr/fs v0.1.0 // indirect
	github.com/mailru/easyjson v0.7.6 // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/sirupsen/logrus v1.9.4 // indirect
	github.com/swaggo/files v0.0.0-20220610200504-28940afbdbfe // indirect
	github.com/swaggo/http-swagger v1.3.4 // indirect
	golang.org/x/mod v0.37.0 // indirect
	golang.org/x/net v0.56.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.40.0 // indirect
	golang.org/x/tools v0.47.0 // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
)

replace github.com/end1essrage/remote-bash-svc/helpers => ../helpers-module

replace github.com/end1essrage/remote-bash-svc/templates => ../templates

replace github.com/end1essrage/remote-bash-svc/agent-binary => ../agent-binary
