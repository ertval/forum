-- Seed data for testing the forum homepage
-- This script assumes a clean database with proper schema

-- Disable foreign key constraints temporarily
PRAGMA foreign_keys = OFF;

-- Clear existing data in the right order (respecting foreign key constraints)
DELETE FROM reactions;
DELETE FROM comments;
DELETE FROM post_categories;
DELETE FROM posts;
DELETE FROM categories;
DELETE FROM users;

-- Enable foreign key constraints back
PRAGMA foreign_keys = ON;

-- Insert test users (INTEGER PRIMARY KEY - auto-increment)
INSERT OR IGNORE INTO users (email, username, password_hash, role, created_at, updated_at, is_active) VALUES
('alice@example.com', 'alice', '$2a$10$XqjW4P1YZF5lQ3Y6N0YGYuZdT7ZiYzQW9P7YZF5lQ3Y6N0YGYuZdT', 'user', datetime('now', '-7 days'), datetime('now', '-7 days'), 1),
('bob@example.com', 'bob', '$2a$10$XqjW4P1YZF5lQ3Y6N0YGYuZdT7ZiYzQW9P7YZF5lQ3Y6N0YGYuZdT', 'user', datetime('now', '-5 days'), datetime('now', '-5 days'), 1),
('charlie@example.com', 'charlie', '$2a$10$XqjW4P1YZF5lQ3Y6N0YGYuZdT7ZiYzQW9P7YZF5lQ3Y6N0YGYuZdT', 'user', datetime('now', '-3 days'), datetime('now', '-3 days'), 1),
('diana@example.com', 'diana', '$2a$10$XqjW4P1YZF5lQ3Y6N0YGYuZdT7ZiYzQW9P7YZF5lQ3Y6N0YGYuZdT', 'user', datetime('now', '-10 days'), datetime('now', '-10 days'), 1),
('eve@example.com', 'eve', '$2a$10$XqjW4P1YZF5lQ3Y6N0YGYuZdT7ZiYzQW9P7YZF5lQ3Y6N0YGYuZdT', 'moderator', datetime('now', '-8 days'), datetime('now', '-8 days'), 1),
('frank@example.com', 'frank', '$2a$10$XqjW4P1YZF5lQ3Y6N0YGYuZdT7ZiYzQW9P7YZF5lQ3Y6N0YGYuZdT', 'user', datetime('now', '-6 days'), datetime('now', '-6 days'), 1),
('grace@example.com', 'grace', '$2a$10$XqjW4P1YZF5lQ3Y6N0YGYuZdT7ZiYzQW9P7YZF5lQ3Y6N0YGYuZdT', 'user', datetime('now', '-4 days'), datetime('now', '-4 days'), 1),
('henry@example.com', 'henry', '$2a$10$XqjW4P1YZF5lQ3Y6N0YGYuZdT7ZiYzQW9P7YZF5lQ3Y6N0YGYuZdT', 'user', datetime('now', '-2 days'), datetime('now', '-2 days'), 1);

-- Insert test categories (TEXT PRIMARY KEY)
INSERT OR IGNORE INTO categories (id, name, description, created_at) VALUES
('general', 'General', 'General discussion topics', datetime('now', '-8 days')),
('technology', 'Technology', 'Tech-related posts and discussions', datetime('now', '-6 days')),
('gaming', 'Gaming', 'Video games and gaming culture', datetime('now', '-4 days')),
('science', 'Science', 'Science and research discussions', datetime('now', '-2 days')),
('entertainment', 'Entertainment', 'Movies, TV shows, and entertainment', datetime('now', '-1 day')),
('sports', 'Sports', 'Sports discussions and news', datetime('now', '-9 days')),
('health', 'Health', 'Health and wellness topics', datetime('now', '-7 days')),
('education', 'Education', 'Learning and educational content', datetime('now', '-5 days')),
('travel', 'Travel', 'Travel experiences and tips', datetime('now', '-3 days')),
('food', 'Food', 'Cooking, recipes, and food culture', datetime('now', '-1 day'));

