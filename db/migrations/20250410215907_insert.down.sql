-- Mock data uses negative IDs so it never collides with real rows
-- (which get positive IDs from the identity sequences).
DELETE FROM blog_tag WHERE blog_id < 0 OR tag_id < 0;
DELETE FROM tag WHERE id < 0;
DELETE FROM blog WHERE id < 0;
