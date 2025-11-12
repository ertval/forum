-- Seed initial categories for the forum
-- These categories should be created before creating posts

INSERT OR IGNORE INTO categories (id, name, description, created_at) VALUES
    ('550e8400-e29b-41d4-a716-446655440001', 'General', 'General discussion topics', datetime('now')),
    ('550e8400-e29b-41d4-a716-446655440002', 'Technology', 'Technology news and discussions', datetime('now')),
    ('550e8400-e29b-41d4-a716-446655440003', 'Gaming', 'Gaming discussions and news', datetime('now')),
    ('550e8400-e29b-41d4-a716-446655440004', 'Programming', 'Programming languages and development', datetime('now')),
    ('550e8400-e29b-41d4-a716-446655440005', 'Science', 'Science and research topics', datetime('now')),
    ('550e8400-e29b-41d4-a716-446655440006', 'Entertainment', 'Movies, TV shows, music', datetime('now')),
    ('550e8400-e29b-41d4-a716-446655440007', 'Sports', 'Sports news and discussions', datetime('now')),
    ('550e8400-e29b-41d4-a716-446655440008', 'Food', 'Cooking and food discussions', datetime('now'));