-- Insert test posts (TEXT PRIMARY KEY, INTEGER author_id)
INSERT OR IGNORE INTO posts (id, title, content, author_id, created_at, updated_at) VALUES
('post-1', 'Welcome to the Forum!', 'This is the first post on our new forum. Feel free to create your own posts and join discussions!', 1, datetime('now', '-7 days'), datetime('now', '-7 days')),
('post-2', 'Best Programming Languages in 2025', 'What do you think are the best programming languages to learn in 2025? I am currently learning Go and loving it!', 2, datetime('now', '-5 days'), datetime('now', '-5 days')),
('post-3', 'Favorite Video Games', 'What are your favorite video games of all time? Mine has to be The Legend of Zelda: Breath of the Wild.', 3, datetime('now', '-3 days'), datetime('now', '-3 days')),
('post-4', 'AI and Machine Learning Trends', 'The field of AI is evolving rapidly. What trends are you most excited about?', 1, datetime('now', '-2 days'), datetime('now', '-2 days')),
('post-5', 'Latest Movie Recommendations', 'Just watched an amazing sci-fi movie. What have you been watching lately?', 2, datetime('now', '-1 day'), datetime('now', '-1 day')),
('post-6', 'Climate Change Research', 'Recent studies show significant progress in renewable energy. Lets discuss!', 3, datetime('now', '-12 hours'), datetime('now', '-12 hours')),
('post-7', 'Healthy Eating Habits', 'What are your go-to healthy eating habits? I try to eat more vegetables every day.', 4, datetime('now', '-9 days'), datetime('now', '-9 days')),
('post-8', 'Remote Work Tips', 'Working from home has its challenges. What tips do you have for staying productive?', 5, datetime('now', '-7 days'), datetime('now', '-7 days')),
('post-9', 'Favorite Travel Destinations', 'Where is your dream travel destination? Mine would be Japan in cherry blossom season!', 6, datetime('now', '-5 days'), datetime('now', '-5 days')),
('post-10', 'Learning New Skills', 'How do you approach learning new skills? Any recommended resources?', 7, datetime('now', '-3 days'), datetime('now', '-3 days')),
('post-11', 'Home Cooking Adventures', 'Share your best home cooking success stories or failures!', 8, datetime('now', '-1 day'), datetime('now', '-1 day')),
('post-12', 'Fitness Motivation', 'What keeps you motivated with your fitness routine?', 4, datetime('now', '-12 hours'), datetime('now', '-12 hours')),
('post-13', 'Book Recommendations', 'What books have you read recently that you would recommend?', 5, datetime('now', '-6 hours'), datetime('now', '-6 hours')),
('post-14', 'Tech Gadgets 2025', 'What tech gadgets are you excited about for 2025?', 6, datetime('now', '-3 hours'), datetime('now', '-3 hours'));

-- Associate posts with categories
INSERT OR IGNORE INTO post_categories (post_id, category_id) VALUES
('post-1', 'general'),   -- Welcome post in General
('post-2', 'technology'), -- Programming languages in Technology
('post-3', 'gaming'),     -- Video games in Gaming
('post-4', 'technology'), -- AI in Technology
('post-5', 'entertainment'), -- Movies in Entertainment
('post-6', 'science'),    -- Climate in Science
('post-7', 'health'),
('post-8', 'technology'),
('post-9', 'travel'),
('post-10', 'education'),
('post-11', 'food'),
('post-12', 'health'),
('post-13', 'general'),
('post-14', 'technology');

-- Insert some test reactions (TEXT target_id referencing posts.id)
INSERT OR IGNORE INTO reactions (user_id, target_id, target_type, type, created_at) VALUES
(2, 'post-1', 'post', 'like', datetime('now', '-6 days')),    -- bob likes post 1
(3, 'post-1', 'post', 'like', datetime('now', '-6 days')),    -- charlie likes post 1
(1, 'post-2', 'post', 'like', datetime('now', '-4 days')),    -- alice likes post 2
(3, 'post-2', 'post', 'like', datetime('now', '-4 days')),    -- charlie likes post 2
(1, 'post-3', 'post', 'like', datetime('now', '-2 days')),    -- alice likes post 3
(2, 'post-3', 'post', 'dislike', datetime('now', '-2 days')), -- bob dislikes post 3
(2, 'post-4', 'post', 'like', datetime('now', '-1 day')),     -- bob likes post 4
(3, 'post-5', 'post', 'like', datetime('now', '-12 hours')),  -- charlie likes post 5
(1, 'post-7', 'post', 'like', datetime('now', '-8 days')),
(2, 'post-7', 'post', 'like', datetime('now', '-8 days')),
(3, 'post-8', 'post', 'like', datetime('now', '-6 days')),
(4, 'post-8', 'post', 'dislike', datetime('now', '-6 days')),
(5, 'post-9', 'post', 'like', datetime('now', '-4 days')),
(6, 'post-10', 'post', 'like', datetime('now', '-2 days')),
(7, 'post-11', 'post', 'like', datetime('now', '-12 hours')),
(8, 'post-12', 'post', 'like', datetime('now', '-10 hours')),
(1, 'post-13', 'post', 'dislike', datetime('now', '-5 hours')),
(2, 'post-14', 'post', 'like', datetime('now', '-2 hours'));

