CREATE TABLE roles (
    id   SERIAL PRIMARY KEY,
    code VARCHAR(20) NOT NULL UNIQUE,
    name VARCHAR(50) NOT NULL,
    CONSTRAINT roles_code_check CHECK (code IN ('manager', 'worker'))
);

CREATE TABLE employees (
    id            SERIAL PRIMARY KEY,
    full_name     VARCHAR(150) NOT NULL,
    login         VARCHAR(50)  NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role_id       INTEGER      NOT NULL REFERENCES roles (id),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    id          VARCHAR(128) PRIMARY KEY,
    employee_id INTEGER      NOT NULL REFERENCES employees (id) ON DELETE CASCADE,
    csrf_token  VARCHAR(128) NOT NULL,
    expires_at  TIMESTAMPTZ  NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE plots (
    id   SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE work_types (
    id   SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE tasks (
    id                 SERIAL PRIMARY KEY,
    title              VARCHAR(150) NOT NULL,
    description        TEXT,
    plot_id            INTEGER      NOT NULL REFERENCES plots (id),
    work_type_id       INTEGER      NOT NULL REFERENCES work_types (id),
    planned_start_date DATE         NOT NULL,
    planned_end_date   DATE         NOT NULL,
    status             VARCHAR(20)  NOT NULL DEFAULT 'not_started',
    version            INTEGER      NOT NULL DEFAULT 1,
    created_by         INTEGER      NOT NULL REFERENCES employees (id),
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    approved_at        TIMESTAMPTZ,
    approved_by        INTEGER      REFERENCES employees (id),
    cancelled_at       TIMESTAMPTZ,
    cancelled_by       INTEGER      REFERENCES employees (id),
    cancel_reason      VARCHAR(500),
    CONSTRAINT tasks_title_length_check CHECK (char_length(title) BETWEEN 3 AND 150),
    CONSTRAINT tasks_description_length_check CHECK (description IS NULL OR char_length(description) <= 2000),
    CONSTRAINT tasks_planned_dates_check CHECK (planned_end_date >= planned_start_date),
    CONSTRAINT tasks_status_check CHECK (status IN ('not_started', 'in_progress', 'pending_approval', 'done', 'cancelled')),
    CONSTRAINT tasks_version_check CHECK (version >= 1),
    CONSTRAINT tasks_approved_check CHECK ((status = 'done') = (approved_at IS NOT NULL AND approved_by IS NOT NULL)),
    CONSTRAINT tasks_cancelled_check CHECK ((status = 'cancelled') = (cancelled_at IS NOT NULL AND cancelled_by IS NOT NULL))
);

CREATE TABLE task_assignments (
    id           SERIAL PRIMARY KEY,
    task_id      INTEGER     NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    employee_id  INTEGER     NOT NULL REFERENCES employees (id),
    status       VARCHAR(20) NOT NULL DEFAULT 'not_started',
    assigned_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at   TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    comment      VARCHAR(1000),
    is_active    BOOLEAN     NOT NULL DEFAULT TRUE,
    removed_at   TIMESTAMPTZ,
    CONSTRAINT task_assignments_task_employee_key UNIQUE (task_id, employee_id),
    CONSTRAINT task_assignments_status_check CHECK (status IN ('not_started', 'in_progress', 'completed')),
    CONSTRAINT task_assignments_removed_check CHECK (is_active OR removed_at IS NOT NULL)
);

CREATE TABLE task_history (
    id            SERIAL PRIMARY KEY,
    task_id       INTEGER     NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    assignment_id INTEGER     REFERENCES task_assignments (id),
    event_type    VARCHAR(30) NOT NULL,
    old_value     TEXT,
    new_value     TEXT,
    author_id     INTEGER     NOT NULL REFERENCES employees (id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT task_history_event_type_check CHECK (event_type IN (
        'task_created',
        'task_updated',
        'assignee_added',
        'assignee_removed',
        'assignment_started',
        'assignment_completed',
        'status_changed',
        'task_approved',
        'task_cancelled'
    ))
);

CREATE INDEX idx_tasks_status ON tasks (status);
CREATE INDEX idx_tasks_planned_end_date ON tasks (planned_end_date);
CREATE INDEX idx_tasks_approved_at ON tasks (approved_at);
CREATE INDEX idx_task_assignments_employee_active ON task_assignments (employee_id, is_active);
CREATE INDEX idx_task_assignments_task_id ON task_assignments (task_id);
CREATE INDEX idx_task_history_task_created ON task_history (task_id, created_at);
CREATE INDEX idx_sessions_expires_at ON sessions (expires_at);
