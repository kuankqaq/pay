-- Backfill default points accounts for existing users.
INSERT INTO points_accounts (user_id, points_type, balance, frozen_balance, version)
SELECT u.username, v.points_type, 0, 0, 0
FROM user_accounts u
CROSS JOIN (VALUES ('points'), ('credits')) AS v(points_type)
ON CONFLICT (user_id, points_type) DO NOTHING;