-- Insert some test comments (INTEGER post_id and author_id)
INSERT OR IGNORE INTO comments (post_id, author_id, content, created_at, updated_at) VALUES
('post-1', 2, 'Great to be here!', datetime('now', '-6 days'), datetime('now', '-6 days')),        -- bob comments on post 1
('post-1', 3, 'Looking forward to interesting discussions.', datetime('now', '-6 days'), datetime('now', '-6 days')), -- charlie comments on post 1
('post-2', 1, 'I agree, Go is fantastic!', datetime('now', '-4 days'), datetime('now', '-4 days')), -- alice comments on post 2
('post-2', 3, 'Python is still my favorite though.', datetime('now', '-4 days'), datetime('now', '-4 days')), -- charlie comments on post 2
('post-3', 1, 'BOTW is amazing! Have you tried Tears of the Kingdom?', datetime('now', '-2 days'), datetime('now', '-2 days')), -- alice comments on post 3
('post-7', 1, 'I try to meal prep on Sundays!', datetime('now', '-8 days'), datetime('now', '-8 days')),
('post-7', 2, 'Smoothies are my favorite way to get more fruits.', datetime('now', '-8 days'), datetime('now', '-8 days')),
('post-8', 3, 'Having a dedicated workspace helps a lot.', datetime('now', '-6 days'), datetime('now', '-6 days')),
('post-9', 4, 'I would love to visit Iceland too!', datetime('now', '-4 days'), datetime('now', '-4 days')),
('post-10', 5, 'Online courses on Coursera are great.', datetime('now', '-2 days'), datetime('now', '-2 days')),
('post-11', 6, 'My first attempt at baking bread was a disaster, but second try was perfect!', datetime('now', '-12 hours'), datetime('now', '-12 hours')),
('post-12', 7, 'Finding a workout buddy keeps me accountable.', datetime('now', '-10 hours'), datetime('now', '-10 hours')),
('post-13', 8, 'Just finished "The Seven Husbands of Evelyn Hugo" - highly recommend!', datetime('now', '-5 hours'), datetime('now', '-5 hours')),
('post-14', 1, 'The new foldable phones look promising.', datetime('now', '-2 hours'), datetime('now', '-2 hours'));

-- Add some comment reactions
INSERT OR IGNORE INTO reactions (user_id, target_id, target_type, type, created_at) VALUES
(2, '1', 'comment', 'like', datetime('now', '-7 days')),
(3, '2', 'comment', 'like', datetime('now', '-7 days')),
(1, '3', 'comment', 'like', datetime('now', '-5 days')),
(4, '4', 'comment', 'dislike', datetime('now', '-3 days')),
(5, '5', 'comment', 'like', datetime('now', '-1 day')),
(6, '6', 'comment', 'like', datetime('now', '-10 hours')),
(7, '7', 'comment', 'like', datetime('now', '-8 hours')),
(8, '8', 'comment', 'dislike', datetime('now', '-4 hours')),
(1, '9', 'comment', 'like', datetime('now', '-1 hour'));

-- Verify data insertion
SELECT 'Users inserted: ' || COUNT(*) FROM users;
SELECT 'Categories inserted: ' || COUNT(*) FROM categories;
SELECT 'Posts inserted: ' || COUNT(*) FROM posts;
SELECT 'Comments inserted: ' || COUNT(*) FROM comments;
SELECT 'Reactions inserted: ' || COUNT(*) FROM reactions;
