create table if not exists api_keys
(
    id         uuid                     not null
        constraint uni_api_keys_id primary key,
    label      text                     not null,
    key_hash text                     not null
        constraint uni_api_keys_key_hash unique,
    role       text                     not null,
    owner_id   text                     not null,
    owner      text                     not null,
    expires_at timestamp with time zone,
    created_at timestamp with time zone not null,
    updated_at timestamp with time zone not null
);

create index if not exists idx_api_keys_owner_id on api_keys (owner_id);

commit;
