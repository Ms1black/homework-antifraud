-- Запустить один раз в новой учебной БД под администратором.
\set ON_ERROR_STOP on
BEGIN;
-- Профиль хранит признаки регистрации и текущее состояние аккаунта.
CREATE TABLE public.accounts (
    id integer PRIMARY KEY,
    registered_at timestamptz NOT NULL DEFAULT current_timestamp,
    owner_country text CHECK (owner_country ~ '^[A-Z]{2}$'),
    email_domain text NOT NULL,
    registration_client text NOT NULL,
    registration_ip inet,
    registration_ip_provider text,
    registration_ip_listed boolean,
    registration_ip_risk integer CHECK (registration_ip_risk BETWEEN 0 AND 100),
    registration_kyc_requested boolean NOT NULL DEFAULT false,
    current_plan text NOT NULL DEFAULT 'free',
    memory_entry_count integer NOT NULL DEFAULT 0 CHECK (memory_entry_count >= 0),
    trust_score integer NOT NULL DEFAULT 70 CHECK (trust_score BETWEEN 0 AND 100),
    monitoring boolean NOT NULL DEFAULT false,
    blocked_at timestamptz
);

-- Строка описывает одно подключение. Пересечение интервалов означает параллельные сеансы.
CREATE TABLE public.sessions (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id integer NOT NULL REFERENCES public.accounts,
    started_at timestamptz NOT NULL,
    ended_at timestamptz CHECK (ended_at >= started_at),
    device_id text NOT NULL,
    operating_system text,
    client_type text NOT NULL,
    third_party_client text,
    ip_address inet,
    region text,
    connection_type text,
    tunnel_enabled boolean,
    dns_leak_observed boolean,
    webrtc_leak_observed boolean,
    time_zone text,
    interface_language text,
    messages_used integer CHECK (messages_used >= 0),
    message_limit integer CHECK (message_limit >= 0),
    forced_logout boolean NOT NULL DEFAULT false
);

-- Время первой оплаты и переход между тарифами определяются из истории платежей.
CREATE TABLE public.payments (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id integer NOT NULL REFERENCES public.accounts,
    paid_at timestamptz NOT NULL,
    previous_plan text NOT NULL,
    new_plan text NOT NULL,
    payment_channel text,
    card_type text,
    issuer_country text CHECK (issuer_country ~ '^[A-Z]{2}$'),
    owner_country_at_payment text,
    foreign_card boolean GENERATED ALWAYS AS
        (issuer_country <> owner_country_at_payment) STORED,
    kyc_requested boolean NOT NULL DEFAULT false
);

CREATE TABLE public.reviews (
    id integer PRIMARY KEY,
    analyst name NOT NULL,
    opened_at timestamptz NOT NULL DEFAULT current_timestamp,
    closed_at timestamptz CHECK (closed_at >= opened_at),
    outcome text,
    account_id integer NOT NULL REFERENCES public.accounts
);
-- Готовые профили. Аккаунты 1 и 2 используются в опытах с транзакциями.
INSERT INTO public.accounts (
    id, registered_at, owner_country, email_domain, registration_client,
    registration_ip, current_plan, memory_entry_count, trust_score, monitoring
)
VALUES
    (1,  '2024-03-12 09:00+00', 'FI', 'example.org', 'web',     '192.0.2.11',    'pro',  8, 70, false),
    (2,  '2025-08-04 15:20+00', 'DE', 'example.net', 'mobile',  '198.51.100.22', 'free', 0, 45, true),
    (3,  '2025-11-18 07:10+00', 'IT', 'example.com', 'desktop', '203.0.113.33',  'max', 15, 88, false),
    (10, '2025-12-29 12:45+00', 'FR', 'example.org', 'mobile',  '192.0.2.44',    'pro',  2, 62, false);

-- У аккаунта 1 есть сеансы с двух устройств. Последний сеанс аккаунта 10 открыт.
INSERT INTO public.sessions (
    account_id, started_at, ended_at, device_id, operating_system,
    client_type, ip_address, messages_used, message_limit, forced_logout
)
VALUES
    (1, '2026-01-03 09:00+00', '2026-01-03 09:40+00', 'laptop-01', 'macOS',   'web',     '192.0.2.11',    12, 100, false),
    (1, '2026-01-03 18:20+00', '2026-01-03 18:35+00', 'phone-01',  'iOS',     'mobile',  '192.0.2.12',     4, 100, false),
    (2, '2026-01-04 11:10+00', '2026-01-04 11:15+00', 'phone-02',  'Android', 'mobile',  '198.51.100.22',  3,  20, true),
    (3, '2026-01-05 13:30+00', '2026-01-05 14:30+00', 'pc-03',     'Windows', 'desktop', '203.0.113.33',   26, 200, false),
    (10,'2026-01-06 08:00+00', NULL,                   'phone-10',  'iOS',     'mobile',  '192.0.2.44',      5, 100, false);

-- История тарифов согласована с текущим тарифом в accounts.
INSERT INTO public.payments (
    account_id, paid_at, previous_plan, new_plan, payment_channel,
    card_type, issuer_country, owner_country_at_payment, kyc_requested
)
VALUES
    (1,  '2025-12-12 10:00+00', 'free', 'pro', 'web',       'physical', 'FI', 'FI', false),
    (3,  '2025-11-21 17:00+00', 'free', 'pro', 'web',       'physical', 'IT', 'IT', false),
    (3,  '2025-12-21 17:00+00', 'pro',  'max', 'web',       'physical', 'IT', 'IT', false),
    (10, '2026-01-02 12:00+00', 'free', 'pro', 'app_store', 'virtual',  'DE', 'FR', true);

-- Каждому аналитику назначена одна проверка для демонстрации RLS.
INSERT INTO public.reviews (id, analyst, account_id, opened_at, closed_at, outcome)
VALUES
    (1, 'developer', 1, '2026-01-03 18:25+00', '2026-01-03 18:45+00', 'Вход подтверждён владельцем'),
    (2, 'engineer',  2, '2026-01-04 11:15+00', NULL, NULL);
COMMIT;

-- Проверяем подключение, созданные таблицы и количество исходных записей.
\conninfo
\dt public.*
SELECT (SELECT count(*) FROM public.accounts) AS accounts,
       (SELECT count(*) FROM public.sessions) AS sessions,
       (SELECT count(*) FROM public.payments) AS payments,
       (SELECT count(*) FROM public.reviews) AS reviews;
