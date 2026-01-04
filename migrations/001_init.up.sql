CREATE SCHEMA IF NOT EXISTS wb;

CREATE TABLE wb.events
(
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title       VARCHAR(255) NOT NULL,
    description TEXT,
    date        TIMESTAMP    NOT NULL,
    total_seats INTEGER      NOT NULL,
    available_seats INT NOT NULL,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    booking_timeout_minutes INTEGER NOT NULL DEFAULT 15
);

CREATE TABLE wb.users
(
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       VARCHAR(255) UNIQUE NOT NULL,
    name        VARCHAR(255)        NOT NULL,
    telegram_id VARCHAR(100),
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE wb.bookings
(
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id            UUID REFERENCES wb.events (id),
    user_id             UUID REFERENCES wb.users (id),
    seats               INTEGER   NOT NULL CHECK (seats > 0),
    status              VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'expired', 'cancelled')),
    expires_at          TIMESTAMP NOT NULL,
    reservation_timeout INTEGER   NOT NULL,
    created_at          TIMESTAMP   DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP   DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_bookings_event_id ON wb.bookings (event_id);
CREATE INDEX idx_bookings_user_id ON wb.bookings (user_id);
CREATE INDEX idx_bookings_status ON wb.bookings (status);
CREATE INDEX idx_bookings_expires_at ON wb.bookings (expires_at);
CREATE UNIQUE INDEX uniq_active_booking ON wb.bookings (event_id, user_id) WHERE status IN ('pending', 'confirmed');
