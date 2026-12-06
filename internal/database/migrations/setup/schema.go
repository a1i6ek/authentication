package setup

// schemaUp is the whole schema of version 1: every table, constraint and
// index, grouped by what it holds, each table after those it refers to. The
// trigram search indexes are made in setup.go, where a database without
// pg_trgm can go without them. A later change is a changelog, and
// TestLiveTheMigrationsMakeWhatTheModelsDescribe holds the two together.
const schemaUp = `
-- The installation

CREATE TABLE organizations (
    id                    uuid         PRIMARY KEY,
    created_at            timestamptz  NOT NULL,
    updated_at            timestamptz  NOT NULL,
    name                  varchar(100) NOT NULL,
    slug                  varchar(64)  NOT NULL,
    logo_version          varchar(16)  NOT NULL DEFAULT '',
    support_email         varchar(255) NOT NULL DEFAULT '',
    support_phone         varchar(32)  NOT NULL DEFAULT '',
    terms_url             varchar(512) NOT NULL DEFAULT '',
    privacy_url           varchar(512) NOT NULL DEFAULT '',
    timezone              varchar(64)  NOT NULL DEFAULT 'UTC',
    agreements_updated_at timestamptz
);
CREATE UNIQUE INDEX idx_organizations_slug ON organizations (slug);
CREATE UNIQUE INDEX idx_organizations_one_row ON organizations ((true));

CREATE TABLE organization_logos (
    id           uuid        PRIMARY KEY,
    created_at   timestamptz NOT NULL,
    updated_at   timestamptz NOT NULL,
    content_type varchar(32) NOT NULL DEFAULT '',
    data         bytea       NOT NULL,
    version      varchar(16) NOT NULL DEFAULT ''
);

CREATE TABLE languages (
    id          uuid        PRIMARY KEY,
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    code        varchar(16) NOT NULL,
    name        varchar(64) NOT NULL,
    native_name varchar(64) NOT NULL,
    is_enabled  boolean     NOT NULL,
    is_default  boolean     NOT NULL,
    "position"  bigint      NOT NULL
);
CREATE UNIQUE INDEX idx_languages_code ON languages (code);

CREATE TABLE translations (
    id          uuid        PRIMARY KEY,
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    language_id uuid        NOT NULL,
    app         varchar(16) NOT NULL,
    messages    jsonb       NOT NULL,
    CONSTRAINT fk_languages_translations FOREIGN KEY (language_id) REFERENCES languages (id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX idx_translations_language_app ON translations (language_id, app);

CREATE TABLE mail_settings (
    id           uuid         PRIMARY KEY,
    created_at   timestamptz  NOT NULL,
    updated_at   timestamptz  NOT NULL,
    is_enabled   boolean      NOT NULL,
    host         varchar(255) NOT NULL DEFAULT '',
    port         bigint       NOT NULL,
    encryption   varchar(16)  NOT NULL,
    username     varchar(255) NOT NULL DEFAULT '',
    password     bytea,
    from_address varchar(255) NOT NULL DEFAULT '',
    from_name    varchar(100) NOT NULL DEFAULT '',
    CONSTRAINT chk_mail_settings_encryption CHECK (encryption IN ('starttls', 'tls', 'none'))
);
CREATE UNIQUE INDEX idx_mail_settings_one_row ON mail_settings ((true));

CREATE TABLE phone_settings (
    id                           uuid         PRIMARY KEY,
    created_at                   timestamptz  NOT NULL,
    updated_at                   timestamptz  NOT NULL,
    telegram_enabled             boolean      NOT NULL,
    telegram_token               bytea,
    whatsapp_enabled             boolean      NOT NULL,
    whatsapp_phone_number_id     varchar(64)  NOT NULL DEFAULT '',
    whatsapp_token               bytea,
    whatsapp_template            varchar(512) NOT NULL DEFAULT '',
    whatsapp_language            varchar(16)  NOT NULL DEFAULT '',
    whatsapp_template_languages  jsonb        NOT NULL DEFAULT '{}',
    whatsapp_app_secret          bytea,
    whatsapp_reported_at         timestamptz,
    whatsapp_failure             varchar(512) NOT NULL DEFAULT '',
    whatsapp_failed_at           timestamptz,
    countries                    jsonb        NOT NULL DEFAULT '[]',
    default_country              varchar(2)   NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX idx_phone_settings_one_row ON phone_settings ((true));

CREATE TABLE otp_settings (
    id               uuid        PRIMARY KEY,
    created_at       timestamptz NOT NULL,
    updated_at       timestamptz NOT NULL,
    code_length      bigint      NOT NULL,
    lifetime_minutes bigint      NOT NULL,
    max_attempts     bigint      NOT NULL,
    resend_seconds   bigint      NOT NULL
);
CREATE UNIQUE INDEX idx_otp_settings_one_row ON otp_settings ((true));

CREATE TABLE server_secrets (
    name       varchar(32) PRIMARY KEY,
    value      bytea       NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE TABLE signing_keys (
    kid         varchar(64) PRIMARY KEY,
    algorithm   varchar(16) NOT NULL,
    private_key bytea       NOT NULL,
    created_at  timestamptz NOT NULL,
    retired_at  timestamptz
);
CREATE INDEX idx_signing_keys_algorithm ON signing_keys (algorithm);

CREATE TABLE login_flows (
    id                       uuid         PRIMARY KEY,
    created_at               timestamptz  NOT NULL,
    updated_at               timestamptz  NOT NULL,
    name                     varchar(100) NOT NULL,
    slug                     varchar(64)  NOT NULL,
    description              varchar(500) NOT NULL DEFAULT '',
    is_default               boolean      NOT NULL,
    is_enabled               boolean      NOT NULL,
    steps                    jsonb        NOT NULL,
    allow_sign_in            boolean      NOT NULL,
    allow_registration       boolean      NOT NULL,
    allow_password_reset     boolean      NOT NULL,
    allow_remember_me        boolean      NOT NULL,
    verify_email_on_register boolean      NOT NULL,
    require_verified_email   boolean      NOT NULL,
    require_second_factor    boolean      NOT NULL,
    allow_email_change       boolean      NOT NULL,
    session_lifetime_hours   bigint       NOT NULL
);
CREATE UNIQUE INDEX idx_login_flows_slug ON login_flows (slug);

CREATE TABLE user_fields (
    id          uuid         PRIMARY KEY,
    created_at  timestamptz  NOT NULL,
    updated_at  timestamptz  NOT NULL,
    name        varchar(64)  NOT NULL,
    label       varchar(100) NOT NULL,
    type        varchar(16)  NOT NULL,
    is_required boolean      NOT NULL DEFAULT false,
    is_unique   boolean      NOT NULL DEFAULT false,
    min         numeric,
    max         numeric,
    starts_with varchar(64)  NOT NULL DEFAULT '',
    "position"  bigint       NOT NULL DEFAULT 0,
    CONSTRAINT chk_user_fields_type CHECK (type IN ('text', 'number', 'bool', 'email', 'date'))
);
CREATE UNIQUE INDEX idx_user_fields_name ON user_fields (name);

-- People

CREATE TABLE users (
    id                     uuid         PRIMARY KEY,
    created_at             timestamptz  NOT NULL,
    updated_at             timestamptz  NOT NULL,
    email                  varchar(255) NOT NULL DEFAULT '',
    is_email_verified      boolean      NOT NULL DEFAULT false,
    phone                  varchar(20)  NOT NULL DEFAULT '',
    is_phone_verified      boolean      NOT NULL DEFAULT false,
    username               varchar(32)  NOT NULL DEFAULT '',
    first_name             varchar(100) NOT NULL DEFAULT '',
    last_name              varchar(100) NOT NULL DEFAULT '',
    is_active              boolean      NOT NULL,
    is_blocked             boolean      NOT NULL DEFAULT false,
    password_hash          varchar(255) NOT NULL DEFAULT '',
    is_password_temporary  boolean      NOT NULL DEFAULT false,
    last_login_at          timestamptz,
    agreements_accepted_at timestamptz,
    data                   jsonb,
    CONSTRAINT chk_users_email_lower CHECK (email = lower(email)),
    CONSTRAINT chk_users_phone_e164 CHECK (phone = '' OR phone ~ '^\+[1-9][0-9]{6,14}$'),
    CONSTRAINT chk_users_contact CHECK (email <> '' OR phone <> ''),
    CONSTRAINT chk_users_username CHECK (username ~ '^[a-z0-9][a-z0-9_.]{2,31}$')
);
CREATE UNIQUE INDEX idx_users_email ON users (email) WHERE email <> '';
CREATE UNIQUE INDEX idx_users_phone ON users (phone) WHERE phone <> '';
CREATE UNIQUE INDEX idx_users_username ON users (username) WHERE username <> '';
CREATE INDEX idx_users_created ON users (created_at DESC);
CREATE INDEX idx_users_email_prefix ON users (email text_pattern_ops);

CREATE TABLE user_sessions (
    id               uuid         PRIMARY KEY,
    created_at       timestamptz  NOT NULL,
    updated_at       timestamptz  NOT NULL,
    token_hash       varchar(64)  NOT NULL,
    user_id          uuid         NOT NULL,
    authenticated_at timestamptz  NOT NULL,
    methods          jsonb,
    expires_at       timestamptz  NOT NULL,
    remember_me      boolean      NOT NULL,
    revoked_at       timestamptz,
    ip               varchar(45)  NOT NULL DEFAULT '',
    user_agent       varchar(255) NOT NULL DEFAULT '',
    CONSTRAINT fk_user_sessions_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_user_sessions_expires_at ON user_sessions (expires_at);
CREATE INDEX idx_user_sessions_user_id ON user_sessions (user_id);
CREATE UNIQUE INDEX idx_user_sessions_token_hash ON user_sessions (token_hash);
CREATE INDEX idx_user_sessions_recent ON user_sessions (created_at DESC, id DESC);

CREATE TABLE user_factors (
    id            uuid         PRIMARY KEY,
    created_at    timestamptz  NOT NULL,
    updated_at    timestamptz  NOT NULL,
    user_id       uuid         NOT NULL,
    method        varchar(32)  NOT NULL,
    label         varchar(100) NOT NULL DEFAULT '',
    secret        text         NOT NULL,
    credential_id varchar(255) NOT NULL DEFAULT '',
    confirmed_at  timestamptz,
    last_used_at  timestamptz,
    CONSTRAINT chk_user_factors_method CHECK (method IN ('totp', 'webauthn')),
    CONSTRAINT fk_user_factors_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_user_factors_credential_id ON user_factors (credential_id);
CREATE INDEX idx_user_factors_user_id ON user_factors (user_id);

CREATE TABLE user_recovery_codes (
    id         uuid        PRIMARY KEY,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    user_id    uuid        NOT NULL,
    code_hash  varchar(64) NOT NULL,
    used_at    timestamptz,
    CONSTRAINT fk_user_recovery_codes_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX idx_user_recovery_codes_code ON user_recovery_codes (user_id, code_hash);

CREATE TABLE email_verifications (
    id         uuid         PRIMARY KEY,
    created_at timestamptz  NOT NULL,
    updated_at timestamptz  NOT NULL,
    token_hash varchar(64)  NOT NULL,
    user_id    uuid         NOT NULL,
    expires_at timestamptz  NOT NULL,
    used_at    timestamptz,
    new_email  varchar(255) NOT NULL DEFAULT '',
    CONSTRAINT fk_email_verifications_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_email_verifications_expires_at ON email_verifications (expires_at);
CREATE INDEX idx_email_verifications_user_id ON email_verifications (user_id);
CREATE UNIQUE INDEX idx_email_verifications_token_hash ON email_verifications (token_hash);

CREATE TABLE password_resets (
    id         uuid        PRIMARY KEY,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    token_hash varchar(64) NOT NULL,
    user_id    uuid        NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    CONSTRAINT fk_password_resets_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_password_resets_expires_at ON password_resets (expires_at);
CREATE INDEX idx_password_resets_user_id ON password_resets (user_id);
CREATE UNIQUE INDEX idx_password_resets_token_hash ON password_resets (token_hash);

CREATE TABLE login_codes (
    id          uuid        PRIMARY KEY,
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    handle_hash varchar(64) NOT NULL,
    code_hash   varchar(64)  NOT NULL,
    email       varchar(255) NOT NULL,
    request     varchar(64)  NOT NULL DEFAULT '',
    attempts    bigint       NOT NULL,
    sent_at     timestamptz  NOT NULL,
    expires_at  timestamptz  NOT NULL,
    used_at     timestamptz
);
CREATE INDEX idx_login_codes_expires_at ON login_codes (expires_at);
CREATE INDEX idx_login_codes_email ON login_codes (email);
CREATE UNIQUE INDEX idx_login_codes_handle_hash ON login_codes (handle_hash);

CREATE TABLE phone_codes (
    id          uuid         PRIMARY KEY,
    created_at  timestamptz  NOT NULL,
    updated_at  timestamptz  NOT NULL,
    handle_hash varchar(64)  NOT NULL,
    code_hash   varchar(64)  NOT NULL,
    phone       varchar(20)  NOT NULL,
    channel     varchar(16)  NOT NULL,
    request     varchar(64)  NOT NULL DEFAULT '',
    attempts    bigint       NOT NULL,
    sent_at     timestamptz  NOT NULL,
    expires_at  timestamptz  NOT NULL,
    used_at     timestamptz,
    CONSTRAINT chk_phone_codes_channel CHECK (channel IN ('telegram', 'whatsapp'))
);
CREATE UNIQUE INDEX idx_phone_codes_handle_hash ON phone_codes (handle_hash);
CREATE INDEX idx_phone_codes_expires_at ON phone_codes (expires_at);

CREATE TABLE passkey_logins (
    id          uuid        PRIMARY KEY,
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL,
    handle_hash varchar(64) NOT NULL,
    request     varchar(64) NOT NULL DEFAULT '',
    ceremony    text        NOT NULL,
    expires_at  timestamptz NOT NULL,
    used_at     timestamptz
);
CREATE INDEX idx_passkey_logins_expires_at ON passkey_logins (expires_at);
CREATE UNIQUE INDEX idx_passkey_logins_handle_hash ON passkey_logins (handle_hash);

CREATE TABLE sign_in_throttles (
    id            uuid         PRIMARY KEY,
    created_at    timestamptz  NOT NULL,
    updated_at    timestamptz  NOT NULL,
    key           varchar(160) NOT NULL,
    failures      bigint       NOT NULL,
    blocked_until timestamptz,
    expires_at    timestamptz  NOT NULL
);
CREATE INDEX idx_sign_in_throttles_expires_at ON sign_in_throttles (expires_at);
CREATE UNIQUE INDEX idx_sign_in_throttles_key ON sign_in_throttles (key);
CREATE INDEX idx_sign_in_throttles_admins_blocked ON sign_in_throttles (blocked_until) WHERE key LIKE 'admin:%';

-- APIs and applications

CREATE TABLE apis (
    id                   uuid         PRIMARY KEY,
    created_at           timestamptz  NOT NULL,
    updated_at           timestamptz  NOT NULL,
    name                 varchar(100) NOT NULL,
    identifier           varchar(255) NOT NULL,
    description          varchar(255) NOT NULL DEFAULT '',
    enforce_roles        boolean      NOT NULL,
    signing_algorithm    varchar(16)  NOT NULL,
    token_lifetime       bigint       NOT NULL,
    allow_offline_access boolean      NOT NULL,
    system               varchar(16)  NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX idx_apis_identifier ON apis (identifier);

CREATE TABLE api_scopes (
    id          uuid         PRIMARY KEY,
    created_at  timestamptz  NOT NULL,
    updated_at  timestamptz  NOT NULL,
    api_id      uuid         NOT NULL,
    name        varchar(128) NOT NULL,
    description varchar(255) NOT NULL DEFAULT '',
    is_default  boolean      NOT NULL,
    CONSTRAINT fk_apis_scopes FOREIGN KEY (api_id) REFERENCES apis (id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX idx_api_scopes_api_name ON api_scopes (api_id, name);

CREATE TABLE applications (
    id                           uuid         PRIMARY KEY,
    created_at                   timestamptz  NOT NULL,
    updated_at                   timestamptz  NOT NULL,
    name                         varchar(100) NOT NULL,
    description                  varchar(255) NOT NULL DEFAULT '',
    profile                      varchar(16)  NOT NULL,
    logo_url                     varchar(512) NOT NULL DEFAULT '',
    website_url                  varchar(512) NOT NULL DEFAULT '',
    privacy_url                  varchar(512) NOT NULL DEFAULT '',
    terms_url                    varchar(512) NOT NULL DEFAULT '',
    allow_registration           boolean      NOT NULL,
    client_id                    varchar(64)  NOT NULL,
    client_secret_hash           varchar(64)  NOT NULL DEFAULT '',
    secret_hint                  varchar(8)   NOT NULL DEFAULT '',
    secret_created_at            timestamptz,
    previous_secret_hash         varchar(64)  NOT NULL DEFAULT '',
    previous_secret_expires_at   timestamptz,
    token_auth_method            varchar(32)  NOT NULL,
    jwks                         jsonb,
    jwks_uri                     varchar(512) NOT NULL DEFAULT '',
    grant_types                  jsonb,
    redirect_uris                jsonb,
    post_logout_redirect_uris    jsonb,
    allowed_origins              jsonb,
    allow_development_redirects  boolean      NOT NULL DEFAULT false,
    ios_app_ids                  jsonb,
    android_apps                 jsonb,
    scopes                       jsonb,
    backchannel_logout_uri       varchar(512) NOT NULL DEFAULT '',
    require_pushed_requests      boolean      NOT NULL,
    access_token_lifetime        bigint       NOT NULL,
    id_token_lifetime            bigint       NOT NULL,
    refresh_token_lifetime       bigint       NOT NULL,
    refresh_token_idle_lifetime  bigint       NOT NULL,
    id_token_signed_response_alg varchar(8)   NOT NULL DEFAULT 'RS256',
    assert_roles                 boolean      NOT NULL,
    require_role_assignment      boolean      NOT NULL DEFAULT false,
    login_flow_id                uuid,
    is_enabled                   boolean      NOT NULL,
    last_used_at                 timestamptz,
    CONSTRAINT chk_applications_id_token_signed_response_alg CHECK (id_token_signed_response_alg IN ('RS256', 'PS256', 'ES256')),
    CONSTRAINT chk_applications_profile CHECK (profile IN ('web', 'spa', 'native', 'desktop', 'machine')),
    CONSTRAINT chk_applications_token_auth_method CHECK (token_auth_method IN ('client_secret_basic', 'client_secret_post', 'private_key_jwt', 'none')),
    CONSTRAINT fk_applications_login_flow FOREIGN KEY (login_flow_id) REFERENCES login_flows (id) ON DELETE SET NULL
);
CREATE INDEX idx_applications_is_enabled ON applications (is_enabled);
CREATE INDEX idx_applications_login_flow_id ON applications (login_flow_id);
CREATE INDEX idx_applications_profile ON applications (profile);
CREATE UNIQUE INDEX idx_applications_client_id ON applications (client_id);

CREATE TABLE application_apis (
    application_id uuid        NOT NULL,
    api_id         uuid        NOT NULL,
    created_at     timestamptz NOT NULL,
    PRIMARY KEY (application_id, api_id),
    CONSTRAINT fk_application_apis_api FOREIGN KEY (api_id) REFERENCES apis (id) ON DELETE CASCADE,
    CONSTRAINT fk_application_apis_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE
);
CREATE INDEX idx_application_apis_api ON application_apis (api_id);

CREATE TABLE application_api_scopes (
    application_id uuid NOT NULL,
    api_scope_id   uuid NOT NULL,
    PRIMARY KEY (application_id, api_scope_id),
    CONSTRAINT fk_application_api_scopes_api_scope FOREIGN KEY (api_scope_id) REFERENCES api_scopes (id) ON DELETE CASCADE,
    CONSTRAINT fk_application_api_scopes_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE
);
CREATE INDEX idx_application_api_scopes_scope ON application_api_scopes (api_scope_id);

CREATE TABLE api_introspectors (
    api_id         uuid        NOT NULL,
    application_id uuid        NOT NULL,
    created_at     timestamptz NOT NULL,
    PRIMARY KEY (api_id, application_id),
    CONSTRAINT fk_api_introspectors_api FOREIGN KEY (api_id) REFERENCES apis (id) ON DELETE CASCADE,
    CONSTRAINT fk_api_introspectors_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE
);
CREATE INDEX idx_api_introspectors_application ON api_introspectors (application_id);

CREATE TABLE token_exchange_rules (
    api_id                 uuid        NOT NULL,
    application_id         uuid        NOT NULL,
    subject_application_id uuid        NOT NULL,
    scopes                 jsonb       NOT NULL,
    created_at             timestamptz NOT NULL,
    PRIMARY KEY (api_id, application_id, subject_application_id),
    CONSTRAINT fk_token_exchange_rules_api FOREIGN KEY (api_id) REFERENCES apis (id) ON DELETE CASCADE,
    CONSTRAINT fk_token_exchange_rules_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE,
    CONSTRAINT fk_token_exchange_rules_subject_application FOREIGN KEY (subject_application_id) REFERENCES applications (id) ON DELETE CASCADE
);
CREATE INDEX idx_token_exchange_rules_application ON token_exchange_rules (application_id);
CREATE INDEX idx_token_exchange_rules_subject_application ON token_exchange_rules (subject_application_id);

CREATE TABLE consents (
    id             uuid        PRIMARY KEY,
    created_at     timestamptz NOT NULL,
    updated_at     timestamptz NOT NULL,
    user_id        uuid        NOT NULL,
    application_id uuid        NOT NULL,
    scopes         jsonb       NOT NULL,
    CONSTRAINT fk_consents_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE,
    CONSTRAINT fk_consents_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_consents_application_id ON consents (application_id);
CREATE UNIQUE INDEX idx_consents_pair ON consents (user_id, application_id);

CREATE TABLE session_applications (
    id             uuid        PRIMARY KEY,
    created_at     timestamptz NOT NULL,
    updated_at     timestamptz NOT NULL,
    session_id     uuid        NOT NULL,
    application_id uuid        NOT NULL,
    CONSTRAINT fk_session_applications_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE,
    CONSTRAINT fk_session_applications_session FOREIGN KEY (session_id) REFERENCES user_sessions (id) ON DELETE CASCADE
);
CREATE INDEX idx_session_applications_application_id ON session_applications (application_id);
CREATE UNIQUE INDEX idx_session_applications_pair ON session_applications (session_id, application_id);

-- Roles people hold

CREATE TABLE user_roles (
    id             uuid         PRIMARY KEY,
    created_at     timestamptz  NOT NULL,
    updated_at     timestamptz  NOT NULL,
    application_id uuid,
    name           varchar(64)  NOT NULL,
    description    varchar(255) NOT NULL DEFAULT '',
    is_default     boolean      NOT NULL DEFAULT false,
    CONSTRAINT fk_user_roles_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE
);
CREATE INDEX idx_user_roles_is_default ON user_roles (is_default);
CREATE UNIQUE INDEX idx_user_roles_application_name ON user_roles (application_id, name);
CREATE UNIQUE INDEX idx_user_roles_global_name ON user_roles (name) WHERE application_id IS NULL;

CREATE TABLE user_role_inherits (
    role_id           uuid NOT NULL,
    inherited_role_id uuid NOT NULL,
    PRIMARY KEY (role_id, inherited_role_id),
    CONSTRAINT fk_user_role_inherits_inherits FOREIGN KEY (inherited_role_id) REFERENCES user_roles (id) ON DELETE CASCADE,
    CONSTRAINT fk_user_role_inherits_user_role FOREIGN KEY (role_id) REFERENCES user_roles (id) ON DELETE CASCADE
);
CREATE INDEX idx_user_role_inherits_inherited ON user_role_inherits (inherited_role_id);

CREATE TABLE user_role_api_scopes (
    user_role_id uuid NOT NULL,
    api_scope_id uuid NOT NULL,
    PRIMARY KEY (user_role_id, api_scope_id),
    CONSTRAINT fk_user_role_api_scopes_api_scope FOREIGN KEY (api_scope_id) REFERENCES api_scopes (id) ON DELETE CASCADE,
    CONSTRAINT fk_user_role_api_scopes_user_role FOREIGN KEY (user_role_id) REFERENCES user_roles (id) ON DELETE CASCADE
);
CREATE INDEX idx_user_role_api_scopes_scope ON user_role_api_scopes (api_scope_id);

CREATE TABLE user_role_members (
    user_id      uuid NOT NULL,
    user_role_id uuid NOT NULL,
    PRIMARY KEY (user_id, user_role_id),
    CONSTRAINT fk_user_role_members_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_user_role_members_user_role FOREIGN KEY (user_role_id) REFERENCES user_roles (id) ON DELETE CASCADE
);
CREATE INDEX idx_user_role_members_role ON user_role_members (user_role_id);

-- Signing in elsewhere

CREATE TABLE social_providers (
    id                   uuid         PRIMARY KEY,
    created_at           timestamptz  NOT NULL,
    updated_at           timestamptz  NOT NULL,
    kind                 varchar(32)  NOT NULL,
    slug                 varchar(64)  NOT NULL,
    name                 varchar(100) NOT NULL,
    client_id            varchar(255) NOT NULL,
    client_secret        bytea,
    scopes               jsonb,
    is_enabled           boolean      NOT NULL,
    "position"           bigint       NOT NULL,
    link_verified_emails boolean      NOT NULL,
    allow_registration   boolean      NOT NULL,
    authorize_url        varchar(512) NOT NULL DEFAULT '',
    token_url            varchar(512) NOT NULL DEFAULT '',
    userinfo_url         varchar(512) NOT NULL DEFAULT '',
    token_auth           varchar(32)  NOT NULL DEFAULT '',
    team_id              varchar(64)  NOT NULL DEFAULT '',
    key_id               varchar(64)  NOT NULL DEFAULT '',
    private_key          bytea,
    CONSTRAINT chk_social_providers_kind CHECK (kind IN ('google', 'apple', 'yandex', 'vk', 'oidc')),
    CONSTRAINT chk_social_providers_token_auth CHECK (token_auth IN ('', 'basic', 'post'))
);
CREATE UNIQUE INDEX idx_social_providers_slug ON social_providers (slug);

CREATE TABLE social_identities (
    id            uuid         PRIMARY KEY,
    created_at    timestamptz  NOT NULL,
    updated_at    timestamptz  NOT NULL,
    user_id       uuid         NOT NULL,
    provider_id   uuid         NOT NULL,
    subject       varchar(255) NOT NULL,
    email         varchar(255) NOT NULL DEFAULT '',
    last_login_at timestamptz,
    CONSTRAINT fk_social_identities_provider FOREIGN KEY (provider_id) REFERENCES social_providers (id) ON DELETE CASCADE,
    CONSTRAINT fk_social_identities_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_social_identities_user_id ON social_identities (user_id);
CREATE UNIQUE INDEX idx_social_identities_subject ON social_identities (provider_id, subject);

CREATE TABLE social_logins (
    id          uuid         PRIMARY KEY,
    created_at  timestamptz  NOT NULL,
    updated_at  timestamptz  NOT NULL,
    state_hash  varchar(64)  NOT NULL,
    provider_id uuid         NOT NULL,
    verifier    varchar(128) NOT NULL DEFAULT '',
    request     varchar(64)  NOT NULL DEFAULT '',
    next        varchar(512) NOT NULL DEFAULT '',
    expires_at  timestamptz  NOT NULL,
    CONSTRAINT fk_social_logins_provider FOREIGN KEY (provider_id) REFERENCES social_providers (id) ON DELETE CASCADE
);
CREATE INDEX idx_social_logins_expires_at ON social_logins (expires_at);
CREATE INDEX idx_social_logins_provider_id ON social_logins (provider_id);
CREATE UNIQUE INDEX idx_social_logins_state_hash ON social_logins (state_hash);

CREATE TABLE sso_connections (
    id                    uuid          PRIMARY KEY,
    created_at            timestamptz   NOT NULL,
    updated_at            timestamptz   NOT NULL,
    slug                  varchar(64)   NOT NULL,
    name                  varchar(100)  NOT NULL,
    protocol              varchar(8)    NOT NULL,
    is_enabled            boolean       NOT NULL,
    domains               jsonb         NOT NULL,
    enforce_domains       boolean       NOT NULL,
    show_on_login         boolean       NOT NULL,
    issuer                varchar(512)  NOT NULL DEFAULT '',
    client_id             varchar(255)  NOT NULL DEFAULT '',
    client_secret         bytea,
    scopes                jsonb,
    client_auth           varchar(16)   NOT NULL DEFAULT 'client_secret',
    assume_email_verified boolean       NOT NULL,
    metadata_url          varchar(1024) NOT NULL DEFAULT '',
    metadata              text          NOT NULL DEFAULT '',
    metadata_checked_at   timestamptz,
    metadata_error        varchar(512)  NOT NULL DEFAULT '',
    name_id_format        varchar(16)   NOT NULL DEFAULT '',
    sign_requests         boolean       NOT NULL,
    sp_key                bytea,
    sp_certificate        text          NOT NULL DEFAULT '',
    matching              varchar(16)   NOT NULL,
    create_users          boolean       NOT NULL,
    sync_profile          boolean       NOT NULL,
    email_attribute       varchar(255)  NOT NULL DEFAULT '',
    first_name_attribute  varchar(255)  NOT NULL DEFAULT '',
    last_name_attribute   varchar(255)  NOT NULL DEFAULT '',
    groups_attribute      varchar(255)  NOT NULL DEFAULT '',
    role_mappings         jsonb         NOT NULL,
    sync_roles            boolean       NOT NULL,
    second_factor         varchar(8)    NOT NULL DEFAULT 'local',
    accepted_amr          jsonb         NOT NULL,
    mfa_contexts          jsonb         NOT NULL,
    CONSTRAINT chk_sso_connections_client_auth CHECK (client_auth IN ('client_secret', 'private_key_jwt')),
    CONSTRAINT chk_sso_connections_matching CHECK (matching IN ('link', 'deny')),
    CONSTRAINT chk_sso_connections_name_id_format CHECK (name_id_format IN ('', 'email', 'persistent', 'unspecified')),
    CONSTRAINT chk_sso_connections_protocol CHECK (protocol IN ('oidc', 'saml')),
    CONSTRAINT chk_sso_connections_second_factor CHECK (second_factor IN ('local', 'provider'))
);
CREATE UNIQUE INDEX idx_sso_connections_slug ON sso_connections (slug);

CREATE TABLE sso_domain_verifications (
    id            uuid         PRIMARY KEY,
    created_at    timestamptz  NOT NULL,
    updated_at    timestamptz  NOT NULL,
    connection_id uuid         NOT NULL,
    domain        varchar(253) NOT NULL,
    token         varchar(64)  NOT NULL,
    method        varchar(16)  NOT NULL DEFAULT '',
    verified_at   timestamptz,
    checked_at    timestamptz,
    CONSTRAINT fk_sso_domain_verifications_connection FOREIGN KEY (connection_id) REFERENCES sso_connections (id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX idx_sso_domain_verifications_domain ON sso_domain_verifications (connection_id, domain);

CREATE TABLE sso_identities (
    id            uuid         PRIMARY KEY,
    created_at    timestamptz  NOT NULL,
    updated_at    timestamptz  NOT NULL,
    user_id       uuid         NOT NULL,
    connection_id uuid         NOT NULL,
    subject       varchar(512) NOT NULL,
    email         varchar(255) NOT NULL DEFAULT '',
    last_login_at timestamptz,
    CONSTRAINT fk_sso_identities_connection FOREIGN KEY (connection_id) REFERENCES sso_connections (id) ON DELETE CASCADE,
    CONSTRAINT fk_sso_identities_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_sso_identities_user_id ON sso_identities (user_id);
CREATE UNIQUE INDEX idx_sso_identities_subject ON sso_identities (connection_id, subject);

CREATE TABLE sso_logins (
    id              uuid         PRIMARY KEY,
    created_at      timestamptz  NOT NULL,
    updated_at      timestamptz  NOT NULL,
    state_hash      varchar(64)  NOT NULL,
    connection_id   uuid         NOT NULL,
    verifier        varchar(128) NOT NULL DEFAULT '',
    nonce           varchar(128) NOT NULL DEFAULT '',
    saml_request_id varchar(128) NOT NULL DEFAULT '',
    relay_hash      varchar(64)  NOT NULL DEFAULT '',
    saml_response   text         NOT NULL DEFAULT '',
    request         varchar(64)  NOT NULL DEFAULT '',
    next            varchar(512) NOT NULL DEFAULT '',
    expires_at      timestamptz  NOT NULL,
    CONSTRAINT fk_sso_logins_connection FOREIGN KEY (connection_id) REFERENCES sso_connections (id) ON DELETE CASCADE
);
CREATE INDEX idx_sso_logins_connection_id ON sso_logins (connection_id);
CREATE INDEX idx_sso_logins_expires_at ON sso_logins (expires_at);
CREATE INDEX idx_sso_logins_relay_hash ON sso_logins (relay_hash);
CREATE UNIQUE INDEX idx_sso_logins_state_hash ON sso_logins (state_hash);

CREATE TABLE saml_assertions (
    id         uuid        PRIMARY KEY,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    hash       varchar(64) NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX idx_saml_assertions_expires_at ON saml_assertions (expires_at);
CREATE UNIQUE INDEX idx_saml_assertions_hash ON saml_assertions (hash);

-- Authorization and tokens

CREATE TABLE authorization_requests (
    id                    uuid         PRIMARY KEY,
    created_at            timestamptz  NOT NULL,
    updated_at            timestamptz  NOT NULL,
    handle_hash           varchar(64)  NOT NULL,
    application_id        uuid         NOT NULL,
    redirect_uri          varchar(512) NOT NULL,
    scope                 text         NOT NULL,
    state                 text         NOT NULL DEFAULT '',
    nonce                 text         NOT NULL DEFAULT '',
    code_challenge        varchar(128) NOT NULL DEFAULT '',
    code_challenge_method varchar(8)   NOT NULL DEFAULT '',
    resource              varchar(255) NOT NULL DEFAULT '',
    login_hint            varchar(255) NOT NULL DEFAULT '',
    force_consent         boolean      NOT NULL,
    session_id            uuid,
    expires_at            timestamptz  NOT NULL,
    completed_at          timestamptz,
    CONSTRAINT fk_authorization_requests_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE,
    CONSTRAINT fk_authorization_requests_session FOREIGN KEY (session_id) REFERENCES user_sessions (id) ON DELETE SET NULL
);
CREATE INDEX idx_authorization_requests_application_id ON authorization_requests (application_id);
CREATE INDEX idx_authorization_requests_expires_at ON authorization_requests (expires_at);
CREATE INDEX idx_authorization_requests_session_id ON authorization_requests (session_id);
CREATE UNIQUE INDEX idx_authorization_requests_handle_hash ON authorization_requests (handle_hash);

CREATE TABLE pushed_requests (
    id             uuid        PRIMARY KEY,
    created_at     timestamptz NOT NULL,
    updated_at     timestamptz NOT NULL,
    handle_hash    varchar(64) NOT NULL,
    application_id uuid        NOT NULL,
    params         text        NOT NULL,
    expires_at     timestamptz NOT NULL,
    used_at        timestamptz,
    CONSTRAINT fk_pushed_requests_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE
);
CREATE INDEX idx_pushed_requests_application_id ON pushed_requests (application_id);
CREATE INDEX idx_pushed_requests_expires_at ON pushed_requests (expires_at);
CREATE UNIQUE INDEX idx_pushed_requests_handle_hash ON pushed_requests (handle_hash);

CREATE TABLE authorization_codes (
    id                    uuid         PRIMARY KEY,
    created_at            timestamptz  NOT NULL,
    updated_at            timestamptz  NOT NULL,
    code_hash             varchar(64)  NOT NULL,
    application_id        uuid         NOT NULL,
    user_id               uuid         NOT NULL,
    session_id            uuid,
    redirect_uri          varchar(512) NOT NULL,
    scope                 text         NOT NULL,
    nonce                 text         NOT NULL DEFAULT '',
    code_challenge        varchar(128) NOT NULL DEFAULT '',
    code_challenge_method varchar(8)   NOT NULL DEFAULT '',
    resource              varchar(255) NOT NULL DEFAULT '',
    authenticated_at      timestamptz  NOT NULL,
    methods               jsonb,
    expires_at            timestamptz  NOT NULL,
    used_at               timestamptz,
    CONSTRAINT fk_authorization_codes_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE,
    CONSTRAINT fk_authorization_codes_session FOREIGN KEY (session_id) REFERENCES user_sessions (id) ON DELETE SET NULL,
    CONSTRAINT fk_authorization_codes_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_authorization_codes_application_id ON authorization_codes (application_id);
CREATE INDEX idx_authorization_codes_expires_at ON authorization_codes (expires_at);
CREATE INDEX idx_authorization_codes_session_id ON authorization_codes (session_id);
CREATE INDEX idx_authorization_codes_user_id ON authorization_codes (user_id);
CREATE UNIQUE INDEX idx_authorization_codes_code_hash ON authorization_codes (code_hash);

CREATE TABLE refresh_tokens (
    id               uuid         PRIMARY KEY,
    created_at       timestamptz  NOT NULL,
    updated_at       timestamptz  NOT NULL,
    token_hash       varchar(64)  NOT NULL,
    family_id        uuid         NOT NULL,
    application_id   uuid         NOT NULL,
    user_id          uuid         NOT NULL,
    code_id          uuid,
    session_id       uuid,
    scope            text         NOT NULL,
    resource         varchar(255) NOT NULL DEFAULT '',
    authenticated_at timestamptz  NOT NULL,
    methods          jsonb,
    expires_at       timestamptz  NOT NULL,
    idle_expires_at  timestamptz,
    revoked_at       timestamptz,
    successor_id     uuid,
    successor_sealed bytea,
    CONSTRAINT fk_refresh_tokens_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE,
    CONSTRAINT fk_refresh_tokens_code FOREIGN KEY (code_id) REFERENCES authorization_codes (id) ON DELETE SET NULL,
    CONSTRAINT fk_refresh_tokens_session FOREIGN KEY (session_id) REFERENCES user_sessions (id) ON DELETE SET NULL,
    CONSTRAINT fk_refresh_tokens_successor FOREIGN KEY (successor_id) REFERENCES refresh_tokens (id) ON DELETE SET NULL,
    CONSTRAINT fk_refresh_tokens_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_refresh_tokens_application_id ON refresh_tokens (application_id);
CREATE INDEX idx_refresh_tokens_code_id ON refresh_tokens (code_id);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens (expires_at);
CREATE INDEX idx_refresh_tokens_family_id ON refresh_tokens (family_id);
CREATE INDEX idx_refresh_tokens_sealed ON refresh_tokens (revoked_at) WHERE (successor_sealed IS NOT NULL);
CREATE INDEX idx_refresh_tokens_session_id ON refresh_tokens (session_id);
CREATE INDEX idx_refresh_tokens_successor_id ON refresh_tokens (successor_id);
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens (user_id);
CREATE UNIQUE INDEX idx_refresh_tokens_token_hash ON refresh_tokens (token_hash);

CREATE TABLE device_authorizations (
    id               uuid         PRIMARY KEY,
    created_at       timestamptz  NOT NULL,
    updated_at       timestamptz  NOT NULL,
    device_code_hash varchar(64)  NOT NULL,
    user_code_hash   varchar(64)  NOT NULL,
    application_id   uuid         NOT NULL,
    scope            text         NOT NULL,
    resource         varchar(255) NOT NULL DEFAULT '',
    request_ip       varchar(45)  NOT NULL DEFAULT '',
    request_agent    varchar(255) NOT NULL DEFAULT '',
    status           varchar(16)  NOT NULL,
    "interval"       bigint       NOT NULL,
    user_id          uuid,
    session_id       uuid,
    authenticated_at timestamptz,
    methods          jsonb,
    last_polled_at   timestamptz,
    expires_at       timestamptz  NOT NULL,
    used_at          timestamptz,
    CONSTRAINT chk_device_authorizations_status CHECK (status IN ('pending', 'approved', 'denied')),
    CONSTRAINT fk_device_authorizations_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE,
    CONSTRAINT fk_device_authorizations_session FOREIGN KEY (session_id) REFERENCES user_sessions (id) ON DELETE SET NULL,
    CONSTRAINT fk_device_authorizations_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_device_authorizations_application_id ON device_authorizations (application_id);
CREATE INDEX idx_device_authorizations_expires_at ON device_authorizations (expires_at);
CREATE INDEX idx_device_authorizations_session_id ON device_authorizations (session_id);
CREATE INDEX idx_device_authorizations_user_id ON device_authorizations (user_id);
CREATE UNIQUE INDEX idx_device_authorizations_device_code_hash ON device_authorizations (device_code_hash);
CREATE UNIQUE INDEX idx_device_authorizations_user_code_hash ON device_authorizations (user_code_hash);

CREATE TABLE pending_sign_ins (
    id                      uuid         PRIMARY KEY,
    created_at              timestamptz  NOT NULL,
    updated_at              timestamptz  NOT NULL,
    handle_hash             varchar(64)  NOT NULL,
    user_id                 uuid         NOT NULL,
    request                 varchar(64)  NOT NULL DEFAULT '',
    methods                 jsonb,
    passkey                 text         NOT NULL DEFAULT '',
    link_connection_id      uuid,
    link_subject            varchar(512) NOT NULL DEFAULT '',
    link_email              varchar(255) NOT NULL DEFAULT '',
    step_up_session_id      uuid,
    application_id          uuid,
    device_authorization_id uuid,
    expires_at              timestamptz  NOT NULL,
    used_at                 timestamptz,
    CONSTRAINT fk_pending_sign_ins_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE,
    CONSTRAINT fk_pending_sign_ins_device_authorization FOREIGN KEY (device_authorization_id) REFERENCES device_authorizations (id) ON DELETE CASCADE,
    CONSTRAINT fk_pending_sign_ins_link_connection FOREIGN KEY (link_connection_id) REFERENCES sso_connections (id) ON DELETE CASCADE,
    CONSTRAINT fk_pending_sign_ins_step_up_session FOREIGN KEY (step_up_session_id) REFERENCES user_sessions (id) ON DELETE CASCADE,
    CONSTRAINT fk_pending_sign_ins_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
CREATE INDEX idx_pending_sign_ins_application_id ON pending_sign_ins (application_id);
CREATE INDEX idx_pending_sign_ins_device_authorization_id ON pending_sign_ins (device_authorization_id);
CREATE INDEX idx_pending_sign_ins_expires_at ON pending_sign_ins (expires_at);
CREATE INDEX idx_pending_sign_ins_link_connection_id ON pending_sign_ins (link_connection_id);
CREATE INDEX idx_pending_sign_ins_step_up_session_id ON pending_sign_ins (step_up_session_id);
CREATE INDEX idx_pending_sign_ins_user_id ON pending_sign_ins (user_id);
CREATE UNIQUE INDEX idx_pending_sign_ins_handle_hash ON pending_sign_ins (handle_hash);

CREATE TABLE client_assertions (
    id         uuid        PRIMARY KEY,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    hash       varchar(64) NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX idx_client_assertions_expires_at ON client_assertions (expires_at);
CREATE UNIQUE INDEX idx_client_assertions_hash ON client_assertions (hash);

CREATE TABLE token_revocations (
    id         uuid         PRIMARY KEY,
    created_at timestamptz  NOT NULL,
    updated_at timestamptz  NOT NULL,
    key        varchar(160) NOT NULL,
    revoked_at timestamptz  NOT NULL,
    expires_at timestamptz  NOT NULL
);
CREATE INDEX idx_token_revocations_expires_at ON token_revocations (expires_at);
CREATE UNIQUE INDEX idx_token_revocations_key ON token_revocations (key);

CREATE TABLE logout_deliveries (
    id             uuid         PRIMARY KEY,
    created_at     timestamptz  NOT NULL,
    updated_at     timestamptz  NOT NULL,
    application_id uuid         NOT NULL,
    session_id     uuid         NOT NULL,
    user_id        uuid         NOT NULL,
    email          varchar(255) NOT NULL DEFAULT '',
    status         varchar(16)  NOT NULL,
    attempts       bigint       NOT NULL,
    next_try_at    timestamptz  NOT NULL,
    last_error     varchar(255) NOT NULL DEFAULT '',
    delivered_at   timestamptz,
    expires_at     timestamptz  NOT NULL,
    CONSTRAINT chk_logout_deliveries_status CHECK (status IN ('pending', 'delivered', 'failed')),
    CONSTRAINT fk_logout_deliveries_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE
);
CREATE INDEX idx_logout_deliveries_application_id ON logout_deliveries (application_id);
CREATE INDEX idx_logout_deliveries_due ON logout_deliveries (status, next_try_at);
CREATE INDEX idx_logout_deliveries_expires_at ON logout_deliveries (expires_at);

-- Administrators

CREATE TABLE admins (
    id                uuid         PRIMARY KEY,
    created_at        timestamptz  NOT NULL,
    updated_at        timestamptz  NOT NULL,
    username          varchar(100) NOT NULL,
    email             varchar(255) NOT NULL,
    first_name        varchar(100) NOT NULL,
    last_name         varchar(100) NOT NULL,
    avatar_url        varchar(512) NOT NULL DEFAULT '',
    password_hash     varchar(255) NOT NULL,
    status            varchar(32)  NOT NULL DEFAULT 'invited',
    email_verified_at timestamptz,
    last_login_at     timestamptz,
    last_login_ip     varchar(45)  NOT NULL DEFAULT '',
    CONSTRAINT chk_admins_email_lower CHECK (email = lower(email)),
    CONSTRAINT chk_admins_status CHECK (status IN ('invited', 'active', 'suspended', 'disabled')),
    CONSTRAINT chk_admins_username_lower CHECK (username = lower(username))
);
CREATE INDEX idx_admins_status ON admins (status);
CREATE UNIQUE INDEX idx_admins_email ON admins (email);
CREATE UNIQUE INDEX idx_admins_username ON admins (username);

CREATE TABLE admin_settings (
    id                   uuid        PRIMARY KEY,
    created_at           timestamptz NOT NULL,
    updated_at           timestamptz NOT NULL,
    require_mfa          boolean     NOT NULL,
    idle_timeout_minutes bigint      NOT NULL DEFAULT 30
);
CREATE UNIQUE INDEX idx_admin_settings_one_row ON admin_settings ((true));

CREATE TABLE admin_roles (
    id          uuid         PRIMARY KEY,
    created_at  timestamptz  NOT NULL,
    updated_at  timestamptz  NOT NULL,
    name        varchar(64)  NOT NULL,
    description varchar(255) NOT NULL DEFAULT '',
    permissions jsonb
);
CREATE UNIQUE INDEX idx_admin_roles_name ON admin_roles (name);

CREATE TABLE admin_role_assignments (
    id             uuid        PRIMARY KEY,
    created_at     timestamptz NOT NULL,
    admin_id       uuid        NOT NULL,
    role_id        uuid        NOT NULL,
    application_id uuid,
    CONSTRAINT fk_admin_role_assignments_application FOREIGN KEY (application_id) REFERENCES applications (id) ON DELETE CASCADE,
    CONSTRAINT fk_admin_role_assignments_role FOREIGN KEY (role_id) REFERENCES admin_roles (id) ON DELETE CASCADE,
    CONSTRAINT fk_admins_assignments FOREIGN KEY (admin_id) REFERENCES admins (id) ON DELETE CASCADE
);
CREATE INDEX idx_admin_role_assignments_admin_id ON admin_role_assignments (admin_id);
CREATE INDEX idx_admin_role_assignments_application_id ON admin_role_assignments (application_id);
CREATE INDEX idx_admin_role_assignments_role_id ON admin_role_assignments (role_id);
CREATE UNIQUE INDEX idx_admin_role_assignments_global ON admin_role_assignments (admin_id, role_id) WHERE application_id IS NULL;
CREATE UNIQUE INDEX idx_admin_role_assignments_scoped ON admin_role_assignments (admin_id, role_id, application_id) WHERE application_id IS NOT NULL;

CREATE TABLE admin_sessions (
    id               uuid         PRIMARY KEY,
    created_at       timestamptz  NOT NULL,
    updated_at       timestamptz  NOT NULL,
    admin_id         uuid         NOT NULL,
    token_hash       varchar(64)  NOT NULL,
    expires_at       timestamptz  NOT NULL,
    revoked_at       timestamptz,
    is_mfa_passed    boolean      NOT NULL DEFAULT false,
    passkey_ceremony text         NOT NULL DEFAULT '',
    last_seen_at     timestamptz  NOT NULL,
    user_agent       varchar(255) NOT NULL DEFAULT '',
    ip               varchar(45)  NOT NULL DEFAULT '',
    CONSTRAINT fk_admins_sessions FOREIGN KEY (admin_id) REFERENCES admins (id) ON DELETE CASCADE
);
CREATE INDEX idx_admin_sessions_admin_id ON admin_sessions (admin_id);
CREATE INDEX idx_admin_sessions_expires_at ON admin_sessions (expires_at);
CREATE UNIQUE INDEX idx_admin_sessions_token_hash ON admin_sessions (token_hash);

CREATE TABLE admin_factors (
    id             uuid         PRIMARY KEY,
    created_at     timestamptz  NOT NULL,
    updated_at     timestamptz  NOT NULL,
    admin_id       uuid         NOT NULL,
    method         varchar(32)  NOT NULL,
    label          varchar(100) NOT NULL DEFAULT '',
    secret         text         NOT NULL,
    credential_id  varchar(255) NOT NULL DEFAULT '',
    recovery_codes jsonb,
    confirmed_at   timestamptz,
    last_used_at   timestamptz,
    CONSTRAINT chk_admin_factors_method CHECK (method IN ('totp', 'webauthn')),
    CONSTRAINT fk_admins_factors FOREIGN KEY (admin_id) REFERENCES admins (id) ON DELETE CASCADE
);
CREATE INDEX idx_admin_factors_admin_id ON admin_factors (admin_id);

CREATE TABLE audit_logs (
    id          uuid         PRIMARY KEY,
    created_at  timestamptz  NOT NULL,
    admin_id    uuid,
    actor_email varchar(255) NOT NULL DEFAULT '',
    action      varchar(128) NOT NULL,
    target_type varchar(64)  NOT NULL DEFAULT '',
    target_id   varchar(64)  NOT NULL DEFAULT '',
    metadata    jsonb,
    ip          varchar(45)  NOT NULL DEFAULT '',
    user_agent  varchar(255) NOT NULL DEFAULT ''
);
CREATE INDEX idx_audit_logs_created_id ON audit_logs (created_at DESC, id DESC);
CREATE INDEX idx_audit_logs_action_created ON audit_logs (action, created_at DESC);
CREATE INDEX idx_audit_logs_actor_created ON audit_logs (actor_email, created_at DESC);
CREATE INDEX idx_audit_logs_target ON audit_logs (target_type, target_id, created_at DESC);
CREATE INDEX idx_audit_logs_api ON audit_logs ((metadata ->> 'api_id')) WHERE metadata ->> 'api_id' IS NOT NULL;
`

