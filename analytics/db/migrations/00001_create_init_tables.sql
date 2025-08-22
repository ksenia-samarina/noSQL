-- +goose Up
-- +goose StatementBegin
CREATE TABLE catalog
(
    name String,
    kennel_breeder String,
    sex String,
    age UInt64,
    weight UInt64,
    height UInt64
)
    ENGINE = MergeTree
ORDER BY name;
-- +goose StatementEnd
