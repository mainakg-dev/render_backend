HTTP Request
↓
Handler (controller)
↓
Service (business rules)
↓
Repository (DB)
↓
Database

net/http
chi // routing
grpc-go // internal APIs
sqlc // DB access
pgx // PostgreSQL driver
zap // logging
otel // tracing

Share things by pointer.
Pass data by value

Use pointers for shared, long-lived resources and values for simple, immutable data — this single rule covers 90% of Go cases.
