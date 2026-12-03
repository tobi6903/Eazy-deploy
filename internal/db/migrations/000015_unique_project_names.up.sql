-- The proxy routes by project name alone, so names must be unique across all users.
-- Rename any existing duplicates first. The project that keeps the name is the one
-- with a live deployment, then the oldest.
WITH ranked AS (
    SELECT id,
           ROW_NUMBER() OVER (
               PARTITION BY lower(name)
               ORDER BY (active_deployment_id IS NULL), created_at, id
           ) AS position
    FROM projects
)
UPDATE projects
SET name = left(lower(projects.name), 54) || '-' || left(projects.id::text, 8),
    production_url = ''
FROM ranked
WHERE projects.id = ranked.id AND ranked.position > 1;

CREATE UNIQUE INDEX idx_projects_name_unique ON projects (lower(name));
