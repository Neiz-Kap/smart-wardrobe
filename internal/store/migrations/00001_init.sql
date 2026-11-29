-- +goose Up
CREATE TABLE app_settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE households (
    id         INTEGER PRIMARY KEY,
    name       TEXT     NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id           INTEGER PRIMARY KEY,
    household_id INTEGER  NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    display_name TEXT     NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX users_household ON users (household_id);

CREATE TABLE invites (
    token        TEXT PRIMARY KEY,
    household_id INTEGER  NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    created_by   INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at   INTEGER  NOT NULL,
    used_by      INTEGER REFERENCES users (id) ON DELETE SET NULL,
    used_at      DATETIME
);

CREATE TABLE sessions (
    token_hash TEXT PRIMARY KEY,
    user_id    INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at INTEGER  NOT NULL
);
CREATE INDEX sessions_user ON sessions (user_id);

CREATE TABLE machines (
    id           INTEGER PRIMARY KEY,
    household_id INTEGER  NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    name         TEXT     NOT NULL,
    capacity_kg  REAL     NOT NULL CHECK (capacity_kg >= 0),
    is_hand_wash BOOLEAN  NOT NULL DEFAULT 0,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX machines_household ON machines (household_id);
-- At most one built-in hand-wash pseudo machine per household.
CREATE UNIQUE INDEX machines_one_hand_wash ON machines (household_id) WHERE is_hand_wash = 1;

CREATE TABLE programs (
    id          INTEGER PRIMARY KEY,
    machine_id  INTEGER NOT NULL REFERENCES machines (id) ON DELETE CASCADE,
    position    INTEGER NOT NULL,
    name        TEXT    NOT NULL,
    max_temp_c  INTEGER NOT NULL CHECK (max_temp_c BETWEEN 0 AND 95),
    max_spin    INTEGER NOT NULL CHECK (max_spin >= 0),
    mode        TEXT    NOT NULL CHECK (mode IN ('normal', 'mild', 'very_mild', 'wool', 'hand', 'sport', 'quick')),
    has_prewash BOOLEAN NOT NULL DEFAULT 0
);
CREATE INDEX programs_machine ON programs (machine_id, position);

CREATE TABLE loads (
    id           INTEGER PRIMARY KEY,
    household_id INTEGER  NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    machine_id   INTEGER REFERENCES machines (id) ON DELETE SET NULL,
    machine_name TEXT     NOT NULL,
    position     INTEGER  NOT NULL,
    status       TEXT     NOT NULL CHECK (status IN ('created', 'running', 'drying', 'done', 'cancelled', 'archived')),
    strategy     TEXT     NOT NULL CHECK (strategy IN ('quality', 'balanced', 'minimum')),
    heavy_soil   BOOLEAN  NOT NULL DEFAULT 0,
    program_name TEXT     NOT NULL DEFAULT '',
    temp_c       INTEGER  NOT NULL,
    mode         TEXT     NOT NULL,
    spin_rpm     INTEGER  NOT NULL,
    hand_wash    BOOLEAN  NOT NULL DEFAULT 0,
    -- planner.Load serialised as JSON: detergent, pre-treatment, drying, warnings…
    plan_json    TEXT     NOT NULL,
    rationale    TEXT     NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX loads_household_status ON loads (household_id, status);

CREATE TABLE items (
    id                INTEGER PRIMARY KEY,
    household_id      INTEGER  NOT NULL REFERENCES households (id) ON DELETE CASCADE,
    owner_id          INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name              TEXT     NOT NULL,
    source_url        TEXT     NOT NULL DEFAULT '',
    photo             TEXT     NOT NULL DEFAULT '',
    category          TEXT     NOT NULL,
    color             TEXT     NOT NULL CHECK (color IN ('white', 'light', 'dark', 'colored')),
    fabric            TEXT     NOT NULL,
    has_print         BOOLEAN  NOT NULL DEFAULT 0,
    bleeds            BOOLEAN  NOT NULL DEFAULT 0,
    wears_before_wash INTEGER  NOT NULL CHECK (wears_before_wash >= 1),
    wear_count        INTEGER  NOT NULL DEFAULT 0 CHECK (wear_count >= 0),
    state             TEXT     NOT NULL DEFAULT 'clean' CHECK (state IN ('clean', 'dirty', 'in_load')),
    care_method       TEXT     NOT NULL CHECK (care_method IN ('machine', 'hand', 'dry_clean', 'steam_only')),
    weight_g          INTEGER  NOT NULL CHECK (weight_g > 0),
    wash_max_temp_c   INTEGER  NOT NULL CHECK (wash_max_temp_c BETWEEN 0 AND 95),
    wash_mode         TEXT     NOT NULL CHECK (wash_mode IN ('normal', 'mild', 'very_mild', 'hand', 'do_not_wash')),
    bleach            TEXT     NOT NULL CHECK (bleach IN ('any', 'non_chlorine', 'none')),
    tumble            TEXT     NOT NULL CHECK (tumble IN ('normal', 'low', 'none')),
    natural_dry       TEXT     NOT NULL CHECK (natural_dry IN ('line', 'drip', 'flat')),
    dry_shade         BOOLEAN  NOT NULL DEFAULT 0,
    iron_max          INTEGER  NOT NULL CHECK (iron_max BETWEEN 0 AND 3),
    dry_clean_allowed BOOLEAN  NOT NULL DEFAULT 1,
    wet_clean_allowed BOOLEAN  NOT NULL DEFAULT 1,
    -- The load the item currently sits in (state = in_load).
    load_id           INTEGER REFERENCES loads (id) ON DELETE SET NULL,
    created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX items_household ON items (household_id, state);
CREATE INDEX items_load ON items (load_id);

CREATE TABLE load_items (
    load_id  INTEGER NOT NULL REFERENCES loads (id) ON DELETE CASCADE,
    item_id  INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    PRIMARY KEY (load_id, item_id)
);
CREATE INDEX load_items_item ON load_items (item_id);

-- +goose Down
DROP TABLE load_items;
DROP TABLE items;
DROP TABLE loads;
DROP TABLE programs;
DROP TABLE machines;
DROP TABLE sessions;
DROP TABLE invites;
DROP TABLE users;
DROP TABLE households;
DROP TABLE app_settings;
