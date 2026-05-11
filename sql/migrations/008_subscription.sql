-- +goose Up
-- +goose StatementBegin

create table if not exists plans (
    id          serial primary key,
    name        varchar(255) not null,
    amount_paise integer not null,
    billing_cycle varchar(50) not null check (billing_cycle in ('monthly', 'yearly')),
    rzp_plan_id varchar(255) unique,
    currency    varchar(10) not null default 'INR',
    is_active   boolean not null default true,
    created_at  timestamp not null default now()
);

create table if not exists subscriptions (
    id                  serial primary key,
    user_id             uuid not null references users(id),
    workspace_id        uuid not null references  workspaces(id) ,
    plan_id             bigint not null references plans(id),
    max_users           integer not null,
    amount              integer not null,
    amount_paid         integer not null,
    discount            integer not null,
    status              varchar(50)  not null check (status in ('created','pending','active','halted','cancelled','completed')),
    rzp_subscription_id varchar(255) unique,
    start_date          timestamp not null,
    expire_date         timestamp not null,
    cancelled_at        timestamp,
    created_at          timestamp not null default now(),
    updated_at          timestamp not null default now()
);


create table if not exists razorpay_payments (
    id              serial primary key,
    subscription_id bigint not null references subscriptions(id),
    amount    integer not null,
    currency        varchar(10) not null default 'INR',
    status          varchar(50) not null
                      check (status in ('created','authorized','captured','failed','refunded')),
    rzp_payment_id  varchar(255) unique,
    rzp_order_id    varchar(255),
    rzp_signature   varchar(512),
    paid_at         timestamp,
    created_at      timestamp not null default now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists razorpay_payments cascade;
drop table if exists subscriptions cascade;
drop table if exists plans cascade;
-- +goose StatementEnd