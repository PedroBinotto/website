-- name: GetBlogs :many
SELECT
  b.id,
  b.title,
  b.synopsis,
  b.url,
  b.body,
  b.created_at,
  COALESCE(
    json_agg(
      json_build_object(
        'display_name', t.display_name,
        'url', t.url
      ) ORDER BY t.display_name
    ) FILTER (WHERE t.id IS NOT NULL),
    '[]'
  ) AS tags
FROM blog b
LEFT JOIN blog_tag bt ON bt.blog_id = b.id
LEFT JOIN tag t       ON t.id = bt.tag_id
GROUP BY b.id
ORDER BY b.created_at DESC, b.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: GetBlogsByTag :many
SELECT
  b.id,
  b.title,
  b.synopsis,
  b.url,
  b.body,
  b.created_at,
  COALESCE(
    json_agg(
      json_build_object(
        'display_name', t.display_name,
        'url', t.url
      ) ORDER BY t.display_name
    ) FILTER (WHERE t.id IS NOT NULL),
    '[]'
  ) AS tags
FROM blog b
LEFT JOIN blog_tag bt ON bt.blog_id = b.id
LEFT JOIN tag t       ON t.id = bt.tag_id
WHERE EXISTS (
  SELECT 1
  FROM blog_tag fbt
  JOIN tag ft ON ft.id = fbt.tag_id
  WHERE fbt.blog_id = b.id AND ft.url = sqlc.arg(tag_slug)
)
GROUP BY b.id
ORDER BY b.created_at DESC, b.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: GetBlogBySlug :one
SELECT
  b.id,
  b.title,
  b.synopsis,
  b.url,
  b.body,
  b.created_at,
  COALESCE(
    json_agg(
      json_build_object(
        'display_name', t.display_name,
        'url', t.url
      ) ORDER BY t.display_name
    ) FILTER (WHERE t.id IS NOT NULL),
    '[]'
  ) AS tags
FROM blog b
LEFT JOIN blog_tag bt ON bt.blog_id = b.id
LEFT JOIN tag t       ON t.id = bt.tag_id
WHERE b.url = sqlc.arg(slug)
GROUP BY b.id;

-- name: GetTagBySlug :one
SELECT id, display_name, url
FROM tag
WHERE url = sqlc.arg(slug);

-- name: GetSitemapBlogs :many
SELECT url, created_at
FROM blog
ORDER BY created_at DESC, id DESC;
