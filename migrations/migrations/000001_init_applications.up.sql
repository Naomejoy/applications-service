CREATE TABLE applications (
id serial PRIMARY KEY,
user_id INT  NOT NULL,
name VARCHAR(255) NOT NULL,
created_at TIMESTAMPZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at TIMESTAMPZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
deteted_at TIMESTAMPZ NULL

);
CREATE INDEX idx_applications_user_id ON applications(user_id);
CREATE INDEX idx_applications_created_at ON applications(created_at);
CREATE INDEX idx_applications_deleted_at ON applications(deleted_at

CREATE TABLE application_status (
    id SERIAL PRIMARY KEY,
    application_id INT NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    user_id INT NOT NULL,
    status VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_application_status_user_id ON application_status(user_id);
CREATE INDEX idx_application_status_application_id ON application_status(application_id);

CREATE TABLE application_file_type (
    id SERIAL PRIMARY KEY,
    application_id INT NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    file_type VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_application_file_type_application_id ON application_file_type(application_id);