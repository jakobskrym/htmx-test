-- Add slug column to articles table
ALTER TABLE articles ADD COLUMN slug TEXT;

-- Create unique index on slug
CREATE UNIQUE INDEX articles_slug_idx ON articles(slug);

-- Generate slugs for existing articles from their titles
UPDATE articles SET slug = 
    LOWER(
        REGEXP_REPLACE(
            REGEXP_REPLACE(title, '[^a-zA-Z0-9\s-]', '', 'g'),
            '\s+', '-', 'g'
        )
    )
WHERE slug IS NULL;

-- Make slug NOT NULL after populating existing records
ALTER TABLE articles ALTER COLUMN slug SET NOT NULL;
