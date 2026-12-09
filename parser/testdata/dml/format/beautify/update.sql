-- Origin SQL:
UPDATE t SET a = 1 WHERE id = 1;
UPDATE db.t ON CLUSTER my_cluster SET a = a + 1, b = concat(b, 'x') WHERE id IN (SELECT id FROM s);
UPDATE t SET a = 1 IN PARTITION '2026-01' WHERE b > 0 SETTINGS mutations_sync = 1;


-- Beautify SQL:
UPDATE t
SET
  a = 1
WHERE id = 1;
UPDATE db.t ON CLUSTER my_cluster
SET
  a = a + 1,
  b = concat(b, 'x')
WHERE id IN (SELECT
  id
FROM
  s);
UPDATE t
SET
  a = 1
IN PARTITION '2026-01'
WHERE b > 0
SETTINGS
  mutations_sync=1;
