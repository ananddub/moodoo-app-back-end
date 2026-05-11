-- +goose Up
-- +goose StatementBegin
create table if not exists mood (
    id serial primary key ,
    name varchar(255) not null unique,
    range_x int[],
    range_y int[],
    created_at timestamp default current_timestamp
);


create table if not exists user_moodo (
    id SERIAL PRIMARY KEY,
    workspace_members_id UUID references workspace_members(id) ON DELETE CASCADE,
    x INT NOT NULL check (x >= 0 AND x <= 10),
    y INT NOT NULL check (y >= 0 AND y <= 10),

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);



create or replace function update_user_moodo_updated_at()
returns trigger as $$
begin
    new.updated_at = CURRENT_TIMESTAMP;
    return new;
end;
$$ language plpgsql;
drop trigger if exists trg_update_user_moodo_updated_at on user_moodo;
create trigger trg_update_user_moodo_updated_at
before update on user_moodo
for each row execute function update_user_moodo_updated_at();


-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_moodo CASCADE;
DROP TABLE IF EXISTS mood CASCADE;
-- +goose StatementEnd