// schemaDown drops everything schemaUp makes, the join tables included;
// CASCADE drops the foreign keys between them, so the order does not matter.
const schemaDown = `
DROP TABLE IF EXISTS
    admin_factors,
    admin_role_assignments,
    admin_roles,
    admin_sessions,
    admin_settings,
    admins,
    api_introspectors,
    api_scopes,
    apis,
    application_api_scopes,
    application_apis,
    applications,
    audit_logs,
    authorization_codes,
    authorization_requests,
    client_assertions,
    consents,
    device_authorizations,
    email_verifications,
    languages,
    login_codes,
    login_flows,
    logout_deliveries,
    mail_settings,
    organization_logos,
    organizations,
    otp_settings,
    passkey_logins,
    password_resets,
    pending_sign_ins,
    phone_codes,
    phone_settings,
    pushed_requests,
    refresh_tokens,
    saml_assertions,
    server_secrets,
    session_applications,
    sign_in_throttles,
    signing_keys,
    social_identities,
    social_logins,
    social_providers,
    sso_connections,
    sso_domain_verifications,
    sso_identities,
    sso_logins,
    token_exchange_rules,
    token_revocations,
    translations,
    user_factors,
    user_fields,
    user_recovery_codes,
    user_role_api_scopes,
    user_role_inherits,
    user_role_members,
    user_roles,
    user_sessions,
    users
CASCADE;
`
