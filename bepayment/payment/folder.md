internal/
├── domain/
│   ├── user/
│   │   ├── entity.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   └── errors.go
│   └── order/
│       ├── entity.go
│       ├── model.go
│       └── repository.go
│
├── application/
│   └── user/
│       ├── create_user.go
│       ├── get_user.go
│       └── dto.go
│
├── infrastructure/
│   ├── persistence/
│   │   └── postgres/
│   │       └── user_repository.go
│   └── sqlc/
│       ├── db.go
│       └── queries.sql.go
│
├── interfaces/
│   └── http/
│       ├── handler/
│       │   └── user_handler.go
│       └── router.go
│
├── conv/
│   └── pg.go
│
└── main.go


internal/
├── user/
│   ├── domain/
│   │   └── user.go
│   ├── repository/
│   │   └── postgres/
│   │       ├── query.sql
│   │       ├── models.go      (generated)
│   │       ├── query.sql.go   (generated)
│   │       └── sqlc.yaml
│
├── order/
│   ├── domain/
│   │   └── order.go
│   ├── repository/
│   │   └── postgres/
│   │       ├── query.sql
│   │       ├── models.go      (generated)
│   │       ├── query.sql.go   (generated)
│   │       └── sqlc.yaml
│
└── shared/
    └── schema/
        └── schema.sql


.
├── cmd/
│   └── api/
│       └── main.go            # Dependency Injection (Wiring everything)
├── internal/
│   ├── domain/                # THE BRAIN (Rich Logic)
│   │   ├── customer/
│   │   │   ├── entity_gen.go  # GENERATED: Your tool creates this
│   │   │   ├── logic.go       # HANDWRITTEN: Business rules/methods
│   │   │   └── repo.go        # HANDWRITTEN: Interface
│   │   ├── product/
│   │   │   ├── entity_gen.go  # GENERATED
│   │   │   ├── logic.go       # HANDWRITTEN (e.g., ApplyDiscount)
│   │   │   └── repo.go        # HANDWRITTEN
│   │   └── order/
│   │       ├── entity_gen.go  # GENERATED
│   │       ├── logic.go       # HANDWRITTEN (e.g., CalculateTotal)
│   │       └── repo.go        # HANDWRITTEN
│   │
│   ├── app/                   # THE FLOW (Thin Application Layer)
│   │   ├── customer/
│   │   │   └── service.go     # Registration, Profile Update
│   │   ├── product/
│   │   │   └── service.go     # Inventory checks, Catalog
│   │   └── order/
│   │       └── service.go     # THE COORDINATOR (Checkout process)
│   │
│   ├── infra/                 # THE MECHANICAL TOOLS
│   │   └── storage/
│   │       ├── sqlc/          # RAW SQLC OUTPUT (DO NOT TOUCH)
│   │       │   └── models.go
│   │       │   └── orders.sql.go
│   │       │   └── products.sql.go
│   │       ├── mapper/        # YOUR GENERATED MAPPERS
│   │       │   ├── customer_map_gen.go
│   │       │   ├── product_map_gen.go
│   │       │   └── order_map_gen.go
│   │       └── postgres/      # REPO IMPLEMENTATIONS (The "Glue")
│   │           ├── customer_repo.go
│   │           ├── product_repo.go
│   │           └── order_repo.go
│   │
│   └── api/                   # TRANSPORT (HTTP/Handlers)
│       ├── handlers.go
│       └── middleware.go
│
├── sql/                       # RAW SQL
│   ├── queries/
│   │   ├── orders.sql
│   │   └── products.sql
│   └── schema/
│       └── 001_init.sql       # Migrations
├── tools/
│   └── mapper-gen/            # YOUR CUSTOM GENERATOR PROGRAM
│       └── main.go
├── Makefile                   # Automates: sqlc -> mapper-gen -> build
├── sqlc.yaml
└── go.mod